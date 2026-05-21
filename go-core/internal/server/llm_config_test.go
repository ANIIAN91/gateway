package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"researchops-gateway-go/internal/config"
	"researchops-gateway-go/internal/store"
)

func TestLLMConfigEndpointPersistsAndRedactsSecrets(t *testing.T) {
	ctx := context.Background()
	tempDir := t.TempDir()
	st, err := store.Open(ctx, filepath.Join(tempDir, "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	var llmRequest struct {
		Model string `json:"model"`
	}
	llmServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Fatalf("unexpected LLM request path: %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer llm-secret" {
			t.Fatalf("LLM request did not use saved API key")
		}
		if err := json.NewDecoder(r.Body).Decode(&llmRequest); err != nil {
			t.Fatal(err)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{
				map[string]any{"message": map[string]string{"role": "assistant", "content": "saved config works"}},
			},
		})
	}))
	defer llmServer.Close()

	envPath := filepath.Join(tempDir, ".env")
	app := New(config.Config{Name: "Test Go Gateway", EnvFilePath: envPath}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Post(server.URL+"/agent/config/llm", "application/json", bytes.NewBufferString(`{
		"base_url":"`+llmServer.URL+`",
		"model":"ops-model",
		"api_key":"llm-secret"
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("config status = %d", resp.StatusCode)
	}
	var body map[string]json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if _, ok := body["api_key"]; ok {
		t.Fatalf("LLM API key must not be exposed at response root: %#v", body)
	}
	var llmStatus map[string]json.RawMessage
	if err := json.Unmarshal(body["llm"], &llmStatus); err != nil {
		t.Fatal(err)
	}
	if _, ok := llmStatus["api_key"]; ok {
		t.Fatalf("LLM API key must not be exposed in status: %#v", llmStatus)
	}
	var ready bool
	if err := json.Unmarshal(llmStatus["ready"], &ready); err != nil {
		t.Fatal(err)
	}
	if !ready {
		t.Fatalf("expected ready LLM config: %#v", llmStatus)
	}
	envContent, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(envContent, []byte("RESEARCHOPS_LLM_API_KEY='llm-secret'")) {
		t.Fatalf("env file was not updated with LLM config: %s", string(envContent))
	}
	if app.LLM.BaseURL != llmServer.URL || app.LLM.Model != "ops-model" || app.LLM.APIKey != "llm-secret" {
		t.Fatalf("runtime LLM client was not updated: %#v", app.LLM)
	}
	chatResp, err := http.Post(server.URL+"/llm/chat", "application/json", bytes.NewBufferString(`{"prompt":"verify saved config"}`))
	if err != nil {
		t.Fatal(err)
	}
	if chatResp.StatusCode != http.StatusOK {
		t.Fatalf("llm chat status = %d", chatResp.StatusCode)
	}
	var chatBody struct {
		Message string `json:"message"`
	}
	if err := json.NewDecoder(chatResp.Body).Decode(&chatBody); err != nil {
		t.Fatal(err)
	}
	if chatBody.Message != "saved config works" || llmRequest.Model != "ops-model" {
		t.Fatalf("saved LLM config was not usable by chat: response=%#v request=%#v", chatBody, llmRequest)
	}
}

func TestLLMConfigEndpointCanUseOpenAIResponses(t *testing.T) {
	ctx := context.Background()
	tempDir := t.TempDir()
	st, err := store.Open(ctx, filepath.Join(tempDir, "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	var requestPath string
	llmServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestPath = r.URL.Path
		if r.Header.Get("Authorization") != "Bearer responses-secret" {
			t.Fatalf("LLM request did not use saved API key")
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"output_text": "responses config works"})
	}))
	defer llmServer.Close()

	app := New(config.Config{Name: "Test Go Gateway"}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Post(server.URL+"/agent/config/llm", "application/json", bytes.NewBufferString(`{
		"provider":"openai-responses",
		"base_url":"`+llmServer.URL+`",
		"model":"responses-model",
		"api_key":"responses-secret"
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("config status = %d", resp.StatusCode)
	}
	if app.LLM.Provider != "openai-responses" {
		t.Fatalf("runtime LLM client provider was not updated: %#v", app.LLM)
	}
	chatResp, err := http.Post(server.URL+"/llm/chat", "application/json", bytes.NewBufferString(`{"prompt":"verify responses config"}`))
	if err != nil {
		t.Fatal(err)
	}
	if chatResp.StatusCode != http.StatusOK {
		t.Fatalf("llm chat status = %d", chatResp.StatusCode)
	}
	var chatBody struct {
		Message string `json:"message"`
	}
	if err := json.NewDecoder(chatResp.Body).Decode(&chatBody); err != nil {
		t.Fatal(err)
	}
	if chatBody.Message != "responses config works" || requestPath != "/responses" {
		t.Fatalf("saved responses config was not usable by chat: response=%#v path=%s", chatBody, requestPath)
	}
}

func TestLLMConfigEndpointCanEnableLocalCodex(t *testing.T) {
	ctx := context.Background()
	tempDir := t.TempDir()
	st, err := store.Open(ctx, filepath.Join(tempDir, "gateway.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	codexScript := filepath.Join(tempDir, "fake-codex")
	if err := os.WriteFile(codexScript, []byte(`#!/usr/bin/env sh
out=""
while [ "$#" -gt 0 ]; do
  if [ "$1" = "--output-last-message" ]; then
    shift
    out="$1"
  fi
  shift
done
printf 'local codex config works' > "$out"
`), 0o755); err != nil {
		t.Fatal(err)
	}

	envPath := filepath.Join(tempDir, ".env")
	app := New(config.Config{Name: "Test Go Gateway", EnvFilePath: envPath}, st)
	server := httptest.NewServer(app.Handler())
	defer server.Close()

	resp, err := http.Post(server.URL+"/agent/config/llm", "application/json", bytes.NewBufferString(`{
		"provider":"local-codex",
		"model":"",
		"codex_command":"`+codexScript+`",
		"codex_workdir":"`+tempDir+`"
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("config status = %d", resp.StatusCode)
	}
	var body struct {
		Config struct {
			Provider     string `json:"provider"`
			CodexCommand string `json:"codex_command"`
		} `json:"config"`
		LLM struct {
			Provider       string `json:"provider"`
			CodexAvailable bool   `json:"codex_available"`
			Ready          bool   `json:"ready"`
		} `json:"llm"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Config.Provider != "local-codex" || body.LLM.Provider != "local-codex" || !body.LLM.CodexAvailable || !body.LLM.Ready {
		t.Fatalf("unexpected local Codex config response: %#v", body)
	}
	if app.LLM.Provider != "local-codex" || app.LLM.CodexCommand != codexScript || app.LLM.CodexWorkdir != tempDir {
		t.Fatalf("runtime LLM client was not updated for local Codex: %#v", app.LLM)
	}
	envContent, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(envContent, []byte("RESEARCHOPS_LLM_PROVIDER='local-codex'")) || !bytes.Contains(envContent, []byte("RESEARCHOPS_LLM_CODEX_COMMAND='"+codexScript+"'")) {
		t.Fatalf("env file was not updated with local Codex config: %s", string(envContent))
	}
	chatResp, err := http.Post(server.URL+"/llm/chat", "application/json", bytes.NewBufferString(`{"prompt":"verify local codex config"}`))
	if err != nil {
		t.Fatal(err)
	}
	if chatResp.StatusCode != http.StatusOK {
		t.Fatalf("llm chat status = %d", chatResp.StatusCode)
	}
	var chatBody struct {
		Message string `json:"message"`
	}
	if err := json.NewDecoder(chatResp.Body).Decode(&chatBody); err != nil {
		t.Fatal(err)
	}
	if chatBody.Message != "local codex config works" {
		t.Fatalf("unexpected local Codex chat response: %#v", chatBody)
	}
}
