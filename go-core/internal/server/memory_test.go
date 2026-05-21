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

func TestMemoryAPIForgetsMemory(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	memory, err := st.CreateMemory(ctx, "global", "decision", "Stale note", "Outdated local preference.", nil, "test")
	if err != nil {
		t.Fatal(err)
	}

	app := New(config.Config{Name: "Test Go Gateway", LLMModel: "mock"}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	req, err := http.NewRequest(http.MethodDelete, server.URL+"/memory/"+memory.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("forget status = %d", resp.StatusCode)
	}
	searchResp, err := http.Get(server.URL + "/memory/search?q=Outdated")
	if err != nil {
		t.Fatal(err)
	}
	var searched struct {
		Memories []store.MemoryEntry `json:"memories"`
	}
	if err := json.NewDecoder(searchResp.Body).Decode(&searched); err != nil {
		t.Fatal(err)
	}
	if len(searched.Memories) != 0 {
		t.Fatalf("forgotten memory should not be returned: %#v", searched)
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
	harness := newMemoryLLMChatHarness(t, st)

	resp, err := http.Post(harness.server.URL+"/llm/chat", "application/json", bytes.NewBufferString(`{"prompt":"Make local checks"}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("llm chat status = %d", resp.StatusCode)
	}
	if len(harness.request.Messages) < 2 || harness.request.Messages[0].Role != "system" || !strings.Contains(harness.request.Messages[0].Content, "Prefer Make targets") {
		t.Fatalf("expected memory system message before user prompt: %#v", harness.request.Messages)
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
	harness := newMemoryLLMChatHarness(t, st)

	resp, err := http.Post(harness.server.URL+"/llm/chat", "application/json", bytes.NewBufferString(`{"prompt":"Make local checks","include_memory":false}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("llm chat status = %d", resp.StatusCode)
	}
	if len(harness.request.Messages) != 1 || harness.request.Messages[0].Role != "user" {
		t.Fatalf("expected no memory system message when disabled: %#v", harness.request.Messages)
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

func TestLLMChatCanScopeMemoryRecall(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if _, err := st.CreateMemory(ctx, "global", "decision", "Global backup", "Global backup note should stay outside scoped recall.", nil, "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateMemory(ctx, "agent:s3-backup-server", "decision", "S3 backup owner", "Keep S3 backup checks under the S3 Backup Server Agent.", nil, "test"); err != nil {
		t.Fatal(err)
	}
	harness := newMemoryLLMChatHarness(t, st)

	resp, err := http.Post(harness.server.URL+"/llm/chat", "application/json", bytes.NewBufferString(`{"prompt":"backup owner","memory_scope":"agent:s3-backup-server"}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("llm chat status = %d", resp.StatusCode)
	}
	if len(harness.request.Messages) < 2 || harness.request.Messages[0].Role != "system" {
		t.Fatalf("expected scoped memory system message before user prompt: %#v", harness.request.Messages)
	}
	systemMessage := harness.request.Messages[0].Content
	if !strings.Contains(systemMessage, "S3 Backup Server Agent") || strings.Contains(systemMessage, "Global backup note") {
		t.Fatalf("unexpected scoped memory system message: %q", systemMessage)
	}
	var body struct {
		Memories []store.MemoryEntry `json:"memories"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if len(body.Memories) != 1 || body.Memories[0].Scope != "agent:s3-backup-server" {
		t.Fatalf("expected only scoped recalled memory: %#v", body)
	}
}

func TestMemoryContextAcceptsKindFilter(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if _, err := st.CreateMemory(ctx, "agent:s3-backup-server", "note", "Backup note", "backup note should not enter decision context", nil, "test"); err != nil {
		t.Fatal(err)
	}
	decision, err := st.CreateMemory(ctx, "agent:s3-backup-server", "decision", "Backup decision", "backup decision should enter context", nil, "test")
	if err != nil {
		t.Fatal(err)
	}
	app := New(config.Config{Name: "Test Go Gateway", LLMModel: "mock"}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Get(server.URL + "/memory/context?q=backup&scope=agent:s3-backup-server&kind=Decision")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("memory context status = %d", resp.StatusCode)
	}
	var body struct {
		MemoryContext string              `json:"memory_context"`
		Memories      []store.MemoryEntry `json:"memories"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if len(body.Memories) != 1 || body.Memories[0].ID != decision.ID || body.Memories[0].Kind != "decision" {
		t.Fatalf("unexpected kind-filtered context memories: %#v", body)
	}
	if !strings.Contains(body.MemoryContext, "backup decision") || strings.Contains(body.MemoryContext, "backup note") {
		t.Fatalf("unexpected kind-filtered context text: %q", body.MemoryContext)
	}
}

type memoryLLMChatHarness struct {
	server  *httptest.Server
	request struct {
		Model    string        `json:"model"`
		Messages []llm.Message `json:"messages"`
	}
}

func newMemoryLLMChatHarness(t *testing.T, st *store.Store) *memoryLLMChatHarness {
	t.Helper()
	harness := &memoryLLMChatHarness{}
	llmServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&harness.request); err != nil {
			t.Fatal(err)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{
				"message": map[string]string{"role": "assistant", "content": "ok"},
			}},
		})
	}))
	t.Cleanup(llmServer.Close)

	app := New(config.Config{Name: "Test Go Gateway", LLMBaseURL: llmServer.URL, LLMAPIKey: "test-key", LLMModel: "test-model"}, st)
	harness.server = httptest.NewServer(app.Handler())
	t.Cleanup(harness.server.Close)
	return harness
}
