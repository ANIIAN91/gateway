from __future__ import annotations

import os
from dataclasses import dataclass, field
from pathlib import Path
from typing import Any

try:
    import yaml
except Exception:  # pragma: no cover
    yaml = None


@dataclass
class TelegramConfig:
    enabled: bool = False
    token: str = ""
    chat_id: str = ""


@dataclass
class SchedulerConfig:
    enabled: bool = True
    due_scan_minutes: int = 10
    morning_plan_hour: int = 8
    morning_plan_minute: int = 0
    evening_review_hour: int = 22
    evening_review_minute: int = 0
    daily_checkin_hour: int = 8
    daily_checkin_minute: int = 5
    backup_check_hour: int = 23
    backup_check_minute: int = 30


@dataclass
class ExecutorConfig:
    daily_checkin_simulate_success: bool = True
    backup_check_path: str = "data/backups"
    service_urls: list[str] = field(default_factory=list)
    project_review_path: str = "."
    project_stale_days: int = 3


@dataclass
class S3BackupConfig:
    endpoint: str = ""
    bucket: str = ""
    region: str = ""
    prefix: str = ""
    access_key_id: str = ""
    secret_access_key: str = ""


@dataclass
class SecurityConfig:
    default_deny_risk_level: str = "critical"
    require_confirmation_from_risk_level: str = "high"


@dataclass
class AppConfig:
    name: str = "ResearchOps Gateway Agent"
    timezone: str = "Asia/Shanghai"
    db_path: str = "data/gateway.sqlite"
    log_dir: str = "logs"
    telegram: TelegramConfig = field(default_factory=TelegramConfig)
    scheduler: SchedulerConfig = field(default_factory=SchedulerConfig)
    executor: ExecutorConfig = field(default_factory=ExecutorConfig)
    s3_backup: S3BackupConfig = field(default_factory=S3BackupConfig)
    security: SecurityConfig = field(default_factory=SecurityConfig)


def _read_yaml(path: str | Path | None) -> dict[str, Any]:
    if not path or not Path(path).exists():
        return {}
    if yaml is None:
        raise RuntimeError("PyYAML is required to load YAML config")
    with open(path, "r", encoding="utf-8") as f:
        data = yaml.safe_load(f) or {}
    return data


def _bool_env(name: str, default: bool) -> bool:
    raw = os.getenv(name)
    if raw is None or raw == "":
        return default
    return raw.lower() in {"1", "true", "yes", "on"}


def load_config(path: str | Path | None = None) -> AppConfig:
    path = path or os.getenv("RESEARCHOPS_CONFIG", "config/app.yaml")
    data = _read_yaml(path)
    app_data = data.get("app", {})
    telegram_data = data.get("telegram", {})
    scheduler_data = data.get("scheduler", {})
    executor_data = data.get("executor", {})
    s3_backup_data = data.get("s3_backup", {})
    security_data = data.get("security", {})

    telegram = TelegramConfig(
        enabled=bool(telegram_data.get("enabled", False)),
        token=str(telegram_data.get("token", "")),
        chat_id=str(telegram_data.get("chat_id", "")),
    )
    scheduler = SchedulerConfig(**{**SchedulerConfig().__dict__, **scheduler_data})
    executor = ExecutorConfig(**{**ExecutorConfig().__dict__, **executor_data})
    s3_backup = S3BackupConfig(**{**S3BackupConfig().__dict__, **s3_backup_data})
    security = SecurityConfig(**{**SecurityConfig().__dict__, **security_data})

    cfg = AppConfig(
        name=str(app_data.get("name", "ResearchOps Gateway Agent")),
        timezone=str(app_data.get("timezone", "Asia/Shanghai")),
        db_path=str(app_data.get("db_path", "data/gateway.sqlite")),
        log_dir=str(app_data.get("log_dir", "logs")),
        telegram=telegram,
        scheduler=scheduler,
        executor=executor,
        s3_backup=s3_backup,
        security=security,
    )

    cfg.db_path = os.getenv("RESEARCHOPS_DB_PATH", cfg.db_path)
    cfg.timezone = os.getenv("RESEARCHOPS_TIMEZONE", cfg.timezone)
    cfg.telegram.token = os.getenv("RESEARCHOPS_TELEGRAM_TOKEN", cfg.telegram.token)
    cfg.telegram.chat_id = os.getenv("RESEARCHOPS_TELEGRAM_CHAT_ID", cfg.telegram.chat_id)
    cfg.telegram.enabled = _bool_env("RESEARCHOPS_TELEGRAM_ENABLED", bool(cfg.telegram.enabled or cfg.telegram.token))
    cfg.executor.daily_checkin_simulate_success = _bool_env(
        "DAILY_CHECKIN_SIMULATE_SUCCESS", cfg.executor.daily_checkin_simulate_success
    )
    cfg.executor.backup_check_path = os.getenv("BACKUP_CHECK_PATH", cfg.executor.backup_check_path)
    cfg.executor.project_review_path = os.getenv("PROJECT_REVIEW_PATH", cfg.executor.project_review_path)
    cfg.s3_backup.endpoint = os.getenv("RESEARCHOPS_S3_ENDPOINT", os.getenv("AWS_ENDPOINT_URL", cfg.s3_backup.endpoint))
    cfg.s3_backup.bucket = os.getenv("RESEARCHOPS_S3_BUCKET", cfg.s3_backup.bucket)
    cfg.s3_backup.region = os.getenv("RESEARCHOPS_S3_REGION", os.getenv("AWS_REGION", cfg.s3_backup.region))
    cfg.s3_backup.prefix = os.getenv("RESEARCHOPS_S3_PREFIX", cfg.s3_backup.prefix)
    cfg.s3_backup.access_key_id = os.getenv(
        "RESEARCHOPS_S3_ACCESS_KEY_ID", os.getenv("AWS_ACCESS_KEY_ID", cfg.s3_backup.access_key_id)
    )
    cfg.s3_backup.secret_access_key = os.getenv(
        "RESEARCHOPS_S3_SECRET_ACCESS_KEY", os.getenv("AWS_SECRET_ACCESS_KEY", cfg.s3_backup.secret_access_key)
    )
    return cfg


def ensure_runtime_dirs(cfg: AppConfig) -> None:
    Path(cfg.db_path).parent.mkdir(parents=True, exist_ok=True)
    Path(cfg.log_dir).mkdir(parents=True, exist_ok=True)
