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

func TestCheckCommandMenuReportsRegisteredMismatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/getMyCommands") {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok": true,
			"result": []map[string]string{
				{"command": "help", "description": "Show available commands."},
				{"command": "legacy", "description": "Old command."},
			},
		})
	}))
	defer server.Close()

	bot := Bot{
		Token:      "123456:test-token",
		APIBaseURL: server.URL,
		HTTPClient: server.Client(),
		Commands: []Command{
			{Command: "help", Description: "Show available commands."},
			{Command: "status", Description: "Show gateway status."},
		},
	}
	status := bot.CheckCommandMenu(context.Background())
	if !status.BotTokenConfigured || !status.APIReady || status.Ready {
		t.Fatalf("unexpected command menu status: %#v", status)
	}
	if strings.Join(status.RegisteredCommands, ",") != "help,legacy" {
		t.Fatalf("unexpected registered commands: %#v", status.RegisteredCommands)
	}
	if strings.Join(status.MissingCommands, ",") != "status" || strings.Join(status.UnexpectedCommands, ",") != "legacy" {
		t.Fatalf("unexpected command diff: %#v", status)
	}
}

func TestCheckCommandMenuReadyWhenRegisteredCommandsMatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok": true,
			"result": []map[string]string{
				{"command": "help", "description": "Show available commands."},
				{"command": "status", "description": "Show gateway status."},
			},
		})
	}))
	defer server.Close()

	bot := Bot{
		Token:      "123456:test-token",
		APIBaseURL: server.URL,
		HTTPClient: server.Client(),
		Commands: []Command{
			{Command: "help", Description: "Show available commands."},
			{Command: "status", Description: "Show gateway status."},
		},
	}
	status := bot.CheckCommandMenu(context.Background())
	if !status.Ready || len(status.MissingCommands) != 0 || len(status.UnexpectedCommands) != 0 {
		t.Fatalf("expected matching menu to be ready: %#v", status)
	}
}

func TestCheckCommandMenuDoesNotExposeTokenOnHTTPError(t *testing.T) {
	token := "123456:secret-token"
	bot := Bot{
		Token:      token,
		APIBaseURL: "http://127.0.0.1:1",
		HTTPClient: &http.Client{},
		Commands:   []Command{{Command: "help", Description: "Show available commands."}},
	}
	status := bot.CheckCommandMenu(context.Background())
	if status.Ready || status.Error == "" {
		t.Fatalf("expected command menu check failure: %#v", status)
	}
	if strings.Contains(status.Error, token) || strings.Contains(status.Error, "123456%3Asecret-token") {
		t.Fatalf("telegram token leaked in error: %q", status.Error)
	}
}

func TestGetUpdatesReportsTelegramDescription(t *testing.T) {
	token := "123456:secret-token"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":          false,
			"description": "Conflict: terminated by other getUpdates request for " + token,
		})
	}))
	defer server.Close()

	bot := Bot{Token: token, APIBaseURL: server.URL, HTTPClient: server.Client()}
	_, err := bot.getUpdates(context.Background(), server.Client(), 0)
	if err == nil || !strings.Contains(err.Error(), "Conflict: terminated by other getUpdates request") {
		t.Fatalf("expected Telegram description, got: %v", err)
	}
	if strings.Contains(err.Error(), token) {
		t.Fatalf("telegram token leaked in getUpdates error: %q", err.Error())
	}
}

func TestSendChatActionPostsTypingAction(t *testing.T) {
	var requested struct {
		ChatID int64  `json:"chat_id"`
		Action string `json:"action"`
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/sendChatAction") {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&requested); err != nil {
			t.Fatal(err)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": true})
	}))
	defer server.Close()

	bot := Bot{Token: "123456:test-token", APIBaseURL: server.URL, HTTPClient: server.Client()}
	if err := bot.sendChatAction(context.Background(), server.Client(), 42, "typing"); err != nil {
		t.Fatal(err)
	}
	if requested.ChatID != 42 || requested.Action != "typing" {
		t.Fatalf("unexpected chat action payload: %#v", requested)
	}
}
