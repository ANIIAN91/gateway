package executor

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

type Result struct {
	OK         bool           `json:"ok"`
	Message    string         `json:"message"`
	TaskID     *string        `json:"task_id,omitempty"`
	EvidenceID *string        `json:"evidence_id,omitempty"`
	Data       map[string]any `json:"data,omitempty"`
}

type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

func (c Client) Run(ctx context.Context, jobType string, input string) (Result, error) {
	if strings.TrimSpace(jobType) == "" {
		return Result{}, errors.New("job_type is required")
	}
	base := strings.TrimRight(c.BaseURL, "/")
	if base == "" {
		base = "http://127.0.0.1:8000"
	}
	body := map[string]any{
		"job_type": jobType,
		"input":    parseInput(input),
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return Result{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/executor/run", bytes.NewReader(payload))
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	client := c.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 120 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return Result{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Result{}, fmt.Errorf("python executor request failed: %s", resp.Status)
	}
	var decoded struct {
		Result Result `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return Result{}, err
	}
	return decoded.Result, nil
}

func parseInput(input string) map[string]any {
	if strings.TrimSpace(input) == "" {
		return map[string]any{}
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(input), &parsed); err == nil {
		return parsed
	}
	return map[string]any{"raw": input}
}
