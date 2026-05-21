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

	"researchops-gateway-go/internal/config"
	"researchops-gateway-go/internal/store"
)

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
	if custom.MemoryScope != "agent:"+created.Agent.ID {
		t.Fatalf("unexpected custom memory scope: %#v", custom)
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
	if preview.Profiles[0].MemoryScope != "agent:custom-file-lab-server-ops" {
		t.Fatalf("unexpected preview memory scope: %#v", preview.Profiles[0])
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
