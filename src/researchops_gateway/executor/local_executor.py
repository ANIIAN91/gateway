from __future__ import annotations

import os
import urllib.request
from dataclasses import dataclass
from pathlib import Path
from time import time
from typing import Any

from researchops_gateway.config import AppConfig
from researchops_gateway.executor.s3_backup import S3BackupChecker
from researchops_gateway.models import CompletionMode, RiskLevel, TaskStatus, TaskType
from researchops_gateway.policy import PolicyEngine
from researchops_gateway.tasks import TaskService
from researchops_gateway.time_utils import utc_iso


@dataclass
class ExecutionResult:
    ok: bool
    message: str
    task_id: str | None = None
    evidence_id: str | None = None
    data: dict[str, Any] | None = None


class LocalExecutor:
    def __init__(self, task_service: TaskService, policy: PolicyEngine, config: AppConfig):
        self.task_service = task_service
        self.policy = policy
        self.config = config
        self.storage = task_service.storage

    def run_daily_checkin(self) -> ExecutionResult:
        decision = self.policy.assess(RiskLevel.LOW.value, "daily-checkin", whitelist=True)
        if not decision.allowed:
            self.storage.add_audit("executor", "daily_checkin", "skill", "daily-checkin", decision.decision, decision.reason)
            return ExecutionResult(False, f"Policy refused: {decision.reason}")

        task = self.task_service.create_task(
            title="每日签到",
            description="自动生成的每日签到任务",
            actor="executor",
            task_type=TaskType.AUTO.value,
            completion_mode=CompletionMode.AUTO.value,
            risk_level=RiskLevel.LOW.value,
            auto_complete_on_success=True,
            requires_user_confirmation=False,
            evidence_required=True,
        )
        self.task_service.set_status(task["id"], TaskStatus.AUTO_RUNNING.value, actor="executor", reason="daily checkin started")
        job_id = self.storage.create_job(task["id"], "daily-checkin", "local")
        self.storage.update_job(job_id, status="running", started_at=utc_iso())
        success = _env_bool("DAILY_CHECKIN_SIMULATE_SUCCESS", self.config.executor.daily_checkin_simulate_success)
        if success:
            evidence_id = self.task_service.create_evidence(
                "api_result",
                "daily-checkin",
                {"success": True, "message": "mock success", "job_id": job_id},
            )
            done = self.task_service.auto_complete_with_evidence(task["id"], evidence_id, actor="executor")
            self.storage.update_job(job_id, status="success", output={"evidence_id": evidence_id}, finished_at=utc_iso())
            return ExecutionResult(True, "每日签到已自动完成。", done["id"], evidence_id)

        self.task_service.set_status(task["id"], TaskStatus.FAILED.value, actor="executor", reason="simulated failure")
        self.storage.update_job(job_id, status="failed", error="simulated failure", finished_at=utc_iso())
        return ExecutionResult(False, "每日签到失败，已记录为 failed。", task["id"])

    def run_backup_check(self, path: str | None = None) -> ExecutionResult:
        target = Path(path or self.config.executor.backup_check_path)
        task = self.task_service.create_task(
            title="服务器备份检查",
            description=f"检查备份路径：{target}",
            actor="executor",
            task_type=TaskType.EVIDENCE.value,
            completion_mode=CompletionMode.EVIDENCE.value,
            risk_level=RiskLevel.MEDIUM.value,
            auto_complete_on_success=True,
            requires_user_confirmation=False,
            evidence_required=True,
        )
        decision = self.policy.assess(RiskLevel.MEDIUM.value, "backup-check", read_only=True, whitelist=True)
        if not decision.allowed:
            self.storage.add_audit("executor", "backup_check", "skill", "backup-check", decision.decision, decision.reason)
            return ExecutionResult(False, decision.reason, task["id"])

        job_id = self.storage.create_job(task["id"], "backup-check", "local", {"path": str(target)})
        self.storage.update_job(job_id, status="running", started_at=utc_iso())
        if target.exists():
            stat = target.stat()
            evidence_id = self.task_service.create_evidence(
                "file_exists",
                "backup-check",
                {"path": str(target), "mtime": stat.st_mtime, "size": stat.st_size, "job_id": job_id},
            )
            done = self.task_service.auto_complete_with_evidence(task["id"], evidence_id, actor="executor")
            self.storage.update_job(job_id, status="success", output={"exists": True, "evidence_id": evidence_id}, finished_at=utc_iso())
            return ExecutionResult(True, f"备份检查通过：{target}", done["id"], evidence_id)

        self.task_service.set_status(task["id"], TaskStatus.RISK.value, actor="executor", reason="backup evidence missing")
        self.storage.update_job(job_id, status="failed", error="backup path not found", finished_at=utc_iso())
        return ExecutionResult(False, f"备份检查未通过：{target} 不存在。", task["id"])

    def run_s3_backup_check(self, prefix: str | None = None, object_key: str | None = None) -> ExecutionResult:
        cfg = self.config.s3_backup
        check_prefix = prefix if prefix is not None else cfg.prefix
        check_object_key = object_key or ""
        target = check_object_key or check_prefix or "<bucket root>"
        task = self.task_service.create_task(
            title="S3备份检查",
            description=f"检查 S3/OSS 备份证据：{cfg.bucket}/{target}",
            actor="executor",
            task_type=TaskType.EVIDENCE.value,
            completion_mode=CompletionMode.EVIDENCE.value,
            risk_level=RiskLevel.MEDIUM.value,
            auto_complete_on_success=True,
            requires_user_confirmation=False,
            evidence_required=True,
        )
        decision = self.policy.assess(RiskLevel.MEDIUM.value, "s3-backup-check", read_only=True, whitelist=True)
        if not decision.allowed:
            self.storage.add_audit("executor", "s3_backup_check", "skill", "s3-backup-check", decision.decision, decision.reason)
            return ExecutionResult(False, decision.reason, task["id"])

        job_input = {"bucket": cfg.bucket, "prefix": check_prefix, "object_key": check_object_key}
        job_id = self.storage.create_job(task["id"], "s3-backup-check", "local", job_input)
        self.storage.update_job(job_id, status="running", started_at=utc_iso())
        result = S3BackupChecker().check(
            endpoint=cfg.endpoint,
            bucket=cfg.bucket,
            region=cfg.region,
            access_key_id=cfg.access_key_id,
            secret_access_key=cfg.secret_access_key,
            prefix=check_prefix,
            object_key=check_object_key,
        )
        evidence_payload = {
            "mode": result.mode,
            "endpoint_host": result.endpoint_host,
            "bucket": result.bucket,
            "prefix": result.prefix,
            "object_key": result.object_key,
            "matched_keys": result.matched_keys,
            "status_code": result.status_code,
            "job_id": job_id,
        }
        if result.ok:
            evidence_id = self.task_service.create_evidence("s3_backup", "s3-backup-check", evidence_payload)
            done = self.task_service.auto_complete_with_evidence(task["id"], evidence_id, actor="executor")
            self.storage.update_job(job_id, status="success", output={"evidence_id": evidence_id, **evidence_payload}, finished_at=utc_iso())
            return ExecutionResult(True, "S3备份检查通过。", done["id"], evidence_id, evidence_payload)

        self.task_service.set_status(task["id"], TaskStatus.RISK.value, actor="executor", reason="s3 backup evidence missing")
        self.storage.update_job(job_id, status="failed", output=evidence_payload, error=result.error, finished_at=utc_iso())
        return ExecutionResult(False, f"S3备份检查未通过：{result.error}", task["id"], data=evidence_payload)

    def run_service_health_check(self, urls: list[str] | None = None) -> ExecutionResult:
        urls = urls if urls is not None else self.config.executor.service_urls
        task = self.task_service.create_task(
            title="服务健康检查",
            description="检查配置的 HTTP 服务",
            actor="executor",
            task_type=TaskType.EVIDENCE.value,
            completion_mode=CompletionMode.EVIDENCE.value,
            risk_level=RiskLevel.MEDIUM.value,
            auto_complete_on_success=True,
            requires_user_confirmation=False,
            evidence_required=True,
        )
        job_id = self.storage.create_job(task["id"], "server-health-check", "local", {"urls": urls})
        self.storage.update_job(job_id, status="running", started_at=utc_iso())
        results = []
        ok = True
        if not urls:
            evidence_id = self.task_service.create_evidence(
                "service_health",
                "server-health-check",
                {"configured_urls": [], "status": "no urls configured", "job_id": job_id},
                confidence=0.5,
            )
            done = self.task_service.auto_complete_with_evidence(task["id"], evidence_id, actor="executor")
            self.storage.update_job(job_id, status="success", output={"no_urls": True, "evidence_id": evidence_id}, finished_at=utc_iso())
            return ExecutionResult(True, "服务健康检查完成：未配置 URL，记录为空检查。", done["id"], evidence_id)

        for url in urls:
            started = time()
            try:
                req = urllib.request.Request(url, method="GET")
                with urllib.request.urlopen(req, timeout=5) as resp:
                    code = int(resp.status)
                elapsed = round(time() - started, 3)
                url_ok = 200 <= code < 400
                ok = ok and url_ok
                results.append({"url": url, "status": code, "ok": url_ok, "elapsed": elapsed})
            except Exception as exc:
                ok = False
                results.append({"url": url, "ok": False, "error": str(exc)})

        evidence_id = self.task_service.create_evidence("service_health", "server-health-check", {"results": results, "job_id": job_id})
        if ok:
            done = self.task_service.auto_complete_with_evidence(task["id"], evidence_id, actor="executor")
            self.storage.update_job(job_id, status="success", output={"results": results, "evidence_id": evidence_id}, finished_at=utc_iso())
            return ExecutionResult(True, "服务健康检查通过。", done["id"], evidence_id, {"results": results})
        self.task_service.set_status(task["id"], TaskStatus.RISK.value, actor="executor", reason="service health failed")
        self.storage.update_job(job_id, status="failed", output={"results": results, "evidence_id": evidence_id}, error="one or more services failed", finished_at=utc_iso())
        return ExecutionResult(False, "服务健康检查失败，已标记 risk。", task["id"], evidence_id, {"results": results})

    def run_project_review(self, path: str | None = None, stale_days: int | None = None) -> ExecutionResult:
        target = Path(path or self.config.executor.project_review_path)
        stale_days = stale_days or self.config.executor.project_stale_days
        task = self.task_service.create_task(
            title="项目推进检查",
            description=f"检查项目路径：{target}",
            actor="executor",
            task_type=TaskType.PROGRESS.value,
            completion_mode=CompletionMode.PROGRESS.value,
            risk_level=RiskLevel.MEDIUM.value,
            auto_complete_on_success=False,
            requires_user_confirmation=False,
            evidence_required=False,
        )
        job_id = self.storage.create_job(task["id"], "project-review", "local", {"path": str(target), "stale_days": stale_days})
        self.storage.update_job(job_id, status="running", started_at=utc_iso())
        if not target.exists():
            self.task_service.set_status(task["id"], TaskStatus.RISK.value, actor="executor", reason="project path missing")
            self.storage.update_job(job_id, status="failed", error="project path not found", finished_at=utc_iso())
            return ExecutionResult(False, f"项目路径不存在：{target}", task["id"])

        latest = _latest_mtime(target)
        age_seconds = max(0, time() - latest)
        age_days = age_seconds / 86400
        evidence_id = self.task_service.create_evidence(
            "project_progress",
            "project-review",
            {"path": str(target), "latest_mtime": latest, "age_days": round(age_days, 2), "job_id": job_id},
        )
        if age_days <= stale_days:
            self.storage.add_event(task["id"], "progress_detected", "Project has recent file updates", evidence_id)
            self.storage.update_job(job_id, status="success", output={"age_days": age_days, "evidence_id": evidence_id}, finished_at=utc_iso())
            return ExecutionResult(True, f"项目最近 {age_days:.1f} 天内有推进。", task["id"], evidence_id)
        self.task_service.set_status(task["id"], TaskStatus.STALE.value, actor="executor", reason=f"no update for {age_days:.1f} days")
        self.storage.update_job(job_id, status="failed", output={"age_days": age_days, "evidence_id": evidence_id}, error="project stale", finished_at=utc_iso())
        return ExecutionResult(False, f"项目已约 {age_days:.1f} 天没有推进，建议拆小任务。", task["id"], evidence_id)


def _latest_mtime(path: Path) -> float:
    if path.is_file():
        return path.stat().st_mtime
    latest = path.stat().st_mtime
    for root, dirs, files in os.walk(path):
        dirs[:] = [d for d in dirs if d not in {".git", ".venv", "__pycache__", "node_modules"}]
        for name in files:
            try:
                latest = max(latest, (Path(root) / name).stat().st_mtime)
            except OSError:
                continue
    return latest


def _env_bool(name: str, default: bool) -> bool:
    raw = os.getenv(name)
    if raw is None or raw == "":
        return default
    return raw.lower() in {"1", "true", "yes", "on"}
