# Part 54 Contract

## Goal

Make Telegram Bot settings discoverable from `http://127.0.0.1:5173/`.

## Scope

- Keep the existing Telegram settings panel.
- Add an Overview entry so the root page visibly shows Telegram Bot status and a Settings action.
- Support direct tab links for Telegram settings.
- Strengthen live smoke markers for the Overview entry and settings panel.

## Non-Goals

- Do not store bot tokens in the browser or backend.
- Do not introduce a routing library for this small console.

## Acceptance

- `/` shows a Telegram Bot status/settings entry on Overview.
- `/#telegram` and `?tab=telegram` open the Telegram settings panel.
- Frontend build and smoke pass.
