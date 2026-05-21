# Part 155 Contract

## Objective

Make Telegram operational recovery match user expectations: restart means restarting local services, and LLM failures should be actionable in chat.

## Scope

- Add `/restart` to the Telegram command menu.
- Make `/restart` run the fixed local service restart path for Go core, Python executor, and Web frontend.
- Refresh the current Telegram bot runtime LLM config and re-sync the command menu after restart.
- Map status-only LLM 401/403/404 failures to readable Telegram guidance.
- Add `make telegram-menu-sync` for explicit menu registration plus verification.
- Update docs, Command page markers, and workflow evidence.

## Non-Goals

- Do not execute user-supplied shell from Telegram.
- Do not expose Telegram tokens or LLM API keys in replies or command output.
- Do not replace the current process supervisor model.
