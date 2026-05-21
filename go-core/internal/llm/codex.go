package llm

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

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
