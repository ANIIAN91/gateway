# Part 57 Task

- [x] 审视: Part 56 added project-level Make targets, but the frontend generated command still used direct `go run`.
- [x] 执行: Switch frontend command generation to Make targets and preserve explicit shell Telegram env values over `.env`.
- [x] 提升: Add smoke coverage for the Make target markers and document the precedence behavior.
