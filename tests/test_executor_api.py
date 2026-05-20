from pathlib import Path
import threading
from http.server import BaseHTTPRequestHandler, HTTPServer

from fastapi.testclient import TestClient

from researchops_gateway.api import create_app


def write_config(tmp_path: Path, s3_endpoint: str = "http://127.0.0.1:1") -> Path:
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

s3_backup:
  endpoint: {s3_endpoint}
  bucket: test-bucket
  region: us-test-1
  prefix: daily/
  access_key_id: test-access-key-id
  secret_access_key: test-secret-value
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
    assert {item["job_type"] for item in body["capabilities"]} >= {"daily-checkin", "backup-check", "s3-backup-check"}


def test_executor_run_backup_check(tmp_path):
    app = create_app(str(write_config(tmp_path)))

    with TestClient(app) as client:
        response = client.post("/executor/run", json={"job_type": "backup-check", "input": {}})

    assert response.status_code == 200
    result = response.json()["result"]
    assert result["ok"] is True
    assert result["task_id"]
    assert result["evidence_id"]


def test_executor_run_s3_backup_check(tmp_path):
    class Handler(BaseHTTPRequestHandler):
        def do_GET(self):
            self.send_response(200)
            self.send_header("Content-Type", "application/xml")
            self.end_headers()
            self.wfile.write(
                b"""<ListBucketResult><Contents><Key>daily/backup.sqlite</Key></Contents></ListBucketResult>"""
            )

        def log_message(self, *_args):
            return

    server, endpoint = start_server(Handler)
    try:
        app = create_app(str(write_config(tmp_path, endpoint)))
        with TestClient(app) as client:
            response = client.post("/executor/run", json={"job_type": "s3-backup-check", "input": {}})
    finally:
        server.shutdown()

    assert response.status_code == 200
    result = response.json()["result"]
    assert result["ok"] is True
    assert result["evidence_id"]
    assert result["data"]["matched_keys"] == ["daily/backup.sqlite"]
    assert "test-secret-value" not in response.text


def test_executor_s3_config_endpoint_updates_runtime_without_returning_secret(tmp_path):
    app = create_app(str(write_config(tmp_path)))

    with TestClient(app) as client:
        response = client.post(
            "/config/s3",
            json={
                "endpoint": "https://s3.updated.test",
                "bucket": "updated-bucket",
                "access_key_id": "updated-access-key",
                "secret_access_key": "updated-secret-value",
            },
        )
        get_response = client.get("/config/s3")

    assert response.status_code == 200
    assert get_response.status_code == 200
    body = response.json()
    assert body["config"]["endpoint"] == "https://s3.updated.test"
    assert body["config"]["bucket"] == "updated-bucket"
    assert body["s3"]["ready"] is True
    assert "updated-secret-value" not in response.text
    assert "updated-access-key" not in response.text
    assert "updated-secret-value" not in get_response.text


def start_server(handler: type[BaseHTTPRequestHandler]) -> tuple[HTTPServer, str]:
    server = HTTPServer(("127.0.0.1", 0), handler)
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    host, port = server.server_address
    return server, f"http://{host}:{port}"
