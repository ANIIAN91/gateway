package telegram

import "testing"

func TestCheckConfigMissingToken(t *testing.T) {
	status := CheckConfig("", "")
	if status.BotTokenConfigured {
		t.Fatalf("token should not be configured: %#v", status)
	}
	if status.BotTokenFormat != "missing" {
		t.Fatalf("unexpected token format: %#v", status)
	}
	if status.Ready {
		t.Fatalf("missing token should not be ready: %#v", status)
	}
}

func TestCheckConfigConfiguredTokenWithoutExposingSecret(t *testing.T) {
	status := CheckConfig("123456:secret-value", "42")
	if !status.BotTokenConfigured || !status.ChatIDConfigured || !status.ChatFilterEnabled || !status.Ready {
		t.Fatalf("unexpected configured status: %#v", status)
	}
	if status.BotTokenFormat != "looks_valid" {
		t.Fatalf("unexpected token format: %#v", status)
	}
}

func TestCheckConfigUnrecognizedTokenFormat(t *testing.T) {
	status := CheckConfig("not-a-telegram-token", "")
	if status.BotTokenFormat != "unrecognized" {
		t.Fatalf("unexpected token format: %#v", status)
	}
	if !status.Ready {
		t.Fatalf("configured token should be ready for local startup: %#v", status)
	}
}
