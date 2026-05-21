# Part 141 Implementation

## Changes

- Added `telegram.Command` and Bot `Commands`.
- Added testable Bot API endpoint construction with optional `APIBaseURL`.
- `Bot.Run` now registers commands through `setMyCommands` before long polling.
- Added `/help` and `/commands` chat replies based on the same command descriptors used for menu registration.
- Added `/tools` to list executor capabilities with a bounded timeout.

## Cause Note

Telegram command menus are not inferred from message handlers. They are stored by Telegram through BotFather or Bot API `setMyCommands`; another caller can overwrite them or clear them. This bot now makes the menu registration explicit at startup and reports registration failures.
