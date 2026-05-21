# Part 143 Summary

Part 143 added explicit Telegram memory commands.

- `/remember <memory>` saves Telegram-scoped memory.
- `/memory [query]` searches Telegram-scoped memory.
- The command menu and `/help` now include the memory commands.
- Tests prove global memories do not leak into Telegram memory search.

Next recommended step: add a confirmation-based Telegram memory delete command if the user wants full memory lifecycle from chat.
