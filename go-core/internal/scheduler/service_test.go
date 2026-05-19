package scheduler

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"researchops-gateway-go/internal/store"
	"researchops-gateway-go/internal/tasks"
)

func TestScanDueMarksOverdue(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	taskService := tasks.NewService(st)
	task, err := taskService.Create(ctx, "submit report", time.Now().Add(-time.Hour).UTC().Format(time.RFC3339), "test")
	if err != nil {
		t.Fatal(err)
	}

	svc := NewService(st, taskService)
	result, err := svc.ScanDue(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if result.Scanned != 1 || len(result.Changed) != 1 {
		t.Fatalf("unexpected result: %#v", result)
	}
	if result.Changed[0].ID != task.ID || result.Changed[0].Status != "overdue" {
		t.Fatalf("unexpected changed task: %#v", result.Changed[0])
	}
}
