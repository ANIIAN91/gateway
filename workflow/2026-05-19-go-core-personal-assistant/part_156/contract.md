# Part 156 Contract

## Objective

Align restart semantics with the user's clarification that restart means all local services, including the Telegram bot process itself.

## Scope

- Add managed Telegram bot start/stop scripts and Make targets.
- Include the managed Telegram bot in `make local-start`, `make local-stop`, and `make local-restart`.
- Change Telegram `/restart` to queue a background all-service restart after sending a reply, so the bot can restart itself safely.
- Surface Telegram long-polling upstream errors in `logs/telegram-bot.log` without leaking tokens.
- Update Command page guidance, docs, local status output, and workflow evidence.

## Non-Goals

- Do not introduce a production service supervisor.
- Do not execute user-supplied shell from Telegram.
- Do not expose Telegram tokens or LLM API keys in logs, replies, status output, or docs.
