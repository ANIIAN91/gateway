from __future__ import annotations

from typing import Any

from fastapi import FastAPI, HTTPException
from pydantic import BaseModel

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


def create_app(config_path: str | None = None) -> FastAPI:
    services = build_services(config_path)
    gateway = services["gateway"]
    task_service = services["task_service"]
    storage = services["storage"]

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

    return app


app = create_app()
