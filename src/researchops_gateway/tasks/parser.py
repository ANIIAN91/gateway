from __future__ import annotations

import re
from dataclasses import dataclass, field

from researchops_gateway.models import CompletionMode, RiskLevel, TaskType
from researchops_gateway.time_utils import parse_cn_datetime


@dataclass
class ParsedCommand:
    kind: str
    title: str = ""
    args: dict = field(default_factory=dict)
    raw: str = ""


USER_CONFIRM_WORDS = ["信用卡", "还款", "付款", "缴费", "交材料", "提交", "预约", "面试", "联系导师", "邮件回复"]
AUTO_WORDS = ["签到", "打卡"]
EVIDENCE_WORDS = ["备份", "服务检查", "检查服务", "健康检查", "检查账单"]
PROGRESS_WORDS = ["推进", "论文", "项目", "阅读", "文献", "实验", "简历", "整理"]


def parse_command(text: str, tz_name: str = "Asia/Shanghai") -> ParsedCommand:
    raw = text.strip()
    normalized = raw.replace("：", ":").strip()
    if not normalized:
        return ParsedCommand(kind="empty", raw=raw)

    if normalized in {"帮助", "help", "/help", "start", "/start"}:
        return ParsedCommand(kind="help", raw=raw)
    if normalized in {"今日任务", "今天任务", "今日", "today"}:
        return ParsedCommand(kind="today", raw=raw)
    if normalized in {"查看风险", "风险任务", "risk"}:
        return ParsedCommand(kind="risk", raw=raw)
    if normalized in {"早间计划", "今日计划", "daily plan"}:
        return ParsedCommand(kind="morning_plan", raw=raw)
    if normalized in {"晚间复盘", "今日复盘", "evening review"}:
        return ParsedCommand(kind="evening_review", raw=raw)
    if normalized in {"运行签到", "每日签到", "checkin"}:
        return ParsedCommand(kind="run_checkin", raw=raw)
    if normalized in {"检查备份", "backup"}:
        return ParsedCommand(kind="check_backup", raw=raw)
    if normalized in {"检查服务", "服务健康检查", "health"}:
        return ParsedCommand(kind="check_service", raw=raw)
    if normalized in {"项目复盘", "检查项目", "project review"}:
        return ParsedCommand(kind="project_review", raw=raw)

    for prefix, kind in [
        ("添加任务:", "add"),
        ("添加:", "add"),
        ("提醒我", "add"),
        ("完成任务:", "done"),
        ("完成:", "done"),
        ("完成", "done"),
        ("取消任务:", "cancel"),
        ("取消:", "cancel"),
        ("取消", "cancel"),
        ("延后提醒:", "snooze"),
        ("延后:", "snooze"),
        ("稍后提醒:", "snooze"),
    ]:
        if normalized.startswith(prefix):
            body = normalized[len(prefix):].strip()
            if kind == "add":
                return _parse_add(body, raw, tz_name)
            if kind == "done":
                return ParsedCommand(kind="done", title=_clean_title(body), raw=raw)
            if kind == "cancel":
                return ParsedCommand(kind="cancel", title=_clean_title(body), raw=raw)
            if kind == "snooze":
                return _parse_snooze(body, raw, tz_name)

    if normalized.startswith("添加任务"):
        return _parse_add(normalized.replace("添加任务", "", 1).strip(": "), raw, tz_name)

    return ParsedCommand(kind="unknown", title=normalized, raw=raw)


def infer_task_profile(text: str) -> dict:
    compact = text.replace(" ", "")
    if any(word in compact for word in AUTO_WORDS):
        return {
            "task_type": TaskType.AUTO.value,
            "completion_mode": CompletionMode.AUTO.value,
            "risk_level": RiskLevel.LOW.value,
            "auto_complete_on_success": True,
            "requires_user_confirmation": False,
            "evidence_required": True,
            "remind_until_done": False,
        }
    if any(word in compact for word in EVIDENCE_WORDS):
        return {
            "task_type": TaskType.EVIDENCE.value,
            "completion_mode": CompletionMode.EVIDENCE.value,
            "risk_level": RiskLevel.MEDIUM.value,
            "auto_complete_on_success": True,
            "requires_user_confirmation": False,
            "evidence_required": True,
            "remind_until_done": True,
        }
    if any(word in compact for word in USER_CONFIRM_WORDS):
        return {
            "task_type": TaskType.USER_CONFIRM.value,
            "completion_mode": CompletionMode.USER_CONFIRM.value,
            "risk_level": RiskLevel.HIGH.value,
            "auto_complete_on_success": False,
            "requires_user_confirmation": True,
            "evidence_required": False,
            "remind_until_done": True,
        }
    if any(word in compact for word in PROGRESS_WORDS):
        return {
            "task_type": TaskType.PROGRESS.value,
            "completion_mode": CompletionMode.PROGRESS.value,
            "risk_level": RiskLevel.MEDIUM.value,
            "auto_complete_on_success": False,
            "requires_user_confirmation": False,
            "evidence_required": False,
            "remind_until_done": False,
        }
    return {
        "task_type": TaskType.GENERAL.value,
        "completion_mode": CompletionMode.USER_CONFIRM.value,
        "risk_level": RiskLevel.MEDIUM.value,
        "auto_complete_on_success": False,
        "requires_user_confirmation": True,
        "evidence_required": False,
        "remind_until_done": True,
    }


def _parse_add(body: str, raw: str, tz_name: str) -> ParsedCommand:
    due_at = parse_cn_datetime(body, tz_name)
    profile = infer_task_profile(body)
    title = _clean_title(body)
    return ParsedCommand(kind="add", title=title, raw=raw, args={"due_at": due_at, **profile})


def _parse_snooze(body: str, raw: str, tz_name: str) -> ParsedCommand:
    snoozed_until = parse_cn_datetime(body, tz_name, default_hour=9, default_minute=0)
    title = re.split(r"[,，]", body, maxsplit=1)[0]
    return ParsedCommand(kind="snooze", title=_clean_title(title), raw=raw, args={"snoozed_until": snoozed_until})


def _clean_title(text: str) -> str:
    text = text.strip().strip("，,。 ")
    text = re.sub(r"^提醒我", "", text).strip()
    text = re.sub(r"每天\s*\d{1,2}\s*点", "", text).strip()
    text = re.sub(r"\d{4}[-/]\d{1,2}[-/]\d{1,2}", "", text).strip()
    text = re.sub(r"\d{1,2}\s*月\s*\d{1,2}\s*[日号]", "", text).strip()
    text = re.sub(r"(今天|明天|后天)(上午|早上|下午|晚上|中午)?\s*\d{0,2}\s*[点:]?\s*\d{0,2}", "", text).strip()
    text = re.sub(r"^提醒我", "", text).strip()
    text = re.sub(r"没确认.*$", "", text).strip("，,。 ")
    return text or "未命名任务"
