# Part 156 Implementation

## Changes

- `Makefile` now has `telegram-start` and `telegram-stop`, and `local-start` / `local-stop` include the managed Telegram bot.
- `scripts/start-telegram-bot.sh` starts Telegram long polling in the background with `.env` loading, pid-file tracking, and a startup liveness check.
- `scripts/stop-telegram-bot.sh` stops the managed Telegram process group and cleans stale pid files.
- `scripts/restart-all-services.sh` is the fixed all-service restart path used by Telegram `/restart`.
- `go-core/cmd/researchops-gateway/telegram.go` queues the all-service restart in a detached process and replies before the bot restarts itself.
- `go-core/internal/telegram/bot.go` logs distinct `getUpdates` failures and preserves Telegram's upstream description while redacting tokens.
- `scripts/local-stack-status.sh` reports managed Telegram bot state.
- Command page, render checks, docs, and acceptance notes now describe `telegram-start`, `telegram-stop`, and all-service restart behavior.

## Safety

- Telegram `/restart` only executes the fixed repo-local `scripts/restart-all-services.sh`.
- The delayed restart allows Telegram to send the acknowledgement before the managed bot process is stopped.
- Token values are not printed; Telegram upstream errors are redacted before logging.
