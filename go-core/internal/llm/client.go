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

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Client struct {
	BaseURL    string
	APIKey     string
	Model      string
	HTTPClient *http.Client
}

var ErrInvalidMessages = errors.New("llm messages are required")

func (c Client) Chat(ctx context.Context, messages []Message) (string, error) {
	normalizedMessages, err := normalizeMessages(messages)
	if err != nil {
		return "", err
	}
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
		"model":    c.Model,
		"messages": normalizedMessages,
	})
	if err != nil {
		return "", err
	}
	client := c.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 60 * time.Second}
	}

	content, err := c.chatAt(ctx, client, base+"/chat/completions", payload)
	if err == nil {
		return content, nil
	}
	if !strings.HasSuffix(base, "/v1") {
		fallbackContent, fallbackErr := c.chatAt(ctx, client, base+"/v1/chat/completions", payload)
		if fallbackErr == nil {
			return fallbackContent, nil
		}
	}
	return "", err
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

func normalizeMessages(messages []Message) ([]Message, error) {
	if len(messages) == 0 {
		return nil, ErrInvalidMessages
	}
	normalized := make([]Message, 0, len(messages))
	for i, message := range messages {
		role := strings.TrimSpace(message.Role)
		content := strings.TrimSpace(message.Content)
		if role == "" {
			return nil, fmt.Errorf("%w: message %d role is required", ErrInvalidMessages, i)
		}
		if content == "" {
			return nil, fmt.Errorf("%w: message %d content is required", ErrInvalidMessages, i)
		}
		normalized = append(normalized, Message{Role: role, Content: content})
	}
	return normalized, nil
}
