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
