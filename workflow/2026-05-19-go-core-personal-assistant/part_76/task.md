# Part 76 Task

- [x] 审视: live DB 中已有 2 个 pending `s3-backup-check`，且 S3 未配置时 evidence 页仍可 enqueue。
- [x] 执行: 增加 pending-only cancel 能力和 HTTP/CLI 入口。
- [x] 执行: Queue 页为 pending job 增加 cancel action。
- [x] 执行: S3 Backup evidence enqueue 在 S3 Agent 未 ready 时禁用。
- [x] 提升: docs/smoke/render/workflow 记录 queue safety 控制。
- [x] 验证: 重启本地栈并跑 acceptance。
- [x] 验证: 跑 secret scan 和 workflow doctor。

## Post-Commit Gate

`make handoff-check CHECK_LLM=0 PYTHON=.venv/bin/python` requires a clean worktree, so it runs after the Part commit.
