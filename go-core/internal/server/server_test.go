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

func TestAPIReadinessTasksQueueAudit(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := New(config.Config{Name: "Test Go Gateway", LLMModel: "mock"}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Get(server.URL + "/ready")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("ready status = %d", resp.StatusCode)
	}

	taskBody := bytes.NewBufferString(`{"title":"write migration plan","actor":"test"}`)
	resp, err = http.Post(server.URL+"/tasks", "application/json", taskBody)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create task status = %d", resp.StatusCode)
	}
	var created struct {
		Task store.Task `json:"task"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	if created.Task.Status != "waiting_confirm" {
		t.Fatalf("unexpected task status: %s", created.Task.Status)
	}

	resp, err = http.Post(server.URL+"/queue/jobs", "application/json", bytes.NewBufferString(`{"job_type":"script","executor":"python"}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create job status = %d", resp.StatusCode)
	}

	resp, err = http.Get(server.URL + "/audit")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("audit status = %d", resp.StatusCode)
	}
	var audit struct {
		Logs []store.AuditLog `json:"audit_logs"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&audit); err != nil {
		t.Fatal(err)
	}
	if len(audit.Logs) < 2 {
		t.Fatalf("expected audit logs, got %d", len(audit.Logs))
	}
}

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

func TestExecutorCapabilitiesProxy(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	executorServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"executor": "python-local",
			"capabilities": []any{
				map[string]string{"job_type": "backup-check", "description": "Check backups"},
			},
		})
	}))
	defer executorServer.Close()

	app := New(config.Config{Name: "Test Go Gateway", PythonExecutorURL: executorServer.URL}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Get(server.URL + "/executor/capabilities")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("capabilities status = %d", resp.StatusCode)
	}
	var body struct {
		Executor     string `json:"executor"`
		Capabilities []struct {
			JobType string `json:"job_type"`
		} `json:"capabilities"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Executor != "python-local" || body.Capabilities[0].JobType != "backup-check" {
		t.Fatalf("unexpected capabilities: %#v", body)
	}
}

func TestStatusPayloadOptions(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := New(config.Config{Name: "Test Go Gateway", Timezone: "Asia/Shanghai", LLMModel: "mock"}, st)
	payload, err := app.Status(ctx, StatusOptions{IncludeConfig: true, IncludeHealth: true})
	if err != nil {
		t.Fatal(err)
	}
	if payload.Config == nil || payload.Config.Name != "Test Go Gateway" {
		t.Fatalf("expected config in payload: %#v", payload.Config)
	}
	if payload.Health == nil || !payload.Health.OK {
		t.Fatalf("expected health in payload: %#v", payload.Health)
	}
	if payload.Queue.ByStatus["pending"] != 0 {
		t.Fatalf("expected stable queue status keys: %#v", payload.Queue.ByStatus)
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

func TestStatusIncludesQueueBreakdownAndWorkerConfig(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := New(config.Config{
		Name:                       "Test Go Gateway",
		QueueWorkerEnabled:         true,
		QueueWorkerIntervalSeconds: 7,
		QueueWorkerBatchSize:       3,
	}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	for i := 0; i < 505; i++ {
		if _, err := app.Queue.Enqueue(ctx, nil, "backup-check", "python", ""); err != nil {
			t.Fatal(err)
		}
	}

	resp, err := http.Get(server.URL + "/status")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status code = %d", resp.StatusCode)
	}
	var body struct {
		Queue struct {
			Total    int            `json:"total"`
			ByStatus map[string]int `json:"by_status"`
			Worker   struct {
				Enabled         bool `json:"enabled"`
				IntervalSeconds int  `json:"interval_seconds"`
				BatchSize       int  `json:"batch_size"`
			} `json:"worker"`
		} `json:"queue"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Queue.Total != 505 || body.Queue.ByStatus["pending"] != 505 {
		t.Fatalf("unexpected queue status: %#v", body.Queue)
	}
	if body.Queue.ByStatus["running"] != 0 || body.Queue.ByStatus["failed"] != 0 {
		t.Fatalf("expected zero-value status keys: %#v", body.Queue.ByStatus)
	}
	if !body.Queue.Worker.Enabled || body.Queue.Worker.IntervalSeconds != 7 || body.Queue.Worker.BatchSize != 3 {
		t.Fatalf("unexpected worker config: %#v", body.Queue.Worker)
	}
}

func TestHTTPStatusKeepsConfigAndOmitsHealth(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := New(config.Config{Name: "Test Go Gateway"}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Get(server.URL + "/status")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status code = %d", resp.StatusCode)
	}
	var raw map[string]json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		t.Fatal(err)
	}
	if _, ok := raw["config"]; !ok {
		t.Fatalf("expected config in HTTP status: %#v", raw)
	}
	if _, ok := raw["health"]; ok {
		t.Fatalf("did not expect health in HTTP status: %#v", raw)
	}
}
