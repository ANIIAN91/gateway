# Part 155 Implementation

## Changes

- `go-core/cmd/researchops-gateway/telegram.go` adds `/restart`, provider-error guidance, and a fixed local service restart helper.
- `go-core/internal/config/localenv.go` adds `.env` readback so the Telegram bot can reload saved LLM values without exposing secrets.
- `go-core/internal/server/agent_config.go` exposes `ReloadLLMConfigFromEnvFile` for in-process LLM client refresh.
- `go-core/internal/telegram/bot.go` exposes `RegisterCommands` so CLI/menu sync and restart can call `setMyCommands`.
- `Makefile` adds `local-restart` and `telegram-menu-sync`.
- `scripts/telegram-bot.sh` starts the bot with `RESEARCHOPS_ENV_FILE` so `/restart` knows the saved local config path.
- Command page and docs list menu sync, local restart, and `/restart`.

## Safety

- `/restart` executes a fixed local Make target from the repo root; it does not evaluate user-supplied text.
- Telegram replies and menu checks remain redacted.
- The running Telegram bot process was restarted locally after the code change so the new handler is live.
