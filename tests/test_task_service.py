from pathlib import Path

from researchops_gateway.models import TaskStatus
from researchops_gateway.storage import SQLiteStorage
from researchops_gateway.tasks import TaskService


def make_service(tmp_path: Path) -> TaskService:
    storage = SQLiteStorage(str(tmp_path / "test.sqlite"))
    storage.init()
    return TaskService(storage)


def test_create_and_complete_user_task(tmp_path):
    service = make_service(tmp_path)
    task = service.create_task_from_text("添加任务：5月25日信用卡还款，没确认就一直提醒")
    assert task["status"] == TaskStatus.WAITING_CONFIRM.value
    done = service.mark_user_done("信用卡还款")
    assert done["status"] == TaskStatus.USER_DONE.value
    events = service.storage.list_events(done["id"])
    assert any(e["event_type"] == "user_mark_done" for e in events)


def test_snooze_task(tmp_path):
    service = make_service(tmp_path)
    service.create_task_from_text("添加任务：明天上午9点提醒我交材料")
    task = service.snooze_task("交材料", None)
    assert task["status"] == TaskStatus.SNOOZED.value
    assert task["snoozed_until"] is not None


def test_evidence_auto_complete(tmp_path):
    service = make_service(tmp_path)
    task = service.create_task("服务器备份检查", completion_mode="evidence", task_type="evidence", evidence_required=True)
    evidence_id = service.create_evidence("file_exists", "test", {"path": "/tmp/demo"})
    done = service.auto_complete_with_evidence(task["id"], evidence_id)
    assert done["status"] == TaskStatus.AUTO_DONE.value
    assert done["evidence_id"] == evidence_id
