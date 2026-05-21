package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"researchops-gateway-go/internal/config"
	"researchops-gateway-go/internal/server"
	"researchops-gateway-go/internal/telegram"
)

const telegramInterfaceMemoryScope = "agent:telegram-interface"

func telegramCommand(ctx context.Context, cfg config.Config, app *server.App, args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("usage: researchops-gateway telegram [check]")
	}
	bot := telegram.Bot{
		Token:   cfg.TelegramToken,
		ChatID:  cfg.TelegramChatID,
		Handler: telegramReplyHandler(app),
	}
	return bot.Run(ctx)
}

func telegramReplyHandler(app *server.App) telegram.Handler {
	return func(ctx context.Context, text string) (string, error) {
		text = strings.TrimSpace(text)
		switch {
		case text == "/status":
			var buf bytes.Buffer
			value, err := status(ctx, app)
			if err != nil {
				return "", err
			}
			_ = json.NewEncoder(&buf).Encode(value)
			return buf.String(), nil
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
		case strings.HasPrefix(text, "/"):
			return "Unknown command. Use /status, /tasks, or /task <title>.", nil
		default:
			content, _, err := app.Chat(ctx, text, nil, true, telegramInterfaceMemoryScope)
			if err != nil {
				return "LLM chat is not ready: " + err.Error(), nil
			}
			return content, nil
		}
	}
}
