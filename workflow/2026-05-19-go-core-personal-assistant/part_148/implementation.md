# Part 148 Implementation

## Changes

- `client.go` now contains `Client`, `Message`, `ErrInvalidMessages`, provider dispatch, and `normalizeMessages`.
- `openai_chat.go` contains OpenAI-compatible `/chat/completions` request, parser, and endpoint resolution.
- `openai_responses.go` contains `/responses` request, parser, output-text extraction, and endpoint resolution.
- `codex.go` contains local Codex execution, prompt construction, and compact error output.

## Safety

- The split keeps all provider methods private to the `llm` package.
- The Codex path still uses read-only ephemeral execution.
- Existing LLM tests continue to cover the same provider routes after the split.
