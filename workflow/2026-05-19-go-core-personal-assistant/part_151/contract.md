# Part 151 Contract

## Objective

Make LLM runtime status provider-aware so Local Codex does not look like it requires remote API credentials.

## Scope

- Suppress remote base URL and API key configured flags when the active provider is `local-codex`.
- Keep the optional model override visible for Local Codex.
- Preserve OpenAI Chat and OpenAI Responses status behavior.
- Add regression coverage at the LLM status layer and HTTP `/status` layer.
- Update API docs and workflow evidence.

## Non-Goals

- Do not change LLM chat request execution.
- Do not remove stored remote provider values from `.env`.
- Do not change the LLM settings save endpoint payload contract.
