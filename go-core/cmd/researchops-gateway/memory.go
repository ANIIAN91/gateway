package main

import (
	"context"
	"fmt"
	"strings"

	"researchops-gateway-go/internal/server"
	"researchops-gateway-go/internal/store"
)

func memoryCommand(ctx context.Context, app *server.App, args []string) error {
	if len(args) == 0 || args[0] == "list" {
		memories, err := app.Store.SearchMemories(ctx, store.MemoryFilter{Limit: 100})
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"memories": memories})
	}
	switch args[0] {
	case "add":
		if len(args) < 4 {
			return fmt.Errorf("memory add requires KIND TITLE CONTENT")
		}
		tags := []string{}
		if len(args) > 4 {
			tags = splitTags(args[4])
		}
		memory, err := app.Store.CreateMemory(ctx, "global", args[1], args[2], args[3], tags, "cli")
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"memory": memory})
	case "search":
		if len(args) < 2 {
			return fmt.Errorf("memory search query is required")
		}
		memories, err := app.Store.SearchMemories(ctx, store.MemoryFilter{Query: strings.Join(args[1:], " "), Limit: 20})
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"memories": memories})
	case "get":
		if len(args) < 2 {
			return fmt.Errorf("memory id is required")
		}
		memory, err := app.Store.GetMemory(ctx, args[1])
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"memory": memory})
	case "forget":
		if len(args) < 2 {
			return fmt.Errorf("memory id is required")
		}
		reason := "manual CLI forget"
		if len(args) > 2 {
			reason = strings.Join(args[2:], " ")
		}
		memory, err := app.Store.ForgetMemory(ctx, args[1], reason)
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"memory": memory})
	case "context":
		if len(args) < 2 {
			return fmt.Errorf("memory context query is required")
		}
		memories, err := app.Store.SearchMemories(ctx, store.MemoryFilter{Query: strings.Join(args[1:], " "), Limit: 5})
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"memory_context": formatCLIMemoryContext(memories), "memories": memories})
	default:
		return fmt.Errorf("unknown memory command: %s", args[0])
	}
}

func formatCLIMemoryContext(memories []store.MemoryEntry) string {
	if len(memories) == 0 {
		return ""
	}
	lines := []string{"Relevant durable memory:"}
	for _, memory := range memories {
		lines = append(lines, fmt.Sprintf("- [%s/%s] %s: %s", memory.Scope, memory.Kind, memory.Title, strings.Join(strings.Fields(memory.Content), " ")))
	}
	return strings.Join(lines, "\n")
}

func splitTags(raw string) []string {
	parts := strings.Split(raw, ",")
	tags := make([]string, 0, len(parts))
	for _, part := range parts {
		if tag := strings.TrimSpace(part); tag != "" {
			tags = append(tags, tag)
		}
	}
	return tags
}
