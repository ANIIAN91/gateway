# Part 152 Contract

## Objective

Fix two user-visible runtime diagnostics: opaque LLM provider rejection text and Web task deletion network failures.

## Scope

- Preserve upstream remote LLM error details when providers return JSON `error.message`, `message`, or `detail` fields.
- Keep generic 401/403/404 frontend guidance only when no upstream detail exists.
- Allow browser CORS preflight for `DELETE` so task deletion and other DELETE endpoints work from the Web console.
- Add regression coverage for LLM upstream error details and DELETE CORS preflight.
- Update API docs and workflow handoff evidence.

## Non-Goals

- Do not expose stored local API keys or bot tokens.
- Do not change task deletion semantics.
- Do not alter LLM provider selection or retry behavior.
