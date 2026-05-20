# Part 91 Contract

## Goal

Expose LLM runtime readiness in the central redacted `/status` payload so saved LLM configuration is visible like S3 and Telegram runtime configuration.

## Scope

- Add `status.llm` using the existing redacted `llm.CheckConfig` shape.
- Add Go test coverage that `/status.llm` reports readiness without exposing the API key.
- Add frontend type/UI visibility for runtime ready, model, and base URL host.
- Add smoke and review-status diagnostics for runtime LLM readiness.
- Update docs and workflow records.

## Non-goals

- No real provider LLM call in the default smoke path.
- No API key exposure in status, frontend, or diagnostics.
- No changes to LLM save semantics.

## Acceptance

- `/status` includes `llm.ready`, `llm.base_url_host`, `llm.api_key_configured`, and `llm.model`.
- Go status tests prove the LLM key is not exposed.
- Frontend render-check covers the new LLM runtime status labels.
- Live acceptance, secret scan, and handoff-check pass.
