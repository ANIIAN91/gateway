# Part 75 Task

- [x] 审视: Part 74 仍由前端硬编码 Agent Registry，多 Agent 的事实来源不够稳。
- [x] 执行: 增加 Go `/agents` 只读 registry。
- [x] 执行: 前端 `Agents` 页优先消费 `/agents`，保留加载前 fallback。
- [x] 提升: smoke/docs/workflow 记录 backend-owned Agent Registry，为 Bitwarden SSH Ops Agent 后续接入留稳定边界。
- [x] 验证: 重启本地栈并跑 acceptance。
- [x] 验证: 跑 secret scan 和 workflow doctor。

## Post-Commit Gate

`make handoff-check CHECK_LLM=0 PYTHON=.venv/bin/python` requires a clean worktree, so it runs after the Part commit.
