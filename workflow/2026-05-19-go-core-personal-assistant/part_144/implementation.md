# Part 144 Implementation

## Changes

- `telegramCommandMenu` now advertises `/forget`.
- `/memory` formats each result with a short memory ID and kind.
- `/forget <id>` resolves the ID prefix only inside `agent:telegram-interface` before calling `ForgetMemory`.
- `/forget <query>` returns matching Telegram memories and asks for an ID instead of deleting.

## Safety Notes

- Deletion does not search or touch global or other Agent memory scopes.
- Ambiguous ID prefixes are rejected and ask for more ID characters.
- Store-level `forget_memory` audit evidence remains the single deletion path.
