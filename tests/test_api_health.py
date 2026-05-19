import json
from pathlib import Path

from fastapi.testclient import TestClient

from researchops_gateway.api import create_app
from researchops_gateway.cli import main


def write_config(tmp_path: Path) -> Path:
    config_path = tmp_path / "app.yaml"
    db_path = tmp_path / "gateway.sqlite"
    log_dir = tmp_path / "logs"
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
""",
        encoding="utf-8",
    )
    return config_path


def test_health_is_lightweight_liveness(tmp_path):
    app = create_app(str(write_config(tmp_path)))

    with TestClient(app) as client:
        response = client.get("/health")

    assert response.status_code == 200
    assert response.json() == {"ok": True, "name": "Test Gateway"}


def test_ready_reports_database_status(tmp_path):
    app = create_app(str(write_config(tmp_path)))

    with TestClient(app) as client:
        response = client.get("/ready")

    assert response.status_code == 200
    body = response.json()
    assert body["ok"] is True
    assert body["checks"]["database"]["ok"] is True
    assert body["checks"]["database"]["missing_tables"] == []
    assert body["config"]["timezone"] == "Asia/Shanghai"


def test_ready_returns_503_when_database_unhealthy(tmp_path):
    app = create_app(str(write_config(tmp_path)))
    app.state.services["storage"].healthcheck = lambda: {"ok": False, "error": "broken"}

    with TestClient(app) as client:
        response = client.get("/ready")

    assert response.status_code == 503
    detail = response.json()["detail"]
    assert detail["ok"] is False
    assert detail["checks"]["database"] == {"ok": False, "error": "broken"}


def test_cli_health_prints_readiness_report(tmp_path, capsys):
    config_path = write_config(tmp_path)

    main(["--config", str(config_path), "health"])

    report = json.loads(capsys.readouterr().out)
    assert report["ok"] is True
    assert report["checks"]["database"]["ok"] is True
