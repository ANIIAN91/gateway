package telegram

type ConfigStatus struct {
	BotTokenConfigured bool   `json:"bot_token_configured"`
	BotTokenFormat     string `json:"bot_token_format"`
	ChatIDConfigured   bool   `json:"chat_id_configured"`
	ChatFilterEnabled  bool   `json:"chat_filter_enabled"`
	Ready              bool   `json:"ready"`
}

func CheckConfig(token string, chatID string) ConfigStatus {
	tokenConfigured := token != ""
	format := tokenFormat(token)
	return ConfigStatus{
		BotTokenConfigured: tokenConfigured,
		BotTokenFormat:     format,
		ChatIDConfigured:   chatID != "",
		ChatFilterEnabled:  chatID != "",
		Ready:              tokenConfigured && format == "looks_valid",
	}
}

func tokenFormat(token string) string {
	if token == "" {
		return "missing"
	}
	for index, value := range token {
		if value != ':' {
			continue
		}
		if index == 0 || index == len(token)-1 {
			return "unrecognized"
		}
		return "looks_valid"
	}
	return "unrecognized"
}
