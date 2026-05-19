---
name: backup-check
risk_level: medium
trigger: 每天 23:30
requires_confirmation: false
allowed_read:
  - configured backup path
allowed_write:
  - task_instances
  - task_events
  - evidences
  - audit_logs
success_condition: 指定目录或文件存在，并记录最近修改时间
failure_policy: 标记 risk 并提醒用户
rollback: 无外部写入，不需要回滚
---

# Backup Check

只做备份证据检查，不删除、不覆盖、不上传文件。
