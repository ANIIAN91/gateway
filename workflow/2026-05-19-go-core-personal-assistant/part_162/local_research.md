# Part 162 Local Research

## Findings

- `make local-status` reports `llm_runtime_provider: local-codex`.
- `make telegram-menu-check` completed in about 2 seconds, so Telegram API command-menu access was not the primary observed bottleneck.
- A direct `/llm/chat` request with `include_memory:false` completed in 13.39 seconds and returned `pong`.
- `telegram.Bot.Run` handled updates sequentially, so a slow plain-chat LLM call blocks processing of following updates.

## Decision

Keep sequential handling for safety, but make the slow path visible and show Telegram typing feedback while Local Codex is generating.
