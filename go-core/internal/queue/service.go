package queue

import (
	"context"
	"errors"
	"strings"

	"researchops-gateway-go/internal/store"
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
