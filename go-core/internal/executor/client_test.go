package executor

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRunCallsPythonExecutor(t *testing.T) {
	var sawJobType string
	var sawInput map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/executor/run" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		var req struct {
			JobType string         `json:"job_type"`
			Input   map[string]any `json:"input"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		sawJobType = req.JobType
		sawInput = req.Input
		_ = json.NewEncoder(w).Encode(map[string]any{
			"result": map[string]any{"ok": true, "message": "done"},
		})
	}))
	defer server.Close()

	client := Client{BaseURL: server.URL, HTTPClient: server.Client()}
	result, err := client.Run(context.Background(), "backup-check", `{"path":"data/backups"}`)
	if err != nil {
		t.Fatal(err)
	}
	if !result.OK || result.Message != "done" {
		t.Fatalf("unexpected result: %#v", result)
	}
	if sawJobType != "backup-check" || sawInput["path"] != "data/backups" {
		t.Fatalf("unexpected request: %s %#v", sawJobType, sawInput)
	}
}

func TestCapabilitiesCallsPythonExecutor(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/executor/capabilities" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"executor": "python-local",
			"capabilities": []any{
				map[string]string{"job_type": "backup-check", "description": "Check backups"},
			},
		})
	}))
	defer server.Close()

	client := Client{BaseURL: server.URL, HTTPClient: server.Client()}
	got, err := client.Capabilities(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got.Executor != "python-local" || got.Capabilities[0].JobType != "backup-check" {
		t.Fatalf("unexpected capabilities: %#v", got)
	}
}
