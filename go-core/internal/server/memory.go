package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"researchops-gateway-go/internal/llm"
	"researchops-gateway-go/internal/store"
)

type MemoryRequest struct {
	Scope   string   `json:"scope"`
	Kind    string   `json:"kind"`
	Title   string   `json:"title"`
	Content string   `json:"content"`
	Tags    []string `json:"tags"`
	Source  string   `json:"source"`
}

func (a *App) memoryRoot(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		memories, err := a.Store.SearchMemories(r.Context(), memoryFilterFromRequest(r))
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"memories": memories})
	case http.MethodPost:
		if !localOriginAllowed(r.Header.Get("Origin")) {
			writeError(w, http.StatusForbidden, errors.New("memory writes are limited to the local console origin"))
			return
		}
		var req MemoryRequest
		if err := readJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		memory, err := a.Store.CreateMemory(r.Context(), req.Scope, req.Kind, req.Title, req.Content, req.Tags, req.Source)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"memory": memory})
	default:
		methodNotAllowed(w)
	}
}

func (a *App) memorySubroutes(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/memory/"), "/")
	if path == "search" {
		if r.Method != http.MethodGet {
			methodNotAllowed(w)
			return
		}
		memories, err := a.Store.SearchMemories(r.Context(), memoryFilterFromRequest(r))
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"memories": memories})
		return
	}
	if path == "context" {
		if r.Method != http.MethodGet {
			methodNotAllowed(w)
			return
		}
		memories, contextText, err := a.memoryContext(r.Context(), r.URL.Query().Get("q"), r.URL.Query().Get("scope"), r.URL.Query().Get("kind"), parseLimit(r))
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"memory_context": contextText, "memories": memories})
		return
	}
	if path == "" {
		writeError(w, http.StatusBadRequest, errors.New("memory id is required"))
		return
	}
	if r.Method == http.MethodDelete {
		if !localOriginAllowed(r.Header.Get("Origin")) {
			writeError(w, http.StatusForbidden, errors.New("memory deletion is limited to the local console origin"))
			return
		}
		memory, err := a.Store.ForgetMemory(r.Context(), path, "manual forget from console")
		if err != nil {
			writeError(w, http.StatusNotFound, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"memory": memory})
		return
	}
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	memory, err := a.Store.GetMemory(r.Context(), path)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"memory": memory})
}

func memoryFilterFromRequest(r *http.Request) store.MemoryFilter {
	return store.MemoryFilter{
		Query: r.URL.Query().Get("q"),
		Scope: r.URL.Query().Get("scope"),
		Kind:  r.URL.Query().Get("kind"),
		Limit: parseLimit(r),
	}
}

func (a *App) memoryContext(ctx context.Context, query string, scope string, kind string, limit int) ([]store.MemoryEntry, string, error) {
	if limit <= 0 || limit > 20 {
		limit = 5
	}
	memories, err := a.Store.SearchMemories(ctx, store.MemoryFilter{Query: query, Scope: strings.TrimSpace(scope), Kind: strings.TrimSpace(kind), Limit: limit})
	if err != nil {
		return nil, "", err
	}
	if len(memories) == 0 {
		return memories, "", nil
	}
	ids := make([]string, 0, len(memories))
	lines := []string{"Relevant durable memory:"}
	for _, memory := range memories {
		ids = append(ids, memory.ID)
		lines = append(lines, fmt.Sprintf("- [%s/%s] %s: %s", memory.Scope, memory.Kind, memory.Title, compactMemoryContent(memory.Content, 220)))
	}
	if err := a.Store.MarkMemoriesRecalled(ctx, ids); err != nil {
		return nil, "", err
	}
	return memories, strings.Join(lines, "\n"), nil
}

func (a *App) recallMemoryMessages(ctx context.Context, query string, scope string) ([]llm.Message, []store.MemoryEntry, error) {
	memories, contextText, err := a.memoryContext(ctx, query, scope, "", 5)
	if err != nil || contextText == "" {
		return nil, memories, err
	}
	return []llm.Message{{Role: "system", Content: contextText}}, memories, nil
}

func compactMemoryContent(content string, max int) string {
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

func memoryQuery(prompt string, messages []llm.Message) string {
	if query := strings.TrimSpace(prompt); query != "" {
		return query
	}
	for i := len(messages) - 1; i >= 0; i-- {
		if strings.TrimSpace(messages[i].Role) == "user" {
			return strings.TrimSpace(messages[i].Content)
		}
	}
	return ""
}
