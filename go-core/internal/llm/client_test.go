package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
