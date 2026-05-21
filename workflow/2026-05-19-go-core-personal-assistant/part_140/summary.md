# Part 140 Summary

Part 140 bound Telegram ordinary chat to the Telegram Interface Agent memory scope.

- Plain Telegram text now calls LLM chat with `agent:telegram-interface`.
- Regression coverage proves Telegram-scoped memory is injected and global Telegram-looking memory is excluded.
- Docs now explain that Telegram normal chat uses Agent-scoped memory while `/task <title>` remains the explicit task capture path.

Next recommended step: improve Telegram and LLM readiness guidance in the user-facing chat path when the API key is missing.
