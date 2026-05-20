package server

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"researchops-gateway-go/internal/config"
	"researchops-gateway-go/internal/store"
)

func TestAgentsRegistryReportsS3AgentFromExecutorCapability(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	executorServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/executor/capabilities" {
			t.Fatalf("unexpected executor request: %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"executor": "python-local",
			"capabilities": []any{
				map[string]string{"job_type": "backup-check", "description": "Check backups"},
				map[string]string{"job_type": "s3-backup-check", "description": "Check S3 evidence"},
			},
		})
	}))
	defer executorServer.Close()

	app := New(config.Config{
		Name:              "Test Go Gateway",
		LLMBaseURL:        "https://code.aniian.com",
		LLMAPIKey:         "llm-secret",
		LLMModel:          "gpt-5.5",
		TelegramToken:     "123456:token",
		PythonExecutorURL: executorServer.URL,
		S3Endpoint:        "https://s3.example.test",
		S3Bucket:          "researchops",
		S3AccessKeyID:     "access-key-id",
		S3SecretAccessKey: "secret-access-key",
	}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Get(server.URL + "/agents")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("agents status = %d", resp.StatusCode)
	}
	var body AgentsResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Executor != "python-local" {
		t.Fatalf("unexpected executor: %#v", body)
	}
	agents := byAgentID(body.Agents)
	if len(agents) != 6 {
		t.Fatalf("expected 6 agents, got %#v", agents)
	}
	if agents["memory-core"].WorkRoute != "/memory" || agents["memory-core"].Capability != "memory_search / memory_get" {
		t.Fatalf("unexpected Memory agent: %#v", agents["memory-core"])
	}
	if agents["memory-core"].MemoryScope != "agent:memory-core" {
		t.Fatalf("unexpected Memory agent scope: %#v", agents["memory-core"])
	}
	if !agents["s3-backup-server"].Ready || agents["s3-backup-server"].ConfigRoute != "/agent/config/s3" {
		t.Fatalf("unexpected S3 agent: %#v", agents["s3-backup-server"])
	}
	if agents["s3-backup-server"].MemoryScope != "agent:s3-backup-server" {
		t.Fatalf("unexpected S3 memory scope: %#v", agents["s3-backup-server"])
	}
	if !agents["llm-runtime"].Ready {
		t.Fatalf("expected ready LLM agent: %#v", agents["llm-runtime"])
	}
	if agents["llm-runtime"].ConfigRoute != "/agent/config/llm" {
		t.Fatalf("unexpected LLM config route: %#v", agents["llm-runtime"])
	}
	if agents["telegram-interface"].ConfigRoute != "/agent/config/telegram" {
		t.Fatalf("unexpected Telegram config route: %#v", agents["telegram-interface"])
	}
	if agents["bitwarden-ssh-ops"].Status != "Needs SSH_AUTH_SOCK" || !agents["bitwarden-ssh-ops"].Planned {
		t.Fatalf("unexpected Bitwarden agent: %#v", agents["bitwarden-ssh-ops"])
	}
	data, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "secret-access-key") || strings.Contains(string(data), "llm-secret") {
		t.Fatalf("agents response leaked secret material: %s", string(data))
	}
}

func TestAgentsRegistryReportsBitwardenSSHPreflight(t *testing.T) {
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

	app := New(config.Config{
		Name:              "Test Go Gateway",
		PythonExecutorURL: "http://127.0.0.1:1",
		SSHAuthSock:       socketPath,
		BWSession:         "secret-session",
	}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Get(server.URL + "/agents")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("agents status = %d", resp.StatusCode)
	}
	var body AgentsResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	agent := byAgentID(body.Agents)["bitwarden-ssh-ops"]
	if agent.Status != "SSH agent ready" || !agent.Ready || !agent.Configured || !agent.Planned {
		t.Fatalf("unexpected Bitwarden SSH agent: %#v", agent)
	}
	data, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "secret-session") {
		t.Fatalf("agents response leaked Bitwarden session: %s", string(data))
	}
}

func TestAgentsRegistrySurvivesExecutorCapabilityFailure(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := New(config.Config{
		Name:              "Test Go Gateway",
		LLMBaseURL:        "https://code.aniian.com",
		LLMModel:          "gpt-5.5",
		PythonExecutorURL: "http://127.0.0.1:1",
		S3Endpoint:        "https://s3.example.test",
		S3Bucket:          "researchops",
		S3AccessKeyID:     "access-key-id",
		S3SecretAccessKey: "secret-access-key",
	}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Get(server.URL + "/agents")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("agents status = %d", resp.StatusCode)
	}
	var body AgentsResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.ExecutorError == "" {
		t.Fatalf("expected executor error: %#v", body)
	}
	agents := byAgentID(body.Agents)
	if agents["s3-backup-server"].Status != "Missing executor" || agents["s3-backup-server"].Available {
		t.Fatalf("unexpected S3 agent after executor failure: %#v", agents["s3-backup-server"])
	}
}

func byAgentID(agents []AgentDescriptor) map[string]AgentDescriptor {
	result := make(map[string]AgentDescriptor, len(agents))
	for _, agent := range agents {
		result[agent.ID] = agent
	}
	return result
}
