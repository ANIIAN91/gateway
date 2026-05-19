# Part 44 Contract

## Goal

Make the Telegram frontend surface clearly recognizable as bot settings and add a live smoke assertion so the UI cannot silently regress again.

## Scope

- Rename the dashboard navigation entry to `Telegram Bot`.
- Expand the Telegram panel into a settings-oriented surface with local token/chat id inputs and generated runtime command.
- Keep bot tokens out of backend status responses and out of committed files.
- Add smoke coverage that checks the live frontend serves Telegram UI markers.

## Non-Goals

- Do not commit or print real Telegram credentials.
- Do not introduce persistent browser storage for Telegram secrets.
- Do not require live Telegram network credentials for automated acceptance.
