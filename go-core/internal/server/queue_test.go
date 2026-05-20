package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"researchops-gateway-go/internal/config"
	"researchops-gateway-go/internal/store"
)

func TestQueueDispatchCallsPythonExecutor(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	executorServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"result": map[string]any{"ok": true, "message": "executed"},
		})
	}))
	defer executorServer.Close()

	app := New(config.Config{Name: "Test Go Gateway", PythonExecutorURL: executorServer.URL}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Post(server.URL+"/queue/jobs", "application/json", bytes.NewBufferString(`{"job_type":"backup-check","executor":"python"}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create job status = %d", resp.StatusCode)
	}

	resp, err = http.Post(server.URL+"/queue/dispatch", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("dispatch status = %d", resp.StatusCode)
	}
	var body struct {
		Job store.Job `json:"job"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Job.Status != "success" {
		t.Fatalf("unexpected job status: %s", body.Job.Status)
	}
}

func TestQueueDrainDispatchesBatch(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	executorServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"result": map[string]any{"ok": true, "message": "executed"},
		})
	}))
	defer executorServer.Close()

	app := New(config.Config{Name: "Test Go Gateway", PythonExecutorURL: executorServer.URL, QueueWorkerBatchSize: 2}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	for i := 0; i < 3; i++ {
		resp, err := http.Post(server.URL+"/queue/jobs", "application/json", bytes.NewBufferString(`{"job_type":"backup-check","executor":"python"}`))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("create job status = %d", resp.StatusCode)
		}
	}

	resp, err := http.Post(server.URL+"/queue/drain?limit=2", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("drain status = %d", resp.StatusCode)
	}
	var body struct {
		Attempted  int `json:"attempted"`
		Dispatched []struct {
			Job store.Job `json:"job"`
		} `json:"dispatched"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Attempted != 2 || len(body.Dispatched) != 2 {
		t.Fatalf("unexpected drain body: %#v", body)
	}
}

func TestQueueDrainUsesConfiguredBatchWhenLimitAbsent(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	executorServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"result": map[string]any{"ok": true, "message": "executed"},
		})
	}))
	defer executorServer.Close()

	app := New(config.Config{Name: "Test Go Gateway", PythonExecutorURL: executorServer.URL, QueueWorkerBatchSize: 2}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	for i := 0; i < 3; i++ {
		if _, err := app.Queue.Enqueue(ctx, nil, "backup-check", "python", ""); err != nil {
			t.Fatal(err)
		}
	}

	resp, err := http.Post(server.URL+"/queue/drain", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("drain status = %d", resp.StatusCode)
	}
	var body struct {
		Attempted int `json:"attempted"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Attempted != 2 {
		t.Fatalf("expected configured batch size, got %#v", body)
	}
}

func TestQueueDrainHonorsExplicitLargeLimit(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	executorServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"result": map[string]any{"ok": true, "message": "executed"},
		})
	}))
	defer executorServer.Close()

	app := New(config.Config{Name: "Test Go Gateway", PythonExecutorURL: executorServer.URL, QueueWorkerBatchSize: 2}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	for i := 0; i < 105; i++ {
		if _, err := app.Queue.Enqueue(ctx, nil, "backup-check", "python", ""); err != nil {
			t.Fatal(err)
		}
	}

	resp, err := http.Post(server.URL+"/queue/drain?limit=200", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("drain status = %d", resp.StatusCode)
	}
	var body struct {
		Attempted int `json:"attempted"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Attempted != 100 {
		t.Fatalf("expected capped explicit limit, got %#v", body)
	}
}

func TestQueueCancelPendingJob(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := New(config.Config{Name: "Test Go Gateway"}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	created, err := app.Queue.Enqueue(ctx, nil, "s3-backup-check", "python", "{}")
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.Post(server.URL+"/queue/jobs/"+created.ID+"/cancel", "application/json", bytes.NewBufferString(`{"reason":"operator canceled"}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("cancel status = %d", resp.StatusCode)
	}
	var body struct {
		Job store.Job `json:"job"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Job.Status != "canceled" || body.Job.Error == nil || *body.Job.Error != "operator canceled" {
		t.Fatalf("unexpected canceled job: %#v", body.Job)
	}
}

func TestQueueCancelRejectsNonPendingJob(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := New(config.Config{Name: "Test Go Gateway"}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	created, err := app.Queue.Enqueue(ctx, nil, "backup-check", "python", "{}")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.Store.FinishJob(ctx, created.ID, true, `{"ok":true}`, ""); err != nil {
		t.Fatal(err)
	}
	resp, err := http.Post(server.URL+"/queue/jobs/"+created.ID+"/cancel", "application/json", bytes.NewBufferString(`{"reason":"too late"}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("expected conflict, got %d", resp.StatusCode)
	}
}
