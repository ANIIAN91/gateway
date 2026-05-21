# Part 144 Contract

## Objective

Add a safe Telegram-side memory forget workflow for Telegram Interface Agent memories.

## Scope

- Add a `/forget` command to the Telegram command menu and handler.
- Require an ID or ID prefix from `/memory` before deleting.
- Keep deletion limited to `agent:telegram-interface`.
- Add regression coverage proving global memories are not deleted.
- Update user-facing docs and workflow evidence.

## Non-Goals

- Do not add cross-chat mutable confirmation state.
- Do not delete memories by natural-language query directly.
- Do not change Web/API/CLI memory forget semantics.
