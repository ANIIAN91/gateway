package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"researchops-gateway-go/internal/config"
	"researchops-gateway-go/internal/executor"
	"researchops-gateway-go/internal/llm"
	"researchops-gateway-go/internal/queue"
	"researchops-gateway-go/internal/scheduler"
	"researchops-gateway-go/internal/state"
	"researchops-gateway-go/internal/store"
	"researchops-gateway-go/internal/tasks"
)

type App struct {
	mu        sync.RWMutex
	Config    config.Config
	Store     *store.Store
	Tasks     *tasks.Service
	Queue     *queue.Service
	Scheduler *scheduler.Service
	LLM       llm.Client
	Executor  executor.Client
}

func New(cfg config.Config, st *store.Store) *App {
	taskService := tasks.NewService(st)
	return &App{
		Config:    cfg,
		Store:     st,
		Tasks:     taskService,
		Queue:     queue.NewService(st),
		Scheduler: scheduler.NewService(st, taskService),
		LLM: llm.Client{
			Provider:     cfg.LLMProvider,
			BaseURL:      cfg.LLMBaseURL,
			APIKey:       cfg.LLMAPIKey,
			Model:        cfg.LLMModel,
			CodexCommand: cfg.LLMCodexCommand,
			CodexWorkdir: cfg.LLMCodexWorkdir,
		},
		Executor: executor.Client{BaseURL: cfg.PythonExecutorURL},
	}
}

func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", a.health)
	mux.HandleFunc("/ready", a.ready)
	mux.HandleFunc("/status", a.status)
	mux.HandleFunc("/agents", a.agentsRoot)
	mux.HandleFunc("/agents/", a.agentSubroutes)
	mux.HandleFunc("/agent/config/llm", a.llmConfigRoot)
	mux.HandleFunc("/config/llm", a.llmConfigRoot)
	mux.HandleFunc("/agent/config/telegram", a.telegramConfigRoot)
	mux.HandleFunc("/config/telegram", a.telegramConfigRoot)
	mux.HandleFunc("/agent/config/s3", a.s3ConfigRoot)
	mux.HandleFunc("/config/s3", a.s3ConfigRoot)
	mux.HandleFunc("/tasks", a.tasksRoot)
	mux.HandleFunc("/tasks/", a.taskSubroutes)
	mux.HandleFunc("/queue/jobs", a.jobsRoot)
	mux.HandleFunc("/queue/jobs/", a.jobSubroutes)
	mux.HandleFunc("/queue/dispatch", a.queueDispatch)
	mux.HandleFunc("/queue/drain", a.queueDrain)
	mux.HandleFunc("/executor/capabilities", a.executorCapabilities)
	mux.HandleFunc("/audit", a.auditRoot)
	mux.HandleFunc("/scheduler/scan", a.schedulerScan)
	mux.HandleFunc("/memory", a.memoryRoot)
	mux.HandleFunc("/memory/", a.memorySubroutes)
	mux.HandleFunc("/llm/chat", a.llmChat)
	return withCORS(mux)
}

func (a *App) health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "name": a.Config.Name})
}

func (a *App) ready(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	health := a.Store.Health(r.Context())
	status := http.StatusOK
	if !health.OK {
		status = http.StatusServiceUnavailable
	}
	writeJSON(w, status, map[string]any{"ok": health.OK, "checks": map[string]any{"database": health}})
}

func (a *App) status(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	payload, err := a.Status(r.Context(), StatusOptions{IncludeConfig: true})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, payload)
}

func (a *App) tasksRoot(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		limit := parseLimit(r)
		tasks, err := a.Tasks.List(r.Context(), limit)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"tasks": tasks})
	case http.MethodPost:
		var req struct {
			Title string `json:"title"`
			DueAt string `json:"due_at"`
			Actor string `json:"actor"`
		}
		if err := readJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		task, err := a.Tasks.Create(r.Context(), req.Title, req.DueAt, req.Actor)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"task": task})
	default:
		methodNotAllowed(w)
	}
}

func (a *App) taskSubroutes(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodDelete {
		id := strings.Trim(strings.TrimPrefix(r.URL.Path, "/tasks/"), "/")
		if id == "" {
			writeError(w, http.StatusBadRequest, errors.New("task id is required"))
			return
		}
		task, err := a.Tasks.Delete(r.Context(), id, "console", "manual delete from console")
		if err != nil {
			writeError(w, http.StatusNotFound, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"task": task})
		return
	}
	if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/transition") {
		id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/tasks/"), "/transition")
		id = strings.Trim(id, "/")
		if id == "" {
			writeError(w, http.StatusBadRequest, errors.New("task id is required"))
			return
		}
		var req struct {
			Status string `json:"status"`
			Actor  string `json:"actor"`
			Reason string `json:"reason"`
		}
		if err := readJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		if req.Status == "" {
			req.Status = state.Active
		}
		task, err := a.Tasks.Transition(r.Context(), id, req.Status, req.Actor, req.Reason)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"task": task})
		return
	}
	methodNotAllowed(w)
}

func (a *App) jobsRoot(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		jobs, err := a.Queue.List(r.Context(), parseLimit(r))
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"jobs": jobs})
	case http.MethodPost:
		var req struct {
			TaskID   string `json:"task_id"`
			JobType  string `json:"job_type"`
			Executor string `json:"executor"`
			Input    string `json:"input"`
		}
		if err := readJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		var taskID *string
		if req.TaskID != "" {
			taskID = &req.TaskID
		}
		job, err := a.Queue.Enqueue(r.Context(), taskID, req.JobType, req.Executor, req.Input)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"job": job})
	default:
		methodNotAllowed(w)
	}
}

func (a *App) jobSubroutes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/cancel") {
		methodNotAllowed(w)
		return
	}
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/queue/jobs/"), "/cancel")
	id = strings.Trim(id, "/")
	if id == "" {
		writeError(w, http.StatusBadRequest, errors.New("job id is required"))
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	job, err := a.Queue.CancelPending(r.Context(), id, req.Reason)
	if errors.Is(err, queue.ErrJobNotPending) {
		writeError(w, http.StatusConflict, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"job": job})
}

func (a *App) queueDispatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	result, err := a.Queue.DispatchNext(r.Context(), a.Executor)
	if errors.Is(err, queue.ErrNoPendingJobs) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (a *App) queueDrain(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	max := a.configSnapshot().QueueWorkerBatchSize
	if parsed, ok := parseOptionalLimit(r); ok {
		max = parsed
	}
	result := a.Queue.Drain(r.Context(), a.Executor, max)
	writeJSON(w, http.StatusOK, result)
}

func (a *App) configSnapshot() config.Config {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.Config
}

func (a *App) updateConfig(update func(*config.Config)) config.Config {
	a.mu.Lock()
	defer a.mu.Unlock()
	update(&a.Config)
	return a.Config
}

func (a *App) executorCapabilities(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	capabilities, err := a.Executor.Capabilities(r.Context())
	if err != nil {
		writeError(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusOK, capabilities)
}

func (a *App) auditRoot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	logs, err := a.Store.ListAudit(r.Context(), parseLimit(r))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"audit_logs": logs})
}

func (a *App) schedulerScan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	result, err := a.Scheduler.ScanDue(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (a *App) llmChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req struct {
		Prompt        string        `json:"prompt"`
		Messages      []llm.Message `json:"messages"`
		IncludeMemory *bool         `json:"include_memory"`
		MemoryScope   string        `json:"memory_scope"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	includeMemory := req.IncludeMemory == nil || *req.IncludeMemory
	content, recalledMemories, err := a.Chat(r.Context(), req.Prompt, req.Messages, includeMemory, req.MemoryScope)
	if errors.Is(err, llm.ErrInvalidMessages) {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"message": content, "memories": recalledMemories})
}

func (a *App) Chat(ctx context.Context, prompt string, messages []llm.Message, includeMemory bool, memoryScope string) (string, []store.MemoryEntry, error) {
	if len(messages) == 0 && prompt != "" {
		messages = []llm.Message{{Role: "user", Content: prompt}}
	}
	recalledMemories := []store.MemoryEntry{}
	if includeMemory {
		query := memoryQuery(prompt, messages)
		if query != "" {
			memoryMessages, memories, err := a.recallMemoryMessages(ctx, query, memoryScope)
			if err != nil {
				return "", recalledMemories, err
			}
			recalledMemories = memories
			messages = append(memoryMessages, messages...)
		}
	}
	content, err := a.LLM.Chat(ctx, messages)
	return content, recalledMemories, err
}

func readJSON(r *http.Request, out any) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(out)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]any{"error": err.Error()})
}

func methodNotAllowed(w http.ResponseWriter) {
	writeError(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
}

func parseLimit(r *http.Request) int {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		return 200
	}
	return limit
}

func parseOptionalLimit(r *http.Request) (int, bool) {
	raw := strings.TrimSpace(r.URL.Query().Get("limit"))
	if raw == "" {
		return 0, false
	}
	limit, err := strconv.Atoi(raw)
	if err != nil || limit <= 0 {
		return 0, false
	}
	return limit, true
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func OpenApp(ctx context.Context, cfg config.Config) (*App, func() error, error) {
	st, err := store.Open(ctx, cfg.DBPath)
	if err != nil {
		return nil, nil, err
	}
	return New(cfg, st), st.Close, nil
}
