# Part 56 Task

- [x] 审视: `telegram check` existed, but setup docs used `.env` while direct `go run` did not load the repo-root `.env`.
- [x] 执行: Add `.env`-aware `make telegram-check` and `make telegram-bot` scripts/targets.
- [x] 提升: Wire Telegram preflight into acceptance so the command path remains tested.
