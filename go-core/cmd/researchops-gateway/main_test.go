package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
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
			Name string `json:"name"`
			File string `json:"file"`
		} `json:"profiles"`
	}
	if err := json.Unmarshal([]byte(preview), &previewBody); err != nil {
		t.Fatal(err)
	}
	if previewBody.Files != 1 || previewBody.Valid != 1 || len(previewBody.Profiles) != 1 || previewBody.Profiles[0].Name != "Lab Server Ops" {
		t.Fatalf("unexpected preview output: %s", preview)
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

func TestMemoryForgetCommandRemovesAndAuditsMemory(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "gateway.sqlite")

	created := captureStdout(t, func() error {
		return run([]string{"--db", dbPath, "memory", "add", "decision", "Stale S3 note", "Old endpoint preference", "agent,s3"})
	})
	var createdBody struct {
		Memory struct {
			ID string `json:"id"`
		} `json:"memory"`
	}
	if err := json.Unmarshal([]byte(created), &createdBody); err != nil {
		t.Fatal(err)
	}
	if createdBody.Memory.ID == "" {
		t.Fatalf("memory add did not return an id: %s", created)
	}

	forgotten := captureStdout(t, func() error {
		return run([]string{"--db", dbPath, "memory", "forget", createdBody.Memory.ID, "stale", "cli", "memory"})
	})
	var forgottenBody struct {
		Memory struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		} `json:"memory"`
	}
	if err := json.Unmarshal([]byte(forgotten), &forgottenBody); err != nil {
		t.Fatal(err)
	}
	if forgottenBody.Memory.ID != createdBody.Memory.ID || forgottenBody.Memory.Title != "Stale S3 note" {
		t.Fatalf("unexpected forget output: %s", forgotten)
	}

	search := captureStdout(t, func() error {
		return run([]string{"--db", dbPath, "memory", "search", "endpoint"})
	})
	var searchBody struct {
		Memories []any `json:"memories"`
	}
	if err := json.Unmarshal([]byte(search), &searchBody); err != nil {
		t.Fatal(err)
	}
	if len(searchBody.Memories) != 0 {
		t.Fatalf("forgotten memory should not be searchable: %s", search)
	}

	audit := captureStdout(t, func() error {
		return run([]string{"--db", dbPath, "audit"})
	})
	var auditBody struct {
		AuditLogs []struct {
			Action   string  `json:"action"`
			TargetID *string `json:"target_id"`
			Reason   string  `json:"reason"`
		} `json:"audit_logs"`
	}
	if err := json.Unmarshal([]byte(audit), &auditBody); err != nil {
		t.Fatal(err)
	}
	for _, log := range auditBody.AuditLogs {
		if log.Action == "forget_memory" && log.TargetID != nil && *log.TargetID == createdBody.Memory.ID && log.Reason == "stale cli memory" {
			return
		}
	}
	t.Fatalf("forget_memory audit log missing: %s", audit)
}

func TestMemoryCommandSupportsScopedFilters(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "gateway.sqlite")

	scoped := captureStdout(t, func() error {
		return run([]string{"--db", dbPath, "memory", "add", "--scope", "agent:s3-backup-server", "decision", "S3 owner", "Scoped endpoint preference", "agent,s3"})
	})
	var scopedBody struct {
		Memory struct {
			ID    string `json:"id"`
			Scope string `json:"scope"`
			Kind  string `json:"kind"`
		} `json:"memory"`
	}
	if err := json.Unmarshal([]byte(scoped), &scopedBody); err != nil {
		t.Fatal(err)
	}
	if scopedBody.Memory.Scope != "agent:s3-backup-server" || scopedBody.Memory.Kind != "decision" {
		t.Fatalf("unexpected scoped memory: %s", scoped)
	}

	_ = captureStdout(t, func() error {
		return run([]string{"--db", dbPath, "memory", "add", "preference", "Global S3 note", "Global endpoint preference"})
	})

	search := captureStdout(t, func() error {
		return run([]string{"--db", dbPath, "memory", "search", "--scope", "agent:s3-backup-server", "--kind", "Decision", "endpoint"})
	})
	var searchBody struct {
		Memories []struct {
			ID    string `json:"id"`
			Scope string `json:"scope"`
		} `json:"memories"`
	}
	if err := json.Unmarshal([]byte(search), &searchBody); err != nil {
		t.Fatal(err)
	}
	if len(searchBody.Memories) != 1 || searchBody.Memories[0].ID != scopedBody.Memory.ID || searchBody.Memories[0].Scope != "agent:s3-backup-server" {
		t.Fatalf("unexpected scoped search output: %s", search)
	}

	list := captureStdout(t, func() error {
		return run([]string{"--db", dbPath, "memory", "list", "--scope", "agent:s3-backup-server"})
	})
	if err := json.Unmarshal([]byte(list), &searchBody); err != nil {
		t.Fatal(err)
	}
	if len(searchBody.Memories) != 1 || searchBody.Memories[0].ID != scopedBody.Memory.ID {
		t.Fatalf("unexpected scoped list output: %s", list)
	}

	contextOutput := captureStdout(t, func() error {
		return run([]string{"--db", dbPath, "memory", "context", "--scope", "agent:s3-backup-server", "endpoint"})
	})
	var contextBody struct {
		MemoryContext string `json:"memory_context"`
		Memories      []struct {
			ID string `json:"id"`
		} `json:"memories"`
	}
	if err := json.Unmarshal([]byte(contextOutput), &contextBody); err != nil {
		t.Fatal(err)
	}
	if len(contextBody.Memories) != 1 || contextBody.Memories[0].ID != scopedBody.Memory.ID || !strings.Contains(contextBody.MemoryContext, "agent:s3-backup-server") {
		t.Fatalf("unexpected scoped context output: %s", contextOutput)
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
