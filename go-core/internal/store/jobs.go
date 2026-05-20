package store

import "context"

type Job struct {
	ID             string  `json:"id"`
	TaskInstanceID *string `json:"task_instance_id,omitempty"`
	JobType        string  `json:"job_type"`
	Status         string  `json:"status"`
	Executor       string  `json:"executor"`
	Input          *string `json:"input,omitempty"`
	Output         *string `json:"output,omitempty"`
	Error          *string `json:"error,omitempty"`
	CreatedAt      string  `json:"created_at"`
	StartedAt      *string `json:"started_at,omitempty"`
	FinishedAt     *string `json:"finished_at,omitempty"`
}

func (s *Store) EnqueueJob(ctx context.Context, taskID *string, jobType, executor, input string) (Job, error) {
	now := Now()
	id := NewID()
	var inputPtr *string
	if input != "" {
		inputPtr = &input
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO jobs
(id,task_instance_id,job_type,status,executor,input,created_at) VALUES (?,?,?,?,?,?,?)`,
		id, taskID, jobType, "pending", executor, inputPtr, now,
	)
	if err != nil {
		return Job{}, err
	}
	if _, err := s.AddAudit(ctx, "go-core", "enqueue_job", "job", &id, "allow", jobType); err != nil {
		return Job{}, err
	}
	return s.GetJob(ctx, id)
}

func (s *Store) GetJob(ctx context.Context, id string) (Job, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id,task_instance_id,job_type,status,executor,input,output,error,
created_at,started_at,finished_at FROM jobs WHERE id = ?`, id)
	return scanJob(row)
}

func (s *Store) ListJobs(ctx context.Context, limit int) ([]Job, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,task_instance_id,job_type,status,executor,input,output,error,
created_at,started_at,finished_at FROM jobs ORDER BY created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var jobs []Job
	for rows.Next() {
		job, err := scanJob(rows)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, job)
	}
	return jobs, rows.Err()
}

func (s *Store) NextPendingJob(ctx context.Context, executor string) (Job, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id,task_instance_id,job_type,status,executor,input,output,error,
created_at,started_at,finished_at FROM jobs
WHERE status = 'pending' AND executor = ?
ORDER BY created_at ASC LIMIT 1`, executor)
	return scanJob(row)
}

func (s *Store) MarkJobRunning(ctx context.Context, id string) (Job, error) {
	now := Now()
	_, err := s.db.ExecContext(ctx, "UPDATE jobs SET status = ?, started_at = ? WHERE id = ?", "running", now, id)
	if err != nil {
		return Job{}, err
	}
	if _, err := s.AddAudit(ctx, "go-core", "dispatch_job", "job", &id, "allow", "started"); err != nil {
		return Job{}, err
	}
	return s.GetJob(ctx, id)
}

func (s *Store) FinishJob(ctx context.Context, id string, ok bool, output string, errorMessage string) (Job, error) {
	status := "success"
	if !ok {
		status = "failed"
	}
	var outputPtr *string
	if output != "" {
		outputPtr = &output
	}
	var errorPtr *string
	if errorMessage != "" {
		errorPtr = &errorMessage
	}
	_, err := s.db.ExecContext(ctx, `UPDATE jobs
SET status = ?, output = ?, error = ?, finished_at = ? WHERE id = ?`, status, outputPtr, errorPtr, Now(), id)
	if err != nil {
		return Job{}, err
	}
	decision := "allow"
	if !ok {
		decision = "deny"
	}
	if _, err := s.AddAudit(ctx, "go-core", "finish_job", "job", &id, decision, status); err != nil {
		return Job{}, err
	}
	return s.GetJob(ctx, id)
}

func (s *Store) CancelJob(ctx context.Context, id string, reason string) (Job, error) {
	var reasonPtr *string
	if reason != "" {
		reasonPtr = &reason
	}
	_, err := s.db.ExecContext(ctx, `UPDATE jobs
SET status = ?, error = ?, finished_at = ? WHERE id = ?`, "canceled", reasonPtr, Now(), id)
	if err != nil {
		return Job{}, err
	}
	if _, err := s.AddAudit(ctx, "go-core", "cancel_job", "job", &id, "allow", reason); err != nil {
		return Job{}, err
	}
	return s.GetJob(ctx, id)
}

func scanJob(row scanner) (Job, error) {
	var j Job
	err := row.Scan(&j.ID, &j.TaskInstanceID, &j.JobType, &j.Status, &j.Executor, &j.Input, &j.Output,
		&j.Error, &j.CreatedAt, &j.StartedAt, &j.FinishedAt)
	return j, err
}
