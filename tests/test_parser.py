from researchops_gateway.models import CompletionMode, RiskLevel
from researchops_gateway.tasks.parser import infer_task_profile, parse_command


def test_parse_add_credit_card():
    cmd = parse_command("添加任务：5月25日信用卡还款，没确认就一直提醒")
    assert cmd.kind == "add"
    assert "信用卡还款" in cmd.title
    assert cmd.args["completion_mode"] == CompletionMode.USER_CONFIRM.value
    assert cmd.args["risk_level"] == RiskLevel.HIGH.value
    assert cmd.args["requires_user_confirmation"] is True


def test_parse_today():
    assert parse_command("今日任务").kind == "today"


def test_infer_auto_checkin():
    profile = infer_task_profile("每日签到")
    assert profile["completion_mode"] == CompletionMode.AUTO.value
    assert profile["evidence_required"] is True
