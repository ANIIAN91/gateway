# Part 67 Task

- [x] 审视: doctor used an inline secret grep that missed Telegram bot token shape and could drift from manual scans.
- [x] 执行: Add a shared `secret-scan` script and Make target, then wire doctor through it.
- [x] 提升: Record secret scanning as a repeatable acceptance gate because real credentials were provided during the thread.
