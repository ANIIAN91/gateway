package server

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"researchops-gateway-go/internal/config"
	"researchops-gateway-go/internal/store"
)

func TestStatusPayloadOptions(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := New(config.Config{
		Name:              "Test Go Gateway",
		Timezone:          "Asia/Shanghai",
		LLMModel:          "mock",
		PythonExecutorURL: "http://127.0.0.1:8000",
	}, st)
	payload, err := app.Status(ctx, StatusOptions{IncludeConfig: true, IncludeHealth: true})
	if err != nil {
		t.Fatal(err)
	}
	if payload.Config == nil || payload.Config.Name != "Test Go Gateway" {
		t.Fatalf("expected config in payload: %#v", payload.Config)
	}
	if payload.Config.PythonExecutorURL != "http://127.0.0.1:8000" {
		t.Fatalf("expected python executor URL in payload: %#v", payload.Config)
	}
	if payload.Health == nil || !payload.Health.OK {
		t.Fatalf("expected health in payload: %#v", payload.Health)
	}
	if payload.Queue.ByStatus["pending"] != 0 {
		t.Fatalf("expected stable queue status keys: %#v", payload.Queue.ByStatus)
	}
}

func TestStatusIncludesBitwardenSSHAgentPreflightWithoutSecrets(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	socketPath := filepath.Join(t.TempDir(), "agent.sock")
	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	app := New(config.Config{Name: "Test Go Gateway", SSHAuthSock: socketPath, BWSession: "secret-session"}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Get(server.URL + "/status")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status code = %d", resp.StatusCode)
	}
	var body struct {
		Ops struct {
			Bitwarden map[string]json.RawMessage `json:"bitwarden"`
		} `json:"ops"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	var ready bool
	if err := json.Unmarshal(body.Ops.Bitwarden["ready"], &ready); err != nil {
		t.Fatal(err)
	}
	if !ready {
		t.Fatalf("unexpected Bitwarden SSH status: %#v", body.Ops.Bitwarden)
	}
	if _, ok := body.Ops.Bitwarden["bw_session"]; ok {
		t.Fatalf("Bitwarden session must not be exposed: %#v", body.Ops.Bitwarden)
	}
	if _, ok := body.Ops.Bitwarden["session"]; ok {
		t.Fatalf("Bitwarden session must not be exposed: %#v", body.Ops.Bitwarden)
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

func TestHTTPStatusIncludesPythonExecutorURL(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := New(config.Config{Name: "Test Go Gateway", PythonExecutorURL: "http://executor.local:8000"}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Get(server.URL + "/status")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status code = %d", resp.StatusCode)
	}
	var body struct {
		Config struct {
			PythonExecutorURL string `json:"python_executor_url"`
		} `json:"config"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Config.PythonExecutorURL != "http://executor.local:8000" {
		t.Fatalf("unexpected config: %#v", body.Config)
	}
}

func TestStatusIncludesLLMRuntimeReadinessWithoutSecrets(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := New(config.Config{
		Name:       "Test Go Gateway",
		LLMBaseURL: "https://code.aniian.com",
		LLMAPIKey:  "llm-secret",
		LLMModel:   "gpt-5.5",
	}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Get(server.URL + "/status")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status code = %d", resp.StatusCode)
	}
	var body struct {
		LLM map[string]json.RawMessage `json:"llm"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	var ready bool
	if err := json.Unmarshal(body.LLM["ready"], &ready); err != nil {
		t.Fatal(err)
	}
	if !ready {
		t.Fatalf("unexpected LLM runtime status: %#v", body.LLM)
	}
	var host string
	if err := json.Unmarshal(body.LLM["base_url_host"], &host); err != nil {
		t.Fatal(err)
	}
	if host != "code.aniian.com" {
		t.Fatalf("unexpected LLM host: %#v", body.LLM)
	}
	if _, ok := body.LLM["api_key"]; ok {
		t.Fatalf("LLM API key must not be exposed: %#v", body.LLM)
	}
}

func TestStatusLocalCodexIgnoresRemoteCredentialFlags(t *testing.T) {
	ctx := context.Background()
	tempDir := t.TempDir()
	st, err := store.Open(ctx, filepath.Join(tempDir, "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	codexScript := filepath.Join(tempDir, "codex")
	if err := os.WriteFile(codexScript, []byte("#!/usr/bin/env sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	app := New(config.Config{
		Name:            "Test Go Gateway",
		LLMProvider:     "local-codex",
		LLMBaseURL:      "https://api.example.com/v1",
		LLMAPIKey:       "stale-remote-value",
		LLMModel:        "gpt-5.5",
		LLMCodexCommand: codexScript,
	}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Get(server.URL + "/status")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status code = %d", resp.StatusCode)
	}
	var body struct {
		LLM struct {
			Provider          string `json:"provider"`
			BaseURLConfigured bool   `json:"base_url_configured"`
			BaseURLHost       string `json:"base_url_host"`
			APIKeyConfigured  bool   `json:"api_key_configured"`
			ModelConfigured   bool   `json:"model_configured"`
			Ready             bool   `json:"ready"`
		} `json:"llm"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.LLM.Provider != "local-codex" || !body.LLM.Ready {
		t.Fatalf("unexpected local Codex status: %#v", body.LLM)
	}
	if body.LLM.BaseURLConfigured || body.LLM.BaseURLHost != "missing" || body.LLM.APIKeyConfigured {
		t.Fatalf("local Codex status should not report remote credential requirements: %#v", body.LLM)
	}
	if !body.LLM.ModelConfigured {
		t.Fatalf("local Codex model override should remain visible: %#v", body.LLM)
	}
}

func TestStatusIncludesTelegramConfigurationWithoutSecrets(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := New(config.Config{Name: "Test Go Gateway", TelegramToken: "test-token", TelegramChatID: "123456"}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Get(server.URL + "/status")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status code = %d", resp.StatusCode)
	}
	var body struct {
		Telegram map[string]json.RawMessage `json:"telegram"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	var tokenConfigured bool
	if err := json.Unmarshal(body.Telegram["bot_token_configured"], &tokenConfigured); err != nil {
		t.Fatal(err)
	}
	var chatConfigured bool
	if err := json.Unmarshal(body.Telegram["chat_id_configured"], &chatConfigured); err != nil {
		t.Fatal(err)
	}
	if !tokenConfigured || !chatConfigured {
		t.Fatalf("unexpected telegram status: %#v", body.Telegram)
	}
	if _, ok := body.Telegram["token"]; ok {
		t.Fatalf("telegram token must not be exposed: %#v", body.Telegram)
	}
	if _, ok := body.Telegram["chat_id"]; ok {
		t.Fatalf("telegram chat id must not be exposed: %#v", body.Telegram)
	}
}

func TestStatusIncludesS3BackupConfigurationWithoutSecrets(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := New(config.Config{
		Name:              "Test Go Gateway",
		S3Endpoint:        "https://s3.example.test",
		S3Bucket:          "researchops",
		S3Region:          "us-test-1",
		S3Prefix:          "daily/",
		S3AccessKeyID:     "access-key-id",
		S3SecretAccessKey: "secret-access-key",
	}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Get(server.URL + "/status")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status code = %d", resp.StatusCode)
	}
	var body struct {
		Backup struct {
			S3 map[string]json.RawMessage `json:"s3"`
		} `json:"backup"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	var ready bool
	if err := json.Unmarshal(body.Backup.S3["ready"], &ready); err != nil {
		t.Fatal(err)
	}
	if !ready {
		t.Fatalf("unexpected S3 status: %#v", body.Backup.S3)
	}
	if _, ok := body.Backup.S3["secret_access_key"]; ok {
		t.Fatalf("S3 secret key must not be exposed: %#v", body.Backup.S3)
	}
	if _, ok := body.Backup.S3["access_key_id"]; ok {
		t.Fatalf("S3 access key id must not be exposed: %#v", body.Backup.S3)
	}
}
