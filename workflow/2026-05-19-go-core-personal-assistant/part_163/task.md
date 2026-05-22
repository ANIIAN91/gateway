# Part 163 Task

## MAGI Cycle

1. 审视：Telegram chat used the configured LLM provider, but provider switching required Web UI or `.env` edits.
2. 执行：add `/llm` status and provider-switch commands.
3. 提升：Telegram Interface Agent can choose OpenAI Chat, OpenAI Responses, or Local Codex from chat while preserving secret hygiene.

## Work Items

- Expose server-side LLM config read/update helpers for command reuse.
- Add Telegram `/llm` command routing and menu entry.
- Add tests for provider switch persistence and secret redaction.
- Update docs and final evidence.
