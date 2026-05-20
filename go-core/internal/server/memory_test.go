package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"researchops-gateway-go/internal/config"
	"researchops-gateway-go/internal/llm"
	"researchops-gateway-go/internal/store"
)

func TestMemoryAPIStoresSearchesAndReportsStatus(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	app := New(config.Config{Name: "Test Go Gateway", LLMModel: "mock"}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Post(server.URL+"/memory", "application/json", bytes.NewBufferString(`{
		"kind":"decision",
		"title":"Agent memory",
		"content":"Keep S3 server settings under the Agent page.",
		"tags":["agent","s3"],
		"source":"test"
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("memory create status = %d", resp.StatusCode)
	}
	var created struct {
		Memory store.MemoryEntry `json:"memory"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	if created.Memory.Scope != "global" || created.Memory.Kind != "decision" {
		t.Fatalf("unexpected created memory: %#v", created.Memory)
	}

	searchResp, err := http.Get(server.URL + "/memory/search?q=s3")
	if err != nil {
		t.Fatal(err)
	}
	var searched struct {
		Memories []store.MemoryEntry `json:"memories"`
	}
	if err := json.NewDecoder(searchResp.Body).Decode(&searched); err != nil {
		t.Fatal(err)
	}
	if len(searched.Memories) != 1 || searched.Memories[0].ID != created.Memory.ID {
		t.Fatalf("unexpected memory search result: %#v", searched)
	}

	statusResp, err := http.Get(server.URL + "/status")
	if err != nil {
		t.Fatal(err)
	}
	var status StatusPayload
	if err := json.NewDecoder(statusResp.Body).Decode(&status); err != nil {
		t.Fatal(err)
	}
	if !status.Memory.Ready || status.Memory.Total != 1 || status.Memory.ByKind["decision"] != 1 {
		t.Fatalf("status did not include memory stats: %#v", status.Memory)
	}
}

func TestCompactMemoryContentKeepsUTF8(t *testing.T) {
	content := strings.Repeat("中文记忆", 80)
	compact := compactMemoryContent(content, 25)
	if !utf8.ValidString(compact) {
		t.Fatalf("compact memory content is invalid utf8: %q", compact)
	}
	if !strings.HasSuffix(compact, "...") {
		t.Fatalf("expected compact content suffix: %q", compact)
	}
	if utf8.RuneCountInString(compact) > 25 {
		t.Fatalf("compact content exceeded rune limit: %d", utf8.RuneCountInString(compact))
	}
}

func TestLLMChatInjectsRelevantMemory(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if _, err := st.CreateMemory(ctx, "global", "preference", "Shell style", "Prefer Make targets for local checks.", nil, "test"); err != nil {
		t.Fatal(err)
	}

	var llmRequest struct {
		Model    string        `json:"model"`
		Messages []llm.Message `json:"messages"`
	}
	llmServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&llmRequest); err != nil {
			t.Fatal(err)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{
				"message": map[string]string{"role": "assistant", "content": "ok"},
			}},
		})
	}))
	defer llmServer.Close()

	app := New(config.Config{Name: "Test Go Gateway", LLMBaseURL: llmServer.URL, LLMAPIKey: "test-key", LLMModel: "test-model"}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Post(server.URL+"/llm/chat", "application/json", bytes.NewBufferString(`{"prompt":"Make local checks"}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("llm chat status = %d", resp.StatusCode)
	}
	if len(llmRequest.Messages) < 2 || llmRequest.Messages[0].Role != "system" || !strings.Contains(llmRequest.Messages[0].Content, "Prefer Make targets") {
		t.Fatalf("expected memory system message before user prompt: %#v", llmRequest.Messages)
	}
	var body struct {
		Memories []store.MemoryEntry `json:"memories"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if len(body.Memories) != 1 {
		t.Fatalf("expected recalled memory in response: %#v", body)
	}
}

func TestLLMChatCanDisableMemoryRecall(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if _, err := st.CreateMemory(ctx, "global", "preference", "Shell style", "Prefer Make targets for local checks.", nil, "test"); err != nil {
		t.Fatal(err)
	}

	var llmRequest struct {
		Model    string        `json:"model"`
		Messages []llm.Message `json:"messages"`
	}
	llmServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&llmRequest); err != nil {
			t.Fatal(err)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{
				"message": map[string]string{"role": "assistant", "content": "ok"},
			}},
		})
	}))
	defer llmServer.Close()

	app := New(config.Config{Name: "Test Go Gateway", LLMBaseURL: llmServer.URL, LLMAPIKey: "test-key", LLMModel: "test-model"}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Post(server.URL+"/llm/chat", "application/json", bytes.NewBufferString(`{"prompt":"Make local checks","include_memory":false}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("llm chat status = %d", resp.StatusCode)
	}
	if len(llmRequest.Messages) != 1 || llmRequest.Messages[0].Role != "user" {
		t.Fatalf("expected no memory system message when disabled: %#v", llmRequest.Messages)
	}
	var body struct {
		Memories []store.MemoryEntry `json:"memories"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if len(body.Memories) != 0 {
		t.Fatalf("expected no recalled memories when disabled: %#v", body)
	}
}
