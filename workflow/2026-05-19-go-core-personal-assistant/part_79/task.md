# Part 79 Task

## Inspect

- User review found Telegram Bot Settings duplicated in Overview, Agents, and Telegram Bot pages.
- User also found the web UI lacked save controls for LLM base URL, API key, model, Telegram Bot Token, and Chat ID.
- Existing S3 config save already established the correct ownership pattern: global Agent settings belong under `/#agents`.

## Execute

- Add LLM and Telegram Agent config save endpoints.
- Wire frontend Agents page to those endpoints.
- Remove duplicate Telegram settings from Overview and Telegram pages.
- Keep dedicated LLM page focused on chat, not settings.

## Improve

- Make `/#agents` the single UI owner for global runtime Agent configuration.
