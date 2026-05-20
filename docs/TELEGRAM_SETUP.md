# Telegram Setup

1. 找 BotFather 创建 Bot，拿到 token。
2. 给 Bot 发一条消息。
3. 获取 chat id，可以用 Telegram Bot API 或临时日志方式。
4. 设置环境变量：

```bash
export RESEARCHOPS_TELEGRAM_TOKEN="你的 token"
export RESEARCHOPS_TELEGRAM_CHAT_ID="你的 chat id"
export RESEARCHOPS_TELEGRAM_ENABLED=true
```

5. 启动：

```bash
python -m researchops_gateway daemon
```

没有 token 时，系统仍然可以用 CLI / FastAPI 运行，提醒输出到控制台。

## Go Core Telegram

Go 常驻核心也提供 Telegram 长轮询入口：

```bash
cd go-core
go run ./cmd/researchops-gateway telegram check
go run ./cmd/researchops-gateway --db ../data/gateway.sqlite telegram
```

`telegram check` 只检查本地环境配置，不联网、不输出 token。它会返回：

- `bot_token_configured`
- `bot_token_format`
- `chat_id_configured`
- `chat_filter_enabled`
- `ready`

支持：

- `/status`
- `/tasks` 或 `/today`
- 其他文本会创建为新任务
