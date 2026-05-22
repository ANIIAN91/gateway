# Part 159 Local Research

## Findings

- Part 156 added Telegram polling error logging.
- `logs/telegram-bot.log` can explain no-reply cases such as `getUpdates` conflicts.
- Operators still had to know the log path manually; `local-status` and `review-status` did not surface it.

## Decision

Print a bounded latest matching error line from the Telegram bot log. If no matching line exists, print `telegram_bot_recent_error: none`.
