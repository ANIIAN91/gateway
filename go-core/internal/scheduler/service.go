package scheduler

import (
	"context"
	"time"

	"researchops-gateway-go/internal/state"
	"researchops-gateway-go/internal/store"
	"researchops-gateway-go/internal/tasks"
)

type Service struct {
	store *store.Store
	tasks *tasks.Service
	now   func() time.Time
}

type ScanResult struct {
	Scanned int          `json:"scanned"`
	Changed []store.Task `json:"changed"`
}

func NewService(store *store.Store, tasks *tasks.Service) *Service {
	return &Service{
		store: store,
		tasks: tasks,
		now:   time.Now,
	}
}

func (s *Service) ScanDue(ctx context.Context) (ScanResult, error) {
	now := s.now().UTC().Format(time.RFC3339)
	due, err := s.store.DueTasks(ctx, now, 100)
	if err != nil {
		return ScanResult{}, err
	}
	result := ScanResult{Scanned: len(due)}
	for _, task := range due {
		changed, err := s.tasks.Transition(ctx, task.ID, state.Overdue, "scheduler", "deadline passed")
		if err != nil {
			return result, err
		}
		result.Changed = append(result.Changed, changed)
	}
	return result, nil
}

func (s *Service) Run(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 10 * time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_, _ = s.ScanDue(ctx)
		}
	}
}
