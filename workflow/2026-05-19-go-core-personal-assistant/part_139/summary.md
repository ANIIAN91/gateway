# Part 139 Summary

Part 139 fixed Telegram's default conversation behavior.

Outputs:
- Plain Telegram text now routes to LLM chat instead of creating tasks.
- `/task <title>` explicitly creates tasks.
- `/status`, `/tasks`, and `/today` remain command responses.
- Go tests cover chat-vs-task behavior.

This improves Telegram assistant usability without changing secrets, config persistence, task APIs, or provider settings.
