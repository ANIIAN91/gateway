from __future__ import annotations

from typing import Any


def build_readiness_report(services: dict[str, Any]) -> dict[str, Any]:
    cfg = services["config"]
    storage = services["storage"]
    database = storage.healthcheck()
    return {
        "ok": bool(database.get("ok")),
        "name": cfg.name,
        "checks": {
            "database": database,
        },
        "config": {
            "timezone": cfg.timezone,
            "scheduler_enabled": bool(cfg.scheduler.enabled),
            "telegram_enabled": bool(cfg.telegram.enabled),
        },
    }

