package server

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"researchops-gateway-go/internal/ops"
)

type AgentsResponse struct {
	Agents        []AgentDescriptor `json:"agents"`
	Executor      string            `json:"executor,omitempty"`
	ExecutorError string            `json:"executor_error,omitempty"`
}

type AgentDescriptor struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	Capability  string `json:"capability"`
	Status      string `json:"status"`
	Tone        string `json:"tone"`
	Ready       bool   `json:"ready"`
	Configured  bool   `json:"configured"`
	Available   bool   `json:"available"`
	Planned     bool   `json:"planned"`
	ConfigRoute string `json:"config_route,omitempty"`
	WorkRoute   string `json:"work_route,omitempty"`
	JobType     string `json:"job_type,omitempty"`
}

func (a *App) agentsRoot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w)
		return
	}
	writeJSON(w, http.StatusOK, a.agentRegistry(r.Context()))
}

func (a *App) agentRegistry(ctx context.Context) AgentsResponse {
	cfg := a.configSnapshot()
	status, err := a.Status(ctx, StatusOptions{IncludeConfig: true})
	if err != nil {
		return AgentsResponse{
			Agents: []AgentDescriptor{
				coreGatewayAgent(),
				bitwardenSSHAgent(ops.CheckBitwardenSSHConfig(cfg.SSHAuthSock, cfg.BWSession)),
			},
			ExecutorError: err.Error(),
		}
	}

	capCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	capabilities, capErr := a.Executor.Capabilities(capCtx)
	jobTypes := make([]string, 0, len(capabilities.Capabilities))
	for _, capability := range capabilities.Capabilities {
		jobTypes = append(jobTypes, capability.JobType)
	}

	agents := []AgentDescriptor{
		coreGatewayAgent(),
		llmRuntimeAgent(cfg.LLMBaseURL, cfg.LLMAPIKey, cfg.LLMModel),
		telegramInterfaceAgent(status),
		s3BackupServerAgent(status, slices.Contains(jobTypes, "s3-backup-check")),
		bitwardenSSHAgent(status.Ops.Bitwarden),
	}
	resp := AgentsResponse{
		Agents:   agents,
		Executor: strings.TrimSpace(capabilities.Executor),
	}
	if capErr != nil {
		resp.ExecutorError = capErr.Error()
	}
	return resp
}

func coreGatewayAgent() AgentDescriptor {
	return AgentDescriptor{
		ID:         "core-gateway",
		Name:       "Core Gateway Agent",
		Kind:       "core",
		Capability: "tasks / queue / audit",
		Status:     "Active",
		Tone:       "ok",
		Ready:      true,
		Configured: true,
		Available:  true,
		WorkRoute:  "/status",
	}
}

func llmRuntimeAgent(baseURL string, apiKey string, model string) AgentDescriptor {
	configured := strings.TrimSpace(model) != "" && strings.TrimSpace(baseURL) != ""
	ready := configured && strings.TrimSpace(apiKey) != ""
	label := "Needs API key"
	tone := "warn"
	if ready {
		label = "Ready"
		tone = "ok"
	} else if !configured {
		label = "Needs model"
	}
	return AgentDescriptor{
		ID:         "llm-runtime",
		Name:       "LLM Runtime Agent",
		Kind:       "llm",
		Capability: "llm/chat",
		Status:     label,
		Tone:       tone,
		Ready:      ready,
		Configured: configured,
		Available:  true,
		WorkRoute:  "/llm/chat",
	}
}

func telegramInterfaceAgent(status StatusPayload) AgentDescriptor {
	ready := status.Telegram.BotTokenConfigured
	label := "Needs token"
	tone := "warn"
	if ready {
		label = "Configured"
		tone = "ok"
	}
	return AgentDescriptor{
		ID:         "telegram-interface",
		Name:       "Telegram Interface Agent",
		Kind:       "telegram",
		Capability: "telegram polling",
		Status:     label,
		Tone:       tone,
		Ready:      ready,
		Configured: ready,
		Available:  true,
	}
}

func s3BackupServerAgent(status StatusPayload, hasCapability bool) AgentDescriptor {
	ready := status.Backup.S3.Ready && hasCapability
	label := "Missing executor"
	tone := "warn"
	if ready {
		label = "Ready"
		tone = "ok"
	} else if hasCapability {
		label = "Needs config"
	}
	return AgentDescriptor{
		ID:          "s3-backup-server",
		Name:        "S3 Backup Server Agent",
		Kind:        "backup",
		Capability:  "s3-backup-check",
		Status:      label,
		Tone:        tone,
		Ready:       ready,
		Configured:  status.Backup.S3.Ready,
		Available:   hasCapability,
		ConfigRoute: "/agent/config/s3",
		WorkRoute:   "/queue/jobs",
		JobType:     "s3-backup-check",
	}
}

func bitwardenSSHAgent(status ops.BitwardenSSHStatus) AgentDescriptor {
	label := "Needs SSH_AUTH_SOCK"
	tone := "warn"
	if status.Ready {
		label = "SSH agent ready"
		tone = "ok"
	} else if status.SSHAuthSockConfigured && !status.SSHAuthSockExists {
		label = "Socket missing"
	} else if status.SSHAuthSockExists && !status.SSHAuthSockIsSocket {
		label = "Not a socket"
	}
	return AgentDescriptor{
		ID:         "bitwarden-ssh-ops",
		Name:       "Bitwarden SSH Ops Agent",
		Kind:       "ops",
		Capability: "ssh operations preflight",
		Status:     label,
		Tone:       tone,
		Ready:      status.Ready,
		Configured: status.SSHAuthSockConfigured,
		Available:  status.Ready,
		Planned:    true,
	}
}
