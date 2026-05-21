package config

import (
	"os"
	"strconv"
)

type Config struct {
	Name                       string
	DBPath                     string
	Addr                       string
	Timezone                   string
	SchedulerEnabled           bool
	QueueWorkerEnabled         bool
	QueueWorkerIntervalSeconds int
	QueueWorkerBatchSize       int
	TelegramToken              string
	TelegramChatID             string
	LLMProvider                string
	LLMBaseURL                 string
	LLMAPIKey                  string
	LLMModel                   string
	LLMCodexCommand            string
	LLMCodexWorkdir            string
	PythonExecutorURL          string
	S3Endpoint                 string
	S3Bucket                   string
	S3Region                   string
	S3Prefix                   string
	S3AccessKeyID              string
	S3SecretAccessKey          string
	SSHAuthSock                string
	BWSession                  string
	EnvFilePath                string
	AgentProfileDir            string
}

func FromEnv() Config {
	return Config{
		Name:                       env("RESEARCHOPS_NAME", "ResearchOps Go Gateway"),
		DBPath:                     env("RESEARCHOPS_DB_PATH", "../data/gateway.sqlite"),
		Addr:                       env("RESEARCHOPS_GO_ADDR", "127.0.0.1:18789"),
		Timezone:                   env("RESEARCHOPS_TIMEZONE", "Asia/Shanghai"),
		SchedulerEnabled:           envBool("RESEARCHOPS_SCHEDULER_ENABLED", true),
		QueueWorkerEnabled:         envBool("RESEARCHOPS_QUEUE_WORKER_ENABLED", false),
		QueueWorkerIntervalSeconds: envInt("RESEARCHOPS_QUEUE_WORKER_INTERVAL_SECONDS", 60),
		QueueWorkerBatchSize:       envInt("RESEARCHOPS_QUEUE_WORKER_BATCH_SIZE", 5),
		TelegramToken:              env("RESEARCHOPS_TELEGRAM_TOKEN", ""),
		TelegramChatID:             env("RESEARCHOPS_TELEGRAM_CHAT_ID", ""),
		LLMProvider:                env("RESEARCHOPS_LLM_PROVIDER", "openai-compatible"),
		LLMBaseURL:                 env("RESEARCHOPS_LLM_BASE_URL", env("OPENAI_BASE_URL", "https://code.aniian.com")),
		LLMAPIKey:                  env("RESEARCHOPS_LLM_API_KEY", env("OPENAI_API_KEY", "")),
		LLMModel:                   env("RESEARCHOPS_LLM_MODEL", env("OPENAI_MODEL", "gpt-5.5")),
		LLMCodexCommand:            env("RESEARCHOPS_LLM_CODEX_COMMAND", env("CODEX_COMMAND", "codex")),
		LLMCodexWorkdir:            env("RESEARCHOPS_LLM_CODEX_WORKDIR", ".."),
		PythonExecutorURL:          env("RESEARCHOPS_PYTHON_EXECUTOR_URL", "http://127.0.0.1:8000"),
		S3Endpoint:                 env("RESEARCHOPS_S3_ENDPOINT", env("AWS_ENDPOINT_URL", "")),
		S3Bucket:                   env("RESEARCHOPS_S3_BUCKET", ""),
		S3Region:                   env("RESEARCHOPS_S3_REGION", env("AWS_REGION", "")),
		S3Prefix:                   env("RESEARCHOPS_S3_PREFIX", ""),
		S3AccessKeyID:              env("RESEARCHOPS_S3_ACCESS_KEY_ID", env("AWS_ACCESS_KEY_ID", "")),
		S3SecretAccessKey:          env("RESEARCHOPS_S3_SECRET_ACCESS_KEY", env("AWS_SECRET_ACCESS_KEY", "")),
		SSHAuthSock:                env("RESEARCHOPS_SSH_AUTH_SOCK", env("SSH_AUTH_SOCK", "")),
		BWSession:                  env("RESEARCHOPS_BW_SESSION", env("BW_SESSION", "")),
		EnvFilePath:                env("RESEARCHOPS_ENV_FILE", ""),
		AgentProfileDir:            env("RESEARCHOPS_AGENT_PROFILE_DIR", "../agents"),
	}
}

func env(name string, fallback string) string {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	return value
}

func envBool(name string, fallback bool) bool {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envInt(name string, fallback int) int {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
