package llm

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Client struct {
	Provider     string
	BaseURL      string
	APIKey       string
	Model        string
	CodexCommand string
	CodexWorkdir string
	HTTPClient   *http.Client
}

var ErrInvalidMessages = errors.New("llm messages are required")

func (c Client) Chat(ctx context.Context, messages []Message) (string, error) {
	normalizedMessages, err := normalizeMessages(messages)
	if err != nil {
		return "", err
	}
	switch NormalizeProvider(c.Provider) {
	case ProviderLocalCodex:
		return c.codexChat(ctx, normalizedMessages)
	case ProviderOpenAIResponses:
		return c.responsesChat(ctx, normalizedMessages)
	}
	return c.chatCompletionsChat(ctx, normalizedMessages)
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
