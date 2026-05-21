# Part 147 Contract

## Objective

Make LLM provider selection explicit, compatible, and simpler for normal chat.

## Scope

- Add a local Codex LLM provider that routes `/llm/chat` through the local Codex CLI instead of API credentials.
- Add an OpenAI Responses provider mode for `/v1/responses` alongside the existing chat-completions mode.
- Accept compatible base URL forms, including root URLs, `/v1`, and full endpoint URLs.
- Keep API keys optional when Local Codex is selected and preserve redacted config/status responses.
- Remove the Agent Memory Scope selector from the Web LLM chat page while keeping API-level `memory_scope` support for advanced callers.
- Add focused tests for provider routing and saved config usability.

## Non-Goals

- Do not remove Memory Core, Agent-scoped memory, or API `memory_scope`.
- Do not run real external LLM provider calls in no-secret acceptance.
- Do not grant Codex write access from the gateway.
