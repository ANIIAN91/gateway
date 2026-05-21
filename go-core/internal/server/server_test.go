package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"researchops-gateway-go/internal/backup"
	"researchops-gateway-go/internal/config"
	"researchops-gateway-go/internal/store"
	"researchops-gateway-go/internal/telegram"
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
	req, err := http.NewRequest(http.MethodDelete, server.URL+"/tasks/"+created.Task.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("delete task status = %d", resp.StatusCode)
	}
	resp, err = http.Get(server.URL + "/tasks")
	if err != nil {
		t.Fatal(err)
	}
	var listed struct {
		Tasks []store.Task `json:"tasks"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&listed); err != nil {
		t.Fatal(err)
	}
	if len(listed.Tasks) != 0 {
		t.Fatalf("deleted task should not be listed: %#v", listed.Tasks)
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

func TestS3ConfigEndpointPersistsAndRedactsSecrets(t *testing.T) {
	ctx := context.Background()
	tempDir := t.TempDir()
	st, err := store.Open(ctx, filepath.Join(tempDir, "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	var synced map[string]string
	executorServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/config/s3" || r.Method != http.MethodPost {
			t.Fatalf("unexpected executor sync request: %s %s", r.Method, r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&synced); err != nil {
			t.Fatal(err)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
	}))
	defer executorServer.Close()

	envPath := filepath.Join(tempDir, ".env")
	app := New(config.Config{
		Name:              "Test Go Gateway",
		PythonExecutorURL: executorServer.URL,
		EnvFilePath:       envPath,
	}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Post(server.URL+"/agent/config/s3", "application/json", bytes.NewBufferString(`{
		"endpoint":"https://s3.example.test",
		"bucket":"researchops",
		"region":"us-test-1",
		"prefix":"daily/",
		"access_key_id":"access-key-id",
		"secret_access_key":"secret-access-key"
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("config status = %d", resp.StatusCode)
	}
	var body map[string]json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if _, ok := body["secret_access_key"]; ok {
		t.Fatalf("secret key must not be exposed at response root: %#v", body)
	}
	var s3 map[string]json.RawMessage
	if err := json.Unmarshal(body["s3"], &s3); err != nil {
		t.Fatal(err)
	}
	if _, ok := s3["secret_access_key"]; ok {
		t.Fatalf("secret key must not be exposed in status: %#v", s3)
	}
	if _, ok := s3["access_key_id"]; ok {
		t.Fatalf("access key id must not be exposed in status: %#v", s3)
	}
	var ready bool
	if err := json.Unmarshal(s3["ready"], &ready); err != nil {
		t.Fatal(err)
	}
	if !ready {
		t.Fatalf("expected ready S3 config: %#v", s3)
	}
	if synced["secret_access_key"] != "secret-access-key" {
		t.Fatalf("python executor did not receive runtime secret")
	}
	envContent, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(envContent, []byte("RESEARCHOPS_S3_SECRET_ACCESS_KEY='secret-access-key'")) {
		t.Fatalf("env file was not updated with S3 config: %s", string(envContent))
	}

	statusResp, err := http.Get(server.URL + "/status")
	if err != nil {
		t.Fatal(err)
	}
	var status struct {
		Backup struct {
			S3 struct {
				Ready bool `json:"ready"`
			} `json:"s3"`
		} `json:"backup"`
	}
	if err := json.NewDecoder(statusResp.Body).Decode(&status); err != nil {
		t.Fatal(err)
	}
	if !status.Backup.S3.Ready {
		t.Fatalf("status did not reflect runtime S3 config: %#v", status.Backup.S3)
	}
	saved := app.configSnapshot()
	check := backup.CheckS3Config(saved.S3Endpoint, saved.S3Bucket, saved.S3Region, saved.S3Prefix, saved.S3AccessKeyID, saved.S3SecretAccessKey)
	if !check.Ready || check.EndpointHost != "s3.example.test" || !check.AccessKeyIDConfigured || !check.SecretAccessKeyConfigured {
		t.Fatalf("saved S3 config is not usable by local check: %#v", check)
	}
}

func TestLLMConfigEndpointPersistsAndRedactsSecrets(t *testing.T) {
	ctx := context.Background()
	tempDir := t.TempDir()
	st, err := store.Open(ctx, filepath.Join(tempDir, "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	var llmRequest struct {
		Model string `json:"model"`
	}
	llmServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Fatalf("unexpected LLM request path: %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer llm-secret" {
			t.Fatalf("LLM request did not use saved API key")
		}
		if err := json.NewDecoder(r.Body).Decode(&llmRequest); err != nil {
			t.Fatal(err)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{
				map[string]any{"message": map[string]string{"role": "assistant", "content": "saved config works"}},
			},
		})
	}))
	defer llmServer.Close()

	envPath := filepath.Join(tempDir, ".env")
	app := New(config.Config{Name: "Test Go Gateway", EnvFilePath: envPath}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Post(server.URL+"/agent/config/llm", "application/json", bytes.NewBufferString(`{
		"base_url":"`+llmServer.URL+`",
		"model":"ops-model",
		"api_key":"llm-secret"
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("config status = %d", resp.StatusCode)
	}
	var body map[string]json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if _, ok := body["api_key"]; ok {
		t.Fatalf("LLM API key must not be exposed at response root: %#v", body)
	}
	var llmStatus map[string]json.RawMessage
	if err := json.Unmarshal(body["llm"], &llmStatus); err != nil {
		t.Fatal(err)
	}
	if _, ok := llmStatus["api_key"]; ok {
		t.Fatalf("LLM API key must not be exposed in status: %#v", llmStatus)
	}
	var ready bool
	if err := json.Unmarshal(llmStatus["ready"], &ready); err != nil {
		t.Fatal(err)
	}
	if !ready {
		t.Fatalf("expected ready LLM config: %#v", llmStatus)
	}
	envContent, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(envContent, []byte("RESEARCHOPS_LLM_API_KEY='llm-secret'")) {
		t.Fatalf("env file was not updated with LLM config: %s", string(envContent))
	}
	if app.LLM.BaseURL != llmServer.URL || app.LLM.Model != "ops-model" || app.LLM.APIKey != "llm-secret" {
		t.Fatalf("runtime LLM client was not updated: %#v", app.LLM)
	}
	chatResp, err := http.Post(server.URL+"/llm/chat", "application/json", bytes.NewBufferString(`{"prompt":"verify saved config"}`))
	if err != nil {
		t.Fatal(err)
	}
	if chatResp.StatusCode != http.StatusOK {
		t.Fatalf("llm chat status = %d", chatResp.StatusCode)
	}
	var chatBody struct {
		Message string `json:"message"`
	}
	if err := json.NewDecoder(chatResp.Body).Decode(&chatBody); err != nil {
		t.Fatal(err)
	}
	if chatBody.Message != "saved config works" || llmRequest.Model != "ops-model" {
		t.Fatalf("saved LLM config was not usable by chat: response=%#v request=%#v", chatBody, llmRequest)
	}
}

func TestTelegramConfigEndpointPersistsAndRedactsToken(t *testing.T) {
	ctx := context.Background()
	tempDir := t.TempDir()
	st, err := store.Open(ctx, filepath.Join(tempDir, "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	envPath := filepath.Join(tempDir, ".env")
	app := New(config.Config{Name: "Test Go Gateway", EnvFilePath: envPath}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Post(server.URL+"/agent/config/telegram", "application/json", bytes.NewBufferString(`{
		"bot_token":"123456:token",
		"chat_id":"999"
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("config status = %d", resp.StatusCode)
	}
	var body map[string]json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if _, ok := body["bot_token"]; ok {
		t.Fatalf("telegram token must not be exposed at response root: %#v", body)
	}
	var telegramStatus map[string]json.RawMessage
	if err := json.Unmarshal(body["telegram"], &telegramStatus); err != nil {
		t.Fatal(err)
	}
	if _, ok := telegramStatus["bot_token"]; ok {
		t.Fatalf("telegram token must not be exposed in status: %#v", telegramStatus)
	}
	if _, ok := telegramStatus["chat_id"]; ok {
		t.Fatalf("telegram chat id must not be exposed in status: %#v", telegramStatus)
	}
	var ready bool
	if err := json.Unmarshal(telegramStatus["ready"], &ready); err != nil {
		t.Fatal(err)
	}
	if !ready {
		t.Fatalf("expected ready telegram config: %#v", telegramStatus)
	}
	envContent, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(envContent, []byte("RESEARCHOPS_TELEGRAM_TOKEN='123456:token'")) {
		t.Fatalf("env file was not updated with Telegram config: %s", string(envContent))
	}
	saved := app.configSnapshot()
	check := telegram.CheckConfig(saved.TelegramToken, saved.TelegramChatID)
	if !check.Ready || check.BotTokenFormat != "looks_valid" || !check.ChatFilterEnabled {
		t.Fatalf("saved Telegram config is not usable by local check: %#v", check)
	}
	statusResp, err := http.Get(server.URL + "/status")
	if err != nil {
		t.Fatal(err)
	}
	var status struct {
		Telegram struct {
			BotTokenConfigured bool `json:"bot_token_configured"`
			ChatIDConfigured   bool `json:"chat_id_configured"`
		} `json:"telegram"`
	}
	if err := json.NewDecoder(statusResp.Body).Decode(&status); err != nil {
		t.Fatal(err)
	}
	if !status.Telegram.BotTokenConfigured || !status.Telegram.ChatIDConfigured {
		t.Fatalf("status did not reflect saved Telegram config: %#v", status.Telegram)
	}
}

func TestS3ConfigEndpointRejectsRemoteBrowserOrigin(t *testing.T) {
	ctx := context.Background()
	tempDir := t.TempDir()
	st, err := store.Open(ctx, filepath.Join(tempDir, "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := New(config.Config{Name: "Test Go Gateway"}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	req, err := http.NewRequest(http.MethodPost, server.URL+"/agent/config/s3", bytes.NewBufferString(`{"bucket":"researchops"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://example.test")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected forbidden remote origin, got %d", resp.StatusCode)
	}
}

func TestAgentConfigEndpointsRejectRemoteBrowserOrigin(t *testing.T) {
	ctx := context.Background()
	tempDir := t.TempDir()
	st, err := store.Open(ctx, filepath.Join(tempDir, "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := New(config.Config{Name: "Test Go Gateway"}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	for _, path := range []string{"/agent/config/llm", "/agent/config/telegram"} {
		req, err := http.NewRequest(http.MethodPost, server.URL+path, bytes.NewBufferString(`{}`))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "https://example.test")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("expected forbidden remote origin for %s, got %d", path, resp.StatusCode)
		}
	}
}
