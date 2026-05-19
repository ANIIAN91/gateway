---
name: evening-review
risk_level: low
trigger: 每天晚上
requires_confirmation: false
allowed_read:
  - task_instances
  - task_events
allowed_write:
  - audit_logs
success_condition: 生成晚间复盘
failure_policy: 记录失败日志
rollback: 无需回滚
---

# Evening Review

汇总自动完成、用户确认、风险、停滞与明日建议。
