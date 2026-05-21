package tasks

import (
	"context"
	"errors"
	"strings"

	"researchops-gateway-go/internal/state"
	"researchops-gateway-go/internal/store"
)

type Service struct {
	store *store.Store
}

func NewService(store *store.Store) *Service {
	return &Service{store: store}
}

func (s *Service) Create(ctx context.Context, title, dueAt, actor string) (store.Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return store.Task{}, errors.New("title is required")
	}
	if actor == "" {
		actor = "go-core"
	}
	return s.store.CreateTask(ctx, title, title, dueAt, actor)
}

func (s *Service) List(ctx context.Context, limit int) ([]store.Task, error) {
	return s.store.ListTasks(ctx, limit)
}

func (s *Service) Transition(ctx context.Context, id, next, actor, reason string) (store.Task, error) {
	task, err := s.store.GetTask(ctx, id)
	if err != nil {
		return store.Task{}, err
	}
	if err := state.AssertTransition(task.Status, next); err != nil {
		return store.Task{}, err
	}
	if actor == "" {
		actor = "go-core"
	}
	return s.store.UpdateTaskStatus(ctx, id, next, actor, reason)
}

func (s *Service) Delete(ctx context.Context, id, actor, reason string) (store.Task, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return store.Task{}, errors.New("task id is required")
	}
	if actor == "" {
		actor = "go-core"
	}
	return s.store.DeleteTask(ctx, id, actor, reason)
}
