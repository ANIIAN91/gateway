# Part 151 Task

## Inspect

`make llm-check` under `local-codex` could still report stale OpenAI-compatible base URL and API key flags as configured. That contradicted the provider contract: Local Codex readiness depends on the Codex command, not on remote API credentials.

## Execute

- Make `llm.CheckConfigWithProvider` clear base URL and API key status for `local-codex`.
- Keep `model_configured` and `model` visible because Local Codex may use the model as an override.
- Add unit coverage for stale remote credentials under Local Codex.
- Add `/status` coverage proving Local Codex status does not expose remote credential requirements.
- Document the provider-aware status behavior.

## Improve

Operator diagnostics now match the selected LLM provider, reducing confusion when switching between OpenAI-compatible endpoints and local Codex.
