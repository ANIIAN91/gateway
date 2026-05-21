# Part 147 Task

## Inspect

The LLM page exposed Agent Memory Scope controls inside ordinary chat, which made the page feel like an Agent/Memory administration surface. Local Codex also needed to be a real provider path, not an OpenAI-compatible request that can fail with API-key errors.

## Execute

- Add provider values for OpenAI Chat Completions, OpenAI Responses, and Local Codex.
- Route Local Codex through `codex exec --sandbox read-only --ephemeral`.
- Route Responses providers through `/responses` / `/v1/responses`.
- Support full endpoint URLs for both OpenAI API shapes.
- Remove the LLM page Memory Scope selector while preserving the `Use Memory` toggle and recalled-memory display.

## Improve

The LLM page now presents API shape and Local Codex as direct choices, while Agent-scoped memory remains an Agent/Memory concern unless an API caller explicitly sends `memory_scope`.
