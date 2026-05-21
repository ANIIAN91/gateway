# Part 155 Task

## Inspect

The Telegram screenshot showed ordinary chat still returning `LLM chat is not ready: llm request failed: 401 Unauthorized`. The menu also needed a restart command. The root operational issue is that Web config saves update Go core and `.env`, while a long-running Telegram bot process keeps its own in-memory LLM client until it is restarted or refreshed.

## Execute

- Add `/restart` to registered Telegram commands and `/help`.
- Implement `/restart` as a fixed `make local-restart` call from the repo root, then reload this bot's LLM config from the ignored `.env`.
- Re-register Telegram commands after the restart path.
- Add `make telegram-menu-sync` to run `setMyCommands` and then verify `getMyCommands`.
- Replace status-only LLM 401/403/404 Telegram replies with readable remediation text.
- Restart the currently running Telegram bot process on the workstation so the new handler is live.

## Improve

Telegram now has a direct operator recovery loop: save settings in Web, send `/restart`, then continue chatting with a refreshed runtime and a synchronized command menu.
