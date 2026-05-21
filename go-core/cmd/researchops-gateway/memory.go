package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"strings"

	"researchops-gateway-go/internal/server"
	"researchops-gateway-go/internal/store"
)

type memoryCLIOptions struct {
	Scope string
	Kind  string
}

func memoryCommand(ctx context.Context, app *server.App, args []string) error {
	if len(args) == 0 {
		memories, err := app.Store.SearchMemories(ctx, store.MemoryFilter{Limit: 100})
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"memories": memories})
	}
	switch args[0] {
	case "list":
		opts, rest, err := parseMemoryCLIOptions("list", args[1:], true)
		if err != nil {
			return err
		}
		if len(rest) != 0 {
			return fmt.Errorf("memory list does not accept positional arguments")
		}
		memories, err := app.Store.SearchMemories(ctx, store.MemoryFilter{Scope: opts.Scope, Kind: opts.Kind, Limit: 100})
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"memories": memories})
	case "add":
		opts, rest, err := parseMemoryCLIOptions("add", args[1:], false)
		if err != nil {
			return err
		}
		if len(rest) < 3 {
			return fmt.Errorf("memory add requires KIND TITLE CONTENT")
		}
		tags := []string{}
		if len(rest) > 3 {
			tags = splitTags(rest[3])
		}
		scope := opts.Scope
		if scope == "" {
			scope = "global"
		}
		memory, err := app.Store.CreateMemory(ctx, scope, rest[0], rest[1], rest[2], tags, "cli")
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"memory": memory})
	case "search":
		opts, rest, err := parseMemoryCLIOptions("search", args[1:], true)
		if err != nil {
			return err
		}
		if len(rest) < 1 {
			return fmt.Errorf("memory search query is required")
		}
		memories, err := app.Store.SearchMemories(ctx, store.MemoryFilter{Query: strings.Join(rest, " "), Scope: opts.Scope, Kind: opts.Kind, Limit: 20})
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
		opts, rest, err := parseMemoryCLIOptions("context", args[1:], true)
		if err != nil {
			return err
		}
		if len(rest) < 1 {
			return fmt.Errorf("memory context query is required")
		}
		memories, err := app.Store.SearchMemories(ctx, store.MemoryFilter{Query: strings.Join(rest, " "), Scope: opts.Scope, Kind: opts.Kind, Limit: 5})
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"memory_context": formatCLIMemoryContext(memories), "memories": memories})
	default:
		return fmt.Errorf("unknown memory command: %s", args[0])
	}
}

func parseMemoryCLIOptions(command string, args []string, includeKind bool) (memoryCLIOptions, []string, error) {
	opts := memoryCLIOptions{}
	fs := flag.NewFlagSet("memory "+command, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&opts.Scope, "scope", "", "memory scope")
	if includeKind {
		fs.StringVar(&opts.Kind, "kind", "", "memory kind")
	}
	if err := fs.Parse(args); err != nil {
		return opts, nil, err
	}
	return opts, fs.Args(), nil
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
