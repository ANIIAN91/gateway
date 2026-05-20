package llm

import (
	"net/url"
	"strings"
)

type ConfigStatus struct {
	BaseURLConfigured bool   `json:"base_url_configured"`
	BaseURLHost       string `json:"base_url_host"`
	APIKeyConfigured  bool   `json:"api_key_configured"`
	ModelConfigured   bool   `json:"model_configured"`
	Model             string `json:"model"`
	Ready             bool   `json:"ready"`
}

func CheckConfig(baseURL string, apiKey string, model string) ConfigStatus {
	baseURL = strings.TrimSpace(baseURL)
	apiKey = strings.TrimSpace(apiKey)
	model = strings.TrimSpace(model)
	baseConfigured := baseURL != ""
	modelConfigured := model != ""
	apiKeyConfigured := apiKey != ""
	return ConfigStatus{
		BaseURLConfigured: baseConfigured,
		BaseURLHost:       baseURLHost(baseURL),
		APIKeyConfigured:  apiKeyConfigured,
		ModelConfigured:   modelConfigured,
		Model:             model,
		Ready:             baseConfigured && modelConfigured && apiKeyConfigured,
	}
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
