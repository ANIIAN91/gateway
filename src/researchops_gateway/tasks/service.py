from __future__ import annotations

from datetime import timedelta
from typing import Any

from researchops_gateway.models import (
    DONE_STATES,
    EVENT_CANCELLED,
    EVENT_CREATED,
    EVENT_DEADLINE_PASSED,
    EVENT_EVIDENCE_DETECTED,
    EVENT_REMINDER_SENT,
    EVENT_SNOOZED,
    EVENT_STATUS_CHANGED,
    EVENT_USER_MARK_DONE,
    CompletionMode,
    TaskStatus,
)
from researchops_gateway.storage import SQLiteStorage
from researchops_gateway.tasks.parser import infer_task_profile, parse_command
from researchops_gateway.tasks.state_machine import assert_transition, can_transition
from researchops_gateway.time_utils import get_tz, human_dt, now_utc, parse_iso, utc_iso


class TaskService:
    def __init__(self, storage: SQLiteStorage, timezone: str = "Asia/Shanghai"):
        self.storage = storage
        self.timezone = timezone

    def create_task_from_text(self, text: str, actor: str = "user") -> dict[str, Any]:
        parsed = parse_command(text, self.timezone)
        if parsed.kind != "add":
            raise ValueError("Text is not an add-task command")
        return self.create_task(
            title=parsed.title,
            description=text,
            due_at=parsed.args.get("due_at"),
            actor=actor,
            **{k: v for k, v in parsed.args.items() if k != "due_at"},
        )

    def create_task(self, title: str, description: str = "", due_at: str | None = None, actor: str = "user", **profile: Any) -> dict[str, Any]:
        profile = {**infer_task_profile(title), **profile}
        status = self._initial_status(profile.get("completion_mode"))
        template_id = self.storage.create_template(
            {
                "title": title,
                "description": description,
                "task_type": profile.get("task_type"),
                "completion_mode": profile.get("completion_mode"),
                "risk_level": profile.get("risk_level"),
                "repeat_rule": profile.get("repeat_rule"),
                "due_rule": profile.get("due_rule"),
                "remind_policy": profile.get("remind_policy"),
                "auto_complete_on_success": profile.get("auto_complete_on_success", False),
                "requires_user_confirmation": profile.get("requires_user_confirmation", False),
                "evidence_required": profile.get("evidence_required", False),
                "enabled": True,
            }
        )
        instance_id = self.storage.create_instance(
            {
                "template_id": template_id,
                "title": title,
                "status": status,
                "scheduled_at": utc_iso(),
                "due_at": due_at,
            }
        )
        self.storage.add_event(instance_id, EVENT_CREATED, f"Task created by {actor}")
        self.storage.add_audit(actor, "create_task", "task_instance", instance_id, "allow", f"status={status}")
        return self.storage.get_instance(instance_id)

    def list_all(self, limit: int = 200) -> list[dict[str, Any]]:
        return self.storage.list_instances(limit=limit)

    def list_today(self) -> list[dict[str, Any]]:
        tz = get_tz(self.timezone)
        today = now_utc().astimezone(tz).date()
        result = []
        for task in self.storage.list_instances(limit=500):
            if task["status"] in DONE_STATES:
                continue
            due = parse_iso(task.get("due_at"))
            local_due = due.astimezone(tz).date() if due else None
            if task["status"] in {"active", "waiting_confirm", "risk", "overdue", "stale", "failed"} or local_due == today:
                result.append(task)
        return result

    def list_risks(self) -> list[dict[str, Any]]:
        return self.storage.list_instances(statuses=[TaskStatus.RISK.value, TaskStatus.OVERDUE.value, TaskStatus.FAILED.value, TaskStatus.STALE.value])

    def find_task(self, query: str) -> dict[str, Any]:
        task = self.storage.find_open_instance_by_title(query)
        if not task:
            raise LookupError(f"没有找到未完成任务：{query}")
        return task

    def mark_user_done(self, query: str, actor: str = "user") -> dict[str, Any]:
        task = self.find_task(query)
        self.set_status(task["id"], TaskStatus.USER_DONE.value, actor=actor, reason="user confirmed done")
        self.storage.update_instance(task["id"], completed_at=utc_iso(), completion_source="user")
        self.storage.add_event(task["id"], EVENT_USER_MARK_DONE, "User confirmed the task is done")
        self.storage.add_audit(actor, "mark_user_done", "task_instance", task["id"], "allow", "manual confirmation")
        return self.storage.get_instance(task["id"])

    def cancel_task(self, query: str, actor: str = "user") -> dict[str, Any]:
        task = self.find_task(query)
        self.set_status(task["id"], TaskStatus.CANCELLED.value, actor=actor, reason="user cancelled")
        self.storage.add_event(task["id"], EVENT_CANCELLED, "User cancelled the task")
        self.storage.add_audit(actor, "cancel_task", "task_instance", task["id"], "allow", "user cancelled")
        return self.storage.get_instance(task["id"])

    def snooze_task(self, query: str, snoozed_until: str | None, actor: str = "user") -> dict[str, Any]:
        task = self.find_task(query)
        if not snoozed_until:
            snoozed_until = utc_iso(now_utc() + timedelta(hours=4))
        self.set_status(task["id"], TaskStatus.SNOOZED.value, actor=actor, reason=f"snoozed until {snoozed_until}")
        self.storage.update_instance(task["id"], snoozed_until=snoozed_until)
        self.storage.add_event(task["id"], EVENT_SNOOZED, f"Snoozed until {snoozed_until}")
        self.storage.add_audit(actor, "snooze_task", "task_instance", task["id"], "allow", snoozed_until)
        return self.storage.get_instance(task["id"])

    def set_status(self, instance_id: str, next_status: str, actor: str = "system", reason: str = "") -> None:
        task = self.storage.get_instance(instance_id)
        if not task:
            raise LookupError(instance_id)
        current = task["status"]
        if not can_transition(current, next_status):
            if next_status == TaskStatus.CANCELLED.value:
                pass
            else:
                assert_transition(current, next_status)
        self.storage.update_instance(instance_id, status=next_status)
        self.storage.add_event(instance_id, EVENT_STATUS_CHANGED, f"{current} -> {next_status}; {reason}")
        self.storage.add_audit(actor, "status_transition", "task_instance", instance_id, "allow", f"{current}->{next_status}; {reason}")

    def create_evidence(self, evidence_type: str, source: str, content: Any, confidence: float = 1.0) -> str:
        return self.storage.add_evidence(evidence_type, source, content, confidence)

    def auto_complete_with_evidence(self, instance_id: str, evidence_id: str, actor: str = "executor") -> dict[str, Any]:
        task = self.storage.get_instance(instance_id)
        if not task:
            raise LookupError(instance_id)
        if task["status"] == TaskStatus.AUTO_RUNNING.value:
            next_status = TaskStatus.AUTO_DONE.value
        elif task["status"] in {TaskStatus.WAITING_EVIDENCE.value, TaskStatus.RISK.value, TaskStatus.SCHEDULED.value}:
            next_status = TaskStatus.AUTO_DONE.value
        else:
            next_status = TaskStatus.AUTO_DONE.value
        if can_transition(task["status"], next_status):
            self.set_status(instance_id, next_status, actor=actor, reason="evidence accepted")
        else:
            self.storage.update_instance(instance_id, status=next_status)
            self.storage.add_event(instance_id, EVENT_STATUS_CHANGED, f"forced {task['status']} -> {next_status}; evidence accepted")
        self.storage.update_instance(
            instance_id,
            completed_at=utc_iso(),
            completion_source="evidence",
            evidence_id=evidence_id,
        )
        self.storage.add_event(instance_id, EVENT_EVIDENCE_DETECTED, "Auto-completed with evidence", evidence_id=evidence_id)
        self.storage.add_audit(actor, "auto_complete", "task_instance", instance_id, "allow", f"evidence={evidence_id}")
        return self.storage.get_instance(instance_id)

    def record_reminder(self, instance_id: str, message: str, actor: str = "system") -> None:
        task = self.storage.get_instance(instance_id)
        count = int(task.get("reminder_count") or 0) + 1 if task else 1
        self.storage.update_instance(instance_id, last_reminded_at=utc_iso(), reminder_count=count)
        self.storage.add_event(instance_id, EVENT_REMINDER_SENT, message)
        self.storage.add_audit(actor, "send_reminder", "task_instance", instance_id, "allow", message[:200])

    def scan_due_tasks(self) -> list[str]:
        now = now_utc()
        reminders: list[str] = []
        for task in self.storage.list_instances(limit=500):
            if task["status"] in DONE_STATES:
                continue
            snooze = parse_iso(task.get("snoozed_until"))
            if snooze and snooze > now:
                continue
            template = self.storage.get_template(task.get("template_id")) or {}
            due = parse_iso(task.get("due_at"))
            status = task["status"]
            completion_mode = template.get("completion_mode") or CompletionMode.USER_CONFIRM.value
            requires_confirm = bool(template.get("requires_user_confirmation"))

            if status == TaskStatus.SNOOZED.value:
                self._resume_snoozed(task, completion_mode)
                task = self.storage.get_instance(task["id"])
                status = task["status"]

            if due and due <= now:
                if requires_confirm or completion_mode == CompletionMode.USER_CONFIRM.value:
                    if status != TaskStatus.OVERDUE.value:
                        self.set_status(task["id"], TaskStatus.OVERDUE.value, reason="deadline passed")
                        self.storage.add_event(task["id"], EVENT_DEADLINE_PASSED, "Deadline passed without confirmation")
                    message = f"已逾期：{task['title']}。当前状态：等待人工确认。"
                    self.record_reminder(task["id"], message)
                    reminders.append(message)
                elif completion_mode == CompletionMode.EVIDENCE.value:
                    if status != TaskStatus.RISK.value:
                        self.set_status(task["id"], TaskStatus.RISK.value, reason="evidence missing at deadline")
                    message = f"需要关注：{task['title']} 未检测到完成证据。"
                    self.record_reminder(task["id"], message)
                    reminders.append(message)
            elif due:
                days = (due - now).days
                if requires_confirm and days <= 7 and status not in {TaskStatus.USER_DONE.value, TaskStatus.CANCELLED.value}:
                    if status == TaskStatus.SCHEDULED.value:
                        self.set_status(task["id"], TaskStatus.WAITING_CONFIRM.value, reason="within reminder window")
                    message = f"提醒：{task['title']}，截止时间 {human_dt(task.get('due_at'), self.timezone)}，尚未确认完成。"
                    if self._should_remind(task):
                        self.record_reminder(task["id"], message)
                        reminders.append(message)
        return reminders

    def morning_plan(self) -> str:
        tasks = self.list_today()
        risks = self.list_risks()
        lines = ["今日建议优先处理："]
        combined = []
        seen = set()
        for task in risks + tasks:
            if task["id"] not in seen:
                combined.append(task)
                seen.add(task["id"])
        if not combined:
            return "今日建议优先处理：\n- 暂无需要立刻处理的任务。"
        for idx, task in enumerate(combined[:8], start=1):
            due = human_dt(task.get("due_at"), self.timezone)
            lines.append(f"{idx}. {task['title']}\n   状态：{task['status']}；截止：{due}")
        self.storage.add_audit("system", "generate_morning_plan", "task_instances", None, "allow", f"items={len(combined)}")
        return "\n".join(lines)

    def evening_review(self) -> str:
        tasks = self.storage.list_instances(limit=500)
        auto_done = [t for t in tasks if t["status"] == TaskStatus.AUTO_DONE.value]
        user_done = [t for t in tasks if t["status"] == TaskStatus.USER_DONE.value]
        attention = [t for t in tasks if t["status"] in {TaskStatus.RISK.value, TaskStatus.OVERDUE.value, TaskStatus.STALE.value, TaskStatus.FAILED.value, TaskStatus.WAITING_CONFIRM.value}]
        lines = ["今日复盘：", "", "已自动完成："]
        lines.extend([f"- {t['title']}" for t in auto_done[:8]] or ["- 无"])
        lines.append("")
        lines.append("已确认完成：")
        lines.extend([f"- {t['title']}" for t in user_done[:8]] or ["- 无"])
        lines.append("")
        lines.append("仍需关注：")
        lines.extend([f"- {t['title']}：{t['status']}" for t in attention[:8]] or ["- 无"])
        lines.append("")
        lines.append("建议明天优先：")
        lines.extend([f"{i}. {t['title']}" for i, t in enumerate(attention[:3], start=1)] or ["1. 保持当前节奏，补充下一步任务。"])
        self.storage.add_audit("system", "generate_evening_review", "task_instances", None, "allow", f"attention={len(attention)}")
        return "\n".join(lines)

    def format_tasks(self, tasks: list[dict[str, Any]]) -> str:
        if not tasks:
            return "暂无任务。"
        lines = []
        for idx, task in enumerate(tasks, start=1):
            lines.append(
                f"{idx}. {task['title']}\n"
                f"   状态：{task['status']}；截止：{human_dt(task.get('due_at'), self.timezone)}；提醒次数：{task.get('reminder_count', 0)}"
            )
        return "\n".join(lines)

    def _initial_status(self, completion_mode: str | None) -> str:
        if completion_mode == CompletionMode.AUTO.value:
            return TaskStatus.SCHEDULED.value
        if completion_mode == CompletionMode.EVIDENCE.value:
            return TaskStatus.WAITING_EVIDENCE.value
        if completion_mode == CompletionMode.PROGRESS.value:
            return TaskStatus.ACTIVE.value
        return TaskStatus.WAITING_CONFIRM.value

    def _resume_snoozed(self, task: dict[str, Any], completion_mode: str) -> None:
        if completion_mode == CompletionMode.EVIDENCE.value:
            next_status = TaskStatus.WAITING_EVIDENCE.value
        elif completion_mode == CompletionMode.PROGRESS.value:
            next_status = TaskStatus.ACTIVE.value
        else:
            next_status = TaskStatus.WAITING_CONFIRM.value
        self.set_status(task["id"], next_status, reason="snooze expired")
        self.storage.update_instance(task["id"], snoozed_until=None)

    def _should_remind(self, task: dict[str, Any]) -> bool:
        last = parse_iso(task.get("last_reminded_at"))
        if not last:
            return True
        return now_utc() - last > timedelta(hours=20)
