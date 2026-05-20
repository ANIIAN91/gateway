# Part 91 Task

- [x] 审视: `/status` exposed S3 and Telegram runtime state, but not LLM readiness.
- [x] 执行: Add `status.llm`, tests, frontend runtime status rows, smoke paths, and review-status fields.
- [x] 提升: Align LLM runtime observability with existing redacted Agent config diagnostics.
- [x] 验证: Run Go/frontend checks, workflow doctor, live acceptance, review-status, secret-scan, and final whitespace checks.
