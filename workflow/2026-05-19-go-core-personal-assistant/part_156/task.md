# Part 156 Task

## User Clarification

The user clarified that restart means restarting all services.

## Work Items

- Verify the previous `/restart` implementation only covered Go/Python/Web and did not keep a managed Telegram bot process alive.
- Add detached Telegram bot lifecycle scripts using the existing `.env` and pid-file conventions.
- Wire Telegram bot lifecycle into local stack restart targets.
- Make Telegram `/restart` queue a delayed detached all-service restart instead of synchronously killing the process before the reply is sent.
- Add diagnostics for Telegram `getUpdates` failures so no-reply cases can be traced from logs.
- Run targeted and full verification, then restart the local stack with the new all-service behavior.
