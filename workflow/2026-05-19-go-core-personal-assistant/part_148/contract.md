# Part 148 Contract

## Objective

Split LLM provider implementations into focused files without changing runtime behavior.

## Scope

- Keep `Client.Chat` as the small provider dispatcher.
- Move OpenAI chat-completions behavior into its own file.
- Move OpenAI Responses behavior into its own file.
- Move Local Codex behavior into its own file.
- Preserve all public request/response contracts, provider names, tests, and safety defaults.
- Update workflow file-size audit and final handoff records.

## Non-Goals

- Do not change LLM provider semantics.
- Do not add new UI controls or endpoints.
- Do not run real external provider calls.
