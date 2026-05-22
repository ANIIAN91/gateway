# Part 156 Local Research

## Findings

- `make local-restart` was implemented as `local-stop local-start`, but those targets only managed Go core, Python executor, and Web frontend.
- `logs/telegram-bot.pid` pointed to a stale pid, and `ps` showed no managed Telegram bot process.
- The existing foreground `make telegram-bot` path loaded `.env` and registered the command menu, but it did not provide a detached pid-managed service lifecycle.
- Telegram `/restart` could not synchronously stop the Telegram process and still send a final post-restart reply. It needs a delayed background restart after the acknowledgement is sent.
- `Bot.Run` retried `getUpdates` errors silently and discarded Telegram's `description` field, making conflict/no-reply cases hard to diagnose.

## Design Choice

Use the existing project script pattern instead of adding a new supervisor:

- `scripts/start-telegram-bot.sh` starts the bot detached and writes `logs/telegram-bot.pid`.
- `scripts/stop-telegram-bot.sh` kills the managed bot process group and removes stale pid files.
- `scripts/restart-all-services.sh` runs `local-stop`, `local-start`, and `local-status` from a detached process.
- `/restart` starts `restart-all-services.sh` with a short delay and returns an acknowledgement immediately.
