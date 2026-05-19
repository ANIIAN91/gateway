#!/usr/bin/env bash
set -euo pipefail

GO_URL="${GO_URL:-http://127.0.0.1:18789}"
FRONTEND_URL="${FRONTEND_URL:-http://127.0.0.1:5173}"
CHECK_LLM="${CHECK_LLM:-0}"
PYTHON="${PYTHON:-python}"

require_json_key() {
  local payload="$1"
  local key="$2"
  if ! grep -q "\"$key\"" <<<"$payload"; then
    echo "missing key '$key' in response: $payload" >&2
    exit 1
  fi
}

ready="$(curl -fsS --max-time 5 "$GO_URL/ready")"
require_json_key "$ready" "ok"

status="$(curl -fsS --max-time 5 "$GO_URL/status")"
require_json_key "$status" "queue"
require_json_key "$status" "by_status"
require_json_key "$status" "worker"
pending="$("$PYTHON" -c 'import json,sys; print(json.load(sys.stdin)["queue"]["by_status"].get("pending", 0))' <<<"$status")"

capabilities="$(curl -fsS --max-time 5 "$GO_URL/executor/capabilities")"
require_json_key "$capabilities" "capabilities"

if [ "$pending" = "0" ]; then
  drain="$(curl -fsS --max-time 5 -X POST "$GO_URL/queue/drain?limit=200")"
  require_json_key "$drain" "dispatched"
else
  echo "skip drain smoke: $pending pending jobs"
fi

curl -fsS --max-time 5 -I "$FRONTEND_URL/" | grep -q "200"

if [ "$CHECK_LLM" = "1" ]; then
  llm="$(curl -fsS --max-time 20 -X POST "$GO_URL/llm/chat" \
    -H 'Content-Type: application/json' \
    -d '{"prompt":"Reply exactly: API_OK"}')"
  if ! grep -q "API_OK" <<<"$llm"; then
    echo "LLM smoke failed: $llm" >&2
    exit 1
  fi
fi

echo "smoke ok"
