package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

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

func scanTask(row scanner) (Task, error) {
	var t Task
	err := row.Scan(&t.ID, &t.TemplateID, &t.Title, &t.Status, &t.ScheduledAt, &t.DueAt, &t.CompletedAt,
		&t.CompletionSource, &t.EvidenceID, &t.LastRemindedAt, &t.ReminderCount, &t.SnoozedUntil,
		&t.CreatedAt, &t.UpdatedAt)
	return t, err
}

func insertEvent(ctx context.Context, tx *sql.Tx, taskID, eventType, message string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO task_events
(id,task_instance_id,event_type,message,created_at) VALUES (?,?,?,?,?)`,
		NewID(), taskID, eventType, message, Now(),
	)
	return err
}
