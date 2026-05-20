# Part 79 Summary

Part 79 centralizes runtime settings under Agents and adds missing save controls.

## Delivered

- `/agent/config/llm` saves LLM Base URL, API Key, and Model.
- `/agent/config/telegram` saves Bot Token and Chat ID.
- `/#agents` owns LLM and Telegram settings.
- Overview and Telegram Bot pages no longer duplicate Telegram Bot Settings.

## Handoff

Use `http://127.0.0.1:5173/#agents` for runtime Agent configuration. API keys and Bot tokens are accepted for local save but never returned by status/config responses.
