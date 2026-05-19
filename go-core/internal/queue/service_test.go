package queue

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"researchops-gateway-go/internal/executor"
	"researchops-gateway-go/internal/store"
)

func TestDispatchNextSuccess(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	service := NewService(st)
	created, err := service.Enqueue(ctx, nil, "backup-check", "python", `{"path":"data/backups"}`)
	if err != nil {
		t.Fatal(err)
	}
	result, err := service.DispatchNext(ctx, fakeRunner{result: executor.Result{OK: true, Message: "ok"}})
	if err != nil {
		t.Fatal(err)
	}
	if result.Job.ID != created.ID || result.Job.Status != "success" {
		t.Fatalf("unexpected dispatch result: %#v", result)
	}
}

func TestDispatchNextFailure(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	service := NewService(st)
	_, err = service.Enqueue(ctx, nil, "backup-check", "python", "")
	if err != nil {
		t.Fatal(err)
	}
	result, err := service.DispatchNext(ctx, fakeRunner{err: errors.New("executor down")})
	if err == nil {
		t.Fatal("expected dispatch error")
	}
	if result.Job.Status != "failed" || result.Job.Error == nil {
		t.Fatalf("unexpected failed job: %#v", result.Job)
	}
}

type fakeRunner struct {
	result executor.Result
	err    error
}

func (f fakeRunner) Run(context.Context, string, string) (executor.Result, error) {
	return f.result, f.err
}
