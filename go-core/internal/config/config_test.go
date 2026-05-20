package config

import "testing"

func TestFromEnvUsesProjectLLMDefaults(t *testing.T) {
	t.Setenv("RESEARCHOPS_LLM_BASE_URL", "")
	t.Setenv("OPENAI_BASE_URL", "")
	t.Setenv("RESEARCHOPS_LLM_MODEL", "")
	t.Setenv("OPENAI_MODEL", "")

	cfg := FromEnv()
	if cfg.LLMBaseURL != "https://code.aniian.com" {
		t.Fatalf("unexpected default LLM base URL: %q", cfg.LLMBaseURL)
	}
	if cfg.LLMModel != "gpt-5.5" {
		t.Fatalf("unexpected default LLM model: %q", cfg.LLMModel)
	}
}

func TestFromEnvAcceptsOpenAICompatibilityVariables(t *testing.T) {
	t.Setenv("RESEARCHOPS_LLM_BASE_URL", "")
	t.Setenv("RESEARCHOPS_LLM_MODEL", "")
	t.Setenv("OPENAI_BASE_URL", "https://example.test")
	t.Setenv("OPENAI_MODEL", "compat-model")
	t.Setenv("OPENAI_API_KEY", "compat-key")

	cfg := FromEnv()
	if cfg.LLMBaseURL != "https://example.test" {
		t.Fatalf("unexpected compatibility base URL: %q", cfg.LLMBaseURL)
	}
	if cfg.LLMModel != "compat-model" {
		t.Fatalf("unexpected compatibility model: %q", cfg.LLMModel)
	}
	if cfg.LLMAPIKey != "compat-key" {
		t.Fatalf("unexpected compatibility API key")
	}
}
