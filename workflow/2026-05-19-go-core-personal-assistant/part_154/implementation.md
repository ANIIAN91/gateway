# Part 154 Implementation

## Changes

- `frontend/src/components/dashboard/LLMPanel.tsx` exports `buildLLMConfigPayload`.
- Local Codex payloads include `provider`, `model`, `codex_command`, and `codex_workdir` only.
- Remote OpenAI-compatible payloads include `provider`, `base_url`, `model`, and only include `api_key` when the field is non-empty.
- LLM settings state now initializes from `llmConfig` and runtime status before effects run, so preloaded Local Codex config renders Codex fields immediately.
- `frontend/src/api.ts` allows `base_url` to be omitted in `LLMConfigPayload`.
- `frontend/scripts/render-check.mjs` validates Local Codex rendered fields and confirms hidden remote fields are absent from the Local Codex payload.

## Safety

- Existing saved remote values are preserved by omission rather than overwritten.
- API keys remain write-only and are not returned by status/config reads.
- Backend config behavior is unchanged.
