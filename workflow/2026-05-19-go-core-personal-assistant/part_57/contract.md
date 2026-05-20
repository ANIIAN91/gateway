# Part 57 Contract

## Goal

Align the frontend Telegram generated command with project-level Telegram Make targets.

## Scope

- Replace direct `go run` Telegram command guidance in the frontend with `make telegram-check` and `make telegram-bot`.
- Ensure explicitly exported Telegram token/chat values win over empty `.env` values for the generated one-off command.
- Keep token/chat values out of committed files and status outputs.
- Extend smoke markers so the frontend command cannot drift back to direct `go run` unnoticed.

## Acceptance

- Frontend generated command contains `make telegram-check` and `make telegram-bot`.
- `make telegram-check` returns `ready: true` when explicit env values are provided even if `.env` has empty Telegram values.
- Frontend build, live smoke, workflow doctor, and acceptance pass.
