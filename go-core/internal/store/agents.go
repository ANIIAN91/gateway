package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

type AgentProfile struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Capability string `json:"capability"`
	Status     string `json:"status"`
	Tone       string `json:"tone"`
	Enabled    bool   `json:"enabled"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

func (s *Store) CreateAgentProfile(ctx context.Context, name, kind, capability string) (AgentProfile, error) {
	name = strings.TrimSpace(name)
	kind = strings.TrimSpace(kind)
	capability = strings.TrimSpace(capability)
	if name == "" {
		return AgentProfile{}, errors.New("agent name is required")
	}
	if kind == "" {
		kind = "custom"
	}
	if capability == "" {
		capability = "manual workflow"
	}
	now := Now()
	id := NewID()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO agent_profiles
(id,name,kind,capability,status,tone,enabled,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?)`,
		id, name, kind, capability, "Profiled", "info", 1, now, now,
	); err != nil {
		return AgentProfile{}, err
	}
	if _, err := s.AddAudit(ctx, "go-core", "create_agent_profile", "agent_profile", &id, "allow", name); err != nil {
		return AgentProfile{}, err
	}
	return s.GetAgentProfile(ctx, id)
}

func (s *Store) UpsertAgentProfile(ctx context.Context, id string, name string, kind string, capability string) (AgentProfile, bool, error) {
	id = strings.TrimSpace(id)
	name = strings.TrimSpace(name)
	kind = strings.TrimSpace(kind)
	capability = strings.TrimSpace(capability)
	if id == "" {
		return AgentProfile{}, false, errors.New("agent profile id is required")
	}
	if name == "" {
		return AgentProfile{}, false, errors.New("agent name is required")
	}
	if kind == "" {
		kind = "custom"
	}
	if capability == "" {
		capability = "manual workflow"
	}
	now := Now()
	_, err := s.GetAgentProfile(ctx, id)
	created := errors.Is(err, sql.ErrNoRows)
	if err != nil && !created {
		return AgentProfile{}, false, err
	}
	if created {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO agent_profiles
(id,name,kind,capability,status,tone,enabled,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?)`,
			id, name, kind, capability, "Profiled", "info", 1, now, now,
		); err != nil {
			return AgentProfile{}, false, err
		}
	} else {
		if _, err := s.db.ExecContext(ctx, `UPDATE agent_profiles
SET name = ?, kind = ?, capability = ?, status = ?, tone = ?, enabled = 1, updated_at = ? WHERE id = ?`,
			name, kind, capability, "Profiled", "info", now, id,
		); err != nil {
			return AgentProfile{}, false, err
		}
	}
	action := "scan_agent_profile"
	if !created {
		action = "rescan_agent_profile"
	}
	if _, err := s.AddAudit(ctx, "go-core", action, "agent_profile", &id, "allow", name); err != nil {
		return AgentProfile{}, false, err
	}
	profile, err := s.GetAgentProfile(ctx, id)
	return profile, created, err
}

func (s *Store) GetAgentProfile(ctx context.Context, id string) (AgentProfile, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id,name,kind,capability,status,tone,enabled,created_at,updated_at
FROM agent_profiles WHERE id = ?`, id)
	return scanAgentProfile(row)
}

func (s *Store) ListAgentProfiles(ctx context.Context, limit int) ([]AgentProfile, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,name,kind,capability,status,tone,enabled,created_at,updated_at
FROM agent_profiles WHERE enabled = 1 ORDER BY created_at ASC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	profiles := []AgentProfile{}
	for rows.Next() {
		profile, err := scanAgentProfile(rows)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, profile)
	}
	return profiles, rows.Err()
}

func (s *Store) ListArchivedAgentProfiles(ctx context.Context, limit int) ([]AgentProfile, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,name,kind,capability,status,tone,enabled,created_at,updated_at
FROM agent_profiles WHERE enabled = 0 ORDER BY updated_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	profiles := []AgentProfile{}
	for rows.Next() {
		profile, err := scanAgentProfile(rows)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, profile)
	}
	return profiles, rows.Err()
}

func (s *Store) UpdateAgentProfile(ctx context.Context, id string, name string, kind string, capability string) (AgentProfile, error) {
	id = strings.TrimSpace(id)
	name = strings.TrimSpace(name)
	kind = strings.TrimSpace(kind)
	capability = strings.TrimSpace(capability)
	if id == "" {
		return AgentProfile{}, errors.New("agent profile id is required")
	}
	if name == "" {
		return AgentProfile{}, errors.New("agent name is required")
	}
	if kind == "" {
		kind = "custom"
	}
	if capability == "" {
		capability = "manual workflow"
	}
	now := Now()
	result, err := s.db.ExecContext(ctx, `UPDATE agent_profiles
SET name = ?, kind = ?, capability = ?, updated_at = ? WHERE id = ? AND enabled = 1`,
		name, kind, capability, now, id,
	)
	if err != nil {
		return AgentProfile{}, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return AgentProfile{}, err
	}
	if affected == 0 {
		return AgentProfile{}, errors.New("agent profile not found")
	}
	if _, err := s.AddAudit(ctx, "go-core", "update_agent_profile", "agent_profile", &id, "allow", name); err != nil {
		return AgentProfile{}, err
	}
	return s.GetAgentProfile(ctx, id)
}

func (s *Store) ArchiveAgentProfile(ctx context.Context, id string, reason string) (AgentProfile, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return AgentProfile{}, errors.New("agent profile id is required")
	}
	now := Now()
	result, err := s.db.ExecContext(ctx, `UPDATE agent_profiles
SET enabled = 0, status = ?, tone = ?, updated_at = ? WHERE id = ? AND enabled = 1`,
		"Archived", "info", now, id,
	)
	if err != nil {
		return AgentProfile{}, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return AgentProfile{}, err
	}
	if affected == 0 {
		return AgentProfile{}, errors.New("agent profile not found")
	}
	if strings.TrimSpace(reason) == "" {
		reason = "manual archive"
	}
	if _, err := s.AddAudit(ctx, "go-core", "archive_agent_profile", "agent_profile", &id, "allow", reason); err != nil {
		return AgentProfile{}, err
	}
	return s.GetAgentProfile(ctx, id)
}

func (s *Store) RestoreAgentProfile(ctx context.Context, id string, reason string) (AgentProfile, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return AgentProfile{}, errors.New("agent profile id is required")
	}
	now := Now()
	result, err := s.db.ExecContext(ctx, `UPDATE agent_profiles
SET enabled = 1, status = ?, tone = ?, updated_at = ? WHERE id = ? AND enabled = 0`,
		"Profiled", "info", now, id,
	)
	if err != nil {
		return AgentProfile{}, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return AgentProfile{}, err
	}
	if affected == 0 {
		return AgentProfile{}, errors.New("agent profile not found")
	}
	if strings.TrimSpace(reason) == "" {
		reason = "manual restore"
	}
	if _, err := s.AddAudit(ctx, "go-core", "restore_agent_profile", "agent_profile", &id, "allow", reason); err != nil {
		return AgentProfile{}, err
	}
	return s.GetAgentProfile(ctx, id)
}

func scanAgentProfile(row scanner) (AgentProfile, error) {
	var profile AgentProfile
	var enabled int
	err := row.Scan(
		&profile.ID,
		&profile.Name,
		&profile.Kind,
		&profile.Capability,
		&profile.Status,
		&profile.Tone,
		&enabled,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)
	profile.Enabled = enabled != 0
	return profile, err
}
