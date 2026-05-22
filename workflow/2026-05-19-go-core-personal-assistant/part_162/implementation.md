# Part 162 Implementation

## Changes

- Telegram poll errors now include timestamps.
- Accepted updates now log `kind`, `handler_ms`, `send_ms`, and `total_ms` without logging message text.
- Plain chat messages trigger a non-blocking Telegram `sendChatAction` typing request before LLM generation.
- `sendMessage` failures are logged instead of silently ignored.
- A Telegram unit test verifies the `sendChatAction` payload.

## Safety

- Message text and tokens are not logged.
- Typing feedback runs with a short independent timeout and does not delay LLM handling.
- State-changing Telegram commands still execute sequentially.
