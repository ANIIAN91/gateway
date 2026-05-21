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
	"strconv"
	"strings"
	"time"
)

type Handler func(ctx context.Context, text string) (string, error)

type Command struct {
	Command     string `json:"command"`
	Description string `json:"description"`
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
		if err := b.setMyCommands(ctx, client); err != nil {
			return err
		}
	}
	offset := 0
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		updates, err := b.getUpdates(ctx, client, offset)
		if err != nil {
			time.Sleep(2 * time.Second)
			continue
		}
		for _, update := range updates {
			offset = update.UpdateID + 1
			if update.Message.Text == "" {
				continue
			}
			if b.ChatID != "" && strconv.FormatInt(update.Message.Chat.ID, 10) != b.ChatID {
				continue
			}
			reply := "received"
			if b.Handler != nil {
				value, err := b.Handler(ctx, update.Message.Text)
				if err != nil {
					reply = err.Error()
				} else {
					reply = value
				}
			}
			_ = b.sendMessage(ctx, client, update.Message.Chat.ID, reply)
		}
	}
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
		return err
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

func (b Bot) getUpdates(ctx context.Context, client *http.Client, offset int) ([]update, error) {
	endpoint := fmt.Sprintf("%s?timeout=30&offset=%d", b.endpoint("getUpdates"), offset)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var decoded struct {
		OK     bool     `json:"ok"`
		Result []update `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return nil, err
	}
	if !decoded.OK {
		return nil, errors.New("telegram getUpdates returned ok=false")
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
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("telegram sendMessage failed: %s", resp.Status)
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

type update struct {
	UpdateID int `json:"update_id"`
	Message  struct {
		Text string `json:"text"`
		Chat struct {
			ID int64 `json:"id"`
		} `json:"chat"`
	} `json:"message"`
}
