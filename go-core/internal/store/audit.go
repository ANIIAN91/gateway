package store

import (
	"context"
	"database/sql"
)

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

func scanAudit(row scanner) (AuditLog, error) {
	var a AuditLog
	err := row.Scan(&a.ID, &a.Actor, &a.Action, &a.TargetType, &a.TargetID, &a.Decision, &a.Reason, &a.CreatedAt)
	return a, err
}

func insertAudit(ctx context.Context, tx *sql.Tx, actor, action, targetType string, targetID *string, decision, reason string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO audit_logs
(id,actor,action,target_type,target_id,decision,reason,created_at) VALUES (?,?,?,?,?,?,?,?)`,
		NewID(), actor, action, targetType, targetID, decision, reason, Now(),
	)
	return err
}
