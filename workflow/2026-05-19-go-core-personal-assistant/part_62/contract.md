# Part 62 Contract

## Goal

Align non-secret LLM provider defaults with the user-supplied OpenAI-compatible provider and make runtime model drift visible during acceptance.

## Scope

- Update Go LLM base URL/model defaults.
- Update `.env.example` and docs examples for base URL/model only.
- Do not write or commit any real API key.
- Add focused config tests for defaults and compatibility env variables.
- Show Go runtime LLM model in local status and review status.

## Acceptance

- `make llm-check` reports `code.aniian.com` and `gpt-5.5` with no API key printed.
- `/status.config.llm_model` reports `gpt-5.5` after restarting Go core.
- Config tests pass.
- Full no-secret acceptance remains green.
