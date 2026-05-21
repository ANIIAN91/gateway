# Part 147 Implementation

## Changes

- `go-core/internal/llm` now normalizes:
  - `openai-compatible` for `/v1/chat/completions`
  - `openai-responses` for `/v1/responses`
  - `local-codex` for local Codex CLI execution
- OpenAI-compatible calls accept root, `/v1`, or full `/v1/chat/completions` base URLs.
- Responses calls accept root, `/v1`, or full `/v1/responses` base URLs and parse `output_text` or output-array text.
- Local Codex calls use `codex exec --sandbox read-only --ephemeral --output-last-message`.
- `/agent/config/llm`, `/status.llm`, CLI `llm check`, review-status, and frontend types carry provider state and Codex availability.
- The LLM page provider control now shows OpenAI Chat, OpenAI Responses, and Local Codex choices.
- The LLM page no longer renders the Agent Memory Scope selector; API `memory_scope` remains supported.

## Safety

- API keys are still never returned in config/status responses.
- Local Codex readiness is based on command availability and does not require an API key.
- Codex is invoked in read-only ephemeral mode from the configured workdir.
- The no-secret acceptance path still avoids live provider calls.
