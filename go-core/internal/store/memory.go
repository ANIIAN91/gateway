package store

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
)

type MemoryEntry struct {
	ID             string   `json:"id"`
	Scope          string   `json:"scope"`
	Kind           string   `json:"kind"`
	Title          string   `json:"title"`
	Content        string   `json:"content"`
	Tags           []string `json:"tags"`
	Source         string   `json:"source"`
	CreatedAt      string   `json:"created_at"`
	UpdatedAt      string   `json:"updated_at"`
	LastRecalledAt *string  `json:"last_recalled_at,omitempty"`
}

type MemoryFilter struct {
	Query string
	Scope string
	Kind  string
	Limit int
}

type MemoryStats struct {
	Total     int            `json:"total"`
	ByKind    map[string]int `json:"by_kind"`
	Backend   string         `json:"backend"`
	Ready     bool           `json:"ready"`
	Search    string         `json:"search"`
	WorkRoute string         `json:"work_route"`
}

func (s *Store) CreateMemory(ctx context.Context, scope, kind, title, content string, tags []string, source string) (MemoryEntry, error) {
	scope = normalizeMemoryScope(scope)
	kind = normalizeMemoryKind(kind)
	title = strings.TrimSpace(title)
	content = strings.TrimSpace(content)
	source = strings.TrimSpace(source)
	if content == "" {
		return MemoryEntry{}, errors.New("memory content is required")
	}
	if title == "" {
		title = deriveMemoryTitle(content)
	}
	if source == "" {
		source = "manual"
	}
	now := Now()
	id := NewID()
	encodedTags, err := encodeMemoryTags(tags)
	if err != nil {
		return MemoryEntry{}, err
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO memories
(id,scope,kind,title,content,tags,source,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?)`,
		id, scope, kind, title, content, encodedTags, source, now, now,
	); err != nil {
		return MemoryEntry{}, err
	}
	if _, err := s.AddAudit(ctx, "go-core", "create_memory", "memory", &id, "allow", title); err != nil {
		return MemoryEntry{}, err
	}
	return s.GetMemory(ctx, id)
}

func (s *Store) GetMemory(ctx context.Context, id string) (MemoryEntry, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return MemoryEntry{}, errors.New("memory id is required")
	}
	row := s.db.QueryRowContext(ctx, `SELECT id,scope,kind,title,content,tags,source,created_at,updated_at,last_recalled_at
FROM memories WHERE id = ?`, id)
	return scanMemory(row)
}

func (s *Store) ForgetMemory(ctx context.Context, id string, reason string) (MemoryEntry, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return MemoryEntry{}, errors.New("memory id is required")
	}
	reason = strings.TrimSpace(reason)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return MemoryEntry{}, err
	}
	defer tx.Rollback()
	row := tx.QueryRowContext(ctx, `SELECT id,scope,kind,title,content,tags,source,created_at,updated_at,last_recalled_at
FROM memories WHERE id = ?`, id)
	memory, err := scanMemory(row)
	if err != nil {
		return MemoryEntry{}, err
	}
	result, err := tx.ExecContext(ctx, `DELETE FROM memories WHERE id = ?`, id)
	if err != nil {
		return MemoryEntry{}, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return MemoryEntry{}, err
	}
	if affected != 1 {
		return MemoryEntry{}, errors.New("memory not found")
	}
	if reason == "" {
		reason = memory.Title
	}
	if err := insertAudit(ctx, tx, "go-core", "forget_memory", "memory", &id, "allow", reason); err != nil {
		return MemoryEntry{}, err
	}
	if err := tx.Commit(); err != nil {
		return MemoryEntry{}, err
	}
	return memory, nil
}

func (s *Store) SearchMemories(ctx context.Context, filter MemoryFilter) ([]MemoryEntry, error) {
	limit := filter.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	clauses := []string{"1=1"}
	args := []any{}
	if scope := strings.TrimSpace(filter.Scope); scope != "" {
		clauses = append(clauses, "scope = ?")
		args = append(args, scope)
	}
	if kind := strings.TrimSpace(filter.Kind); kind != "" {
		clauses = append(clauses, "kind = ?")
		args = append(args, normalizeMemoryKind(kind))
	}
	if query := strings.TrimSpace(filter.Query); query != "" {
		searchClauses := []string{}
		for _, term := range memorySearchTerms(query) {
			like := "%" + strings.ToLower(term) + "%"
			searchClauses = append(searchClauses, `(lower(title) LIKE ? OR lower(content) LIKE ? OR lower(tags) LIKE ? OR lower(source) LIKE ?)`)
			args = append(args, like, like, like, like)
		}
		if len(searchClauses) > 0 {
			clauses = append(clauses, "("+strings.Join(searchClauses, " OR ")+")")
		}
	}
	args = append(args, limit)
	rows, err := s.db.QueryContext(ctx, `SELECT id,scope,kind,title,content,tags,source,created_at,updated_at,last_recalled_at
FROM memories WHERE `+strings.Join(clauses, " AND ")+` ORDER BY updated_at DESC LIMIT ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	memories := []MemoryEntry{}
	for rows.Next() {
		memory, err := scanMemory(rows)
		if err != nil {
			return nil, err
		}
		memories = append(memories, memory)
	}
	return memories, rows.Err()
}

func (s *Store) MarkMemoriesRecalled(ctx context.Context, ids []string) error {
	clean := make([]string, 0, len(ids))
	for _, id := range ids {
		if trimmed := strings.TrimSpace(id); trimmed != "" {
			clean = append(clean, trimmed)
		}
	}
	if len(clean) == 0 {
		return nil
	}
	now := Now()
	for _, id := range clean {
		if _, err := s.db.ExecContext(ctx, `UPDATE memories SET last_recalled_at = ? WHERE id = ?`, now, id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) MemoryStats(ctx context.Context) (MemoryStats, error) {
	stats := MemoryStats{ByKind: map[string]int{}, Backend: "sqlite", Ready: true, Search: "keyword", WorkRoute: "/memory"}
	row := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM memories`)
	if err := row.Scan(&stats.Total); err != nil {
		return MemoryStats{}, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT kind, COUNT(*) FROM memories GROUP BY kind ORDER BY kind ASC`)
	if err != nil {
		return MemoryStats{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var kind string
		var count int
		if err := rows.Scan(&kind, &count); err != nil {
			return MemoryStats{}, err
		}
		stats.ByKind[kind] = count
	}
	return stats, rows.Err()
}

func scanMemory(row scanner) (MemoryEntry, error) {
	var memory MemoryEntry
	var encodedTags string
	err := row.Scan(
		&memory.ID,
		&memory.Scope,
		&memory.Kind,
		&memory.Title,
		&memory.Content,
		&encodedTags,
		&memory.Source,
		&memory.CreatedAt,
		&memory.UpdatedAt,
		&memory.LastRecalledAt,
	)
	if err != nil {
		return MemoryEntry{}, err
	}
	memory.Tags = decodeMemoryTags(encodedTags)
	return memory, nil
}

func normalizeMemoryScope(scope string) string {
	scope = strings.TrimSpace(scope)
	if scope == "" {
		return "global"
	}
	return scope
}

func normalizeMemoryKind(kind string) string {
	kind = strings.ToLower(strings.TrimSpace(kind))
	if kind == "" {
		return "note"
	}
	return kind
}

func deriveMemoryTitle(content string) string {
	title := strings.TrimSpace(strings.Split(content, "\n")[0])
	title = strings.TrimSpace(truncateMemoryRunes(title, 80))
	if title == "" {
		return "Untitled memory"
	}
	return title
}

func truncateMemoryRunes(value string, max int) string {
	if max <= 0 {
		return ""
	}
	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	return string(runes[:max])
}

func encodeMemoryTags(tags []string) (string, error) {
	normalized := make([]string, 0, len(tags))
	seen := map[string]bool{}
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag == "" || seen[tag] {
			continue
		}
		seen[tag] = true
		normalized = append(normalized, tag)
	}
	encoded, err := json.Marshal(normalized)
	return string(encoded), err
}

func decodeMemoryTags(encoded string) []string {
	if strings.TrimSpace(encoded) == "" {
		return []string{}
	}
	var tags []string
	if err := json.Unmarshal([]byte(encoded), &tags); err != nil {
		return []string{}
	}
	if tags == nil {
		return []string{}
	}
	return tags
}

func memorySearchTerms(query string) []string {
	terms := []string{strings.TrimSpace(query)}
	seen := map[string]bool{strings.ToLower(strings.TrimSpace(query)): true}
	for _, field := range strings.Fields(query) {
		field = strings.TrimSpace(field)
		key := strings.ToLower(field)
		if len([]rune(field)) < 2 || seen[key] {
			continue
		}
		seen[key] = true
		terms = append(terms, field)
		if len(terms) >= 8 {
			break
		}
	}
	return terms
}
