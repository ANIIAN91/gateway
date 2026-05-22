package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Handler func(ctx context.Context, text string) (string, error)

type Command struct {
	Command     string `json:"command"`
	Description string `json:"description"`
}

type CommandMenuStatus struct {
	BotTokenConfigured bool     `json:"bot_token_configured"`
	APIReady           bool     `json:"api_ready"`
	Ready              bool     `json:"ready"`
	ExpectedCommands   []string `json:"expected_commands"`
	RegisteredCommands []string `json:"registered_commands"`
	MissingCommands    []string `json:"missing_commands"`
	UnexpectedCommands []string `json:"unexpected_commands"`
	Error              string   `json:"error,omitempty"`
}

type Bot struct {
	Token      string
	ChatID     string
	APIBaseURL string
	HTTPClient *http.Client
	Handler    Handler
	Commands   []Command
}

func (b Bot) Run(ctx context.Context) error {
	if b.Token == "" {
		return errors.New("telegram token is not configured")
	}
	client := b.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 60 * time.Second}
	}
	if len(b.Commands) > 0 {
		if err := b.registerCommands(ctx, client); err != nil {
			return err
		}
	}
	offset := 0
	lastPollError := ""
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		updates, err := b.getUpdates(ctx, client, offset)
		if err != nil {
			message := err.Error()
			if message != lastPollError {
				fmt.Fprintf(os.Stderr, "%s telegram getUpdates failed: %s\n", telegramLogTime(), message)
				lastPollError = message
			}
			time.Sleep(2 * time.Second)
			continue
		}
		lastPollError = ""
		for _, update := range updates {
			offset = update.UpdateID + 1
			if update.Message.Text == "" {
				continue
			}
			if b.ChatID != "" && strconv.FormatInt(update.Message.Chat.ID, 10) != b.ChatID {
				continue
			}
			started := time.Now()
			if isPlainChatText(update.Message.Text) {
				b.notifyChatAction(client, update.Message.Chat.ID, "typing")
			}
			reply := "received"
			handlerStarted := time.Now()
			if b.Handler != nil {
				value, err := b.Handler(ctx, update.Message.Text)
				if err != nil {
					reply = err.Error()
				} else {
					reply = value
				}
			}
			handlerElapsed := time.Since(handlerStarted)
			sendStarted := time.Now()
			if err := b.sendMessage(ctx, client, update.Message.Chat.ID, reply); err != nil {
				fmt.Fprintf(os.Stderr, "%s telegram sendMessage failed: update_id=%d error=%s\n", telegramLogTime(), update.UpdateID, err)
			}
			fmt.Fprintf(
				os.Stderr,
				"%s telegram update processed: update_id=%d kind=%s handler_ms=%d send_ms=%d total_ms=%d\n",
				telegramLogTime(),
				update.UpdateID,
				messageKind(update.Message.Text),
				handlerElapsed.Milliseconds(),
				time.Since(sendStarted).Milliseconds(),
				time.Since(started).Milliseconds(),
			)
		}
	}
}

func (b Bot) RegisterCommands(ctx context.Context) error {
	client := b.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	return b.registerCommands(ctx, client)
}

func (b Bot) registerCommands(ctx context.Context, client *http.Client) error {
	if len(b.Commands) == 0 {
		return nil
	}
	return b.setMyCommands(ctx, client)
}

func (b Bot) setMyCommands(ctx context.Context, client *http.Client) error {
	body, err := json.Marshal(map[string]any{"commands": b.Commands})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.endpoint("setMyCommands"), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return redactTelegramError(err, b.Token)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("telegram setMyCommands failed: %s %s", resp.Status, strings.TrimSpace(string(data)))
	}
	var decoded struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	if !decoded.OK {
		if strings.TrimSpace(decoded.Description) == "" {
			decoded.Description = "telegram setMyCommands returned ok=false"
		}
		return errors.New(decoded.Description)
	}
	return nil
}

func (b Bot) CheckCommandMenu(ctx context.Context) CommandMenuStatus {
	status := CommandMenuStatus{
		BotTokenConfigured: b.Token != "",
		ExpectedCommands:   commandNames(b.Commands),
	}
	if b.Token == "" {
		status.Error = "telegram token is not configured"
		return status
	}
	client := b.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	commands, err := b.getMyCommands(ctx, client)
	if err != nil {
		status.Error = redactTelegramToken(err.Error(), b.Token)
		return status
	}
	status.APIReady = true
	status.RegisteredCommands = commandNames(commands)
	status.MissingCommands = missingCommands(status.ExpectedCommands, status.RegisteredCommands)
	status.UnexpectedCommands = missingCommands(status.RegisteredCommands, status.ExpectedCommands)
	status.Ready = len(status.MissingCommands) == 0 && len(status.UnexpectedCommands) == 0
	return status
}

func (b Bot) getMyCommands(ctx context.Context, client *http.Client) ([]Command, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, b.endpoint("getMyCommands"), nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, redactTelegramError(err, b.Token)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("telegram getMyCommands failed: %s %s", resp.Status, strings.TrimSpace(string(data)))
	}
	var decoded struct {
		OK          bool      `json:"ok"`
		Result      []Command `json:"result"`
		Description string    `json:"description"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		return nil, err
	}
	if !decoded.OK {
		if strings.TrimSpace(decoded.Description) == "" {
			decoded.Description = "telegram getMyCommands returned ok=false"
		}
		return nil, errors.New(decoded.Description)
	}
	return decoded.Result, nil
}

func (b Bot) getUpdates(ctx context.Context, client *http.Client, offset int) ([]update, error) {
	endpoint := fmt.Sprintf("%s?timeout=30&offset=%d", b.endpoint("getUpdates"), offset)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, redactTelegramError(err, b.Token)
	}
	defer resp.Body.Close()
	var decoded struct {
		OK          bool     `json:"ok"`
		Result      []update `json:"result"`
		Description string   `json:"description"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return nil, err
	}
	if !decoded.OK {
		description := strings.TrimSpace(decoded.Description)
		if description == "" {
			description = "telegram getUpdates returned ok=false"
		}
		return nil, errors.New(redactTelegramToken(description, b.Token))
	}
	return decoded.Result, nil
}

func (b Bot) sendMessage(ctx context.Context, client *http.Client, chatID int64, text string) error {
	body, _ := json.Marshal(map[string]any{"chat_id": chatID, "text": text})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.endpoint("sendMessage"), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return redactTelegramError(err, b.Token)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("telegram sendMessage failed: %s", resp.Status)
	}
	return nil
}

func (b Bot) notifyChatAction(client *http.Client, chatID int64, action string) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := b.sendChatAction(ctx, client, chatID, action); err != nil {
			fmt.Fprintf(os.Stderr, "%s telegram sendChatAction failed: %s\n", telegramLogTime(), err)
		}
	}()
}

func (b Bot) sendChatAction(ctx context.Context, client *http.Client, chatID int64, action string) error {
	body, _ := json.Marshal(map[string]any{"chat_id": chatID, "action": action})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, b.endpoint("sendChatAction"), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return redactTelegramError(err, b.Token)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("telegram sendChatAction failed: %s", resp.Status)
	}
	return nil
}

func (b Bot) endpoint(method string) string {
	base := strings.TrimRight(b.APIBaseURL, "/")
	if base == "" {
		base = "https://api.telegram.org"
	}
	return fmt.Sprintf("%s/bot%s/%s", base, url.PathEscape(b.Token), method)
}

func commandNames(commands []Command) []string {
	names := make([]string, 0, len(commands))
	for _, command := range commands {
		if name := strings.TrimSpace(command.Command); name != "" {
			names = append(names, name)
		}
	}
	return names
}

func missingCommands(expected []string, actual []string) []string {
	actualSet := map[string]bool{}
	for _, command := range actual {
		actualSet[command] = true
	}
	missing := []string{}
	for _, command := range expected {
		if !actualSet[command] {
			missing = append(missing, command)
		}
	}
	return missing
}

func redactTelegramError(err error, token string) error {
	if err == nil {
		return nil
	}
	return errors.New(redactTelegramToken(err.Error(), token))
}

func redactTelegramToken(value string, token string) string {
	token = strings.TrimSpace(token)
	if token == "" {
		return value
	}
	value = strings.ReplaceAll(value, token, "<telegram-token>")
	return strings.ReplaceAll(value, url.PathEscape(token), "<telegram-token>")
}

func isPlainChatText(text string) bool {
	text = strings.TrimSpace(text)
	return text != "" && !strings.HasPrefix(text, "/")
}

func messageKind(text string) string {
	if isPlainChatText(text) {
		return "chat"
	}
	if strings.HasPrefix(strings.TrimSpace(text), "/") {
		return "command"
	}
	return "other"
}

func telegramLogTime() string {
	return time.Now().Format(time.RFC3339)
}

type update struct {
	UpdateID int `json:"update_id"`
	Message  struct {
		Text string `json:"text"`
		Chat struct {
			ID int64 `json:"id"`
		} `json:"chat"`
	} `json:"message"`
}
