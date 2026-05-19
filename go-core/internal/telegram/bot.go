package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type Handler func(ctx context.Context, text string) (string, error)

type Bot struct {
	Token      string
	ChatID     string
	HTTPClient *http.Client
	Handler    Handler
}

func (b Bot) Run(ctx context.Context) error {
	if b.Token == "" {
		return errors.New("telegram token is not configured")
	}
	client := b.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 60 * time.Second}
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

func (b Bot) getUpdates(ctx context.Context, client *http.Client, offset int) ([]update, error) {
	endpoint := fmt.Sprintf("https://api.telegram.org/bot%s/getUpdates?timeout=30&offset=%d", url.PathEscape(b.Token), offset)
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
	endpoint := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", url.PathEscape(b.Token))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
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

type update struct {
	UpdateID int `json:"update_id"`
	Message  struct {
		Text string `json:"text"`
		Chat struct {
			ID int64 `json:"id"`
		} `json:"chat"`
	} `json:"message"`
}
