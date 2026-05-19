from __future__ import annotations

import json
import sqlite3
import uuid
from pathlib import Path
from typing import Any, Iterable

from researchops_gateway.time_utils import utc_iso


class SQLiteStorage:
    def __init__(self, db_path: str):
        self.db_path = db_path
        Path(db_path).parent.mkdir(parents=True, exist_ok=True)

    def connect(self) -> sqlite3.Connection:
        conn = sqlite3.connect(self.db_path)
        conn.row_factory = sqlite3.Row
        conn.execute("PRAGMA foreign_keys = ON")
        conn.execute("PRAGMA journal_mode = WAL")
        return conn

    def init(self) -> None:
        with self.connect() as conn:
            conn.executescript(SCHEMA)

    def create_template(self, data: dict[str, Any]) -> str:
        template_id = data.get("id") or str(uuid.uuid4())
        now = utc_iso()
        row = {
            "id": template_id,
            "title": data["title"],
            "description": data.get("description", ""),
            "task_type": data.get("task_type", "general"),
            "completion_mode": data.get("completion_mode", "manual"),
            "risk_level": data.get("risk_level", "low"),
            "repeat_rule": _json(data.get("repeat_rule")),
            "due_rule": _json(data.get("due_rule")),
            "remind_policy": _json(data.get("remind_policy")),
            "auto_complete_on_success": int(bool(data.get("auto_complete_on_success", False))),
            "requires_user_confirmation": int(bool(data.get("requires_user_confirmation", False))),
            "evidence_required": int(bool(data.get("evidence_required", False))),
            "enabled": int(bool(data.get("enabled", True))),
            "created_at": data.get("created_at", now),
            "updated_at": data.get("updated_at", now),
        }
        with self.connect() as conn:
            conn.execute(
                """
                INSERT INTO task_templates (
                  id,title,description,task_type,completion_mode,risk_level,repeat_rule,due_rule,
                  remind_policy,auto_complete_on_success,requires_user_confirmation,evidence_required,
                  enabled,created_at,updated_at
                ) VALUES (
                  :id,:title,:description,:task_type,:completion_mode,:risk_level,:repeat_rule,:due_rule,
                  :remind_policy,:auto_complete_on_success,:requires_user_confirmation,:evidence_required,
                  :enabled,:created_at,:updated_at
                )
                """,
                row,
            )
        return template_id

    def create_instance(self, data: dict[str, Any]) -> str:
        instance_id = data.get("id") or str(uuid.uuid4())
        now = utc_iso()
        row = {
            "id": instance_id,
            "template_id": data.get("template_id"),
            "title": data["title"],
            "status": data.get("status", "scheduled"),
            "scheduled_at": data.get("scheduled_at", now),
            "due_at": data.get("due_at"),
            "completed_at": data.get("completed_at"),
            "completion_source": data.get("completion_source"),
            "evidence_id": data.get("evidence_id"),
            "last_reminded_at": data.get("last_reminded_at"),
            "reminder_count": int(data.get("reminder_count", 0)),
            "snoozed_until": data.get("snoozed_until"),
            "created_at": data.get("created_at", now),
            "updated_at": data.get("updated_at", now),
        }
        with self.connect() as conn:
            conn.execute(
                """
                INSERT INTO task_instances (
                  id,template_id,title,status,scheduled_at,due_at,completed_at,completion_source,
                  evidence_id,last_reminded_at,reminder_count,snoozed_until,created_at,updated_at
                ) VALUES (
                  :id,:template_id,:title,:status,:scheduled_at,:due_at,:completed_at,:completion_source,
                  :evidence_id,:last_reminded_at,:reminder_count,:snoozed_until,:created_at,:updated_at
                )
                """,
                row,
            )
        return instance_id

    def update_instance(self, instance_id: str, **fields: Any) -> None:
        if not fields:
            return
        fields["updated_at"] = utc_iso()
        assignments = ", ".join(f"{key} = :{key}" for key in fields)
        fields["id"] = instance_id
        with self.connect() as conn:
            conn.execute(f"UPDATE task_instances SET {assignments} WHERE id = :id", fields)

    def get_instance(self, instance_id: str) -> dict[str, Any] | None:
        with self.connect() as conn:
            row = conn.execute("SELECT * FROM task_instances WHERE id = ?", (instance_id,)).fetchone()
        return _row(row)

    def get_template(self, template_id: str | None) -> dict[str, Any] | None:
        if not template_id:
            return None
        with self.connect() as conn:
            row = conn.execute("SELECT * FROM task_templates WHERE id = ?", (template_id,)).fetchone()
        return _row(row)

    def list_instances(self, statuses: Iterable[str] | None = None, limit: int = 200) -> list[dict[str, Any]]:
        sql = "SELECT * FROM task_instances"
        params: list[Any] = []
        if statuses:
            marks = ",".join("?" for _ in statuses)
            sql += f" WHERE status IN ({marks})"
            params.extend(list(statuses))
        sql += " ORDER BY COALESCE(due_at, scheduled_at, created_at) ASC LIMIT ?"
        params.append(limit)
        with self.connect() as conn:
            rows = conn.execute(sql, params).fetchall()
        return [_row(r) for r in rows]

    def list_templates(self, limit: int = 200) -> list[dict[str, Any]]:
        with self.connect() as conn:
            rows = conn.execute("SELECT * FROM task_templates ORDER BY created_at DESC LIMIT ?", (limit,)).fetchall()
        return [_row(r) for r in rows]

    def find_open_instance_by_title(self, query: str) -> dict[str, Any] | None:
        like = f"%{query.strip()}%"
        with self.connect() as conn:
            row = conn.execute(
                """
                SELECT * FROM task_instances
                WHERE title LIKE ? AND status NOT IN ('auto_done','user_done','cancelled')
                ORDER BY COALESCE(due_at, scheduled_at, created_at) ASC
                LIMIT 1
                """,
                (like,),
            ).fetchone()
        return _row(row)

    def add_event(self, task_instance_id: str, event_type: str, message: str = "", evidence_id: str | None = None) -> str:
        event_id = str(uuid.uuid4())
        with self.connect() as conn:
            conn.execute(
                """
                INSERT INTO task_events (id,task_instance_id,event_type,message,evidence_id,created_at)
                VALUES (?,?,?,?,?,?)
                """,
                (event_id, task_instance_id, event_type, message, evidence_id, utc_iso()),
            )
        return event_id

    def list_events(self, task_instance_id: str | None = None, limit: int = 200) -> list[dict[str, Any]]:
        if task_instance_id:
            sql = "SELECT * FROM task_events WHERE task_instance_id = ? ORDER BY created_at DESC LIMIT ?"
            params = (task_instance_id, limit)
        else:
            sql = "SELECT * FROM task_events ORDER BY created_at DESC LIMIT ?"
            params = (limit,)
        with self.connect() as conn:
            rows = conn.execute(sql, params).fetchall()
        return [_row(r) for r in rows]

    def add_evidence(self, evidence_type: str, source: str, content: Any, confidence: float = 1.0) -> str:
        evidence_id = str(uuid.uuid4())
        with self.connect() as conn:
            conn.execute(
                """
                INSERT INTO evidences (id,evidence_type,source,content,confidence,created_at)
                VALUES (?,?,?,?,?,?)
                """,
                (evidence_id, evidence_type, source, _json(content), float(confidence), utc_iso()),
            )
        return evidence_id

    def list_evidences(self, limit: int = 200) -> list[dict[str, Any]]:
        with self.connect() as conn:
            rows = conn.execute("SELECT * FROM evidences ORDER BY created_at DESC LIMIT ?", (limit,)).fetchall()
        return [_row(r) for r in rows]

    def create_job(self, task_instance_id: str | None, job_type: str, executor: str, input_data: Any = None) -> str:
        job_id = str(uuid.uuid4())
        with self.connect() as conn:
            conn.execute(
                """
                INSERT INTO jobs (id,task_instance_id,job_type,status,executor,input,created_at)
                VALUES (?,?,?,?,?,?,?)
                """,
                (job_id, task_instance_id, job_type, "pending", executor, _json(input_data), utc_iso()),
            )
        return job_id

    def update_job(self, job_id: str, **fields: Any) -> None:
        if not fields:
            return
        for key in ("input", "output"):
            if key in fields:
                fields[key] = _json(fields[key])
        assignments = ", ".join(f"{key} = :{key}" for key in fields)
        fields["id"] = job_id
        with self.connect() as conn:
            conn.execute(f"UPDATE jobs SET {assignments} WHERE id = :id", fields)

    def add_audit(self, actor: str, action: str, target_type: str, target_id: str | None, decision: str, reason: str = "") -> str:
        audit_id = str(uuid.uuid4())
        with self.connect() as conn:
            conn.execute(
                """
                INSERT INTO audit_logs (id,actor,action,target_type,target_id,decision,reason,created_at)
                VALUES (?,?,?,?,?,?,?,?)
                """,
                (audit_id, actor, action, target_type, target_id, decision, reason, utc_iso()),
            )
        return audit_id

    def list_audit(self, limit: int = 200) -> list[dict[str, Any]]:
        with self.connect() as conn:
            rows = conn.execute("SELECT * FROM audit_logs ORDER BY created_at DESC LIMIT ?", (limit,)).fetchall()
        return [_row(r) for r in rows]

    def healthcheck(self) -> dict[str, Any]:
        try:
            with self.connect() as conn:
                conn.execute("SELECT 1").fetchone()
                rows = conn.execute("SELECT name FROM sqlite_master WHERE type = 'table'").fetchall()
        except Exception as exc:
            return {
                "ok": False,
                "error": type(exc).__name__,
                "message": str(exc),
            }

        existing = {str(row["name"]) for row in rows}
        missing = sorted(REQUIRED_TABLES - existing)
        return {
            "ok": not missing,
            "missing_tables": missing,
        }


def _json(value: Any) -> str | None:
    if value is None:
        return None
    if isinstance(value, str):
        return value
    return json.dumps(value, ensure_ascii=False)


def _row(row: sqlite3.Row | None) -> dict[str, Any] | None:
    if row is None:
        return None
    return dict(row)


REQUIRED_TABLES = {
    "task_templates",
    "task_instances",
    "task_events",
    "evidences",
    "jobs",
    "audit_logs",
}


SCHEMA = """
CREATE TABLE IF NOT EXISTS task_templates (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT DEFAULT '',
    task_type TEXT NOT NULL,
    completion_mode TEXT NOT NULL,
    risk_level TEXT NOT NULL,
    repeat_rule TEXT,
    due_rule TEXT,
    remind_policy TEXT,
    auto_complete_on_success INTEGER NOT NULL DEFAULT 0,
    requires_user_confirmation INTEGER NOT NULL DEFAULT 0,
    evidence_required INTEGER NOT NULL DEFAULT 0,
    enabled INTEGER NOT NULL DEFAULT 1,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS task_instances (
    id TEXT PRIMARY KEY,
    template_id TEXT,
    title TEXT NOT NULL,
    status TEXT NOT NULL,
    scheduled_at TEXT,
    due_at TEXT,
    completed_at TEXT,
    completion_source TEXT,
    evidence_id TEXT,
    last_reminded_at TEXT,
    reminder_count INTEGER NOT NULL DEFAULT 0,
    snoozed_until TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    FOREIGN KEY(template_id) REFERENCES task_templates(id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_task_instances_status ON task_instances(status);
CREATE INDEX IF NOT EXISTS idx_task_instances_due_at ON task_instances(due_at);
CREATE INDEX IF NOT EXISTS idx_task_instances_title ON task_instances(title);

CREATE TABLE IF NOT EXISTS task_events (
    id TEXT PRIMARY KEY,
    task_instance_id TEXT NOT NULL,
    event_type TEXT NOT NULL,
    message TEXT DEFAULT '',
    evidence_id TEXT,
    created_at TEXT NOT NULL,
    FOREIGN KEY(task_instance_id) REFERENCES task_instances(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_task_events_instance ON task_events(task_instance_id);

CREATE TABLE IF NOT EXISTS evidences (
    id TEXT PRIMARY KEY,
    evidence_type TEXT NOT NULL,
    source TEXT NOT NULL,
    content TEXT,
    confidence REAL NOT NULL DEFAULT 1.0,
    created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS jobs (
    id TEXT PRIMARY KEY,
    task_instance_id TEXT,
    job_type TEXT NOT NULL,
    status TEXT NOT NULL,
    executor TEXT NOT NULL,
    input TEXT,
    output TEXT,
    error TEXT,
    created_at TEXT NOT NULL,
    started_at TEXT,
    finished_at TEXT,
    FOREIGN KEY(task_instance_id) REFERENCES task_instances(id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS audit_logs (
    id TEXT PRIMARY KEY,
    actor TEXT NOT NULL,
    action TEXT NOT NULL,
    target_type TEXT NOT NULL,
    target_id TEXT,
    decision TEXT NOT NULL,
    reason TEXT DEFAULT '',
    created_at TEXT NOT NULL
);
"""
