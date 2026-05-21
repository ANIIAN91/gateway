package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"researchops-gateway-go/internal/config"
	"researchops-gateway-go/internal/server"
	"researchops-gateway-go/internal/store"
	"researchops-gateway-go/internal/telegram"
)

const telegramInterfaceMemoryScope = "agent:telegram-interface"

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
	{Command: "tools", Description: "List available runtime tools."},
}

func telegramCommand(ctx context.Context, cfg config.Config, app *server.App, args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("usage: researchops-gateway telegram [check]")
	}
	bot := telegram.Bot{
		Token:    cfg.TelegramToken,
		ChatID:   cfg.TelegramChatID,
		Handler:  telegramReplyHandler(app),
		Commands: telegramCommandMenu,
	}
	return bot.Run(ctx)
}

func telegramReplyHandler(app *server.App) telegram.Handler {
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
		case text == "/tools":
			return telegramTools(ctx, app), nil
		case strings.HasPrefix(text, "/"):
			return "Unknown command. Use /help or /commands.", nil
		default:
			content, _, err := app.Chat(ctx, text, nil, true, telegramInterfaceMemoryScope)
			if err != nil {
				return "LLM chat is not ready: " + err.Error(), nil
			}
			return content, nil
		}
	}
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

func telegramRemember(ctx context.Context, app *server.App, content string) (string, error) {
	if strings.TrimSpace(content) == "" {
		return "Usage: /remember <memory>", nil
	}
	memory, err := app.Store.CreateMemory(ctx, telegramInterfaceMemoryScope, "note", "", content, []string{"telegram"}, "telegram")
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Remembered: %s\nScope: %s", memory.Title, memory.Scope), nil
}

func telegramMemorySearch(ctx context.Context, app *server.App, query string) (string, error) {
	memories, err := app.Store.SearchMemories(ctx, store.MemoryFilter{Query: query, Scope: telegramInterfaceMemoryScope, Limit: 5})
	if err != nil {
		return "", err
	}
	if len(memories) == 0 {
		if strings.TrimSpace(query) == "" {
			return "No Telegram memories yet. Use /remember <memory> to save one.", nil
		}
		return "No Telegram memories matched: " + query, nil
	}
	header := "Telegram memories:"
	if strings.TrimSpace(query) != "" {
		header = "Telegram memories matching \"" + query + "\":"
	}
	lines := []string{header}
	for _, memory := range memories {
		lines = append(lines, telegramMemoryLine(memory))
	}
	return strings.Join(lines, "\n"), nil
}

func telegramForgetMemory(ctx context.Context, app *server.App, target string) (string, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return "Usage: /forget <memory-id>. Use /memory [query] to find IDs.", nil
	}
	if !looksLikeMemoryIDPrefix(target) {
		memories, err := app.Store.SearchMemories(ctx, store.MemoryFilter{Query: target, Scope: telegramInterfaceMemoryScope, Limit: 5})
		if err != nil {
			return "", err
		}
		if len(memories) == 0 {
			return "No Telegram memories matched: " + target, nil
		}
		lines := []string{"Matching Telegram memories. Use /forget <id> to delete one:"}
		for _, memory := range memories {
			lines = append(lines, telegramMemoryLine(memory))
		}
		return strings.Join(lines, "\n"), nil
	}
	memory, message, err := telegramResolveMemoryID(ctx, app, strings.ToLower(target))
	if err != nil || message != "" {
		return message, err
	}
	forgotten, err := app.Store.ForgetMemory(ctx, memory.ID, "telegram forget: "+memory.Title)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Forgot: %s\nScope: %s", forgotten.Title, forgotten.Scope), nil
}

func telegramResolveMemoryID(ctx context.Context, app *server.App, target string) (store.MemoryEntry, string, error) {
	memories, err := app.Store.SearchMemories(ctx, store.MemoryFilter{Scope: telegramInterfaceMemoryScope, Limit: 500})
	if err != nil {
		return store.MemoryEntry{}, "", err
	}
	matches := []store.MemoryEntry{}
	for _, memory := range memories {
		if memory.ID == target || strings.HasPrefix(memory.ID, target) {
			matches = append(matches, memory)
		}
	}
	switch len(matches) {
	case 0:
		return store.MemoryEntry{}, "No Telegram memory matched id: " + target, nil
	case 1:
		return matches[0], "", nil
	default:
		return store.MemoryEntry{}, "Memory id is ambiguous. Use more ID characters from /memory.", nil
	}
}

func looksLikeMemoryIDPrefix(value string) bool {
	value = strings.ToLower(strings.TrimSpace(value))
	if len(value) < 6 || len(value) > 32 {
		return false
	}
	for _, ch := range value {
		if (ch < '0' || ch > '9') && (ch < 'a' || ch > 'f') {
			return false
		}
	}
	return true
}

func telegramMemoryLine(memory store.MemoryEntry) string {
	return fmt.Sprintf("- %s [id:%s kind:%s]: %s", memory.Title, telegramShortID(memory.ID), memory.Kind, telegramCompact(memory.Content, 160))
}

func telegramShortID(id string) string {
	runes := []rune(strings.TrimSpace(id))
	if len(runes) <= 8 {
		return string(runes)
	}
	return string(runes[:8])
}

func telegramCompact(content string, max int) string {
	content = strings.Join(strings.Fields(content), " ")
	if max <= 0 {
		return ""
	}
	runes := []rune(content)
	if len(runes) <= max {
		return content
	}
	if max <= 3 {
		return string(runes[:max])
	}
	return strings.TrimSpace(string(runes[:max-3])) + "..."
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
