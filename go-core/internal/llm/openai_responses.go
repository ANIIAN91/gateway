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

func (c Client) responsesChat(ctx context.Context, messages []Message) (string, error) {
	if c.APIKey == "" {
		return "", errors.New("llm api key is not configured")
	}
	if c.Model == "" {
		return "", errors.New("llm model is not configured")
	}
	base := strings.TrimRight(c.BaseURL, "/")
	if base == "" {
		base = "https://api.openai.com/v1"
	}
	payload, err := json.Marshal(map[string]any{
		"model": c.Model,
		"input": responseInput(messages),
	})
	if err != nil {
		return "", err
	}
	client := c.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 60 * time.Second}
	}

	var firstErr error
	for _, endpoint := range responsesEndpoints(base) {
		content, err := c.responsesAt(ctx, client, endpoint, payload)
		if err == nil {
			return content, nil
		}
		if firstErr == nil {
			firstErr = err
		}
	}
	return "", firstErr
}

func (c Client) responsesAt(ctx context.Context, client *http.Client, endpoint string, payload []byte) (string, error) {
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
	var decoded responsePayload
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return "", err
	}
	content := strings.TrimSpace(decoded.OutputText)
	if content != "" {
		return content, nil
	}
	for _, output := range decoded.Output {
		for _, item := range output.Content {
			if strings.TrimSpace(item.Text) != "" {
				return strings.TrimSpace(item.Text), nil
			}
		}
	}
	return "", errors.New("llm responses response had no output text")
}

type responsePayload struct {
	OutputText string `json:"output_text"`
	Output     []struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	} `json:"output"`
}

func responseInput(messages []Message) []map[string]string {
	input := make([]map[string]string, 0, len(messages))
	for _, message := range messages {
		input = append(input, map[string]string{
			"role":    message.Role,
			"content": message.Content,
		})
	}
	return input
}

func responsesEndpoints(base string) []string {
	if strings.HasSuffix(base, "/responses") {
		return []string{base}
	}
	if strings.HasSuffix(base, "/v1") {
		return []string{base + "/responses"}
	}
	return []string{base + "/responses", base + "/v1/responses"}
}
