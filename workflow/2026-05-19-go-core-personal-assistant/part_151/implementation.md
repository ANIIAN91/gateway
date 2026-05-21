# Part 151 Implementation

## Changes

- `go-core/internal/llm/status.go` now clears remote `base_url_configured`, `base_url_host`, and `api_key_configured` status fields for `local-codex`.
- `go-core/internal/llm/status_test.go` now seeds stale remote values and verifies Local Codex ignores them while keeping model override status.
- `go-core/internal/server/status_test.go` now verifies `/status.llm` has provider-aware Local Codex flags without returning secrets.
- `docs/API.md` documents that Local Codex mode reports API key and base URL as not configured because they are not required.

## Safety

- Saved `.env` values are not deleted; switching back to an OpenAI provider can still reuse saved remote settings.
- LLM provider execution code is unchanged.
- Status responses still never return secret values.
