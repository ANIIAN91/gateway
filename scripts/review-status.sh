#!/usr/bin/env bash
set -euo pipefail

GO_URL="${GO_URL:-http://127.0.0.1:18789}"
PYTHON_EXECUTOR_URL="${PYTHON_EXECUTOR_URL:-http://127.0.0.1:8000}"
FRONTEND_URL="${FRONTEND_URL:-http://127.0.0.1:5173}"
PYTHON="${PYTHON:-python}"

branch="$(git branch --show-current)"
commit="$(git log -1 --pretty='%h %s')"
if [ -z "$(git status --porcelain)" ]; then
  worktree="clean"
else
  worktree="dirty"
fi

ready="$(curl -fsS --max-time 5 "$GO_URL/ready" 2>/dev/null || true)"
status="$(curl -fsS --max-time 5 "$GO_URL/status" 2>/dev/null || true)"

printf 'branch: %s\n' "$branch"
printf 'latest_commit: %s\n' "$commit"
printf 'worktree: %s\n' "$worktree"
printf 'go_url: %s\n' "$GO_URL"
printf 'python_executor_url: %s\n' "$PYTHON_EXECUTOR_URL"
printf 'frontend_url: %s\n' "$FRONTEND_URL"

if curl -fsS --max-time 3 "$PYTHON_EXECUTOR_URL/health" >/dev/null 2>&1; then
	printf 'python_executor_ready: true\n'
else
	printf 'python_executor_ready: false\n'
fi

if curl -fsS --max-time 3 "$FRONTEND_URL/" >/dev/null 2>&1; then
	printf 'frontend_ready: true\n'
else
	printf 'frontend_ready: false\n'
fi

if [ -n "$ready" ]; then
	printf '%s' "$ready" | "$PYTHON" -c '
import json
import sys

data = json.load(sys.stdin)
ready = str(data.get("ok") is True).lower()
print("ready: " + ready)
'
else
	printf 'ready: false\n'
fi

if [ -n "$status" ]; then
	printf '%s' "$status" | "$PYTHON" -c '
import json
import sys

data = json.load(sys.stdin)
queue = data.get("queue", {})
queue_by_status = queue.get("by_status", {})
worker = queue.get("worker", {})
tasks = data.get("tasks", {})
telegram = data.get("telegram", {})
config = data.get("config", {})
status_ok = str(data.get("ok") is True).lower()
print("status_ok: " + status_ok)
print("go_config_python_executor_url: " + str(config.get("python_executor_url", "")))
print("tasks_total: " + str(tasks.get("total", 0)))
print(
    "queue: "
    + "pending=" + str(queue_by_status.get("pending", 0))
    + " running=" + str(queue_by_status.get("running", 0))
    + " success=" + str(queue_by_status.get("success", 0))
    + " failed=" + str(queue_by_status.get("failed", 0))
)
queue_worker_enabled = str(worker.get("enabled") is True).lower()
print("queue_worker_enabled: " + queue_worker_enabled)
telegram_token_configured = str(telegram.get("bot_token_configured") is True).lower()
telegram_chat_configured = str(telegram.get("chat_id_configured") is True).lower()
print("telegram_bot_token_configured: " + telegram_token_configured)
print("telegram_chat_id_configured: " + telegram_chat_configured)
'
else
	printf 'status_ok: false\n'
	printf 'go_config_python_executor_url: unknown\n'
	printf 'tasks_total: unknown\n'
	printf 'queue: pending=unknown running=unknown success=unknown failed=unknown\n'
	printf 'queue_worker_enabled: unknown\n'
	printf 'telegram_bot_token_configured: unknown\n'
	printf 'telegram_chat_id_configured: unknown\n'
fi

printf 'acceptance_command: make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python\n'
printf 'review_packet: docs/REVIEW_PACKET.md\n'
