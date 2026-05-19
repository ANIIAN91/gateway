# TASK MODEL

## Task Template

任务模板描述任务规则：类型、完成模式、风险等级、重复规则、提醒规则、是否需要证据。

字段：

- `title`
- `description`
- `task_type`
- `completion_mode`
- `risk_level`
- `repeat_rule`
- `due_rule`
- `remind_policy`
- `auto_complete_on_success`
- `requires_user_confirmation`
- `evidence_required`

## Task Instance

任务实例是某一天、某一次具体要做的任务。

字段：

- `title`
- `status`
- `scheduled_at`
- `due_at`
- `completed_at`
- `completion_source`
- `evidence_id`
- `last_reminded_at`
- `reminder_count`
- `snoozed_until`

## Evidence

自动完成必须能解释“为什么完成”。证据类型包括：

- API 返回成功
- 备份文件存在
- HTTP 服务健康
- 项目目录近期更新

## Audit Log

审计日志记录：谁触发、做了什么、目标是什么、决策是什么、原因是什么。
