# Part 144 Task

## Inspect

Telegram memory could be saved and searched, but chat-native memory cleanup still required Web/API/CLI access.

## Execute

- Show short memory IDs in `/memory` output.
- Add `/forget <id>` for Telegram-scoped memory deletion.
- Treat `/forget <query>` as a candidate-listing flow instead of direct deletion.
- Extend Telegram handler tests.

## Improve

This completes a safer create/search/delete loop for Telegram-scoped memory while keeping ordinary chat from auto-recording durable memory.
