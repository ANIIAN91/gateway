# Part 146 Contract

## Objective

Add a repeatable Telegram slash-command menu verification path.

## Scope

- Add a safe Go command that calls Telegram Bot API `getMyCommands`.
- Report expected, registered, missing, and unexpected command names without returning the bot token.
- Add a Make target and script that load ignored `.env` consistently with existing Telegram commands.
- Surface the new command on the Web Command page.
- Add regression tests for matching, missing, unexpected, and redacted error behavior.

## Non-Goals

- Do not run the network menu check inside no-secret acceptance by default.
- Do not change Telegram command names or handler behavior.
- Do not expose Telegram token values in command output or errors.
