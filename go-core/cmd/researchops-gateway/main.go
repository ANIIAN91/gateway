package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"researchops-gateway-go/internal/backup"
	"researchops-gateway-go/internal/config"
	"researchops-gateway-go/internal/llm"
	"researchops-gateway-go/internal/ops"
	"researchops-gateway-go/internal/server"
	"researchops-gateway-go/internal/telegram"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	cfg := config.FromEnv()
	fs := flag.NewFlagSet("researchops-gateway", flag.ExitOnError)
	fs.StringVar(&cfg.DBPath, "db", cfg.DBPath, "SQLite database path")
	fs.StringVar(&cfg.Addr, "addr", cfg.Addr, "HTTP listen address")
	fs.StringVar(&cfg.LLMBaseURL, "llm-base-url", cfg.LLMBaseURL, "OpenAI-compatible base URL")
	fs.StringVar(&cfg.LLMModel, "llm-model", cfg.LLMModel, "OpenAI-compatible model")
	fs.StringVar(&cfg.PythonExecutorURL, "python-executor-url", cfg.PythonExecutorURL, "Python executor FastAPI base URL")
	fs.StringVar(&cfg.AgentProfileDir, "agent-profile-dir", cfg.AgentProfileDir, "local Agent profile JSON directory")
	fs.BoolVar(&cfg.QueueWorkerEnabled, "queue-worker", cfg.QueueWorkerEnabled, "enable automatic queue worker")
	if err := fs.Parse(args); err != nil {
		return err
	}
	rest := fs.Args()
	if len(rest) == 0 {
		usage()
		return nil
	}
	if rest[0] == "telegram" && len(rest) > 1 && rest[1] == "check" {
		return printJSON(telegram.CheckConfig(cfg.TelegramToken, cfg.TelegramChatID))
	}
	if rest[0] == "llm" && len(rest) > 1 && rest[1] == "check" {
		return printJSON(llm.CheckConfig(cfg.LLMBaseURL, cfg.LLMAPIKey, cfg.LLMModel))
	}
	if rest[0] == "backup" && len(rest) == 3 && rest[1] == "s3" && rest[2] == "check" {
		return printJSON(backup.CheckS3Config(
			cfg.S3Endpoint,
			cfg.S3Bucket,
			cfg.S3Region,
			cfg.S3Prefix,
			cfg.S3AccessKeyID,
			cfg.S3SecretAccessKey,
		))
	}
	if rest[0] == "bitwarden" && len(rest) > 1 && rest[1] == "check" {
		return printJSON(ops.CheckBitwardenSSHConfig(cfg.SSHAuthSock, cfg.BWSession))
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	app, closeFn, err := server.OpenApp(ctx, cfg)
	if err != nil {
		return err
	}
	defer closeFn()

	switch rest[0] {
	case "serve":
		return serve(ctx, cfg, app)
	case "status":
		return printJSONResult(status(ctx, app))
	case "agents":
		return agentsCommand(ctx, app, rest[1:])
	case "tasks":
		return tasksCommand(ctx, app, rest[1:])
	case "queue":
		return queueCommand(ctx, app, rest[1:])
	case "executor":
		return executorCommand(ctx, app, rest[1:])
	case "audit":
		logs, err := app.Store.ListAudit(ctx, 100)
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"audit_logs": logs})
	case "memory":
		return memoryCommand(ctx, app, rest[1:])
	case "scan":
		result, err := app.Scheduler.ScanDue(ctx)
		if err != nil {
			return err
		}
		return printJSON(result)
	case "llm":
		return llmCommand(ctx, app, rest[1:])
	case "telegram":
		return telegramCommand(ctx, cfg, app, rest[1:])
	case "backup":
		return backupCommand(rest[1:])
	default:
		usage()
		return fmt.Errorf("unknown command: %s", rest[0])
	}
}

func usage() {
	fmt.Println(`Usage:
  researchops-gateway [--db path] [--addr host:port] serve
  researchops-gateway [--db path] status
  researchops-gateway [--db path] agents list
  researchops-gateway [--db path] agents preview [DIR]
  researchops-gateway [--db path] agents scan [DIR]
  researchops-gateway [--db path] agents archived
  researchops-gateway [--db path] agents add NAME [KIND] [CAPABILITY]
  researchops-gateway [--db path] agents update ID NAME [KIND] [CAPABILITY]
  researchops-gateway [--db path] agents archive ID [REASON]
  researchops-gateway [--db path] agents restore ID [REASON]
  researchops-gateway [--db path] tasks list
  researchops-gateway [--db path] tasks add "title" [due_at]
  researchops-gateway [--db path] tasks transition TASK_ID STATUS
  researchops-gateway [--db path] queue add JOB_TYPE [INPUT]
  researchops-gateway [--db path] queue dispatch
  researchops-gateway [--db path] queue drain [max]
  researchops-gateway [--db path] queue list
  researchops-gateway [--python-executor-url url] executor capabilities
  researchops-gateway [--db path] memory list [--scope SCOPE] [--kind KIND]
  researchops-gateway [--db path] memory add [--scope SCOPE] KIND TITLE CONTENT [tag1,tag2]
  researchops-gateway [--db path] memory search [--scope SCOPE] [--kind KIND] QUERY
  researchops-gateway [--db path] memory get ID
  researchops-gateway [--db path] memory forget ID [REASON]
  researchops-gateway [--db path] memory context [--scope SCOPE] [--kind KIND] QUERY
  researchops-gateway [--db path] audit
  researchops-gateway [--db path] scan
  researchops-gateway llm check
  researchops-gateway llm chat "prompt"
	researchops-gateway telegram check
  researchops-gateway bitwarden check
	researchops-gateway [--db path] telegram
	researchops-gateway backup s3 check`)
}

func serve(ctx context.Context, cfg config.Config, app *server.App) error {
	if cfg.SchedulerEnabled {
		go app.Scheduler.Run(ctx, 10*time.Minute)
	}
	if cfg.QueueWorkerEnabled {
		interval := time.Duration(cfg.QueueWorkerIntervalSeconds) * time.Second
		go app.Queue.RunWorker(ctx, app.Executor, interval, cfg.QueueWorkerBatchSize)
	}
	srv := &http.Server{Addr: cfg.Addr, Handler: app.Handler()}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()
	fmt.Printf("ResearchOps Go Gateway listening on http://%s\n", cfg.Addr)
	err := srv.ListenAndServe()
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}

func status(ctx context.Context, app *server.App) (server.StatusPayload, error) {
	return app.Status(ctx, server.StatusOptions{IncludeHealth: true})
}

func agentsCommand(ctx context.Context, app *server.App, args []string) error {
	if len(args) == 0 || args[0] == "list" {
		profiles, err := app.Store.ListAgentProfiles(ctx, 200)
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"agent_profiles": profiles})
	}
	if args[0] == "preview" {
		dir := app.Config.AgentProfileDir
		if len(args) > 1 {
			dir = args[1]
		}
		return printJSON(app.PreviewAgentProfiles(dir))
	}
	if args[0] == "scan" {
		dir := app.Config.AgentProfileDir
		if len(args) > 1 {
			dir = args[1]
		}
		return printJSONResult(app.ScanAgentProfiles(ctx, dir))
	}
	if args[0] == "archived" {
		profiles, err := app.Store.ListArchivedAgentProfiles(ctx, 200)
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"agent_profiles": profiles})
	}
	if args[0] == "archive" {
		if len(args) < 2 {
			return fmt.Errorf("agent profile id is required")
		}
		reason := "manual CLI archive"
		if len(args) > 2 {
			reason = strings.Join(args[2:], " ")
		}
		profile, err := app.Store.ArchiveAgentProfile(ctx, strings.TrimPrefix(args[1], "custom-"), reason)
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"agent_profile": profile})
	}
	if args[0] == "restore" {
		if len(args) < 2 {
			return fmt.Errorf("agent profile id is required")
		}
		reason := "manual CLI restore"
		if len(args) > 2 {
			reason = strings.Join(args[2:], " ")
		}
		profile, err := app.Store.RestoreAgentProfile(ctx, strings.TrimPrefix(args[1], "custom-"), reason)
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"agent_profile": profile})
	}
	if args[0] == "update" {
		if len(args) < 3 {
			return fmt.Errorf("agent profile id and name are required")
		}
		kind := "custom"
		if len(args) > 3 {
			kind = args[3]
		}
		capability := "manual workflow"
		if len(args) > 4 {
			capability = strings.Join(args[4:], " ")
		}
		profile, err := app.Store.UpdateAgentProfile(ctx, strings.TrimPrefix(args[1], "custom-"), args[2], kind, capability)
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"agent_profile": profile})
	}
	if args[0] != "add" {
		return fmt.Errorf("unknown agents command: %s", args[0])
	}
	if len(args) < 2 {
		return fmt.Errorf("agent name is required")
	}
	kind := "custom"
	if len(args) > 2 {
		kind = args[2]
	}
	capability := "manual workflow"
	if len(args) > 3 {
		capability = strings.Join(args[3:], " ")
	}
	profile, err := app.Store.CreateAgentProfile(ctx, args[1], kind, capability)
	if err != nil {
		return err
	}
	return printJSON(map[string]any{"agent_profile": profile})
}

func tasksCommand(ctx context.Context, app *server.App, args []string) error {
	if len(args) == 0 || args[0] == "list" {
		tasks, err := app.Tasks.List(ctx, 100)
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"tasks": tasks})
	}
	switch args[0] {
	case "add":
		if len(args) < 2 {
			return fmt.Errorf("task title is required")
		}
		dueAt := ""
		if len(args) > 2 {
			dueAt = args[2]
		}
		task, err := app.Tasks.Create(ctx, args[1], dueAt, "cli")
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"task": task})
	case "transition":
		if len(args) < 3 {
			return fmt.Errorf("task id and status are required")
		}
		task, err := app.Tasks.Transition(ctx, args[1], args[2], "cli", "manual CLI transition")
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"task": task})
	default:
		return fmt.Errorf("unknown tasks command: %s", args[0])
	}
}

func queueCommand(ctx context.Context, app *server.App, args []string) error {
	if len(args) == 0 || args[0] == "list" {
		jobs, err := app.Queue.List(ctx, 100)
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"jobs": jobs})
	}
	if args[0] != "add" {
		if args[0] == "dispatch" {
			result, err := app.Queue.DispatchNext(ctx, app.Executor)
			if err != nil {
				return err
			}
			return printJSON(result)
		}
		if args[0] == "drain" {
			max := app.Config.QueueWorkerBatchSize
			if len(args) > 1 {
				if parsed, err := strconv.Atoi(args[1]); err == nil {
					max = parsed
				}
			}
			result := app.Queue.Drain(ctx, app.Executor, max)
			return printJSON(result)
		}
		if args[0] == "cancel" {
			if len(args) < 2 {
				return fmt.Errorf("job id is required")
			}
			reason := "manual CLI cancel"
			if len(args) > 2 {
				reason = strings.Join(args[2:], " ")
			}
			job, err := app.Queue.CancelPending(ctx, args[1], reason)
			if err != nil {
				return err
			}
			return printJSON(map[string]any{"job": job})
		}
		return fmt.Errorf("unknown queue command: %s", args[0])
	}
	if len(args) < 2 {
		return fmt.Errorf("job type is required")
	}
	input := ""
	if len(args) > 2 {
		input = args[2]
	}
	job, err := app.Queue.Enqueue(ctx, nil, args[1], "python", input)
	if err != nil {
		return err
	}
	return printJSON(map[string]any{"job": job})
}

func executorCommand(ctx context.Context, app *server.App, args []string) error {
	if len(args) == 0 || args[0] != "capabilities" {
		return fmt.Errorf("usage: researchops-gateway executor capabilities")
	}
	capabilities, err := app.Executor.Capabilities(ctx)
	if err != nil {
		return err
	}
	return printJSON(capabilities)
}

func llmCommand(ctx context.Context, app *server.App, args []string) error {
	if len(args) < 2 || args[0] != "chat" {
		return fmt.Errorf(`usage: researchops-gateway llm chat "prompt"`)
	}
	content, err := app.LLM.Chat(ctx, []llm.Message{{Role: "user", Content: strings.Join(args[1:], " ")}})
	if err != nil {
		return err
	}
	return printJSON(map[string]any{"message": content})
}

func telegramCommand(ctx context.Context, cfg config.Config, app *server.App, args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("usage: researchops-gateway telegram [check]")
	}
	bot := telegram.Bot{
		Token:  cfg.TelegramToken,
		ChatID: cfg.TelegramChatID,
		Handler: func(ctx context.Context, text string) (string, error) {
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
			default:
				task, err := app.Tasks.Create(ctx, text, "", "telegram")
				if err != nil {
					return "", err
				}
				return "Added task: " + task.Title, nil
			}
		},
	}
	return bot.Run(ctx)
}

func backupCommand(args []string) error {
	if len(args) == 2 && args[0] == "s3" && args[1] == "check" {
		cfg := config.FromEnv()
		return printJSON(backup.CheckS3Config(
			cfg.S3Endpoint,
			cfg.S3Bucket,
			cfg.S3Region,
			cfg.S3Prefix,
			cfg.S3AccessKeyID,
			cfg.S3SecretAccessKey,
		))
	}
	return fmt.Errorf("usage: researchops-gateway backup s3 check")
}

func printJSONResult(value any, err error) error {
	if err != nil {
		return err
	}
	return printJSON(value)
}

func printJSON(value any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}
