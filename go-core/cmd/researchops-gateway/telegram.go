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
	"researchops-gateway-go/internal/server"
	"researchops-gateway-go/internal/telegram"
)

var telegramCommandMenu = []telegram.Command{
	{Command: "help", Description: "Show available commands."},
	{Command: "commands", Description: "List available slash commands."},
	{Command: "status", Description: "Show gateway status."},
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
		return telegramRestartAllServices(ctx, cfg, app, bot)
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

func telegramRestartAllServices(ctx context.Context, cfg config.Config, app *server.App, bot telegram.Bot) (string, error) {
	output, restartErr := restartManagedLocalServices(ctx, cfg)
	if restartErr != nil {
		return "Restart failed: " + trimCommandOutput(output), nil
	}
	cfg, err := app.ReloadLLMConfigFromEnvFile()
	if err != nil {
		return "Restart failed: services restarted but Telegram could not reload LLM config: " + err.Error(), nil
	}
	if menuErr := bot.RegisterCommands(ctx); menuErr != nil {
		return "Restart failed: services restarted but Telegram menu sync failed: " + menuErr.Error(), nil
	}
	status, err := app.Status(ctx, server.StatusOptions{IncludeHealth: false})
	if err != nil {
		return "", err
	}
	llmState := "not ready"
	if status.LLM.Ready {
		llmState = "ready"
	}
	return strings.Join([]string{
		"All local services restarted.",
		"- Go core, Python executor, and Web frontend restarted.",
		"- Telegram bot runtime config reloaded and command menu synced.",
		fmt.Sprintf("- LLM provider: %s", status.LLM.Provider),
		fmt.Sprintf("- LLM model: %s", emptyAs(cfg.LLMModel, "default")),
		fmt.Sprintf("- LLM status: %s", llmState),
	}, "\n"), nil
}

func restartManagedLocalServices(ctx context.Context, cfg config.Config) (string, error) {
	repoRoot, err := localServiceRepoRoot(cfg)
	if err != nil {
		return "", err
	}
	restartCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(restartCtx, "make", "local-restart", "PYTHON="+pythonForRestart(repoRoot))
	cmd.Dir = repoRoot
	output, err := cmd.CombinedOutput()
	if restartCtx.Err() == context.DeadlineExceeded {
		return string(output), fmt.Errorf("local service restart timed out")
	}
	return string(output), err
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

func trimCommandOutput(output string) string {
	output = strings.TrimSpace(output)
	if output == "" {
		return "local service restart command failed without output"
	}
	if len(output) > 1200 {
		return output[len(output)-1200:]
	}
	return output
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
