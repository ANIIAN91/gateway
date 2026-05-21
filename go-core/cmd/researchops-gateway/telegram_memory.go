package main

import (
	"context"
	"fmt"
	"strings"

	"researchops-gateway-go/internal/server"
	"researchops-gateway-go/internal/store"
)

const telegramInterfaceMemoryScope = "agent:telegram-interface"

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
