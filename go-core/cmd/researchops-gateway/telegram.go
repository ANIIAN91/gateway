package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"researchops-gateway-go/internal/config"
	"researchops-gateway-go/internal/llm"
	"researchops-gateway-go/internal/server"
	"researchops-gateway-go/internal/telegram"
)

var telegramCommandMenu = []telegram.Command{
	{Command: "help", Description: "Show available commands."},
	{Command: "commands", Description: "List available slash commands."},
	{Command: "status", Description: "Show gateway status."},
	{Command: "llm", Description: "Show or switch LLM chat backend."},
	{Command: "tasks", Description: "List recent tasks."},
	{Command: "today", Description: "List recent tasks."},
	{Command: "task", Description: "Create a task with /task title."},
	{Command: "remember", Description: "Save Telegram-scoped memory."},
	{Command: "memory", Description: "Search Telegram-scoped memory."},
	{Command: "forget", Description: "Delete Telegram-scoped memory by ID."},
	{Command: "restart", Description: "Restart all local services."},
	{Command: "tools", Description: "List available runtime tools."},
}

type telegramRestartHandler func(ctx context.Context) (string, error)

func telegramCommand(ctx context.Context, cfg config.Config, app *server.App, args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("usage: researchops-gateway telegram [check|commands]")
	}
	bot := telegram.Bot{
		Token:    cfg.TelegramToken,
		ChatID:   cfg.TelegramChatID,
		Commands: telegramCommandMenu,
	}
	bot.Handler = telegramReplyHandlerWithRestart(app, func(ctx context.Context) (string, error) {
		return telegramRestartAllServices(ctx, cfg)
	})
	return bot.Run(ctx)
}

func telegramReplyHandler(app *server.App) telegram.Handler {
	return telegramReplyHandlerWithRestart(app, nil)
}

func telegramReplyHandlerWithRestart(app *server.App, restart telegramRestartHandler) telegram.Handler {
	return func(ctx context.Context, text string) (string, error) {
		text = strings.TrimSpace(text)
		switch {
		case text == "/help" || text == "/commands":
			return telegramHelp(), nil
		case text == "/status":
			value, err := status(ctx, app)
			if err != nil {
				return "", err
			}
			return telegramStatusSummary(value), nil
		case text == "/llm":
			return telegramLLMStatus(app), nil
		case strings.HasPrefix(text, "/llm "):
			return telegramSwitchLLM(app, strings.TrimSpace(strings.TrimPrefix(text, "/llm ")))
		case text == "/today" || text == "/tasks":
			tasks, err := app.Tasks.List(ctx, 20)
			if err != nil {
				return "", err
			}
			lines := []string{"Tasks:"}
			for _, task := range tasks {
				lines = append(lines, "- "+task.Title+" ["+task.Status+"]")
			}
			return strings.Join(lines, "\n"), nil
		case text == "/task":
			return "Usage: /task <title>", nil
		case strings.HasPrefix(text, "/task "):
			task, err := app.Tasks.Create(ctx, strings.TrimSpace(strings.TrimPrefix(text, "/task ")), "", "telegram")
			if err != nil {
				return "", err
			}
			return "Added task: " + task.Title, nil
		case text == "/remember":
			return "Usage: /remember <memory>", nil
		case strings.HasPrefix(text, "/remember "):
			return telegramRemember(ctx, app, strings.TrimSpace(strings.TrimPrefix(text, "/remember ")))
		case text == "/memory" || text == "/memories":
			return telegramMemorySearch(ctx, app, "")
		case strings.HasPrefix(text, "/memory "):
			return telegramMemorySearch(ctx, app, strings.TrimSpace(strings.TrimPrefix(text, "/memory ")))
		case strings.HasPrefix(text, "/memories "):
			return telegramMemorySearch(ctx, app, strings.TrimSpace(strings.TrimPrefix(text, "/memories ")))
		case text == "/forget":
			return "Usage: /forget <memory-id>. Use /memory [query] to find IDs.", nil
		case strings.HasPrefix(text, "/forget "):
			return telegramForgetMemory(ctx, app, strings.TrimSpace(strings.TrimPrefix(text, "/forget ")))
		case text == "/restart":
			if restart == nil {
				return "Restart is not available in this process. Start Telegram with make telegram-bot, then send /restart again.", nil
			}
			return restart(ctx)
		case text == "/tools":
			return telegramTools(ctx, app), nil
		case strings.HasPrefix(text, "/"):
			return "Unknown command. Use /help or /commands.", nil
		default:
			content, _, err := app.Chat(ctx, text, nil, true, telegramInterfaceMemoryScope)
			if err != nil {
				return telegramLLMError(err), nil
			}
			return content, nil
		}
	}
}

func telegramRestartAllServices(_ context.Context, cfg config.Config) (string, error) {
	repoRoot, err := localServiceRepoRoot(cfg)
	if err != nil {
		return "", err
	}
	logPath, err := queueAllLocalServicesRestart(repoRoot)
	if err != nil {
		return "Restart failed: " + err.Error(), nil
	}
	return strings.Join([]string{
		"Restart queued for all local services.",
		"- Go core, Python executor, Web frontend, and Telegram bot will restart.",
		"- Telegram may be unavailable for a few seconds while the bot reconnects.",
		fmt.Sprintf("- Restart log: %s", logPath),
	}, "\n"), nil
}

func telegramLLMStatus(app *server.App) string {
	response := app.LLMConfig()
	return strings.Join([]string{
		"LLM backend:",
		fmt.Sprintf("- Provider: %s", telegramLLMProviderLabel(response.Config.Provider)),
		fmt.Sprintf("- Model: %s", emptyAs(response.Config.Model, "Codex default")),
		fmt.Sprintf("- Ready: %s", boolStatus(response.LLM.Ready, "yes", "no")),
		"Switch with /llm chat, /llm responses, or /llm codex.",
	}, "\n")
}

func telegramSwitchLLM(app *server.App, value string) (string, error) {
	provider, ok := telegramLLMProviderFromCommand(value)
	if !ok {
		return "Usage: /llm chat | responses | codex", nil
	}
	response, err := app.UpdateLLMConfig(server.LLMConfigRequest{Provider: stringPointer(provider)})
	if err != nil {
		return "", err
	}
	lines := []string{
		"LLM backend updated.",
		fmt.Sprintf("- Provider: %s", telegramLLMProviderLabel(response.Config.Provider)),
		fmt.Sprintf("- Model: %s", emptyAs(response.Config.Model, "Codex default")),
		fmt.Sprintf("- Ready: %s", boolStatus(response.LLM.Ready, "yes", "no")),
	}
	if !response.LLM.Ready {
		lines = append(lines, telegramLLMNotReadyHint(response))
	}
	if response.EnvFileConfigured && response.EnvFileUpdated {
		lines = append(lines, "- Saved to local .env for the next restart.")
	} else if !response.EnvFileConfigured {
		lines = append(lines, "- Runtime updated for this Telegram bot process only; RESEARCHOPS_ENV_FILE is not configured.")
	}
	return strings.Join(lines, "\n"), nil
}

func telegramLLMProviderFromCommand(value string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "chat", "openai", "openai-chat", "openai-compatible", "chat-completions":
		return llm.ProviderOpenAICompatible, true
	case "responses", "openai-responses", "response":
		return llm.ProviderOpenAIResponses, true
	case "codex", "local-codex", "local":
		return llm.ProviderLocalCodex, true
	default:
		return "", false
	}
}

func telegramLLMProviderLabel(provider string) string {
	switch llm.NormalizeProvider(provider) {
	case llm.ProviderOpenAIResponses:
		return "OpenAI Responses"
	case llm.ProviderLocalCodex:
		return "Local Codex"
	default:
		return "OpenAI Chat"
	}
}

func telegramLLMNotReadyHint(response server.LLMConfigResponse) string {
	switch response.LLM.Provider {
	case llm.ProviderLocalCodex:
		return "- Not ready: Codex CLI is not available."
	default:
		if !response.LLM.APIKeyConfigured {
			return "- Not ready: API key is missing. Save it in LLM Settings first."
		}
		if !response.LLM.BaseURLConfigured {
			return "- Not ready: Base URL is missing. Save it in LLM Settings first."
		}
		if !response.LLM.ModelConfigured {
			return "- Not ready: model is missing. Save it in LLM Settings first."
		}
		return "- Not ready: check LLM Settings."
	}
}

func stringPointer(value string) *string {
	return &value
}

func queueAllLocalServicesRestart(repoRoot string) (string, error) {
	logDir := filepath.Join(repoRoot, "logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return "", err
	}
	logPath := filepath.Join(logDir, "restart-all-services.log")
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return "", err
	}
	cmd := exec.Command("setsid", filepath.Join(repoRoot, "scripts/restart-all-services.sh"))
	cmd.Dir = repoRoot
	cmd.Env = append(os.Environ(), "PYTHON="+pythonForRestart(repoRoot), "RESTART_DELAY_SECONDS=2")
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	if err := cmd.Start(); err != nil {
		_ = logFile.Close()
		return "", err
	}
	if err := cmd.Process.Release(); err != nil {
		_ = logFile.Close()
		return "", err
	}
	_ = logFile.Close()
	return logPath, nil
}

func localServiceRepoRoot(cfg config.Config) (string, error) {
	if strings.TrimSpace(cfg.EnvFilePath) != "" {
		return filepath.Abs(filepath.Dir(cfg.EnvFilePath))
	}
	return filepath.Abs("..")
}

func pythonForRestart(repoRoot string) string {
	if value := strings.TrimSpace(os.Getenv("PYTHON")); value != "" {
		return value
	}
	if _, err := os.Stat(filepath.Join(repoRoot, ".venv/bin/python")); err == nil {
		return ".venv/bin/python"
	}
	return "python"
}

func telegramStatusSummary(value server.StatusPayload) string {
	llmStatus := "LLM needs configuration"
	if value.LLM.Ready {
		llmStatus = "LLM config is present"
	} else if value.LLM.ModelConfigured && value.LLM.BaseURLConfigured && !value.LLM.APIKeyConfigured {
		llmStatus = "LLM needs an API key"
	}
	telegramStatus := "Telegram token missing"
	if value.Telegram.BotTokenConfigured {
		telegramStatus = "Telegram token configured"
	}
	s3Status := "S3 backup needs configuration"
	if value.Backup.S3.Ready {
		s3Status = "S3 backup configured"
	}
	queue := value.Queue.ByStatus
	return strings.Join([]string{
		"Gateway status:",
		fmt.Sprintf("- Core: %s", boolStatus(value.OK, "healthy", "unhealthy")),
		fmt.Sprintf("- %s; model %s", llmStatus, emptyAs(value.LLM.Model, "unknown")),
		fmt.Sprintf("- %s", telegramStatus),
		fmt.Sprintf("- Memory: %d saved memories", value.Memory.Total),
		fmt.Sprintf("- Tasks: %d total", value.Tasks.Total),
		fmt.Sprintf("- Queue: %d pending, %d running, %d failed", queue["pending"], queue["running"], queue["failed"]),
		fmt.Sprintf("- %s", s3Status),
	}, "\n")
}

var llmStatusOnlyError = regexp.MustCompile(`(?i)^llm request failed:\s*(401 Unauthorized|403[^:]*|404[^:]*)\s*$`)

func telegramLLMError(err error) string {
	message := strings.TrimSpace(err.Error())
	lower := strings.ToLower(message)
	switch {
	case strings.Contains(lower, "local codex request failed") && (strings.Contains(lower, "401") || strings.Contains(lower, "unauthorized")):
		return "LLM chat is not ready: Local Codex rejected its configured credentials. Run codex login or fix the Codex provider config, then send /restart."
	case llmStatusOnlyError.MatchString(message) && strings.Contains(lower, "401"):
		return "LLM chat is not ready: LLM provider rejected the API key. Save a valid API key in LLM Settings, then send /restart."
	case llmStatusOnlyError.MatchString(message) && strings.Contains(lower, "403"):
		return "LLM chat is not ready: LLM provider refused this request. Check API key permissions and the selected model, then send /restart."
	case llmStatusOnlyError.MatchString(message) && strings.Contains(lower, "404"):
		return "LLM chat is not ready: LLM provider did not find the selected model or endpoint. Check Base URL and Model, then send /restart."
	default:
		return "LLM chat is not ready: " + message
	}
}

func boolStatus(ok bool, yes string, no string) string {
	if ok {
		return yes
	}
	return no
}

func emptyAs(value string, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func telegramHelp() string {
	lines := []string{"Available commands:"}
	for _, command := range telegramCommandMenu {
		lines = append(lines, fmt.Sprintf("/%s - %s", command.Command, command.Description))
	}
	lines = append(lines, "Plain text starts an LLM chat with Telegram Interface Agent memory.")
	return strings.Join(lines, "\n")
}

func telegramTools(ctx context.Context, app *server.App) string {
	toolCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	capabilities, err := app.Executor.Capabilities(toolCtx)
	if err != nil {
		return "Runtime tools are not ready: " + err.Error()
	}
	if len(capabilities.Capabilities) == 0 {
		return "Runtime tools: none"
	}
	lines := []string{"Runtime tools:"}
	for _, capability := range capabilities.Capabilities {
		description := strings.TrimSpace(capability.Description)
		if description == "" {
			description = "available"
		}
		lines = append(lines, "- "+capability.JobType+": "+description)
	}
	return strings.Join(lines, "\n")
}
