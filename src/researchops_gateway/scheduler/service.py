from __future__ import annotations

from researchops_gateway.config import AppConfig
from researchops_gateway.executor import LocalExecutor
from researchops_gateway.notifier import Notifier
from researchops_gateway.tasks import TaskService


class GatewayScheduler:
    def __init__(self, task_service: TaskService, executor: LocalExecutor, notifier: Notifier, config: AppConfig):
        self.task_service = task_service
        self.executor = executor
        self.notifier = notifier
        self.config = config
        self.scheduler = None

    def start(self) -> None:
        try:
            from apscheduler.schedulers.background import BackgroundScheduler
        except Exception as exc:  # pragma: no cover
            raise RuntimeError("APScheduler is required for daemon mode") from exc

        cfg = self.config.scheduler
        self.scheduler = BackgroundScheduler(timezone=self.config.timezone)
        self.scheduler.add_job(self.scan_due_tasks, "interval", minutes=cfg.due_scan_minutes, id="due-scan", replace_existing=True)
        self.scheduler.add_job(
            self.send_morning_plan,
            "cron",
            hour=cfg.morning_plan_hour,
            minute=cfg.morning_plan_minute,
            id="morning-plan",
            replace_existing=True,
        )
        self.scheduler.add_job(
            self.send_evening_review,
            "cron",
            hour=cfg.evening_review_hour,
            minute=cfg.evening_review_minute,
            id="evening-review",
            replace_existing=True,
        )
        self.scheduler.add_job(
            self.run_daily_checkin,
            "cron",
            hour=cfg.daily_checkin_hour,
            minute=cfg.daily_checkin_minute,
            id="daily-checkin",
            replace_existing=True,
        )
        self.scheduler.add_job(
            self.run_backup_check,
            "cron",
            hour=cfg.backup_check_hour,
            minute=cfg.backup_check_minute,
            id="backup-check",
            replace_existing=True,
        )
        self.scheduler.start()

    def stop(self) -> None:
        if self.scheduler:
            self.scheduler.shutdown(wait=False)

    def scan_due_tasks(self) -> None:
        for message in self.task_service.scan_due_tasks():
            self.notifier.send(message)

    def send_morning_plan(self) -> None:
        self.notifier.send(self.task_service.morning_plan())

    def send_evening_review(self) -> None:
        self.notifier.send(self.task_service.evening_review())

    def run_daily_checkin(self) -> None:
        result = self.executor.run_daily_checkin()
        if not result.ok:
            self.notifier.send(result.message)

    def run_backup_check(self) -> None:
        result = self.executor.run_backup_check()
        if not result.ok:
            self.notifier.send(result.message)
