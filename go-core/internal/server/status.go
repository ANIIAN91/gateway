package server

import (
	"context"

	"researchops-gateway-go/internal/backup"
	"researchops-gateway-go/internal/llm"
	"researchops-gateway-go/internal/ops"
	"researchops-gateway-go/internal/store"
)

type StatusOptions struct {
	IncludeConfig bool
	IncludeHealth bool
}

type StatusPayload struct {
	OK       bool               `json:"ok"`
	Health   *store.Health      `json:"health,omitempty"`
	Config   *StatusConfig      `json:"config,omitempty"`
	Tasks    store.StatusCounts `json:"tasks"`
	Queue    QueueStatus        `json:"queue"`
	LLM      llm.ConfigStatus   `json:"llm"`
	Memory   store.MemoryStats  `json:"memory"`
	Telegram TelegramStatus     `json:"telegram"`
	Backup   BackupStatus       `json:"backup"`
	Ops      OpsStatus          `json:"ops"`
}

type StatusConfig struct {
	Name              string `json:"name"`
	Timezone          string `json:"timezone"`
	LLMProvider       string `json:"llm_provider"`
	LLMModel          string `json:"llm_model"`
	PythonExecutorURL string `json:"python_executor_url"`
}

type QueueStatus struct {
	Total    int               `json:"total"`
	ByStatus map[string]int    `json:"by_status"`
	Worker   QueueWorkerStatus `json:"worker"`
}

type QueueWorkerStatus struct {
	Enabled         bool `json:"enabled"`
	IntervalSeconds int  `json:"interval_seconds"`
	BatchSize       int  `json:"batch_size"`
}

type TelegramStatus struct {
	BotTokenConfigured bool `json:"bot_token_configured"`
	ChatIDConfigured   bool `json:"chat_id_configured"`
}

type BackupStatus struct {
	S3 backup.S3ConfigStatus `json:"s3"`
}

type OpsStatus struct {
	Bitwarden ops.BitwardenSSHStatus `json:"bitwarden"`
}

func (a *App) Status(ctx context.Context, opts StatusOptions) (StatusPayload, error) {
	cfg := a.configSnapshot()
	taskCounts, err := a.Store.CountTasksByStatus(ctx)
	if err != nil {
		return StatusPayload{}, err
	}
	queueSummary, err := a.Queue.Summary(ctx)
	if err != nil {
		return StatusPayload{}, err
	}
	memoryStats, err := a.Store.MemoryStats(ctx)
	if err != nil {
		return StatusPayload{}, err
	}
	payload := StatusPayload{
		OK:    true,
		Tasks: taskCounts,
		Queue: QueueStatus{
			Total:    queueSummary.Total,
			ByStatus: queueSummary.ByStatus,
			Worker: QueueWorkerStatus{
				Enabled:         cfg.QueueWorkerEnabled,
				IntervalSeconds: cfg.QueueWorkerIntervalSeconds,
				BatchSize:       cfg.QueueWorkerBatchSize,
			},
		},
		Memory: memoryStats,
		Telegram: TelegramStatus{
			BotTokenConfigured: cfg.TelegramToken != "",
			ChatIDConfigured:   cfg.TelegramChatID != "",
		},
		LLM: llm.CheckConfigWithProvider(cfg.LLMProvider, cfg.LLMBaseURL, cfg.LLMAPIKey, cfg.LLMModel, cfg.LLMCodexCommand),
		Backup: BackupStatus{
			S3: backup.CheckS3Config(
				cfg.S3Endpoint,
				cfg.S3Bucket,
				cfg.S3Region,
				cfg.S3Prefix,
				cfg.S3AccessKeyID,
				cfg.S3SecretAccessKey,
			),
		},
		Ops: OpsStatus{
			Bitwarden: ops.CheckBitwardenSSHConfig(cfg.SSHAuthSock, cfg.BWSession),
		},
	}
	if opts.IncludeHealth {
		health := a.Store.Health(ctx)
		payload.Health = &health
	}
	if opts.IncludeConfig {
		payload.Config = &StatusConfig{
			Name:              cfg.Name,
			Timezone:          cfg.Timezone,
			LLMProvider:       llm.NormalizeProvider(cfg.LLMProvider),
			LLMModel:          cfg.LLMModel,
			PythonExecutorURL: cfg.PythonExecutorURL,
		}
	}
	return payload, nil
}
