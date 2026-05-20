# Part 63 Contract

## Goal

Make Telegram local preflight strict enough to reject malformed token formats and make the next setup step visible in review output.

## Scope

- Keep token values redacted.
- Treat recognizable BotFather-style token shape as the readiness requirement.
- Add review-status next-step guidance for missing or unrecognized local tokens.
- Update setup and acceptance docs.
- Do not require a live Telegram network call.

## Acceptance

- Missing token returns `ready: false`.
- Token without a colon returns `bot_token_format: unrecognized` and `ready: false`.
- Recognizable dummy token returns `ready: true` without printing the token.
- `make review-status` prints `telegram_next_step` when Telegram local setup is incomplete.
