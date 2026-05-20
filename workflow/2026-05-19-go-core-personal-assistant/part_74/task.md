# Part 74 Task

- [x] 审视: 用户指出 S3 服务器保存应属于 Agent 全局设置，且 Agent 未来会有多种类型。
- [x] 执行: 新增 `Agents` 页面和 Agent Registry，把 S3 配置保存移入 `S3 Backup Server Agent`。
- [x] 执行: 将 `#backup` 收窄为 S3 备份证据检查，不再承担服务器配置保存。
- [x] 执行: 增加 Go `/agent/config/s3` 路由，保留 `/config/s3` 兼容。
- [x] 提升: 更新 render/smoke/docs/workflow，使后续 Bitwarden SSH Ops Agent 能按同一归属模型扩展。
- [x] 验证: 跑完整 no-secret acceptance。
- [x] 验证: 跑 secret scan 和 workflow doctor。

## Post-Commit Gate

`make handoff-check CHECK_LLM=0 PYTHON=.venv/bin/python` requires a clean worktree, so it runs after the Part commit.
