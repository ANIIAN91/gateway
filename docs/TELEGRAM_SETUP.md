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
