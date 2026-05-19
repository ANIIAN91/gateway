---
name: project-review
risk_level: medium
trigger: daily / manual
requires_confirmation: false
allowed_read:
  - configured project path
allowed_write:
  - task_instances
  - task_events
  - evidences
  - audit_logs
success_condition: 项目目录在 stale_days 内有文件更新
failure_policy: 标记 stale 并建议拆成更小任务
rollback: 无外部写入，不需要回滚
---

# Project Review

检查项目目录是否长时间没有推进。不会修改项目文件。
