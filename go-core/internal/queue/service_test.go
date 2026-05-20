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

func TestDrainDispatchesMultipleJobs(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	service := NewService(st)
	for i := 0; i < 3; i++ {
		if _, err := service.Enqueue(ctx, nil, "backup-check", "python", ""); err != nil {
			t.Fatal(err)
		}
	}
	result := service.Drain(ctx, fakeRunner{result: executor.Result{OK: true, Message: "ok"}}, 2)
	if result.Attempted != 2 || len(result.Dispatched) != 2 || len(result.Errors) != 0 {
		t.Fatalf("unexpected drain result: %#v", result)
	}
	jobs, err := service.List(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	statuses := map[string]int{}
	for _, job := range jobs {
		statuses[job.Status]++
	}
	if statuses["success"] != 2 || statuses["pending"] != 1 {
		t.Fatalf("unexpected statuses: %#v", statuses)
	}
}

func TestDrainStopsWhenNoPendingJobs(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	service := NewService(st)
	result := service.Drain(ctx, fakeRunner{result: executor.Result{OK: true, Message: "ok"}}, 5)
	if result.Attempted != 0 || len(result.Dispatched) != 0 || result.Dispatched == nil {
		t.Fatalf("unexpected drain result: %#v", result)
	}
}

func TestCancelPendingJob(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	service := NewService(st)
	created, err := service.Enqueue(ctx, nil, "s3-backup-check", "python", "{}")
	if err != nil {
		t.Fatal(err)
	}
	canceled, err := service.CancelPending(ctx, created.ID, "operator canceled")
	if err != nil {
		t.Fatal(err)
	}
	if canceled.Status != StatusCanceled || canceled.Error == nil || *canceled.Error != "operator canceled" {
		t.Fatalf("unexpected canceled job: %#v", canceled)
	}
	if _, err := service.CancelPending(ctx, created.ID, "again"); !errors.Is(err, ErrJobNotPending) {
		t.Fatalf("expected ErrJobNotPending, got %v", err)
	}
}

func TestCancelRejectsNonPendingJob(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	service := NewService(st)
	created, err := service.Enqueue(ctx, nil, "backup-check", "python", "{}")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.DispatchNext(ctx, fakeRunner{result: executor.Result{OK: true, Message: "ok"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.CancelPending(ctx, created.ID, "too late"); !errors.Is(err, ErrJobNotPending) {
		t.Fatalf("expected ErrJobNotPending, got %v", err)
	}
}

func TestDrainCapsOversizedBatch(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	service := NewService(st)
	for i := 0; i < 105; i++ {
		if _, err := service.Enqueue(ctx, nil, "backup-check", "python", ""); err != nil {
			t.Fatal(err)
		}
	}
	result := service.Drain(ctx, fakeRunner{result: executor.Result{OK: true, Message: "ok"}}, 200)
	if result.Attempted != 100 || len(result.Dispatched) != 100 {
		t.Fatalf("unexpected capped drain result: %#v", result)
	}
}

func TestSummarizeJobsIncludesKnownStatuses(t *testing.T) {
	summary := SummarizeJobs([]store.Job{
		{Status: StatusPending},
		{Status: StatusPending},
		{Status: StatusFailed},
		{Status: "custom"},
	})
	if summary.Total != 4 {
		t.Fatalf("unexpected total: %d", summary.Total)
	}
	if summary.ByStatus[StatusPending] != 2 || summary.ByStatus[StatusFailed] != 1 || summary.ByStatus["custom"] != 1 {
		t.Fatalf("unexpected status summary: %#v", summary.ByStatus)
	}
	if _, ok := summary.ByStatus[StatusRunning]; !ok {
		t.Fatalf("expected running status key in summary: %#v", summary.ByStatus)
	}
	if _, ok := summary.ByStatus[StatusSuccess]; !ok {
		t.Fatalf("expected success status key in summary: %#v", summary.ByStatus)
	}
}

func TestSummaryUsesStoreAggregate(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	service := NewService(st)
	for i := 0; i < 3; i++ {
		if _, err := service.Enqueue(ctx, nil, "backup-check", "python", ""); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := service.DispatchNext(ctx, fakeRunner{result: executor.Result{OK: true, Message: "ok"}}); err != nil {
		t.Fatal(err)
	}
	summary, err := service.Summary(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Total != 3 || summary.ByStatus[StatusSuccess] != 1 || summary.ByStatus[StatusPending] != 2 {
		t.Fatalf("unexpected queue summary: %#v", summary)
	}
	if summary.ByStatus[StatusRunning] != 0 || summary.ByStatus[StatusFailed] != 0 {
		t.Fatalf("expected stable zero-value keys: %#v", summary.ByStatus)
	}
}

type fakeRunner struct {
	result executor.Result
	err    error
}

func (f fakeRunner) Run(context.Context, string, string) (executor.Result, error) {
	return f.result, f.err
}
