# Part 148 Task

## Inspect

Part 147 made LLM provider selection correct, but `go-core/internal/llm/client.go` now carried chat-completions, responses, and Local Codex logic in one file. That was still under the hard line limit, but it made the next provider harder to add safely.

## Execute

- Keep shared client types, dispatch, and message validation in `client.go`.
- Move chat-completions request/parse/endpoint logic to `openai_chat.go`.
- Move responses request/parse/endpoint logic to `openai_responses.go`.
- Move Codex command execution and prompt/error helpers to `codex.go`.

## Improve

Future LLM provider work can now touch one file per provider instead of editing a mixed implementation file.
