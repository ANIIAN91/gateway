package telegram

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSetMyCommandsPostsConfiguredCommands(t *testing.T) {
	var requested struct {
		Commands []Command `json:"commands"`
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/setMyCommands") {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&requested); err != nil {
			t.Fatal(err)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": true})
	}))
	defer server.Close()

	bot := Bot{
		Token:      "123456:test-token",
		APIBaseURL: server.URL,
		Commands: []Command{
			{Command: "help", Description: "Show available commands."},
			{Command: "status", Description: "Show gateway status."},
		},
	}
	if err := bot.setMyCommands(context.Background(), server.Client()); err != nil {
		t.Fatal(err)
	}
	if len(requested.Commands) != 2 || requested.Commands[0].Command != "help" || requested.Commands[1].Description != "Show gateway status." {
		t.Fatalf("unexpected command registration payload: %#v", requested)
	}
}

func TestSetMyCommandsReportsTelegramError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "description": "bad command list"})
	}))
	defer server.Close()

	bot := Bot{Token: "123456:test-token", APIBaseURL: server.URL, Commands: []Command{{Command: "bad", Description: "Bad."}}}
	err := bot.setMyCommands(context.Background(), server.Client())
	if err == nil || !strings.Contains(err.Error(), "bad command list") {
		t.Fatalf("expected Telegram error to be reported, got: %v", err)
	}
}
