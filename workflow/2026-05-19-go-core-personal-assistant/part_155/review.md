# Part 155 Review

## Findings

- Pass: Telegram help/menu includes `/restart`.
- Pass: Telegram menu sync reports `restart` registered and no missing/unexpected commands.
- Pass: LLM 401 status-only errors now tell the user to fix the API key in LLM Settings and send `/restart`.
- Pass: The restart path is fixed to `make local-restart`, not user-controlled shell.

## Residual Risk

- `/restart` restarts the managed local Go/Python/Web services and refreshes the current Telegram bot runtime. It does not replace the Telegram polling process itself during the same reply because the bot must remain alive long enough to send the result message.

## Verification

- `cd go-core && go test ./cmd/researchops-gateway ./internal/config ./internal/server ./internal/telegram`
- `cd frontend && npm run build && npm run render-check`
- `make telegram-menu-sync`
