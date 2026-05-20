package server

import (
	"errors"
	"net/http"
	"strings"

	"researchops-gateway-go/internal/config"
	"researchops-gateway-go/internal/llm"
	"researchops-gateway-go/internal/telegram"
)

type LLMConfigRequest struct {
	BaseURL *string `json:"base_url"`
	APIKey  *string `json:"api_key"`
	Model   *string `json:"model"`
}

type LLMConfigView struct {
	BaseURL string `json:"base_url"`
	Model   string `json:"model"`
}

type LLMConfigResponse struct {
	Config            LLMConfigView    `json:"config"`
	LLM               llm.ConfigStatus `json:"llm"`
	EnvFileConfigured bool             `json:"env_file_configured"`
	EnvFileUpdated    bool             `json:"env_file_updated"`
}

type TelegramConfigRequest struct {
	BotToken *string `json:"bot_token"`
	ChatID   *string `json:"chat_id"`
}

type TelegramConfigResponse struct {
	Telegram          telegram.ConfigStatus `json:"telegram"`
	EnvFileConfigured bool                  `json:"env_file_configured"`
	EnvFileUpdated    bool                  `json:"env_file_updated"`
}

func (a *App) llmConfigRoot(w http.ResponseWriter, r *http.Request) {
	if !localOriginAllowed(r.Header.Get("Origin")) {
		writeError(w, http.StatusForbidden, errors.New("config writes are limited to the local console origin"))
		return
	}
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, a.llmConfigResponse(a.configSnapshot(), false))
	case http.MethodPost:
		var req LLMConfigRequest
		if err := readJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		cfg := a.updateConfig(func(cfg *config.Config) {
			applyString(req.BaseURL, &cfg.LLMBaseURL)
			applyString(req.APIKey, &cfg.LLMAPIKey)
			applyString(req.Model, &cfg.LLMModel)
		})
		a.updateLLMClient(cfg)

		envUpdated := false
		if strings.TrimSpace(cfg.EnvFilePath) != "" {
			if err := config.WriteEnvValues(cfg.EnvFilePath, llmEnvValues(cfg)); err != nil {
				writeError(w, http.StatusInternalServerError, err)
				return
			}
			envUpdated = true
		}
		writeJSON(w, http.StatusOK, a.llmConfigResponse(cfg, envUpdated))
	default:
		methodNotAllowed(w)
	}
}

func (a *App) telegramConfigRoot(w http.ResponseWriter, r *http.Request) {
	if !localOriginAllowed(r.Header.Get("Origin")) {
		writeError(w, http.StatusForbidden, errors.New("config writes are limited to the local console origin"))
		return
	}
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, a.telegramConfigResponse(a.configSnapshot(), false))
	case http.MethodPost:
		var req TelegramConfigRequest
		if err := readJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		cfg := a.updateConfig(func(cfg *config.Config) {
			applyString(req.BotToken, &cfg.TelegramToken)
			applyString(req.ChatID, &cfg.TelegramChatID)
		})

		envUpdated := false
		if strings.TrimSpace(cfg.EnvFilePath) != "" {
			if err := config.WriteEnvValues(cfg.EnvFilePath, telegramEnvValues(cfg)); err != nil {
				writeError(w, http.StatusInternalServerError, err)
				return
			}
			envUpdated = true
		}
		writeJSON(w, http.StatusOK, a.telegramConfigResponse(cfg, envUpdated))
	default:
		methodNotAllowed(w)
	}
}

func (a *App) llmConfigResponse(cfg config.Config, envUpdated bool) LLMConfigResponse {
	return LLMConfigResponse{
		Config: LLMConfigView{
			BaseURL: cfg.LLMBaseURL,
			Model:   cfg.LLMModel,
		},
		LLM:               llm.CheckConfig(cfg.LLMBaseURL, cfg.LLMAPIKey, cfg.LLMModel),
		EnvFileConfigured: strings.TrimSpace(cfg.EnvFilePath) != "",
		EnvFileUpdated:    envUpdated,
	}
}

func (a *App) telegramConfigResponse(cfg config.Config, envUpdated bool) TelegramConfigResponse {
	return TelegramConfigResponse{
		Telegram:          telegram.CheckConfig(cfg.TelegramToken, cfg.TelegramChatID),
		EnvFileConfigured: strings.TrimSpace(cfg.EnvFilePath) != "",
		EnvFileUpdated:    envUpdated,
	}
}

func (a *App) updateLLMClient(cfg config.Config) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.LLM = llm.Client{
		BaseURL: cfg.LLMBaseURL,
		APIKey:  cfg.LLMAPIKey,
		Model:   cfg.LLMModel,
	}
}

func llmEnvValues(cfg config.Config) map[string]string {
	return map[string]string{
		"RESEARCHOPS_LLM_API_KEY":  cfg.LLMAPIKey,
		"RESEARCHOPS_LLM_BASE_URL": cfg.LLMBaseURL,
		"RESEARCHOPS_LLM_MODEL":    cfg.LLMModel,
	}
}

func telegramEnvValues(cfg config.Config) map[string]string {
	return map[string]string{
		"RESEARCHOPS_TELEGRAM_CHAT_ID": cfg.TelegramChatID,
		"RESEARCHOPS_TELEGRAM_TOKEN":   cfg.TelegramToken,
	}
}
