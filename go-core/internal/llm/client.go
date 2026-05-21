package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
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
		"messages": normalizedMessages,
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

func (c Client) codexChat(ctx context.Context, messages []Message) (string, error) {
	command := normalizeCodexCommand(c.CodexCommand)
	if _, err := exec.LookPath(command); err != nil {
		return "", fmt.Errorf("local codex command is not available: %s", command)
	}
	outFile, err := os.CreateTemp("", "researchops-codex-*.txt")
	if err != nil {
		return "", err
	}
	outPath := outFile.Name()
	_ = outFile.Close()
	defer os.Remove(outPath)

	args := []string{"exec", "--sandbox", "read-only", "--ephemeral", "--output-last-message", outPath}
	if strings.TrimSpace(c.Model) != "" {
		args = append(args, "-m", strings.TrimSpace(c.Model))
	}
	if workdir := strings.TrimSpace(c.CodexWorkdir); workdir != "" {
		args = append(args, "-C", filepath.Clean(workdir))
	}
	args = append(args, codexPrompt(messages))
	cmd := exec.CommandContext(ctx, command, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("local codex request failed: %v: %s", err, compactErrorOutput(string(output), 500))
	}
	content, err := os.ReadFile(outPath)
	if err != nil {
		return "", err
	}
	reply := strings.TrimSpace(string(content))
	if reply == "" {
		reply = strings.TrimSpace(string(output))
	}
	if reply == "" {
		return "", errors.New("local codex returned an empty response")
	}
	return reply, nil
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

func chatCompletionEndpoints(base string) []string {
	if strings.HasSuffix(base, "/chat/completions") {
		return []string{base}
	}
	if strings.HasSuffix(base, "/v1") {
		return []string{base + "/chat/completions"}
	}
	return []string{base + "/chat/completions", base + "/v1/chat/completions"}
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

func codexPrompt(messages []Message) string {
	lines := []string{
		"You are the LLM backend for ResearchOps Gateway.",
		"Answer the user's conversation directly.",
		"Do not edit files, run commands, or change the workspace.",
		"Return only the assistant reply.",
		"",
		"Conversation:",
	}
	for _, message := range messages {
		lines = append(lines, strings.ToUpper(message.Role)+": "+message.Content)
	}
	return strings.Join(lines, "\n")
}

func compactErrorOutput(value string, max int) string {
	value = strings.Join(strings.Fields(value), " ")
	if max <= 0 || len(value) <= max {
		return value
	}
	if max <= 3 {
		return value[:max]
	}
	return strings.TrimSpace(value[:max-3]) + "..."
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
