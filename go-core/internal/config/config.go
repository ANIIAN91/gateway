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
	LLMBaseURL                 string
	LLMAPIKey                  string
	LLMModel                   string
	PythonExecutorURL          string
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
		LLMBaseURL:                 env("RESEARCHOPS_LLM_BASE_URL", env("OPENAI_BASE_URL", "https://api.openai.com/v1")),
		LLMAPIKey:                  env("RESEARCHOPS_LLM_API_KEY", env("OPENAI_API_KEY", "")),
		LLMModel:                   env("RESEARCHOPS_LLM_MODEL", env("OPENAI_MODEL", "gpt-4o-mini")),
		PythonExecutorURL:          env("RESEARCHOPS_PYTHON_EXECUTOR_URL", "http://127.0.0.1:8000"),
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
