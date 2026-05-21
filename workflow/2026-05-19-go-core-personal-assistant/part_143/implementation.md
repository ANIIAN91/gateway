# Part 143 Implementation

## Changes

- Added `/remember <memory>` to create a note memory in `agent:telegram-interface`.
- Added `/memory [query]` and `/memories [query]` to list/search Telegram-scoped memories.
- Updated the Telegram command menu so clients can discover the new memory commands.
- Added a compact formatter for Telegram memory search replies.
- Added tests proving scoped memory creation and global-memory exclusion.

## Safety

Ordinary chat still does not write memory automatically. Memory creation requires an explicit `/remember` command.
