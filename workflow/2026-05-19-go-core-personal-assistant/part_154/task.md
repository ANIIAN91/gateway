# Part 154 Task

## Inspect

Part 151 made Local Codex status ignore remote API key and base URL flags, and Part 147 made the UI hide remote fields when Local Codex is selected. The remaining weak point was the save boundary: the form still built one generic payload, so hidden remote values could be sent with a Local Codex save.

## Execute

- Add a provider-aware payload helper for LLM settings.
- Keep remote provider saves compatible with API key rotation and "keep current if blank".
- Keep Local Codex saves scoped to Codex command/workdir and optional model override.
- Initialize the LLM form from current config/status to avoid rendering OpenAI fields for an already configured Local Codex runtime.
- Add render-check assertions for Local Codex fields and payload omission.

## Improve

The LLM settings page now matches the provider contract more closely: Local Codex is a local provider path, while OpenAI-compatible providers own remote endpoint and API key fields.
