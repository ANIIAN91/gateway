from __future__ import annotations

from enum import Enum


class TaskStatus(str, Enum):
    SCHEDULED = "scheduled"
    ACTIVE = "active"
    AUTO_RUNNING = "auto_running"
    AUTO_DONE = "auto_done"
    USER_DONE = "user_done"
    WAITING_CONFIRM = "waiting_confirm"
    WAITING_EVIDENCE = "waiting_evidence"
    STALE = "stale"
    RISK = "risk"
    OVERDUE = "overdue"
    FAILED = "failed"
    SNOOZED = "snoozed"
    CANCELLED = "cancelled"


class TaskType(str, Enum):
    AUTO = "auto"
    EVIDENCE = "evidence"
    USER_CONFIRM = "user_confirm"
    PROGRESS = "progress"
    GENERAL = "general"


class CompletionMode(str, Enum):
    AUTO = "auto"
    EVIDENCE = "evidence"
    USER_CONFIRM = "user_confirm"
    PROGRESS = "progress"
    MANUAL = "manual"


class RiskLevel(str, Enum):
    LOW = "low"
    MEDIUM = "medium"
    HIGH = "high"
    CRITICAL = "critical"


DONE_STATES = {TaskStatus.AUTO_DONE.value, TaskStatus.USER_DONE.value, TaskStatus.CANCELLED.value}
OPEN_STATES = {status.value for status in TaskStatus} - DONE_STATES

EVENT_CREATED = "created"
EVENT_TRIGGERED = "triggered"
EVENT_AUTO_RUN_STARTED = "auto_run_started"
EVENT_AUTO_RUN_SUCCESS = "auto_run_success"
EVENT_AUTO_RUN_FAILED = "auto_run_failed"
EVENT_EVIDENCE_DETECTED = "evidence_detected"
EVENT_USER_MARK_DONE = "user_mark_done"
EVENT_REMINDER_SENT = "reminder_sent"
EVENT_SNOOZED = "snoozed"
EVENT_DEADLINE_PASSED = "deadline_passed"
EVENT_ESCALATED = "escalated"
EVENT_CANCELLED = "cancelled"
EVENT_STATUS_CHANGED = "status_changed"
