from __future__ import annotations

import json
import threading
from http.server import BaseHTTPRequestHandler, HTTPServer
from pathlib import Path

from researchops_gateway.config import AppConfig, S3BackupConfig
from researchops_gateway.executor import LocalExecutor
from researchops_gateway.executor.s3_backup import S3BackupChecker
from researchops_gateway.models import TaskStatus
from researchops_gateway.policy import PolicyEngine
from researchops_gateway.storage import SQLiteStorage
from researchops_gateway.tasks import TaskService


def make_executor(tmp_path: Path, endpoint: str) -> LocalExecutor:
    storage = SQLiteStorage(str(tmp_path / "test.sqlite"))
    storage.init()
    cfg = AppConfig(
        db_path=str(tmp_path / "test.sqlite"),
        s3_backup=S3BackupConfig(
            endpoint=endpoint,
            bucket="researchops",
            region="us-test-1",
            prefix="daily/",
            access_key_id="access-key-id",
            secret_access_key="secret-value",
        ),
    )
    service = TaskService(storage)
    return LocalExecutor(service, PolicyEngine(), cfg)


def test_s3_backup_checker_lists_prefix_without_secret_in_headers():
    seen: dict[str, str] = {}

    class Handler(BaseHTTPRequestHandler):
        def do_GET(self):
            seen["path"] = self.path
            seen["authorization"] = self.headers.get("Authorization", "")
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
        result = S3BackupChecker().check(
            endpoint=endpoint,
            bucket="researchops",
            region="us-test-1",
            prefix="daily/",
            access_key_id="access-key-id",
            secret_access_key="secret-value",
        )
    finally:
        server.shutdown()

    assert result.ok is True
    assert result.matched_keys == ["daily/backup.sqlite"]
    assert seen["path"].startswith("/researchops?")
    assert "access-key-id" in seen["authorization"]
    assert "secret-value" not in seen["authorization"]


def test_s3_backup_executor_auto_completes_with_sanitized_evidence(tmp_path):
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
        executor = make_executor(tmp_path, endpoint)
        result = executor.run_s3_backup_check()
    finally:
        server.shutdown()

    assert result.ok is True
    assert result.task_id
    assert result.evidence_id
    task = executor.storage.get_instance(result.task_id)
    assert task["status"] == TaskStatus.AUTO_DONE.value
    evidence = executor.storage.list_evidences(limit=1)[0]
    content = json.loads(evidence["content"])
    assert content["matched_keys"] == ["daily/backup.sqlite"]
    assert "secret-value" not in evidence["content"]


def test_s3_backup_executor_marks_missing_evidence_as_risk(tmp_path):
    class Handler(BaseHTTPRequestHandler):
        def do_GET(self):
            self.send_response(200)
            self.send_header("Content-Type", "application/xml")
            self.end_headers()
            self.wfile.write(b"<ListBucketResult></ListBucketResult>")

        def log_message(self, *_args):
            return

    server, endpoint = start_server(Handler)
    try:
        executor = make_executor(tmp_path, endpoint)
        result = executor.run_s3_backup_check()
    finally:
        server.shutdown()

    assert result.ok is False
    task = executor.storage.get_instance(result.task_id)
    assert task["status"] == TaskStatus.RISK.value


def start_server(handler: type[BaseHTTPRequestHandler]) -> tuple[HTTPServer, str]:
    server = HTTPServer(("127.0.0.1", 0), handler)
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    host, port = server.server_address
    return server, f"http://{host}:{port}"
