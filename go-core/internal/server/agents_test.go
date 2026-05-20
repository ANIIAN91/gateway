package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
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
	if len(agents) != 5 {
		t.Fatalf("expected 5 agents, got %#v", agents)
	}
	if !agents["s3-backup-server"].Ready || agents["s3-backup-server"].ConfigRoute != "/agent/config/s3" {
		t.Fatalf("unexpected S3 agent: %#v", agents["s3-backup-server"])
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

func TestAgentsRegistryCreatesCustomAgentProfile(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := New(config.Config{Name: "Test Go Gateway", PythonExecutorURL: "http://127.0.0.1:1"}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Post(server.URL+"/agents", "application/json", bytes.NewBufferString(`{
		"name": "Lab Server Ops",
		"kind": "ops",
		"capability": "ssh maintenance"
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d", resp.StatusCode)
	}
	var created struct {
		Agent AgentDescriptor `json:"agent"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	if !created.Agent.Custom || created.Agent.Name != "Lab Server Ops" || created.Agent.Capability != "ssh maintenance" {
		t.Fatalf("unexpected created agent: %#v", created.Agent)
	}

	resp, err = http.Get(server.URL + "/agents")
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
	agents := byAgentID(body.Agents)
	custom, ok := agents[created.Agent.ID]
	if !ok {
		t.Fatalf("custom agent missing from registry: %#v", body.Agents)
	}
	if !custom.Custom || !custom.Configured || !custom.Planned || custom.Ready || custom.Available {
		t.Fatalf("unexpected custom agent descriptor: %#v", custom)
	}

	resp, err = http.Post(server.URL+"/agents/"+created.Agent.ID, "application/json", bytes.NewBufferString(`{"name":"Renamed Ops","kind":"ops","capability":"ssh maintenance updated"}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("update status = %d", resp.StatusCode)
	}
	var updated struct {
		Agent AgentDescriptor `json:"agent"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&updated); err != nil {
		t.Fatal(err)
	}
	if updated.Agent.Name != "Renamed Ops" || updated.Agent.Capability != "ssh maintenance updated" {
		t.Fatalf("unexpected updated agent: %#v", updated.Agent)
	}
	created.Agent.ID = updated.Agent.ID

	resp, err = http.Post(server.URL+"/agents/"+created.Agent.ID+"/archive", "application/json", bytes.NewBufferString(`{"reason":"cleanup"}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("archive status = %d", resp.StatusCode)
	}
	resp, err = http.Get(server.URL + "/agents")
	if err != nil {
		t.Fatal(err)
	}
	var afterArchive AgentsResponse
	if err := json.NewDecoder(resp.Body).Decode(&afterArchive); err != nil {
		t.Fatal(err)
	}
	if _, ok := byAgentID(afterArchive.Agents)[created.Agent.ID]; ok {
		t.Fatalf("archived custom agent should be hidden: %#v", afterArchive.Agents)
	}
	resp, err = http.Get(server.URL + "/agents/archived")
	if err != nil {
		t.Fatal(err)
	}
	var archived struct {
		AgentProfiles []store.AgentProfile `json:"agent_profiles"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&archived); err != nil {
		t.Fatal(err)
	}
	if len(archived.AgentProfiles) != 1 || archived.AgentProfiles[0].ID == "" || archived.AgentProfiles[0].Enabled {
		t.Fatalf("unexpected archived profiles: %#v", archived.AgentProfiles)
	}
	resp, err = http.Post(server.URL+"/agents/"+created.Agent.ID+"/restore", "application/json", bytes.NewBufferString(`{"reason":"undo"}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("restore status = %d", resp.StatusCode)
	}
	resp, err = http.Get(server.URL + "/agents")
	if err != nil {
		t.Fatal(err)
	}
	var afterRestore AgentsResponse
	if err := json.NewDecoder(resp.Body).Decode(&afterRestore); err != nil {
		t.Fatal(err)
	}
	if _, ok := byAgentID(afterRestore.Agents)[created.Agent.ID]; !ok {
		t.Fatalf("restored custom agent should be active: %#v", afterRestore.Agents)
	}
}

func TestAgentsScanImportsLocalProfileFiles(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	profileDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(profileDir, "lab-server-ops.agent.json"), []byte(`{"name":"Lab Server Ops","kind":"ops","capability":"ssh maintenance"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	app := New(config.Config{Name: "Test Go Gateway", PythonExecutorURL: "http://127.0.0.1:1", AgentProfileDir: profileDir}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Get(server.URL + "/agents/scan")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("preview status = %d", resp.StatusCode)
	}
	var preview AgentScanPreviewResponse
	if err := json.NewDecoder(resp.Body).Decode(&preview); err != nil {
		t.Fatal(err)
	}
	if preview.Files != 1 || preview.Valid != 1 || preview.Skipped != 0 || len(preview.Profiles) != 1 {
		t.Fatalf("unexpected scan preview: %#v", preview)
	}
	resp, err = http.Get(server.URL + "/agents")
	if err != nil {
		t.Fatal(err)
	}
	var beforeImport AgentsResponse
	if err := json.NewDecoder(resp.Body).Decode(&beforeImport); err != nil {
		t.Fatal(err)
	}
	if _, ok := byAgentID(beforeImport.Agents)["custom-file-lab-server-ops"]; ok {
		t.Fatalf("scan preview should not import custom agents: %#v", beforeImport.Agents)
	}

	resp, err = http.Post(server.URL+"/agents/scan", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("scan status = %d", resp.StatusCode)
	}
	var scanned AgentScanResponse
	if err := json.NewDecoder(resp.Body).Decode(&scanned); err != nil {
		t.Fatal(err)
	}
	if scanned.Files != 1 || scanned.Valid != 1 || scanned.Imported != 1 || scanned.Updated != 0 || scanned.Skipped != 0 || len(scanned.AgentProfiles) != 1 {
		t.Fatalf("unexpected scan result: %#v", scanned)
	}
	if scanned.AgentProfiles[0].ID != "file-lab-server-ops" {
		t.Fatalf("unexpected scanned profile: %#v", scanned.AgentProfiles[0])
	}

	resp, err = http.Get(server.URL + "/agents")
	if err != nil {
		t.Fatal(err)
	}
	var body AgentsResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if _, ok := byAgentID(body.Agents)["custom-file-lab-server-ops"]; !ok {
		t.Fatalf("scanned custom agent missing from registry: %#v", body.Agents)
	}

	resp, err = http.Post(server.URL+"/agents/scan", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	var rescanned AgentScanResponse
	if err := json.NewDecoder(resp.Body).Decode(&rescanned); err != nil {
		t.Fatal(err)
	}
	if rescanned.Imported != 0 || rescanned.Updated != 1 {
		t.Fatalf("second scan should update existing profile: %#v", rescanned)
	}
}

func TestAgentsScanRejectsUnsupportedProfileFields(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	profileDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(profileDir, "unsafe.json"), []byte(`{"name":"Unsafe","token":"secret"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	app := New(config.Config{Name: "Test Go Gateway", AgentProfileDir: profileDir}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Get(server.URL + "/agents/scan")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("preview status = %d", resp.StatusCode)
	}
	var preview AgentScanPreviewResponse
	if err := json.NewDecoder(resp.Body).Decode(&preview); err != nil {
		t.Fatal(err)
	}
	if preview.Files != 1 || preview.Valid != 0 || preview.Skipped != 1 || len(preview.Profiles) != 0 || len(preview.Errors) != 1 {
		t.Fatalf("unexpected unsafe preview result: %#v", preview)
	}

	resp, err = http.Post(server.URL+"/agents/scan", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("scan status = %d", resp.StatusCode)
	}
	var scanned AgentScanResponse
	if err := json.NewDecoder(resp.Body).Decode(&scanned); err != nil {
		t.Fatal(err)
	}
	if scanned.Files != 1 || scanned.Valid != 0 || scanned.Imported != 0 || scanned.Updated != 0 || scanned.Skipped != 1 || len(scanned.AgentProfiles) != 0 || len(scanned.Errors) != 1 {
		t.Fatalf("unexpected unsafe scan result: %#v", scanned)
	}
}

func TestAgentsArchiveRejectsBuiltInAgent(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := New(config.Config{Name: "Test Go Gateway"}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Post(server.URL+"/agents/core-gateway/archive", "application/json", bytes.NewBufferString(`{"reason":"no"}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected built-in archive to be rejected, got %d", resp.StatusCode)
	}
}

func TestAgentsUpdateRejectsBuiltInAgent(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := New(config.Config{Name: "Test Go Gateway"}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Post(server.URL+"/agents/core-gateway", "application/json", bytes.NewBufferString(`{"name":"no"}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected built-in update to be rejected, got %d", resp.StatusCode)
	}
}

func TestAgentsRestoreRejectsBuiltInAgent(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := New(config.Config{Name: "Test Go Gateway"}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Post(server.URL+"/agents/core-gateway/restore", "application/json", bytes.NewBufferString(`{"reason":"no"}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected built-in restore to be rejected, got %d", resp.StatusCode)
	}
}

func TestAgentsProfileWritesRejectRemoteBrowserOrigin(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := New(config.Config{Name: "Test Go Gateway"}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	for _, path := range []string{"/agents", "/agents/scan", "/agents/custom-test", "/agents/custom-test/archive", "/agents/custom-test/restore"} {
		req, err := http.NewRequest(http.MethodPost, server.URL+path, bytes.NewBufferString(`{"name":"x"}`))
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
