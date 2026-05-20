package llm

import "testing"

func TestCheckConfigMissingKey(t *testing.T) {
	status := CheckConfig("https://api.openai.com/v1", "", "gpt-4o-mini")
	if !status.BaseURLConfigured || status.BaseURLHost != "api.openai.com" {
		t.Fatalf("unexpected base url status: %#v", status)
	}
	if status.APIKeyConfigured {
		t.Fatalf("api key should not be configured: %#v", status)
	}
	if status.Ready {
		t.Fatalf("missing api key should not be ready: %#v", status)
	}
}

func TestCheckConfigReadyWithoutExposingKey(t *testing.T) {
	status := CheckConfig("https://code.aniian.com", "secret-key", "gpt-5.5")
	if !status.Ready || !status.APIKeyConfigured || !status.ModelConfigured {
		t.Fatalf("unexpected ready status: %#v", status)
	}
	if status.BaseURLHost != "code.aniian.com" {
		t.Fatalf("unexpected base url host: %#v", status)
	}
	if status.Model != "gpt-5.5" {
		t.Fatalf("unexpected model: %#v", status)
	}
}

func TestCheckConfigInvalidBaseURL(t *testing.T) {
	status := CheckConfig("not a url", "secret-key", "gpt-5.5")
	if status.BaseURLHost != "invalid" {
		t.Fatalf("unexpected base url host: %#v", status)
	}
}
