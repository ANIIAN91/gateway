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
make telegram-check
make telegram-menu-check
make telegram-bot
```

`make telegram-check` 会加载仓库根目录 `.env`，然后运行 `telegram check`。如果当前 shell 已经导出了 `RESEARCHOPS_TELEGRAM_TOKEN` 或 `RESEARCHOPS_TELEGRAM_CHAT_ID`，这些显式导出值会优先于 `.env`，便于使用前端生成的一次性命令。它只检查本地环境配置，不联网、不输出 token。它会返回：

- `bot_token_configured`
- `bot_token_format`
- `chat_id_configured`
- `chat_filter_enabled`
- `ready`

`ready=true` 需要 token 存在并且本地格式看起来像 `数字:密钥`。`chat_id` 是可选过滤器；设置后 bot 只处理该 chat。

`make telegram-bot` 会以前台长轮询方式启动 bot；`make telegram-start` 会启动后台托管进程，`make telegram-stop` 会停止该进程。启动时会通过 Telegram Bot API `setMyCommands` 注册命令菜单。Telegram 客户端菜单不会自动从代码里的 handler 推断出来；BotFather、其他脚本、或同一 token 的旧进程再次调用 `setMyCommands` / `deleteMyCommands` 都会覆盖或清空菜单。客户端也可能缓存菜单，重启 bot 后需要重新打开聊天或等待刷新。`make telegram-menu-check` 会联网调用 Telegram Bot API `getMyCommands`，用脱敏 JSON 显示 Telegram 服务端当前保存的命令、期望命令、缺失命令和多余命令。`make telegram-menu-sync` 会先重新注册菜单再检查当前服务端菜单。

支持：

- `/help`
- `/commands`
- `/status`
- `/llm` 查看当前 LLM 聊天后端；`/llm chat` 切换到 OpenAI Chat，`/llm responses` 切换到 OpenAI Responses，`/llm codex` 切换到 Local Codex
- `/tasks` 或 `/today`
- `/task 任务标题` 会创建新任务
- `/remember 记忆内容` 会写入 `agent:telegram-interface` 范围的记忆
- `/memory 查询词` 会只搜索 Telegram Interface Agent 的记忆并显示可删除的短 ID；不带查询词时列出最近记忆
- `/forget 短ID` 会只删除 `agent:telegram-interface` 范围内匹配该 ID 的记忆；用自然语言时只列候选项，不会直接删除
- `/restart` 会把“重启全部本地服务”排入后台：Telegram 先回复确认，然后依次重启 Telegram bot、Go core、Python executor 和 Web frontend；新 bot 启动时会重新读取 `.env` 并注册命令菜单
- `/tools` 会列出当前 Python executor 暴露的运行工具
- 其他文本会作为普通 LLM 聊天处理，并只召回 `agent:telegram-interface` 范围内的记忆；如果 LLM API key 没有配置，会返回本地提示而不会创建任务
