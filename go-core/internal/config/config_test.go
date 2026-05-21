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

func TestFromEnvLoadsLocalCodexLLMVariables(t *testing.T) {
	t.Setenv("RESEARCHOPS_LLM_PROVIDER", "local-codex")
	t.Setenv("RESEARCHOPS_LLM_CODEX_COMMAND", "/usr/local/bin/codex")
	t.Setenv("RESEARCHOPS_LLM_CODEX_WORKDIR", "/tmp/project")

	cfg := FromEnv()
	if cfg.LLMProvider != "local-codex" {
		t.Fatalf("unexpected LLM provider: %q", cfg.LLMProvider)
	}
	if cfg.LLMCodexCommand != "/usr/local/bin/codex" || cfg.LLMCodexWorkdir != "/tmp/project" {
		t.Fatalf("unexpected Codex config: %#v", cfg)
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

func TestFromEnvLoadsBitwardenSSHVariables(t *testing.T) {
	t.Setenv("SSH_AUTH_SOCK", "/tmp/ssh-agent.sock")
	t.Setenv("BW_SESSION", "session-token")

	cfg := FromEnv()
	if cfg.SSHAuthSock != "/tmp/ssh-agent.sock" {
		t.Fatalf("unexpected SSH_AUTH_SOCK: %q", cfg.SSHAuthSock)
	}
	if cfg.BWSession != "session-token" {
		t.Fatalf("unexpected BW_SESSION loading")
	}
}

func TestFromEnvPrefersResearchOpsBitwardenSSHVariables(t *testing.T) {
	t.Setenv("SSH_AUTH_SOCK", "/tmp/ssh-agent.sock")
	t.Setenv("BW_SESSION", "session-token")
	t.Setenv("RESEARCHOPS_SSH_AUTH_SOCK", "/tmp/researchops-agent.sock")
	t.Setenv("RESEARCHOPS_BW_SESSION", "researchops-session")

	cfg := FromEnv()
	if cfg.SSHAuthSock != "/tmp/researchops-agent.sock" {
		t.Fatalf("unexpected ResearchOps SSH_AUTH_SOCK override: %q", cfg.SSHAuthSock)
	}
	if cfg.BWSession != "researchops-session" {
		t.Fatalf("unexpected ResearchOps BW_SESSION override")
	}
}

func TestFromEnvLoadsLocalEnvFilePath(t *testing.T) {
	t.Setenv("RESEARCHOPS_ENV_FILE", "/tmp/researchops.env")

	cfg := FromEnv()
	if cfg.EnvFilePath != "/tmp/researchops.env" {
		t.Fatalf("unexpected env file path: %q", cfg.EnvFilePath)
	}
}

func TestFromEnvLoadsAgentProfileDir(t *testing.T) {
	t.Setenv("RESEARCHOPS_AGENT_PROFILE_DIR", "")
	cfg := FromEnv()
	if cfg.AgentProfileDir != "../agents" {
		t.Fatalf("unexpected default Agent profile dir: %q", cfg.AgentProfileDir)
	}

	t.Setenv("RESEARCHOPS_AGENT_PROFILE_DIR", "/tmp/researchops-agents")
	cfg = FromEnv()
	if cfg.AgentProfileDir != "/tmp/researchops-agents" {
		t.Fatalf("unexpected Agent profile dir override: %q", cfg.AgentProfileDir)
	}
}
