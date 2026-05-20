# Part 61 Contract

## Goal

Make `http://127.0.0.1:5173/` directly show the full Telegram Bot settings surface.

## Scope

- Reuse the existing Telegram settings UI on the root Overview page.
- Keep the dedicated `#telegram` tab working.
- Update smoke markers so the Overview page cannot regress to a hidden-link-only state.
- Update acceptance and workflow notes.

## Acceptance

- Overview renders `TelegramSettingsCard`.
- The dedicated Telegram tab still renders the same settings card.
- Frontend build and live smoke pass.
