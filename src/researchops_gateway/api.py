from __future__ import annotations

from dataclasses import asdict
from typing import Any

from fastapi import FastAPI, HTTPException
from pydantic import BaseModel, Field

from researchops_gateway.cli import build_services
from researchops_gateway.health import build_readiness_report


class CommandRequest(BaseModel):
    text: str
    actor: str = "api"


class CreateTaskRequest(BaseModel):
    text: str
    actor: str = "api"


class DoneRequest(BaseModel):
    query: str
    actor: str = "api"


class ExecutorRunRequest(BaseModel):
    job_type: str
    input: dict[str, Any] = Field(default_factory=dict)


class S3ConfigRequest(BaseModel):
    endpoint: str | None = None
    bucket: str | None = None
    region: str | None = None
    prefix: str | None = None
    access_key_id: str | None = None
    secret_access_key: str | None = None


def create_app(config_path: str | None = None) -> FastAPI:
    services = build_services(config_path)
    gateway = services["gateway"]
    task_service = services["task_service"]
    storage = services["storage"]
    executor = services["executor"]

    app = FastAPI(title="ResearchOps Gateway Agent", version="0.1.0")
    app.state.services = services

    @app.get("/health")
    def health() -> dict[str, Any]:
        return {"ok": True, "name": services["config"].name}

    @app.get("/ready")
    def ready() -> dict[str, Any]:
        report = build_readiness_report(services)
        if not report["ok"]:
            raise HTTPException(status_code=503, detail=report)
        return report

    @app.post("/commands")
    def command(req: CommandRequest) -> dict[str, Any]:
        return {"reply": gateway.handle_text(req.text, actor=req.actor)}

    @app.post("/tasks")
    def create_task(req: CreateTaskRequest) -> dict[str, Any]:
        try:
            task = task_service.create_task_from_text(req.text, actor=req.actor)
            return {"task": task}
        except Exception as exc:
            raise HTTPException(status_code=400, detail=str(exc)) from exc

    @app.get("/tasks")
    def list_tasks(limit: int = 200) -> dict[str, Any]:
        return {"tasks": task_service.list_all(limit=limit)}

    @app.get("/tasks/today")
    def today() -> dict[str, Any]:
        return {"tasks": task_service.list_today()}

    @app.post("/tasks/done")
    def done(req: DoneRequest) -> dict[str, Any]:
        try:
            return {"task": task_service.mark_user_done(req.query, actor=req.actor)}
        except LookupError as exc:
            raise HTTPException(status_code=404, detail=str(exc)) from exc

    @app.get("/tasks/{task_id}/events")
    def events(task_id: str) -> dict[str, Any]:
        return {"events": storage.list_events(task_id)}

    @app.get("/audit")
    def audit(limit: int = 200) -> dict[str, Any]:
        return {"audit_logs": storage.list_audit(limit=limit)}

    @app.get("/evidences")
    def evidences(limit: int = 200) -> dict[str, Any]:
        return {"evidences": storage.list_evidences(limit=limit)}

    @app.get("/plan/morning")
    def morning_plan() -> dict[str, Any]:
        return {"text": task_service.morning_plan()}

    @app.get("/review/evening")
    def evening_review() -> dict[str, Any]:
        return {"text": task_service.evening_review()}

    @app.get("/executor/capabilities")
    def executor_capabilities() -> dict[str, Any]:
        return {
            "executor": "python-local",
            "capabilities": [
                {"job_type": "daily-checkin", "description": "Run the daily check-in automation."},
                {"job_type": "backup-check", "description": "Check whether a backup path exists."},
                {"job_type": "s3-backup-check", "description": "Check whether configured S3/OSS backup evidence exists."},
                {"job_type": "server-health-check", "description": "Check configured or provided HTTP URLs."},
                {"job_type": "project-review", "description": "Check whether a project path has recent activity."},
            ],
        }

    @app.get("/config/s3")
    def s3_config() -> dict[str, Any]:
        return _s3_config_payload(services["config"])

    @app.post("/config/s3")
    def update_s3_config(req: S3ConfigRequest) -> dict[str, Any]:
        cfg = services["config"].s3_backup
        _apply_optional(req.endpoint, "endpoint", cfg)
        _apply_optional(req.bucket, "bucket", cfg)
        _apply_optional(req.region, "region", cfg)
        _apply_optional(req.prefix, "prefix", cfg)
        _apply_optional(req.access_key_id, "access_key_id", cfg)
        _apply_optional(req.secret_access_key, "secret_access_key", cfg)
        return _s3_config_payload(services["config"])

    @app.post("/executor/run")
    def executor_run(req: ExecutorRunRequest) -> dict[str, Any]:
        try:
            if req.job_type == "daily-checkin":
                result = executor.run_daily_checkin()
            elif req.job_type == "backup-check":
                result = executor.run_backup_check(path=req.input.get("path"))
            elif req.job_type == "s3-backup-check":
                result = executor.run_s3_backup_check(
                    prefix=req.input.get("prefix"),
                    object_key=req.input.get("object_key"),
                )
            elif req.job_type == "server-health-check":
                urls = req.input.get("urls")
                result = executor.run_service_health_check(urls=urls if isinstance(urls, list) else None)
            elif req.job_type == "project-review":
                result = executor.run_project_review(
                    path=req.input.get("path"),
                    stale_days=req.input.get("stale_days"),
                )
            else:
                raise ValueError(f"Unsupported executor job_type: {req.job_type}")
        except Exception as exc:
            raise HTTPException(status_code=400, detail=str(exc)) from exc
        return {"result": asdict(result)}

    return app


def _apply_optional(value: str | None, name: str, target: Any) -> None:
    if value is None:
        return
    setattr(target, name, value.strip())


def _s3_config_payload(config: Any) -> dict[str, Any]:
    cfg = config.s3_backup
    return {
        "config": {
            "endpoint": cfg.endpoint,
            "bucket": cfg.bucket,
            "region": cfg.region,
            "prefix": cfg.prefix,
        },
        "s3": {
            "endpoint_configured": bool(cfg.endpoint),
            "bucket_configured": bool(cfg.bucket),
            "region_configured": bool(cfg.region),
            "prefix_configured": bool(cfg.prefix),
            "access_key_id_configured": bool(cfg.access_key_id),
            "secret_access_key_configured": bool(cfg.secret_access_key),
            "ready": bool(cfg.endpoint and cfg.bucket and cfg.access_key_id and cfg.secret_access_key),
        },
    }


app = create_app()
