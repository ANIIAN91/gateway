package llm

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func llmHTTPError(resp *http.Response) error {
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if detail := providerErrorDetail(raw); detail != "" {
		return fmt.Errorf("llm request failed: %s: %s", resp.Status, detail)
	}
	return fmt.Errorf("llm request failed: %s", resp.Status)
}

func providerErrorDetail(raw []byte) string {
	text := strings.TrimSpace(string(raw))
	if text == "" {
		return ""
	}
	var payload map[string]any
	if json.Unmarshal(raw, &payload) == nil {
		if detail := stringField(payload, "message"); detail != "" {
			return detail
		}
		if detail := stringField(payload, "detail"); detail != "" {
			return detail
		}
		if errValue, ok := payload["error"]; ok {
			if errText, ok := errValue.(string); ok {
				return strings.TrimSpace(errText)
			}
			if errObj, ok := errValue.(map[string]any); ok {
				if detail := stringField(errObj, "message"); detail != "" {
					return detail
				}
				if detail := stringField(errObj, "detail"); detail != "" {
					return detail
				}
			}
		}
	}
	return compactErrorOutput(text, 500)
}

func stringField(payload map[string]any, key string) string {
	value, ok := payload[key].(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(value)
}
