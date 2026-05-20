# Part 58 Contract

## Goal

Make review-status distinguish Go runtime Telegram flags from local `.env`/shell Telegram preflight readiness.

## Scope

- Run the existing redacted Telegram check from `scripts/review-status.sh`.
- Print local Telegram preflight fields with a `telegram_local_` prefix.
- Keep Go runtime status fields unchanged.
- Keep secret values out of output.

## Acceptance

- `make review-status` prints `telegram_local_ready`.
- Explicit shell token/chat values produce `telegram_local_ready: true` even when `.env` has empty Telegram values.
- Go runtime Telegram fields remain separate.
- Full live acceptance and workflow doctor pass.
