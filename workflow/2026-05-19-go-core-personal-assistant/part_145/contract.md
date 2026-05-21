# Part 145 Contract

## Objective

Split Telegram memory helpers out of the command entry file without changing Telegram behavior.

## Scope

- Move Telegram memory scope, remember/search/forget helpers, ID helpers, and compact formatting into a focused file.
- Keep command routing, status, help, and tools in `telegram.go`.
- Preserve existing tests and user-visible replies.
- Update workflow and file-size audit evidence.

## Non-Goals

- Do not change Telegram command names, menu ordering, or response text.
- Do not change memory storage, search, or forget semantics.
- Do not touch Web UI behavior.
