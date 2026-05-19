#!/usr/bin/env bash
set -euo pipefail

GO_URL="${GO_URL:-http://127.0.0.1:18789}"
PYTHON="${PYTHON:-python}"

branch="$(git branch --show-current)"
commit="$(git log -1 --pretty='%h %s')"
if [ -z "$(git status --porcelain)" ]; then
  worktree="clean"
else
  worktree="dirty"
fi

ready="$(curl -fsS --max-time 5 "$GO_URL/ready")"
status="$(curl -fsS --max-time 5 "$GO_URL/status")"

printf 'branch: %s\n' "$branch"
printf 'latest_commit: %s\n' "$commit"
printf 'worktree: %s\n' "$worktree"
printf 'go_url: %s\n' "$GO_URL"

printf '%s' "$ready" | "$PYTHON" -c '
import json
import sys

data = json.load(sys.stdin)
ready = str(data.get("ok") is True).lower()
print("ready: " + ready)
'

printf '%s' "$status" | "$PYTHON" -c '
import json
import sys

data = json.load(sys.stdin)
queue = data.get("queue", {})
queue_by_status = queue.get("by_status", {})
worker = queue.get("worker", {})
tasks = data.get("tasks", {})
telegram = data.get("telegram", {})
status_ok = str(data.get("ok") is True).lower()
print("status_ok: " + status_ok)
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

printf 'acceptance_command: make acceptance CHECK_LLM=0 PYTHON=.venv/bin/python\n'
printf 'review_packet: docs/REVIEW_PACKET.md\n'
