# Part 146 Task

## Inspect

Telegram startup registered slash commands, but there was no first-class way to inspect what Telegram currently stores server-side.

## Execute

- Add `telegram commands` to the CLI.
- Add `make telegram-menu-check`.
- Add command-menu status JSON and tests in `internal/telegram`.
- Add the Make target to the Command page and docs.

## Improve

Operators can now distinguish local config readiness from server-side menu state when Telegram clients show missing or stale slash commands.
