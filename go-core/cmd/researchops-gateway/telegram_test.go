package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"researchops-gateway-go/internal/config"
	"researchops-gateway-go/internal/server"
	"researchops-gateway-go/internal/store"
)

func TestTelegramDefaultMessageUsesLLMChat(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	var requested struct {
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}
	llmServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&requested); err != nil {
			t.Fatal(err)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{
				"message": map[string]string{"role": "assistant", "content": "normal chat reply"},
			}},
		})
	}))
	defer llmServer.Close()

	app := server.New(config.Config{Name: "Test Go Gateway", LLMBaseURL: llmServer.URL, LLMAPIKey: "test-key", LLMModel: "test-model"}, st)
	reply, err := telegramReplyHandler(app)(ctx, "你是谁")
	if err != nil {
		t.Fatal(err)
	}
	if reply != "normal chat reply" {
		t.Fatalf("unexpected chat reply: %q", reply)
	}
	if len(requested.Messages) != 1 || requested.Messages[0].Role != "user" || requested.Messages[0].Content != "你是谁" {
		t.Fatalf("unexpected LLM messages: %#v", requested.Messages)
	}
	tasks, err := app.Tasks.List(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 0 {
		t.Fatalf("plain Telegram chat should not create tasks: %#v", tasks)
	}
}

func TestTelegramTaskCommandCreatesTask(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := server.New(config.Config{Name: "Test Go Gateway", LLMModel: "mock"}, st)
	reply, err := telegramReplyHandler(app)(ctx, "/task follow up backup")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reply, "Added task: follow up backup") {
		t.Fatalf("unexpected task reply: %q", reply)
	}
	tasks, err := app.Tasks.List(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].Title != "follow up backup" {
		t.Fatalf("expected task command to create one task: %#v", tasks)
	}
}
