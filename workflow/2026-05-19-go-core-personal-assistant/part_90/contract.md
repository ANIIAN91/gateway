# Part 90 Contract

## Goal

Add tests proving saved S3, Telegram Bot, and LLM configurations become usable, not only persisted and redacted.

## Scope

- Strengthen S3 config endpoint tests with runtime readiness evidence from `backup.CheckS3Config`.
- Strengthen LLM config endpoint tests by calling `/llm/chat` against a fake OpenAI-compatible server after saving config.
- Strengthen Telegram config endpoint tests with `telegram.CheckConfig` and `/status` evidence after saving config.
- Update workflow and acceptance records.

## Non-goals

- No real S3 provider call.
- No real Telegram polling.
- No real external LLM provider call.

## Acceptance

- Go server tests fail if saved S3 config is not ready for local check.
- Go server tests fail if saved LLM config is not used by `/llm/chat`.
- Go server tests fail if saved Telegram config is not ready for local bot preflight/status.
- Full Go tests, live acceptance, secret scan, and handoff-check pass.
