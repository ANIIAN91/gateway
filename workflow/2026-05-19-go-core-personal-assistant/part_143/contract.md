# Part 143 Contract

## Goal

Allow Telegram users to explicitly save and search Telegram Interface Agent memories without automatically recording ordinary chat.

## Inputs

- User emphasis on improving Memory system and Agent usage flows.
- Part 140 Telegram chat memory scope.
- Part 141 Telegram command menu registration.
- Part 142 natural-language Telegram status.

## Scope

- Add `/remember <memory>` to save a note in `agent:telegram-interface`.
- Add `/memory [query]` to list or search only Telegram-scoped memories.
- Register the new commands in the Telegram command menu.
- Add regression coverage proving global memories do not leak into `/memory` results.
- Update docs and workflow evidence.

## Non-Goals

- Do not automatically persist every Telegram chat message.
- Do not add memory deletion from Telegram in this Part.
- Do not change Web/CLI memory semantics.

## Acceptance

- `/remember` creates a scoped memory with `source=telegram`.
- `/memory query` returns Telegram-scoped matches and excludes global memory.
- `/help` includes the new commands.
- Targeted Go tests pass.
