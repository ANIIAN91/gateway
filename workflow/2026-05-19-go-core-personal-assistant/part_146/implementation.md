# Part 146 Implementation

## Changes

- `Bot.CheckCommandMenu` calls `getMyCommands` and compares registered commands with the expected command menu.
- `telegram commands` prints redacted JSON with:
  - `expected_commands`
  - `registered_commands`
  - `missing_commands`
  - `unexpected_commands`
  - `ready`
- `make telegram-menu-check` loads `.env` like the existing Telegram scripts.
- The Command page now lists `make telegram-menu-check` with Telegram local commands.

## Safety

- The command never returns the bot token.
- HTTP client errors are redacted for raw and path-escaped token forms.
- The network check is optional and is not wired into no-secret acceptance.
