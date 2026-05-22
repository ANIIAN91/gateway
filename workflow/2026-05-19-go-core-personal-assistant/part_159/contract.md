# Part 159 Contract

## Objective

Improve Telegram no-reply diagnostics by surfacing the managed bot log path and latest relevant error in status commands.

## Scope

- Add Telegram bot log status to `make local-status`.
- Add Telegram bot log status to `make review-status`.
- Update acceptance/runbook/review docs and workflow evidence.

## Non-Goals

- Do not change Telegram runtime behavior.
- Do not expose Telegram tokens, chat IDs, or message content.
- Do not add a new logging backend.
