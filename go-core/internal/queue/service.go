package queue

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	"researchops-gateway-go/internal/executor"
	"researchops-gateway-go/internal/store"
)

var ErrNoPendingJobs = errors.New("no pending jobs")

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

type Runner interface {
	Run(ctx context.Context, jobType string, input string) (executor.Result, error)
}

type DispatchResult struct {
	Job    store.Job       `json:"job"`
	Result executor.Result `json:"result"`
}

func marshalResult(result executor.Result) string {
	payload, err := json.Marshal(result)
	if err != nil {
		return ""
	}
	return string(payload)
}
