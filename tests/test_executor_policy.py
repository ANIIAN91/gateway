from pathlib import Path

from researchops_gateway.config import AppConfig, ExecutorConfig
from researchops_gateway.executor import LocalExecutor
from researchops_gateway.models import TaskStatus
from researchops_gateway.policy import PolicyEngine
from researchops_gateway.storage import SQLiteStorage
from researchops_gateway.tasks import TaskService


def make_executor(tmp_path: Path) -> LocalExecutor:
    storage = SQLiteStorage(str(tmp_path / "test.sqlite"))
    storage.init()
    cfg = AppConfig(db_path=str(tmp_path / "test.sqlite"), executor=ExecutorConfig(backup_check_path=str(tmp_path / "backups")))
    service = TaskService(storage)
    return LocalExecutor(service, PolicyEngine(), cfg)


def test_policy_high_requires_confirmation():
    decision = PolicyEngine().assess("high", "send email")
    assert decision.decision == "require_confirmation"


def test_daily_checkin_auto_done(tmp_path, monkeypatch):
    monkeypatch.setenv("DAILY_CHECKIN_SIMULATE_SUCCESS", "true")
    executor = make_executor(tmp_path)
    result = executor.run_daily_checkin()
    assert result.ok is True
    task = executor.storage.get_instance(result.task_id)
    assert task["status"] == TaskStatus.AUTO_DONE.value
    assert result.evidence_id is not None


def test_backup_missing_is_risk(tmp_path):
    executor = make_executor(tmp_path)
    result = executor.run_backup_check()
    assert result.ok is False
    task = executor.storage.get_instance(result.task_id)
    assert task["status"] == TaskStatus.RISK.value
