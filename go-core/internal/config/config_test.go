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

func TestFromEnvLoadsS3BackupVariables(t *testing.T) {
	t.Setenv("RESEARCHOPS_S3_ENDPOINT", "https://s3.example.test")
	t.Setenv("RESEARCHOPS_S3_BUCKET", "researchops")
	t.Setenv("RESEARCHOPS_S3_REGION", "us-test-1")
	t.Setenv("RESEARCHOPS_S3_PREFIX", "daily/")
	t.Setenv("RESEARCHOPS_S3_ACCESS_KEY_ID", "access-key-id")
	t.Setenv("RESEARCHOPS_S3_SECRET_ACCESS_KEY", "secret-access-key")

	cfg := FromEnv()
	if cfg.S3Endpoint != "https://s3.example.test" || cfg.S3Bucket != "researchops" {
		t.Fatalf("unexpected S3 target: %#v", cfg)
	}
	if cfg.S3AccessKeyID != "access-key-id" || cfg.S3SecretAccessKey != "secret-access-key" {
		t.Fatalf("unexpected S3 credential loading")
	}
}

func TestFromEnvLoadsLocalEnvFilePath(t *testing.T) {
	t.Setenv("RESEARCHOPS_ENV_FILE", "/tmp/researchops.env")

	cfg := FromEnv()
	if cfg.EnvFilePath != "/tmp/researchops.env" {
		t.Fatalf("unexpected env file path: %q", cfg.EnvFilePath)
	}
}
