package llm

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckConfigMissingKey(t *testing.T) {
	status := CheckConfig("https://api.openai.com/v1", "", "gpt-4o-mini")
	if !status.BaseURLConfigured || status.BaseURLHost != "api.openai.com" {
		t.Fatalf("unexpected base url status: %#v", status)
	}
	if status.APIKeyConfigured {
		t.Fatalf("api key should not be configured: %#v", status)
	}
	if status.Ready {
		t.Fatalf("missing api key should not be ready: %#v", status)
	}
}

func TestCheckConfigReadyWithoutExposingKey(t *testing.T) {
	status := CheckConfig("https://code.aniian.com", "secret-key", "gpt-5.5")
	if !status.Ready || !status.APIKeyConfigured || !status.ModelConfigured {
		t.Fatalf("unexpected ready status: %#v", status)
	}
	if status.BaseURLHost != "code.aniian.com" {
		t.Fatalf("unexpected base url host: %#v", status)
	}
	if status.Model != "gpt-5.5" {
		t.Fatalf("unexpected model: %#v", status)
	}
}

func TestCheckConfigInvalidBaseURL(t *testing.T) {
	status := CheckConfig("not a url", "secret-key", "gpt-5.5")
	if status.BaseURLHost != "invalid" {
		t.Fatalf("unexpected base url host: %#v", status)
	}
}

func TestCheckConfigWithOpenAIResponsesProvider(t *testing.T) {
	status := CheckConfigWithProvider("responses", "https://api.openai.com/v1", "secret-key", "gpt-5.5", "missing-codex-command")
	if !status.Ready || status.Provider != ProviderOpenAIResponses {
		t.Fatalf("unexpected responses status: %#v", status)
	}
}

func TestCheckConfigWithLocalCodexProvider(t *testing.T) {
	script := filepath.Join(t.TempDir(), "codex")
	if err := os.WriteFile(script, []byte("#!/usr/bin/env sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	status := CheckConfigWithProvider("local-codex", "https://api.example.com/v1", "stale-secret", "gpt-5.5", script)
	if !status.Ready || !status.CodexAvailable || status.Provider != ProviderLocalCodex {
		t.Fatalf("unexpected local codex status: %#v", status)
	}
	if status.APIKeyConfigured {
		t.Fatalf("local codex should not require API key: %#v", status)
	}
	if status.BaseURLConfigured || status.BaseURLHost != "missing" {
		t.Fatalf("local codex should not require a base URL: %#v", status)
	}
	if !status.ModelConfigured || status.Model != "gpt-5.5" {
		t.Fatalf("local codex model override should still be visible: %#v", status)
	}
}

func TestCheckConfigWithMissingLocalCodexProvider(t *testing.T) {
	status := CheckConfigWithProvider("local-codex", "", "", "", "missing-codex-command")
	if status.Ready || status.CodexAvailable {
		t.Fatalf("missing local codex command should not be ready: %#v", status)
	}
}
