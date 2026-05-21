# Part 144 Summary

Part 144 added Telegram memory deletion.

- `/memory [query]` now shows short IDs.
- `/forget <id>` deletes only `agent:telegram-interface` memory.
- `/forget <query>` lists candidates and requires an explicit ID before deletion.
- Tests prove global memories do not leak into or get deleted by Telegram memory forget.

Next recommended step: consider extracting Telegram memory helpers into a separate file if the command surface keeps growing.
