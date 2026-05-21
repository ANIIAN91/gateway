# Part 146 Summary

Part 146 added repeatable Telegram command-menu verification.

- `telegram commands` / `make telegram-menu-check` calls Telegram `getMyCommands`.
- Output is redacted and compares registered commands against the expected app menu.
- The Web Command page and docs now include the menu check.
- Tests cover matching menus, missing/unexpected commands, and token redaction on HTTP errors.

Next recommended step: consider adding the menu status to `review-status` only if network-backed diagnostics are acceptable in that command.
