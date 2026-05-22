# Part 162 Contract

## Objective

Diagnose and improve the Telegram slow-reply experience without weakening safety.

## Scope

- Measure whether the current delay is Telegram API latency or LLM generation latency.
- Add Telegram bot logs that separate handler, send, and total per-update time.
- Show Telegram typing feedback for plain chat while LLM generation is running.

## Non-Goals

- Do not parallelize command/task/memory mutation handling.
- Do not change the configured LLM provider or credentials.
- Do not log Telegram message text or secrets.
