package server

import (
	"context"
	"slices"
	"strings"
	"time"

	"researchops-gateway-go/internal/config"
	"researchops-gateway-go/internal/llm"
	"researchops-gateway-go/internal/ops"
	"researchops-gateway-go/internal/store"
)

func (a *App) agentRegistry(ctx context.Context) AgentsResponse {
	cfg := a.configSnapshot()
	status, err := a.Status(ctx, StatusOptions{IncludeConfig: true})
	if err != nil {
		custom, customErr := a.customAgentDescriptors(ctx)
		resp := AgentsResponse{
			Agents: []AgentDescriptor{
				coreGatewayAgent(),
				bitwardenSSHAgent(ops.CheckBitwardenSSHConfig(cfg.SSHAuthSock, cfg.BWSession)),
			},
			ExecutorError: err.Error(),
		}
		resp.Agents = append(resp.Agents, custom...)
		if customErr != nil {
			resp.RegistryError = customErr.Error()
		}
		return resp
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
		memoryCoreAgent(status.Memory),
		llmRuntimeAgent(cfg),
		telegramInterfaceAgent(status),
		s3BackupServerAgent(status, slices.Contains(jobTypes, "s3-backup-check")),
		bitwardenSSHAgent(status.Ops.Bitwarden),
	}
	customAgents, customErr := a.customAgentDescriptors(ctx)
	agents = append(agents, customAgents...)
	resp := AgentsResponse{
		Agents:   agents,
		Executor: strings.TrimSpace(capabilities.Executor),
	}
	if capErr != nil {
		resp.ExecutorError = capErr.Error()
	}
	if customErr != nil {
		resp.RegistryError = customErr.Error()
	}
	return resp
}

func (a *App) customAgentDescriptors(ctx context.Context) ([]AgentDescriptor, error) {
	profiles, err := a.Store.ListAgentProfiles(ctx, 200)
	if err != nil {
		return nil, err
	}
	agents := make([]AgentDescriptor, 0, len(profiles))
	for _, profile := range profiles {
		agents = append(agents, customAgentDescriptor(profile))
	}
	return agents, nil
}

func customAgentDescriptor(profile store.AgentProfile) AgentDescriptor {
	id := customAgentID(profile.ID)
	return AgentDescriptor{
		ID:          id,
		Name:        profile.Name,
		Kind:        profile.Kind,
		Capability:  profile.Capability,
		Status:      profile.Status,
		Tone:        profile.Tone,
		Configured:  true,
		Planned:     true,
		Custom:      true,
		MemoryScope: memoryScopeForAgent(id),
	}
}

func customAgentID(profileID string) string {
	return "custom-" + strings.TrimSpace(profileID)
}

func coreGatewayAgent() AgentDescriptor {
	id := "core-gateway"
	return AgentDescriptor{
		ID:          id,
		Name:        "Core Gateway Agent",
		Kind:        "core",
		Capability:  "tasks / queue / audit",
		Status:      "Active",
		Tone:        "ok",
		Ready:       true,
		Configured:  true,
		Available:   true,
		WorkRoute:   "/status",
		MemoryScope: memoryScopeForAgent(id),
	}
}

func memoryCoreAgent(status store.MemoryStats) AgentDescriptor {
	id := "memory-core"
	label := "Ready"
	tone := "ok"
	if status.Total == 0 {
		label = "Ready, empty"
		tone = "info"
	}
	return AgentDescriptor{
		ID:          id,
		Name:        "Memory Core Agent",
		Kind:        "memory",
		Capability:  "memory_search / memory_get",
		Status:      label,
		Tone:        tone,
		Ready:       status.Ready,
		Configured:  true,
		Available:   true,
		WorkRoute:   "/memory",
		MemoryScope: memoryScopeForAgent(id),
	}
}

func llmRuntimeAgent(cfg config.Config) AgentDescriptor {
	id := "llm-runtime"
	status := llm.CheckConfigWithProvider(cfg.LLMProvider, cfg.LLMBaseURL, cfg.LLMAPIKey, cfg.LLMModel, cfg.LLMCodexCommand)
	configured := status.ModelConfigured && status.BaseURLConfigured
	ready := status.Ready
	label := "Needs API key"
	tone := "warn"
	if status.Provider == llm.ProviderLocalCodex {
		configured = true
		label = "Needs Codex CLI"
		if ready {
			label = "Local Codex ready"
			tone = "ok"
		}
	} else if ready {
		label = "Ready"
		tone = "ok"
	} else if !configured {
		label = "Needs model"
	}
	return AgentDescriptor{
		ID:          id,
		Name:        "LLM Runtime Agent",
		Kind:        "llm",
		Capability:  "llm/chat",
		Status:      label,
		Tone:        tone,
		Ready:       ready,
		Configured:  configured,
		Available:   true,
		ConfigRoute: "/agent/config/llm",
		WorkRoute:   "/llm/chat",
		MemoryScope: memoryScopeForAgent(id),
	}
}

func telegramInterfaceAgent(status StatusPayload) AgentDescriptor {
	id := "telegram-interface"
	ready := status.Telegram.BotTokenConfigured
	label := "Needs token"
	tone := "warn"
	if ready {
		label = "Configured"
		tone = "ok"
	}
	return AgentDescriptor{
		ID:          id,
		Name:        "Telegram Interface Agent",
		Kind:        "telegram",
		Capability:  "telegram polling",
		Status:      label,
		Tone:        tone,
		Ready:       ready,
		Configured:  ready,
		Available:   true,
		ConfigRoute: "/agent/config/telegram",
		MemoryScope: memoryScopeForAgent(id),
	}
}

func s3BackupServerAgent(status StatusPayload, hasCapability bool) AgentDescriptor {
	id := "s3-backup-server"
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
		ID:          id,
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
		MemoryScope: memoryScopeForAgent(id),
	}
}

func bitwardenSSHAgent(status ops.BitwardenSSHStatus) AgentDescriptor {
	id := "bitwarden-ssh-ops"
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
		ID:          id,
		Name:        "Bitwarden SSH Ops Agent",
		Kind:        "ops",
		Capability:  "ssh operations preflight",
		Status:      label,
		Tone:        tone,
		Ready:       status.Ready,
		Configured:  status.SSHAuthSockConfigured,
		Available:   status.Ready,
		Planned:     true,
		MemoryScope: memoryScopeForAgent(id),
	}
}

func memoryScopeForAgent(id string) string {
	id = strings.TrimSpace(id)
	if id == "" {
		return ""
	}
	return "agent:" + id
}
