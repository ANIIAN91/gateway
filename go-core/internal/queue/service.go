package queue

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"researchops-gateway-go/internal/executor"
	"researchops-gateway-go/internal/store"
)

var ErrNoPendingJobs = errors.New("no pending jobs")
var ErrJobNotPending = errors.New("job is not pending")

const (
	StatusPending  = "pending"
	StatusRunning  = "running"
	StatusSuccess  = "success"
	StatusFailed   = "failed"
	StatusCanceled = "canceled"
)

type Service struct {
	store *store.Store
}

func NewService(store *store.Store) *Service {
	return &Service{store: store}
}

func (s *Service) Enqueue(ctx context.Context, taskID *string, jobType, executor, input string) (store.Job, error) {
	jobType = strings.TrimSpace(jobType)
	executor = strings.TrimSpace(executor)
	if jobType == "" {
		return store.Job{}, errors.New("job_type is required")
	}
	if executor == "" {
		executor = "python"
	}
	return s.store.EnqueueJob(ctx, taskID, jobType, executor, input)
}

func (s *Service) List(ctx context.Context, limit int) ([]store.Job, error) {
	return s.store.ListJobs(ctx, limit)
}

func (s *Service) Summary(ctx context.Context) (StatusSummary, error) {
	counts, err := s.store.CountJobsByStatus(ctx)
	if err != nil {
		return StatusSummary{}, err
	}
	return StatusSummary{
		Total:    counts.Total,
		ByStatus: withKnownStatusKeys(counts.ByStatus),
	}, nil
}

func SummarizeJobs(jobs []store.Job) StatusSummary {
	byStatus := withKnownStatusKeys(nil)
	for _, job := range jobs {
		byStatus[job.Status]++
	}
	return StatusSummary{
		Total:    len(jobs),
		ByStatus: byStatus,
	}
}

func withKnownStatusKeys(byStatus map[string]int) map[string]int {
	if byStatus == nil {
		byStatus = map[string]int{}
	}
	for _, status := range []string{StatusPending, StatusRunning, StatusSuccess, StatusFailed, StatusCanceled} {
		if _, ok := byStatus[status]; !ok {
			byStatus[status] = 0
		}
	}
	return byStatus
}

func (s *Service) CancelPending(ctx context.Context, id string, reason string) (store.Job, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return store.Job{}, errors.New("job id is required")
	}
	job, err := s.store.GetJob(ctx, id)
	if err != nil {
		return store.Job{}, err
	}
	if job.Status != StatusPending {
		return store.Job{}, ErrJobNotPending
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = "manual cancel"
	}
	return s.store.CancelJob(ctx, id, reason)
}

func (s *Service) DispatchNext(ctx context.Context, runner Runner) (DispatchResult, error) {
	job, err := s.store.NextPendingJob(ctx, "python")
	if errors.Is(err, sql.ErrNoRows) {
		return DispatchResult{}, ErrNoPendingJobs
	}
	if err != nil {
		return DispatchResult{}, err
	}
	job, err = s.store.MarkJobRunning(ctx, job.ID)
	if err != nil {
		return DispatchResult{}, err
	}
	input := ""
	if job.Input != nil {
		input = *job.Input
	}
	result, err := runner.Run(ctx, job.JobType, input)
	output := marshalResult(result)
	if err != nil {
		finished, finishErr := s.store.FinishJob(ctx, job.ID, false, output, err.Error())
		if finishErr != nil {
			return DispatchResult{}, finishErr
		}
		return DispatchResult{Job: finished, Result: result}, err
	}
	errorMessage := ""
	if !result.OK {
		errorMessage = result.Message
	}
	finished, err := s.store.FinishJob(ctx, job.ID, result.OK, output, errorMessage)
	if err != nil {
		return DispatchResult{}, err
	}
	return DispatchResult{Job: finished, Result: result}, nil
}

func (s *Service) Drain(ctx context.Context, runner Runner, max int) DrainResult {
	if max <= 0 {
		max = 10
	}
	if max > 100 {
		max = 100
	}
	result := DrainResult{Dispatched: []DispatchResult{}}
	for result.Attempted < max {
		dispatched, err := s.DispatchNext(ctx, runner)
		if errors.Is(err, ErrNoPendingJobs) {
			break
		}
		result.Attempted++
		if err != nil {
			result.Errors = append(result.Errors, err.Error())
			if dispatched.Job.ID != "" {
				result.Dispatched = append(result.Dispatched, dispatched)
			}
			continue
		}
		result.Dispatched = append(result.Dispatched, dispatched)
	}
	return result
}

func (s *Service) RunWorker(ctx context.Context, runner Runner, interval time.Duration, batchSize int) {
	if interval <= 0 {
		interval = time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = s.Drain(ctx, runner, batchSize)
		}
	}
}

type Runner interface {
	Run(ctx context.Context, jobType string, input string) (executor.Result, error)
}

type DispatchResult struct {
	Job    store.Job       `json:"job"`
	Result executor.Result `json:"result"`
}

type DrainResult struct {
	Attempted  int              `json:"attempted"`
	Dispatched []DispatchResult `json:"dispatched"`
	Errors     []string         `json:"errors,omitempty"`
}

type StatusSummary struct {
	Total    int            `json:"total"`
	ByStatus map[string]int `json:"by_status"`
}

func marshalResult(result executor.Result) string {
	payload, err := json.Marshal(result)
	if err != nil {
		return ""
	}
	return string(payload)
}
