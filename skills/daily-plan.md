---
name: daily-plan
risk_level: low
trigger: 每天早上
requires_confirmation: false
allowed_read:
  - task_instances
  - task_events
allowed_write:
  - audit_logs
success_condition: 生成今日任务建议
failure_policy: 记录失败日志
rollback: 无需回滚
---

# Daily Plan

读取今日到期任务、风险任务、停滞任务，生成早间计划。
