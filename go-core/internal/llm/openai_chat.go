package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

func (c Client) chatCompletionsChat(ctx context.Context, messages []Message) (string, error) {
	if c.APIKey == "" {
		return "", errors.New("llm api key is not configured")
	}
	if c.Model == "" {
		return "", errors.New("llm model is not configured")
	}
	base := strings.TrimRight(c.BaseURL, "/")
	if base == "" {
		base = "https://code.aniian.com"
	}
	payload, err := json.Marshal(map[string]any{
		"model":    c.Model,
		"messages": messages,
	})
	if err != nil {
		return "", err
	}
	client := c.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 60 * time.Second}
	}

	var firstErr error
	for _, endpoint := range chatCompletionEndpoints(base) {
		content, err := c.chatAt(ctx, client, endpoint, payload)
		if err == nil {
			return content, nil
		}
		if firstErr == nil {
			firstErr = err
		}
	}
	return "", firstErr
}

func (c Client) chatAt(ctx context.Context, client *http.Client, endpoint string, payload []byte) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("llm request failed: %s", resp.Status)
	}
	var decoded struct {
		Choices []struct {
			Message Message `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return "", err
	}
	if len(decoded.Choices) == 0 {
		return "", errors.New("llm response had no choices")
	}
	return decoded.Choices[0].Message.Content, nil
}

func chatCompletionEndpoints(base string) []string {
	if strings.HasSuffix(base, "/chat/completions") {
		return []string{base}
	}
	if strings.HasSuffix(base, "/v1") {
		return []string{base + "/chat/completions"}
	}
	return []string{base + "/chat/completions", base + "/v1/chat/completions"}
}
