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
	Provider     *string `json:"provider"`
	BaseURL      *string `json:"base_url"`
	APIKey       *string `json:"api_key"`
	Model        *string `json:"model"`
	CodexCommand *string `json:"codex_command"`
	CodexWorkdir *string `json:"codex_workdir"`
}

type LLMConfigView struct {
	Provider     string `json:"provider"`
	BaseURL      string `json:"base_url"`
	Model        string `json:"model"`
	CodexCommand string `json:"codex_command"`
	CodexWorkdir string `json:"codex_workdir"`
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
		response, err := a.UpdateLLMConfig(req)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, response)
	default:
		methodNotAllowed(w)
	}
}

func (a *App) LLMConfig() LLMConfigResponse {
	return a.llmConfigResponse(a.configSnapshot(), false)
}

func (a *App) UpdateLLMConfig(req LLMConfigRequest) (LLMConfigResponse, error) {
	cfg := a.updateConfig(func(cfg *config.Config) {
		applyString(req.Provider, &cfg.LLMProvider)
		applyString(req.BaseURL, &cfg.LLMBaseURL)
		applyString(req.APIKey, &cfg.LLMAPIKey)
		applyString(req.Model, &cfg.LLMModel)
		applyString(req.CodexCommand, &cfg.LLMCodexCommand)
		applyString(req.CodexWorkdir, &cfg.LLMCodexWorkdir)
	})
	a.updateLLMClient(cfg)

	envUpdated := false
	if strings.TrimSpace(cfg.EnvFilePath) != "" {
		if err := config.WriteEnvValues(cfg.EnvFilePath, llmEnvValues(cfg)); err != nil {
			return LLMConfigResponse{}, err
		}
		envUpdated = true
	}
	return a.llmConfigResponse(cfg, envUpdated), nil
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

func (a *App) ReloadLLMConfigFromEnvFile() (config.Config, error) {
	current := a.configSnapshot()
	path := strings.TrimSpace(current.EnvFilePath)
	if path == "" {
		return current, errors.New("RESEARCHOPS_ENV_FILE is not configured for this process")
	}
	values, err := config.ReadEnvValues(path)
	if err != nil {
		return current, err
	}
	cfg := a.updateConfig(func(cfg *config.Config) {
		cfg.LLMProvider = firstEnvValue(values, cfg.LLMProvider, "RESEARCHOPS_LLM_PROVIDER")
		cfg.LLMBaseURL = firstEnvValue(values, cfg.LLMBaseURL, "RESEARCHOPS_LLM_BASE_URL", "OPENAI_BASE_URL")
		cfg.LLMAPIKey = firstEnvValue(values, cfg.LLMAPIKey, "RESEARCHOPS_LLM_API_KEY", "OPENAI_API_KEY")
		cfg.LLMModel = firstEnvValue(values, cfg.LLMModel, "RESEARCHOPS_LLM_MODEL", "OPENAI_MODEL")
		cfg.LLMCodexCommand = firstEnvValue(values, cfg.LLMCodexCommand, "RESEARCHOPS_LLM_CODEX_COMMAND", "CODEX_COMMAND")
		cfg.LLMCodexWorkdir = firstEnvValue(values, cfg.LLMCodexWorkdir, "RESEARCHOPS_LLM_CODEX_WORKDIR")
	})
	a.updateLLMClient(cfg)
	return cfg, nil
}

func (a *App) llmConfigResponse(cfg config.Config, envUpdated bool) LLMConfigResponse {
	return LLMConfigResponse{
		Config: LLMConfigView{
			Provider:     llm.NormalizeProvider(cfg.LLMProvider),
			BaseURL:      cfg.LLMBaseURL,
			Model:        cfg.LLMModel,
			CodexCommand: cfg.LLMCodexCommand,
			CodexWorkdir: cfg.LLMCodexWorkdir,
		},
		LLM:               llm.CheckConfigWithProvider(cfg.LLMProvider, cfg.LLMBaseURL, cfg.LLMAPIKey, cfg.LLMModel, cfg.LLMCodexCommand),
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
		Provider:     cfg.LLMProvider,
		BaseURL:      cfg.LLMBaseURL,
		APIKey:       cfg.LLMAPIKey,
		Model:        cfg.LLMModel,
		CodexCommand: cfg.LLMCodexCommand,
		CodexWorkdir: cfg.LLMCodexWorkdir,
	}
}

func llmEnvValues(cfg config.Config) map[string]string {
	return map[string]string{
		"RESEARCHOPS_LLM_API_KEY":       cfg.LLMAPIKey,
		"RESEARCHOPS_LLM_BASE_URL":      cfg.LLMBaseURL,
		"RESEARCHOPS_LLM_CODEX_COMMAND": cfg.LLMCodexCommand,
		"RESEARCHOPS_LLM_CODEX_WORKDIR": cfg.LLMCodexWorkdir,
		"RESEARCHOPS_LLM_MODEL":         cfg.LLMModel,
		"RESEARCHOPS_LLM_PROVIDER":      llm.NormalizeProvider(cfg.LLMProvider),
	}
}

func firstEnvValue(values map[string]string, fallback string, keys ...string) string {
	for _, key := range keys {
		if value, ok := values[key]; ok {
			return value
		}
	}
	return fallback
}

func telegramEnvValues(cfg config.Config) map[string]string {
	return map[string]string{
		"RESEARCHOPS_TELEGRAM_CHAT_ID": cfg.TelegramChatID,
		"RESEARCHOPS_TELEGRAM_TOKEN":   cfg.TelegramToken,
	}
}
