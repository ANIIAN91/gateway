---
name: daily-checkin
risk_level: low
trigger: 每天 08:00
requires_confirmation: false
allowed_read:
  - config/app.yaml
allowed_write:
  - task_instances
  - task_events
  - evidences
  - audit_logs
success_condition: 返回 success 或检测到签到完成状态
failure_policy: 失败后提醒用户
rollback: 不回滚外部签到，仅回滚本系统任务状态需要人工操作
---

# Daily Check-in

用于低风险每日签到。执行成功后写入 evidence，并把任务标记为 `auto_done`。
