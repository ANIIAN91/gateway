# Part 55 Contract

## Goal

Add a safe Telegram Bot local preflight before long polling starts.

## Scope

- Provide a Go CLI command that checks Telegram environment configuration.
- Do not call Telegram's network API.
- Do not print token or chat id values.
- Connect the preflight to the frontend generated command and setup docs.

## Acceptance

- `go run ./cmd/researchops-gateway telegram check` returns JSON with redacted configuration status.
- Missing token returns `ready: false`.
- Configured token returns `ready: true` without printing the token or chat id.
- Go tests, frontend build, and live smoke pass.
