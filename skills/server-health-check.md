---
name: server-health-check
risk_level: medium
trigger: interval / manual
requires_confirmation: false
allowed_read:
  - configured service urls
allowed_write:
  - task_instances
  - task_events
  - evidences
  - audit_logs
success_condition: 所有配置的 URL 返回 2xx/3xx
failure_policy: 标记 risk 并提醒用户
rollback: 无外部写入，不需要回滚
---

# Server Health Check

只做 HTTP 健康检查，不修改服务器配置。
