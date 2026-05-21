package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestAgentsPreviewDoesNotImportProfiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "lab-server-ops.agent.json"), []byte(`{"name":"Lab Server Ops","kind":"ops","capability":"ssh maintenance"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(t.TempDir(), "gateway.sqlite")

	preview := captureStdout(t, func() error {
		return run([]string{"--db", dbPath, "--agent-profile-dir", dir, "agents", "preview"})
	})
	var previewBody struct {
		Files    int `json:"files"`
		Valid    int `json:"valid"`
		Profiles []struct {
			Name        string `json:"name"`
			File        string `json:"file"`
			MemoryScope string `json:"memory_scope"`
		} `json:"profiles"`
	}
	if err := json.Unmarshal([]byte(preview), &previewBody); err != nil {
		t.Fatal(err)
	}
	if previewBody.Files != 1 || previewBody.Valid != 1 || len(previewBody.Profiles) != 1 || previewBody.Profiles[0].Name != "Lab Server Ops" {
		t.Fatalf("unexpected preview output: %s", preview)
	}
	if previewBody.Profiles[0].MemoryScope != "agent:custom-file-lab-server-ops" {
		t.Fatalf("unexpected preview memory scope: %s", preview)
	}

	list := captureStdout(t, func() error {
		return run([]string{"--db", dbPath, "agents", "list"})
	})
	var listBody struct {
		AgentProfiles []any `json:"agent_profiles"`
	}
	if err := json.Unmarshal([]byte(list), &listBody); err != nil {
		t.Fatal(err)
	}
	if len(listBody.AgentProfiles) != 0 {
		t.Fatalf("agents preview should not import profiles: %s", list)
	}
}

func captureStdout(t *testing.T, fn func() error) string {
	t.Helper()
	original := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = writer
	err = fn()
	_ = writer.Close()
	os.Stdout = original
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, reader); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}
