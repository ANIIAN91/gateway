# Part 163 Local Research

## Findings

- `server.llmConfigRoot` already had the correct provider save behavior, but it was only reachable through HTTP.
- The Telegram bot owns its own `server.App`, so updating that App makes new plain chat messages use the selected backend immediately.
- `scripts/telegram-bot.sh` starts the bot with `RESEARCHOPS_ENV_FILE`, allowing the switch to persist to ignored `.env`.

## Decision

Move LLM config update into exported `server.App` helpers and call them from Telegram `/llm` commands.
