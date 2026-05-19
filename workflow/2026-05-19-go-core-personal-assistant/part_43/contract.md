# Part 43 Contract

## Name

Telegram frontend settings/status surface.

## MAGI Position

- 审视: User found that the frontend at `http://127.0.0.1:5173/` did not expose Telegram bot settings.
- 执行: Add a safe Telegram status/settings panel backed by non-secret Go status fields.
- 提升: Explain and encode the security boundary: Telegram tokens stay in `.env` or shell runtime, not browser storage.

## Responsibilities

- Add non-secret Telegram config status to Go `/status`.
- Ensure Telegram token and chat id values are not exposed.
- Add a frontend Telegram tab.
- Show configuration state and runtime command.
- Update review/status docs and acceptance checklist.
- Verify Go tests, frontend build, live status, and acceptance.

## Boundaries

- Do not store Telegram token in browser.
- Do not add persistent settings storage.
- No `update_goal` call before user acceptance.

## Acceptance Criteria

- `/status` includes `telegram.bot_token_configured` and `telegram.chat_id_configured`.
- Frontend has a Telegram tab.
- `make acceptance CHECK_LLM=0 PYTHON=.venv/bin/python` passes.
- Live Go core is restarted and returns Telegram status.
