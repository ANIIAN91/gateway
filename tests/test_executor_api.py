from pathlib import Path

from fastapi.testclient import TestClient

from researchops_gateway.api import create_app


def write_config(tmp_path: Path) -> Path:
    config_path = tmp_path / "app.yaml"
    db_path = tmp_path / "gateway.sqlite"
    log_dir = tmp_path / "logs"
    backup_dir = tmp_path / "backups"
    backup_dir.mkdir()
    config_path.write_text(
        f"""
app:
  name: Test Gateway
  timezone: Asia/Shanghai
  db_path: {db_path}
  log_dir: {log_dir}

telegram:
  enabled: false
  token: ""
  chat_id: ""

executor:
  backup_check_path: {backup_dir}
""",
        encoding="utf-8",
    )
    return config_path


def test_executor_capabilities(tmp_path):
    app = create_app(str(write_config(tmp_path)))

    with TestClient(app) as client:
        response = client.get("/executor/capabilities")

    assert response.status_code == 200
    body = response.json()
    assert body["executor"] == "python-local"
    assert {item["job_type"] for item in body["capabilities"]} >= {"daily-checkin", "backup-check"}


def test_executor_run_backup_check(tmp_path):
    app = create_app(str(write_config(tmp_path)))

    with TestClient(app) as client:
        response = client.post("/executor/run", json={"job_type": "backup-check", "input": {}})

    assert response.status_code == 200
    result = response.json()["result"]
    assert result["ok"] is True
    assert result["task_id"]
    assert result["evidence_id"]
