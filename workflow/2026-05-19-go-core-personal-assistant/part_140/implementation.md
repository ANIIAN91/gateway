# Part 140 Implementation

## Changes

- Added `telegramInterfaceMemoryScope` in the Telegram CLI handler.
- Routed default Telegram text through `app.Chat(..., "agent:telegram-interface")`.
- Extended the Telegram handler regression test to seed both global and Telegram-scoped memory, proving only the Telegram-scoped memory is injected.
- Updated Telegram, API, architecture, runbook, and review docs to describe the scoped memory behavior.

## Notes

The HTTP `/llm/chat` default remains unchanged: omitting `memory_scope` still recalls across scopes for compatibility with existing callers.
