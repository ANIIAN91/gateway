package server

import (
	"context"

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
	Telegram TelegramStatus     `json:"telegram"`
}

type StatusConfig struct {
	Name              string `json:"name"`
	Timezone          string `json:"timezone"`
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

func (a *App) Status(ctx context.Context, opts StatusOptions) (StatusPayload, error) {
	taskCounts, err := a.Store.CountTasksByStatus(ctx)
	if err != nil {
		return StatusPayload{}, err
	}
	queueSummary, err := a.Queue.Summary(ctx)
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
				Enabled:         a.Config.QueueWorkerEnabled,
				IntervalSeconds: a.Config.QueueWorkerIntervalSeconds,
				BatchSize:       a.Config.QueueWorkerBatchSize,
			},
		},
		Telegram: TelegramStatus{
			BotTokenConfigured: a.Config.TelegramToken != "",
			ChatIDConfigured:   a.Config.TelegramChatID != "",
		},
	}
	if opts.IncludeHealth {
		health := a.Store.Health(ctx)
		payload.Health = &health
	}
	if opts.IncludeConfig {
		payload.Config = &StatusConfig{
			Name:              a.Config.Name,
			Timezone:          a.Config.Timezone,
			LLMModel:          a.Config.LLMModel,
			PythonExecutorURL: a.Config.PythonExecutorURL,
		}
	}
	return payload, nil
}
