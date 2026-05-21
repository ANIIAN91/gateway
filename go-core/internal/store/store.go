package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

type Task struct {
	ID               string  `json:"id"`
	TemplateID       *string `json:"template_id,omitempty"`
	Title            string  `json:"title"`
	Status           string  `json:"status"`
	ScheduledAt      *string `json:"scheduled_at,omitempty"`
	DueAt            *string `json:"due_at,omitempty"`
	CompletedAt      *string `json:"completed_at,omitempty"`
	CompletionSource *string `json:"completion_source,omitempty"`
	EvidenceID       *string `json:"evidence_id,omitempty"`
	LastRemindedAt   *string `json:"last_reminded_at,omitempty"`
	ReminderCount    int     `json:"reminder_count"`
	SnoozedUntil     *string `json:"snoozed_until,omitempty"`
	CreatedAt        string  `json:"created_at"`
	UpdatedAt        string  `json:"updated_at"`
}

type AuditLog struct {
	ID         string  `json:"id"`
	Actor      string  `json:"actor"`
	Action     string  `json:"action"`
	TargetType string  `json:"target_type"`
	TargetID   *string `json:"target_id,omitempty"`
	Decision   string  `json:"decision"`
	Reason     string  `json:"reason"`
	CreatedAt  string  `json:"created_at"`
}

type Health struct {
	OK            bool     `json:"ok"`
	MissingTables []string `json:"missing_tables"`
	Error         string   `json:"error,omitempty"`
}

func Open(ctx context.Context, path string) (*Store, error) {
	if path == "" {
		return nil, errors.New("db path is required")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	store := &Store{db: db}
	if err := store.Init(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return store, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) Init(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, "PRAGMA foreign_keys = ON"); err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, "PRAGMA journal_mode = WAL"); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, schema)
	return err
}

func (s *Store) Health(ctx context.Context) Health {
	rows, err := s.db.QueryContext(ctx, "SELECT name FROM sqlite_master WHERE type = 'table'")
	if err != nil {
		return Health{OK: false, Error: err.Error()}
	}
	defer rows.Close()
	existing := map[string]bool{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return Health{OK: false, Error: err.Error()}
		}
		existing[name] = true
	}
	missing := make([]string, 0)
	for _, table := range requiredTables {
		if !existing[table] {
			missing = append(missing, table)
		}
	}
	return Health{OK: len(missing) == 0, MissingTables: missing}
}

func (s *Store) CreateTask(ctx context.Context, title, description, dueAt, actor string) (Task, error) {
	now := Now()
	templateID := NewID()
	taskID := NewID()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Task{}, err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `
INSERT INTO task_templates (
  id,title,description,task_type,completion_mode,risk_level,repeat_rule,due_rule,
  remind_policy,auto_complete_on_success,requires_user_confirmation,evidence_required,
  enabled,created_at,updated_at
) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		templateID, title, description, "general", "user_confirm", "low", nil, nil,
		nil, 0, 1, 0, 1, now, now,
	)
	if err != nil {
		return Task{}, err
	}
	var due *string
	if dueAt != "" {
		due = &dueAt
	}
	_, err = tx.ExecContext(ctx, `
INSERT INTO task_instances (
  id,template_id,title,status,scheduled_at,due_at,created_at,updated_at
) VALUES (?,?,?,?,?,?,?,?)`,
		taskID, templateID, title, "waiting_confirm", now, due, now, now,
	)
	if err != nil {
		return Task{}, err
	}
	if err := insertEvent(ctx, tx, taskID, "created", "Task created by "+actor); err != nil {
		return Task{}, err
	}
	if err := insertAudit(ctx, tx, actor, "create_task", "task_instance", &taskID, "allow", "go-core"); err != nil {
		return Task{}, err
	}
	if err := tx.Commit(); err != nil {
		return Task{}, err
	}
	return s.GetTask(ctx, taskID)
}

func (s *Store) GetTask(ctx context.Context, id string) (Task, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id,template_id,title,status,scheduled_at,due_at,completed_at,
completion_source,evidence_id,last_reminded_at,reminder_count,snoozed_until,created_at,updated_at
FROM task_instances WHERE id = ?`, id)
	return scanTask(row)
}

func (s *Store) ListTasks(ctx context.Context, limit int) ([]Task, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,template_id,title,status,scheduled_at,due_at,completed_at,
completion_source,evidence_id,last_reminded_at,reminder_count,snoozed_until,created_at,updated_at
FROM task_instances ORDER BY COALESCE(due_at, scheduled_at, created_at) ASC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tasks []Task
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

func (s *Store) UpdateTaskStatus(ctx context.Context, id, status, actor, reason string) (Task, error) {
	current, err := s.GetTask(ctx, id)
	if err != nil {
		return Task{}, err
	}
	now := Now()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Task{}, err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, "UPDATE task_instances SET status = ?, updated_at = ? WHERE id = ?", status, now, id)
	if err != nil {
		return Task{}, err
	}
	message := fmt.Sprintf("%s -> %s; %s", current.Status, status, reason)
	if err := insertEvent(ctx, tx, id, "status_changed", message); err != nil {
		return Task{}, err
	}
	if err := insertAudit(ctx, tx, actor, "status_transition", "task_instance", &id, "allow", message); err != nil {
		return Task{}, err
	}
	if err := tx.Commit(); err != nil {
		return Task{}, err
	}
	return s.GetTask(ctx, id)
}

func (s *Store) DeleteTask(ctx context.Context, id, actor, reason string) (Task, error) {
	task, err := s.GetTask(ctx, id)
	if err != nil {
		return Task{}, err
	}
	if actor == "" {
		actor = "go-core"
	}
	if reason == "" {
		reason = "manual task deletion"
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Task{}, err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, "DELETE FROM task_instances WHERE id = ?", id)
	if err != nil {
		return Task{}, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return Task{}, err
	}
	if affected != 1 {
		return Task{}, errors.New("task not found")
	}
	if task.TemplateID != nil {
		_, err = tx.ExecContext(ctx, `DELETE FROM task_templates
WHERE id = ? AND NOT EXISTS (SELECT 1 FROM task_instances WHERE template_id = ?)`, *task.TemplateID, *task.TemplateID)
		if err != nil {
			return Task{}, err
		}
	}
	if err := insertAudit(ctx, tx, actor, "delete_task", "task_instance", &id, "allow", reason); err != nil {
		return Task{}, err
	}
	if err := tx.Commit(); err != nil {
		return Task{}, err
	}
	return task, nil
}

func (s *Store) AddAudit(ctx context.Context, actor, action, targetType string, targetID *string, decision, reason string) (AuditLog, error) {
	id := NewID()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO audit_logs
(id,actor,action,target_type,target_id,decision,reason,created_at) VALUES (?,?,?,?,?,?,?,?)`,
		id, actor, action, targetType, targetID, decision, reason, Now(),
	); err != nil {
		return AuditLog{}, err
	}
	return s.GetAudit(ctx, id)
}

func (s *Store) GetAudit(ctx context.Context, id string) (AuditLog, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id,actor,action,target_type,target_id,decision,reason,created_at
FROM audit_logs WHERE id = ?`, id)
	return scanAudit(row)
}

func (s *Store) ListAudit(ctx context.Context, limit int) ([]AuditLog, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,actor,action,target_type,target_id,decision,reason,created_at
FROM audit_logs ORDER BY created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var logs []AuditLog
	for rows.Next() {
		log, err := scanAudit(rows)
		if err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, rows.Err()
}

func (s *Store) DueTasks(ctx context.Context, now string, limit int) ([]Task, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,template_id,title,status,scheduled_at,due_at,completed_at,
completion_source,evidence_id,last_reminded_at,reminder_count,snoozed_until,created_at,updated_at
FROM task_instances
WHERE due_at IS NOT NULL AND due_at <= ? AND status NOT IN ('auto_done','user_done','cancelled','overdue')
ORDER BY due_at ASC LIMIT ?`, now, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tasks []Task
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

func Now() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func NewID() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf[:])
}

type scanner interface {
	Scan(dest ...any) error
}

func scanTask(row scanner) (Task, error) {
	var t Task
	err := row.Scan(&t.ID, &t.TemplateID, &t.Title, &t.Status, &t.ScheduledAt, &t.DueAt, &t.CompletedAt,
		&t.CompletionSource, &t.EvidenceID, &t.LastRemindedAt, &t.ReminderCount, &t.SnoozedUntil,
		&t.CreatedAt, &t.UpdatedAt)
	return t, err
}

func scanAudit(row scanner) (AuditLog, error) {
	var a AuditLog
	err := row.Scan(&a.ID, &a.Actor, &a.Action, &a.TargetType, &a.TargetID, &a.Decision, &a.Reason, &a.CreatedAt)
	return a, err
}

func insertEvent(ctx context.Context, tx *sql.Tx, taskID, eventType, message string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO task_events
(id,task_instance_id,event_type,message,created_at) VALUES (?,?,?,?,?)`,
		NewID(), taskID, eventType, message, Now(),
	)
	return err
}

func insertAudit(ctx context.Context, tx *sql.Tx, actor, action, targetType string, targetID *string, decision, reason string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO audit_logs
(id,actor,action,target_type,target_id,decision,reason,created_at) VALUES (?,?,?,?,?,?,?,?)`,
		NewID(), actor, action, targetType, targetID, decision, reason, Now(),
	)
	return err
}

var requiredTables = []string{"task_templates", "task_instances", "task_events", "evidences", "jobs", "audit_logs", "agent_profiles", "memories"}

const schema = `
CREATE TABLE IF NOT EXISTS task_templates (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT DEFAULT '',
    task_type TEXT NOT NULL,
    completion_mode TEXT NOT NULL,
    risk_level TEXT NOT NULL,
    repeat_rule TEXT,
    due_rule TEXT,
    remind_policy TEXT,
    auto_complete_on_success INTEGER NOT NULL DEFAULT 0,
    requires_user_confirmation INTEGER NOT NULL DEFAULT 0,
    evidence_required INTEGER NOT NULL DEFAULT 0,
    enabled INTEGER NOT NULL DEFAULT 1,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS task_instances (
    id TEXT PRIMARY KEY,
    template_id TEXT,
    title TEXT NOT NULL,
    status TEXT NOT NULL,
    scheduled_at TEXT,
    due_at TEXT,
    completed_at TEXT,
    completion_source TEXT,
    evidence_id TEXT,
    last_reminded_at TEXT,
    reminder_count INTEGER NOT NULL DEFAULT 0,
    snoozed_until TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    FOREIGN KEY(template_id) REFERENCES task_templates(id) ON DELETE SET NULL
);
CREATE INDEX IF NOT EXISTS idx_task_instances_status ON task_instances(status);
CREATE INDEX IF NOT EXISTS idx_task_instances_due_at ON task_instances(due_at);
CREATE INDEX IF NOT EXISTS idx_task_instances_title ON task_instances(title);
CREATE TABLE IF NOT EXISTS task_events (
    id TEXT PRIMARY KEY,
    task_instance_id TEXT NOT NULL,
    event_type TEXT NOT NULL,
    message TEXT DEFAULT '',
    evidence_id TEXT,
    created_at TEXT NOT NULL,
    FOREIGN KEY(task_instance_id) REFERENCES task_instances(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_task_events_instance ON task_events(task_instance_id);
CREATE TABLE IF NOT EXISTS evidences (
    id TEXT PRIMARY KEY,
    evidence_type TEXT NOT NULL,
    source TEXT NOT NULL,
    content TEXT,
    confidence REAL NOT NULL DEFAULT 1.0,
    created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS jobs (
    id TEXT PRIMARY KEY,
    task_instance_id TEXT,
    job_type TEXT NOT NULL,
    status TEXT NOT NULL,
    executor TEXT NOT NULL,
    input TEXT,
    output TEXT,
    error TEXT,
    created_at TEXT NOT NULL,
    started_at TEXT,
    finished_at TEXT,
    FOREIGN KEY(task_instance_id) REFERENCES task_instances(id) ON DELETE SET NULL
);
CREATE TABLE IF NOT EXISTS audit_logs (
    id TEXT PRIMARY KEY,
    actor TEXT NOT NULL,
    action TEXT NOT NULL,
    target_type TEXT NOT NULL,
    target_id TEXT,
    decision TEXT NOT NULL,
    reason TEXT DEFAULT '',
    created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS agent_profiles (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    kind TEXT NOT NULL,
    capability TEXT NOT NULL,
    status TEXT NOT NULL,
    tone TEXT NOT NULL,
    enabled INTEGER NOT NULL DEFAULT 1,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS memories (
    id TEXT PRIMARY KEY,
    scope TEXT NOT NULL DEFAULT 'global',
    kind TEXT NOT NULL DEFAULT 'note',
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    tags TEXT NOT NULL DEFAULT '[]',
    source TEXT NOT NULL DEFAULT 'manual',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    last_recalled_at TEXT
);
CREATE INDEX IF NOT EXISTS idx_memories_scope ON memories(scope);
CREATE INDEX IF NOT EXISTS idx_memories_kind ON memories(kind);
CREATE INDEX IF NOT EXISTS idx_memories_updated_at ON memories(updated_at);
CREATE INDEX IF NOT EXISTS idx_memories_title ON memories(title);`
