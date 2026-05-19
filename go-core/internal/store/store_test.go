package store

import (
	"context"
	"path/filepath"
	"testing"
)

func TestStoreTaskQueueAudit(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	health := st.Health(ctx)
	if !health.OK {
		t.Fatalf("expected healthy store: %#v", health)
	}

	task, err := st.CreateTask(ctx, "pay card", "", "", "test")
	if err != nil {
		t.Fatal(err)
	}
	if task.Status != "waiting_confirm" {
		t.Fatalf("unexpected status: %s", task.Status)
	}

	updated, err := st.UpdateTaskStatus(ctx, task.ID, "overdue", "test", "deadline passed")
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != "overdue" {
		t.Fatalf("unexpected updated status: %s", updated.Status)
	}
	taskCounts, err := st.CountTasksByStatus(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if taskCounts.Total != 1 || taskCounts.ByStatus["overdue"] != 1 {
		t.Fatalf("unexpected task counts: %#v", taskCounts)
	}

	job, err := st.EnqueueJob(ctx, &task.ID, "script", "python", `{"name":"check"}`)
	if err != nil {
		t.Fatal(err)
	}
	if job.Status != "pending" || job.Executor != "python" {
		t.Fatalf("unexpected job: %#v", job)
	}
	jobCounts, err := st.CountJobsByStatus(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if jobCounts.Total != 1 || jobCounts.ByStatus["pending"] != 1 {
		t.Fatalf("unexpected job counts: %#v", jobCounts)
	}

	logs, err := st.ListAudit(ctx, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) < 3 {
		t.Fatalf("expected audit logs, got %d", len(logs))
	}
}
