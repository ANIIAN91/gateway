package llm

import (
	"net/url"
	"os/exec"
	"strings"
)

const (
	ProviderOpenAICompatible = "openai-compatible"
	ProviderOpenAIResponses  = "openai-responses"
	ProviderLocalCodex       = "local-codex"
)

type ConfigStatus struct {
	Provider          string `json:"provider"`
	BaseURLConfigured bool   `json:"base_url_configured"`
	BaseURLHost       string `json:"base_url_host"`
	APIKeyConfigured  bool   `json:"api_key_configured"`
	ModelConfigured   bool   `json:"model_configured"`
	Model             string `json:"model"`
	CodexCommand      string `json:"codex_command,omitempty"`
	CodexAvailable    bool   `json:"codex_available"`
	Ready             bool   `json:"ready"`
}

func CheckConfig(baseURL string, apiKey string, model string) ConfigStatus {
	return CheckConfigWithProvider(ProviderOpenAICompatible, baseURL, apiKey, model, "codex")
}

func CheckConfigWithProvider(provider string, baseURL string, apiKey string, model string, codexCommand string) ConfigStatus {
	provider = NormalizeProvider(provider)
	baseURL = strings.TrimSpace(baseURL)
	apiKey = strings.TrimSpace(apiKey)
	model = strings.TrimSpace(model)
	codexCommand = normalizeCodexCommand(codexCommand)
	baseConfigured := baseURL != ""
	modelConfigured := model != ""
	apiKeyConfigured := apiKey != ""
	_, codexErr := exec.LookPath(codexCommand)
	codexAvailable := codexErr == nil
	ready := baseConfigured && modelConfigured && apiKeyConfigured
	if provider == ProviderLocalCodex {
		baseConfigured = false
		apiKeyConfigured = false
		baseURL = ""
		ready = codexAvailable
	}
	return ConfigStatus{
		Provider:          provider,
		BaseURLConfigured: baseConfigured,
		BaseURLHost:       baseURLHost(baseURL),
		APIKeyConfigured:  apiKeyConfigured,
		ModelConfigured:   modelConfigured,
		Model:             model,
		CodexCommand:      codexCommand,
		CodexAvailable:    codexAvailable,
		Ready:             ready,
	}
}

func NormalizeProvider(provider string) string {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "", ProviderOpenAICompatible, "openai", "openai-chat", "openai_chat", "chat-completions", "chat_completions":
		return ProviderOpenAICompatible
	case ProviderOpenAIResponses, "openai_responses", "responses":
		return ProviderOpenAIResponses
	case ProviderLocalCodex, "codex", "local_codex":
		return ProviderLocalCodex
	default:
		return ProviderOpenAICompatible
	}
}

func normalizeCodexCommand(command string) string {
	command = strings.TrimSpace(command)
	if command == "" {
		return "codex"
	}
	return command
}

func baseURLHost(value string) string {
	if value == "" {
		return "missing"
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" {
		return "invalid"
	}
	return parsed.Host
}
