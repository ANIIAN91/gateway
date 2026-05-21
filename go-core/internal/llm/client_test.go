package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestChatUsesOpenAICompatibleEndpoint(t *testing.T) {
	var sawAuth string
	var sawPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawAuth = r.Header.Get("Authorization")
		sawPath = r.URL.Path
		var req struct {
			Model    string    `json:"model"`
			Messages []Message `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if req.Model != "test-model" || req.Messages[0].Content != "hello" {
			t.Fatalf("unexpected request: %#v", req)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{
				"message": map[string]string{"role": "assistant", "content": "hi"},
			}},
		})
	}))
	defer server.Close()

	client := Client{BaseURL: server.URL, APIKey: "test-key", Model: "test-model", HTTPClient: server.Client()}
	got, err := client.Chat(context.Background(), []Message{{Role: "user", Content: "hello"}})
	if err != nil {
		t.Fatal(err)
	}
	if got != "hi" {
		t.Fatalf("unexpected response: %s", got)
	}
	if sawPath != "/chat/completions" {
		t.Fatalf("unexpected path: %s", sawPath)
	}
	if sawAuth != "Bearer test-key" {
		t.Fatalf("unexpected auth header: %s", sawAuth)
	}
}

func TestChatUsesOpenAIResponsesEndpoint(t *testing.T) {
	var sawAuth string
	var sawPath string
	var sawModel string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawAuth = r.Header.Get("Authorization")
		sawPath = r.URL.Path
		var req struct {
			Model string `json:"model"`
			Input []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"input"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		sawModel = req.Model
		if len(req.Input) != 1 || req.Input[0].Content != "hello" {
			t.Fatalf("unexpected responses request: %#v", req)
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"output_text": "responses hi"})
	}))
	defer server.Close()

	client := Client{Provider: ProviderOpenAIResponses, BaseURL: server.URL, APIKey: "test-key", Model: "test-model", HTTPClient: server.Client()}
	got, err := client.Chat(context.Background(), []Message{{Role: "user", Content: "hello"}})
	if err != nil {
		t.Fatal(err)
	}
	if got != "responses hi" {
		t.Fatalf("unexpected response: %s", got)
	}
	if sawPath != "/responses" || sawAuth != "Bearer test-key" || sawModel != "test-model" {
		t.Fatalf("unexpected responses call: path=%s auth=%s model=%s", sawPath, sawAuth, sawModel)
	}
}

func TestChatParsesOpenAIResponsesOutputArray(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"output": []any{
				map[string]any{
					"content": []any{map[string]string{"type": "output_text", "text": "array hi"}},
				},
			},
		})
	}))
	defer server.Close()

	client := Client{Provider: ProviderOpenAIResponses, BaseURL: server.URL, APIKey: "test-key", Model: "test-model", HTTPClient: server.Client()}
	got, err := client.Chat(context.Background(), []Message{{Role: "user", Content: "hello"}})
	if err != nil {
		t.Fatal(err)
	}
	if got != "array hi" {
		t.Fatalf("unexpected response: %s", got)
	}
}

func TestChatReturnsProviderErrorMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]string{"message": "upstream says the selected key is expired"},
		})
	}))
	defer server.Close()

	client := Client{BaseURL: server.URL, APIKey: "test-key", Model: "test-model", HTTPClient: server.Client()}
	_, err := client.Chat(context.Background(), []Message{{Role: "user", Content: "hello"}})
	if err == nil || !strings.Contains(err.Error(), "upstream says the selected key is expired") {
		t.Fatalf("expected provider error detail, got: %v", err)
	}
}

func TestResponsesReturnsProviderErrorMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(map[string]string{"detail": "model is disabled for this account"})
	}))
	defer server.Close()

	client := Client{Provider: ProviderOpenAIResponses, BaseURL: server.URL, APIKey: "test-key", Model: "test-model", HTTPClient: server.Client()}
	_, err := client.Chat(context.Background(), []Message{{Role: "user", Content: "hello"}})
	if err == nil || !strings.Contains(err.Error(), "model is disabled for this account") {
		t.Fatalf("expected provider error detail, got: %v", err)
	}
}

func TestChatRequiresAPIKey(t *testing.T) {
	client := Client{Model: "test-model"}
	if _, err := client.Chat(context.Background(), []Message{{Role: "user", Content: "hello"}}); err == nil {
		t.Fatalf("expected missing api key error")
	}
}

func TestChatRequiresMessages(t *testing.T) {
	client := Client{APIKey: "test-key", Model: "test-model"}
	if _, err := client.Chat(context.Background(), nil); err == nil {
		t.Fatal("expected missing messages error")
	}
}

func TestChatRequiresMessageContent(t *testing.T) {
	client := Client{APIKey: "test-key", Model: "test-model"}
	if _, err := client.Chat(context.Background(), []Message{{Role: "user", Content: "  "}}); err == nil {
		t.Fatal("expected missing message content error")
	}
}

func TestChatCanUseLocalCodexCommand(t *testing.T) {
	script := filepath.Join(t.TempDir(), "fake-codex")
	if err := os.WriteFile(script, []byte(`#!/usr/bin/env sh
out=""
while [ "$#" -gt 0 ]; do
  if [ "$1" = "--output-last-message" ]; then
    shift
    out="$1"
  fi
  shift
done
printf 'local codex reply' > "$out"
`), 0o755); err != nil {
		t.Fatal(err)
	}
	client := Client{Provider: ProviderLocalCodex, CodexCommand: script, CodexWorkdir: t.TempDir()}
	got, err := client.Chat(context.Background(), []Message{{Role: "user", Content: "hello"}})
	if err != nil {
		t.Fatal(err)
	}
	if got != "local codex reply" {
		t.Fatalf("unexpected local codex response: %q", got)
	}
}

func TestChatReportsMissingLocalCodexCommand(t *testing.T) {
	client := Client{Provider: ProviderLocalCodex, CodexCommand: "missing-codex-command"}
	_, err := client.Chat(context.Background(), []Message{{Role: "user", Content: "hello"}})
	if err == nil || !strings.Contains(err.Error(), "local codex command is not available") {
		t.Fatalf("expected missing codex command error, got: %v", err)
	}
}

func TestChatRetriesV1PathAfterNotFound(t *testing.T) {
	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if r.URL.Path == "/chat/completions" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{
				"message": map[string]string{"role": "assistant", "content": "fallback ok"},
			}},
		})
	}))
	defer server.Close()

	client := Client{BaseURL: server.URL, APIKey: "test-key", Model: "test-model", HTTPClient: server.Client()}
	got, err := client.Chat(context.Background(), []Message{{Role: "user", Content: "hello"}})
	if err != nil {
		t.Fatal(err)
	}
	if got != "fallback ok" {
		t.Fatalf("unexpected response: %s", got)
	}
	if len(paths) != 2 || paths[0] != "/chat/completions" || paths[1] != "/v1/chat/completions" {
		t.Fatalf("unexpected paths: %#v", paths)
	}
}

func TestChatAcceptsFullChatCompletionsEndpoint(t *testing.T) {
	var sawPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawPath = r.URL.Path
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{
				"message": map[string]string{"role": "assistant", "content": "full endpoint ok"},
			}},
		})
	}))
	defer server.Close()

	client := Client{BaseURL: server.URL + "/v1/chat/completions", APIKey: "test-key", Model: "test-model", HTTPClient: server.Client()}
	got, err := client.Chat(context.Background(), []Message{{Role: "user", Content: "hello"}})
	if err != nil {
		t.Fatal(err)
	}
	if got != "full endpoint ok" || sawPath != "/v1/chat/completions" {
		t.Fatalf("unexpected full endpoint response/path: %s %s", got, sawPath)
	}
}

func TestChatAcceptsFullResponsesEndpoint(t *testing.T) {
	var sawPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawPath = r.URL.Path
		_ = json.NewEncoder(w).Encode(map[string]string{"output_text": "full responses ok"})
	}))
	defer server.Close()

	client := Client{Provider: ProviderOpenAIResponses, BaseURL: server.URL + "/v1/responses", APIKey: "test-key", Model: "test-model", HTTPClient: server.Client()}
	got, err := client.Chat(context.Background(), []Message{{Role: "user", Content: "hello"}})
	if err != nil {
		t.Fatal(err)
	}
	if got != "full responses ok" || sawPath != "/v1/responses" {
		t.Fatalf("unexpected full responses endpoint response/path: %s %s", got, sawPath)
	}
}

func TestChatRetriesV1PathAfterNonJSONRoot(t *testing.T) {
	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if r.URL.Path == "/chat/completions" {
			_, _ = w.Write([]byte("<html></html>"))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{
				"message": map[string]string{"role": "assistant", "content": "json ok"},
			}},
		})
	}))
	defer server.Close()

	client := Client{BaseURL: server.URL, APIKey: "test-key", Model: "test-model", HTTPClient: server.Client()}
	got, err := client.Chat(context.Background(), []Message{{Role: "user", Content: "hello"}})
	if err != nil {
		t.Fatal(err)
	}
	if got != "json ok" {
		t.Fatalf("unexpected response: %s", got)
	}
	if len(paths) != 2 || paths[0] != "/chat/completions" || paths[1] != "/v1/chat/completions" {
		t.Fatalf("unexpected paths: %#v", paths)
	}
}
