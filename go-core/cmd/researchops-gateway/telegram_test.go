package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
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
	if _, err := st.CreateMemory(ctx, "global", "decision", "Global telegram routing", "Global telegram note should not enter Telegram Interface Agent chat.", nil, "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateMemory(ctx, telegramInterfaceMemoryScope, "decision", "Telegram Interface Agent routing", "Telegram Interface Agent should answer ordinary chat without creating tasks.", nil, "test"); err != nil {
		t.Fatal(err)
	}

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
	reply, err := telegramReplyHandler(app)(ctx, "telegram routing")
	if err != nil {
		t.Fatal(err)
	}
	if reply != "normal chat reply" {
		t.Fatalf("unexpected chat reply: %q", reply)
	}
	if len(requested.Messages) < 2 || requested.Messages[0].Role != "system" || requested.Messages[1].Role != "user" || requested.Messages[1].Content != "telegram routing" {
		t.Fatalf("unexpected LLM messages: %#v", requested.Messages)
	}
	if !strings.Contains(requested.Messages[0].Content, "Telegram Interface Agent should answer") || strings.Contains(requested.Messages[0].Content, "Global telegram note") {
		t.Fatalf("unexpected Telegram memory scope context: %q", requested.Messages[0].Content)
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

func TestTelegramHelpCommandListsMenuCommands(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := server.New(config.Config{Name: "Test Go Gateway", LLMModel: "mock"}, st)
	reply, err := telegramReplyHandler(app)(ctx, "/help")
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"/help", "/commands", "/status", "/llm", "/tasks", "/task", "/remember", "/memory", "/forget", "/restart", "/tools"} {
		if !strings.Contains(reply, expected) {
			t.Fatalf("expected help reply to include %s, got: %q", expected, reply)
		}
	}
}

func TestTelegramLLMCommandSwitchesProvider(t *testing.T) {
	ctx := context.Background()
	tempDir := t.TempDir()
	st, err := store.Open(ctx, filepath.Join(tempDir, "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	envPath := filepath.Join(tempDir, ".env")
	app := server.New(config.Config{
		Name:            "Test Go Gateway",
		LLMProvider:     "local-codex",
		LLMBaseURL:      "https://code.example.test/v1",
		LLMAPIKey:       "test-key",
		LLMModel:        "fast-model",
		LLMCodexCommand: "codex",
		EnvFilePath:     envPath,
	}, st)
	handler := telegramReplyHandler(app)

	reply, err := handler(ctx, "/llm responses")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reply, "OpenAI Responses") || !strings.Contains(reply, "Ready: yes") || strings.Contains(reply, "test-key") {
		t.Fatalf("unexpected switch reply: %q", reply)
	}
	if app.LLM.Provider != "openai-responses" {
		t.Fatalf("runtime LLM provider was not switched: %#v", app.LLM)
	}
	envContent, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(envContent), "RESEARCHOPS_LLM_PROVIDER='openai-responses'") {
		t.Fatalf("provider was not persisted to env file: %s", envContent)
	}

	statusReply, err := handler(ctx, "/llm")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(statusReply, "OpenAI Responses") || !strings.Contains(statusReply, "/llm chat") {
		t.Fatalf("unexpected LLM status reply: %q", statusReply)
	}
}

func TestTelegramLLMProviderCommandAliases(t *testing.T) {
	for input, expected := range map[string]string{
		"chat":      "openai-compatible",
		"responses": "openai-responses",
		"codex":     "local-codex",
	} {
		provider, ok := telegramLLMProviderFromCommand(input)
		if !ok || provider != expected {
			t.Fatalf("provider alias %q = %q, %v; want %q, true", input, provider, ok, expected)
		}
	}
}

func TestTelegramRestartCommandRunsConfiguredRestarter(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := server.New(config.Config{Name: "Test Go Gateway", LLMModel: "mock"}, st)
	called := false
	reply, err := telegramReplyHandlerWithRestart(app, func(context.Context) (string, error) {
		called = true
		return "All local services restarted.", nil
	})(ctx, "/restart")
	if err != nil {
		t.Fatal(err)
	}
	if !called || !strings.Contains(reply, "All local services restarted") {
		t.Fatalf("unexpected restart reply/call: called=%v reply=%q", called, reply)
	}
}

func TestTelegramRestartCommandExplainsMissingRestarter(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := server.New(config.Config{Name: "Test Go Gateway", LLMModel: "mock"}, st)
	reply, err := telegramReplyHandler(app)(ctx, "/restart")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reply, "Restart is not available") || !strings.Contains(reply, "make telegram-bot") {
		t.Fatalf("unexpected restart unavailable reply: %q", reply)
	}
}

func TestTelegramLLMErrorMapsUnauthorizedProviderFailure(t *testing.T) {
	reply := telegramLLMError(errors.New("llm request failed: 401 Unauthorized"))
	if !strings.Contains(reply, "LLM provider rejected the API key") || strings.Contains(reply, "401 Unauthorized") || !strings.Contains(reply, "/restart") {
		t.Fatalf("unexpected LLM error reply: %q", reply)
	}
}

func TestTelegramRememberAndMemoryUseTelegramScope(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if _, err := st.CreateMemory(ctx, "global", "note", "Global note", "telegram scoped preference should not leak from global scope", nil, "test"); err != nil {
		t.Fatal(err)
	}

	app := server.New(config.Config{Name: "Test Go Gateway", LLMModel: "mock"}, st)
	remembered, err := telegramReplyHandler(app)(ctx, "/remember telegram scoped preference")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(remembered, "Remembered: telegram scoped preference") || !strings.Contains(remembered, telegramInterfaceMemoryScope) {
		t.Fatalf("unexpected remember reply: %q", remembered)
	}
	memories, err := st.SearchMemories(ctx, store.MemoryFilter{Scope: telegramInterfaceMemoryScope, Query: "preference", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(memories) != 1 || memories[0].Source != "telegram" {
		t.Fatalf("expected Telegram-scoped memory: %#v", memories)
	}
	reply, err := telegramReplyHandler(app)(ctx, "/memory preference")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reply, "telegram scoped preference") || strings.Contains(reply, "global scope") {
		t.Fatalf("unexpected memory search reply: %q", reply)
	}
}

func TestTelegramForgetOnlyDeletesTelegramScopedMemoryByID(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	global, err := st.CreateMemory(ctx, "global", "note", "Global preference", "telegram delete candidate should not leak from global scope", nil, "test")
	if err != nil {
		t.Fatal(err)
	}
	scoped, err := st.CreateMemory(ctx, telegramInterfaceMemoryScope, "note", "Telegram preference", "telegram delete candidate", nil, "test")
	if err != nil {
		t.Fatal(err)
	}

	app := server.New(config.Config{Name: "Test Go Gateway", LLMModel: "mock"}, st)
	handler := telegramReplyHandler(app)
	listReply, err := handler(ctx, "/memory delete candidate")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(listReply, "id:"+scoped.ID[:8]) || strings.Contains(listReply, global.ID[:8]) {
		t.Fatalf("unexpected memory list reply: %q", listReply)
	}
	queryReply, err := handler(ctx, "/forget delete candidate")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(queryReply, "Use /forget <id>") {
		t.Fatalf("expected query forget to require ID, got: %q", queryReply)
	}
	if _, err := st.GetMemory(ctx, scoped.ID); err != nil {
		t.Fatalf("query forget should not delete memory: %v", err)
	}
	forgetReply, err := handler(ctx, "/forget "+scoped.ID[:8])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(forgetReply, "Forgot: Telegram preference") || !strings.Contains(forgetReply, telegramInterfaceMemoryScope) {
		t.Fatalf("unexpected forget reply: %q", forgetReply)
	}
	if _, err := st.GetMemory(ctx, scoped.ID); err == nil {
		t.Fatal("expected Telegram scoped memory to be forgotten")
	}
	if _, err := st.GetMemory(ctx, global.ID); err != nil {
		t.Fatalf("global memory should remain untouched: %v", err)
	}
}

func TestTelegramStatusCommandReturnsNaturalLanguage(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := server.New(config.Config{Name: "Test Go Gateway", LLMBaseURL: "https://code.aniian.com/v1", LLMAPIKey: "test-key", LLMModel: "gpt-5.5"}, st)
	reply, err := telegramReplyHandler(app)(ctx, "/status")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reply, "Gateway status:") || !strings.Contains(reply, "LLM config is present") {
		t.Fatalf("unexpected status reply: %q", reply)
	}
	if strings.Contains(reply, "{\"") {
		t.Fatalf("status reply should be natural language, got JSON-looking reply: %q", reply)
	}
}

func TestTelegramToolsCommandListsExecutorCapabilities(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	executorServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/executor/capabilities" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"executor": "python-local",
			"capabilities": []map[string]string{
				{"job_type": "s3-backup-check", "description": "Check S3 backup credentials."},
			},
		})
	}))
	defer executorServer.Close()

	app := server.New(config.Config{Name: "Test Go Gateway", LLMModel: "mock", PythonExecutorURL: executorServer.URL}, st)
	reply, err := telegramReplyHandler(app)(ctx, "/tools")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reply, "s3-backup-check") || !strings.Contains(reply, "Check S3 backup credentials.") {
		t.Fatalf("unexpected tools reply: %q", reply)
	}
}
