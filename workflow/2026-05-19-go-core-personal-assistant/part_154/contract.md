# Part 154 Contract

## Objective

Make the Web LLM settings save path provider-aware so Local Codex does not send or render remote API credentials.

## Scope

- Build LLM config payloads according to the selected provider.
- Omit `base_url` and `api_key` when saving `local-codex`.
- Preserve remote provider behavior: send base URL/model and send API key only when the user typed one.
- Seed the initial LLM settings form from the loaded config/status so Local Codex does not flash OpenAI fields.
- Add render-check coverage for the Local Codex field boundary and payload shape.
- Update workflow and final evidence.

## Non-Goals

- Do not delete existing saved remote LLM credentials when Local Codex is selected.
- Do not change the backend config endpoint contract.
- Do not change Local Codex execution permissions.
