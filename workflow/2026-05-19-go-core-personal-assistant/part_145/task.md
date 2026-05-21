# Part 145 Task

## Inspect

`telegram.go` grew to 295 lines after Telegram chat, task, status, menu, and memory lifecycle additions.

## Execute

- Add `telegram_memory.go` for memory-specific Telegram helpers.
- Remove memory helper implementations from `telegram.go`.
- Keep the same test surface.

## Improve

The Telegram command entry file is smaller and future command-family work has a clearer file boundary.
