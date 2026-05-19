from __future__ import annotations

from researchops_gateway.models import TaskStatus


ALLOWED_TRANSITIONS: dict[str, set[str]] = {
    TaskStatus.SCHEDULED.value: {
        TaskStatus.ACTIVE.value,
        TaskStatus.AUTO_RUNNING.value,
        TaskStatus.WAITING_CONFIRM.value,
        TaskStatus.WAITING_EVIDENCE.value,
        TaskStatus.CANCELLED.value,
    },
    TaskStatus.ACTIVE.value: {
        TaskStatus.WAITING_CONFIRM.value,
        TaskStatus.WAITING_EVIDENCE.value,
        TaskStatus.USER_DONE.value,
        TaskStatus.STALE.value,
        TaskStatus.RISK.value,
        TaskStatus.SNOOZED.value,
        TaskStatus.CANCELLED.value,
    },
    TaskStatus.AUTO_RUNNING.value: {TaskStatus.AUTO_DONE.value, TaskStatus.FAILED.value, TaskStatus.RISK.value},
    TaskStatus.FAILED.value: {TaskStatus.AUTO_RUNNING.value, TaskStatus.RISK.value, TaskStatus.SNOOZED.value, TaskStatus.CANCELLED.value},
    TaskStatus.WAITING_CONFIRM.value: {
        TaskStatus.USER_DONE.value,
        TaskStatus.RISK.value,
        TaskStatus.OVERDUE.value,
        TaskStatus.SNOOZED.value,
        TaskStatus.CANCELLED.value,
    },
    TaskStatus.WAITING_EVIDENCE.value: {
        TaskStatus.AUTO_DONE.value,
        TaskStatus.RISK.value,
        TaskStatus.STALE.value,
        TaskStatus.SNOOZED.value,
        TaskStatus.CANCELLED.value,
    },
    TaskStatus.RISK.value: {
        TaskStatus.USER_DONE.value,
        TaskStatus.AUTO_DONE.value,
        TaskStatus.OVERDUE.value,
        TaskStatus.SNOOZED.value,
        TaskStatus.CANCELLED.value,
        TaskStatus.WAITING_CONFIRM.value,
        TaskStatus.WAITING_EVIDENCE.value,
    },
    TaskStatus.OVERDUE.value: {TaskStatus.USER_DONE.value, TaskStatus.SNOOZED.value, TaskStatus.CANCELLED.value},
    TaskStatus.STALE.value: {
        TaskStatus.ACTIVE.value,
        TaskStatus.WAITING_EVIDENCE.value,
        TaskStatus.USER_DONE.value,
        TaskStatus.SNOOZED.value,
        TaskStatus.CANCELLED.value,
    },
    TaskStatus.SNOOZED.value: {
        TaskStatus.ACTIVE.value,
        TaskStatus.WAITING_CONFIRM.value,
        TaskStatus.WAITING_EVIDENCE.value,
        TaskStatus.RISK.value,
        TaskStatus.OVERDUE.value,
        TaskStatus.CANCELLED.value,
        TaskStatus.USER_DONE.value,
    },
    TaskStatus.AUTO_DONE.value: set(),
    TaskStatus.USER_DONE.value: set(),
    TaskStatus.CANCELLED.value: set(),
}


def can_transition(current: str, next_status: str) -> bool:
    if current == next_status:
        return True
    return next_status in ALLOWED_TRANSITIONS.get(current, set())


def assert_transition(current: str, next_status: str) -> None:
    if not can_transition(current, next_status):
        raise ValueError(f"Invalid task status transition: {current} -> {next_status}")
