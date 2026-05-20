#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="${ENV_FILE:-$ROOT/.env}"

if [ -f "$ENV_FILE" ]; then
  set -a
  # shellcheck disable=SC1090
  . "$ENV_FILE"
  set +a
fi

GO="${GO:-go}"
PYTHON="${PYTHON:-python}"
GO_CORE_DB="${GO_CORE_DB:-${RESEARCHOPS_DB_PATH:-data/gateway.sqlite}}"
case "$GO_CORE_DB" in
  /* | ../*) GO_CORE_DB_FOR_CMD="$GO_CORE_DB" ;;
  *) GO_CORE_DB_FOR_CMD="../$GO_CORE_DB" ;;
esac
GO_URL="${GO_URL:-http://${RESEARCHOPS_GO_ADDR:-127.0.0.1:18789}}"
LOG_DIR="${LOG_DIR:-$ROOT/logs}"
PID_FILE="${GO_CORE_PID_FILE:-$LOG_DIR/go-core.pid}"
LOG_FILE="${GO_CORE_LOG_FILE:-$LOG_DIR/go-core.log}"
READY_TIMEOUT_SECONDS="${READY_TIMEOUT_SECONDS:-15}"
EXPECTED_PYTHON_EXECUTOR_URL="${EXPECTED_PYTHON_EXECUTOR_URL:-}"

mkdir -p "$LOG_DIR"

restart_managed_go_core() {
  local reason="$1"
  if [ -f "$PID_FILE" ]; then
    pid="$(cat "$PID_FILE" 2>/dev/null || true)"
    if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
      echo "restarting managed Go core because $reason"
      kill -- "-$pid" 2>/dev/null || kill "$pid" 2>/dev/null || true
      local deadline=$((SECONDS + 5))
      while [ "$SECONDS" -le "$deadline" ] && kill -0 "$pid" 2>/dev/null; do
        sleep 0.2
      done
      if kill -0 "$pid" 2>/dev/null; then
        echo "managed Go core pid $pid did not stop cleanly" >&2
        exit 1
      fi
      rm -f "$PID_FILE"
      return
    fi
  fi
  echo "go core already ready at $GO_URL but $reason" >&2
  echo "stop the stale unmanaged Go core before starting this stack" >&2
  exit 1
}

if curl -fsS --max-time 2 "$GO_URL/ready" >/dev/null 2>&1; then
  if [ -n "$EXPECTED_PYTHON_EXECUTOR_URL" ]; then
    status_payload="$(curl -fsS --max-time 2 "$GO_URL/status" 2>/dev/null || true)"
    actual_python_executor_url="$(printf '%s' "$status_payload" | "$PYTHON" -c '
import json
import sys

try:
    data = json.load(sys.stdin)
except json.JSONDecodeError:
    print("")
    raise SystemExit(0)
print(data.get("config", {}).get("python_executor_url", ""))
' 2>/dev/null || true)"
    if [ "$actual_python_executor_url" != "$EXPECTED_PYTHON_EXECUTOR_URL" ]; then
      echo "go core already ready at $GO_URL but python executor URL does not match" >&2
      echo "expected: $EXPECTED_PYTHON_EXECUTOR_URL" >&2
      echo "actual: ${actual_python_executor_url:-unknown}" >&2
      echo "stop the existing Go core before starting this stack" >&2
      exit 1
    fi
  fi
  if ! curl -fsS --max-time 2 "$GO_URL/memory" >/dev/null 2>&1; then
    restart_managed_go_core "it is missing the required /memory route"
  elif ! curl -fsS --max-time 2 "$GO_URL/agents" | "$PYTHON" -c '
import json
import sys

try:
    data = json.load(sys.stdin)
except json.JSONDecodeError:
    raise SystemExit(1)
agents = {item.get("id"): item for item in data.get("agents", []) if isinstance(item, dict)}
required = {
    "memory-core": "agent:memory-core",
    "s3-backup-server": "agent:s3-backup-server",
}
for agent_id, scope in required.items():
    if agents.get(agent_id, {}).get("memory_scope") != scope:
        raise SystemExit(1)
'; then
    restart_managed_go_core "it is missing required Agent memory_scope descriptors"
  else
    echo "go core already ready: $GO_URL"
    exit 0
  fi
fi

if [ -f "$PID_FILE" ]; then
  pid="$(cat "$PID_FILE" 2>/dev/null || true)"
  if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
    echo "go core pid $pid exists but readiness failed: $GO_URL" >&2
    echo "check $LOG_FILE or stop the process before starting another instance" >&2
    exit 1
  fi
fi

(
  cd "$ROOT/go-core"
  nohup setsid env RESEARCHOPS_ENV_FILE="$ENV_FILE" "$GO" run ./cmd/researchops-gateway --db "$GO_CORE_DB_FOR_CMD" serve >"$LOG_FILE" 2>&1 < /dev/null &
  echo $! >"$PID_FILE"
)

deadline=$((SECONDS + READY_TIMEOUT_SECONDS))
while [ "$SECONDS" -le "$deadline" ]; do
  if curl -fsS --max-time 2 "$GO_URL/ready" >/dev/null 2>&1; then
    echo "go core ready: $GO_URL"
    echo "pid: $(cat "$PID_FILE")"
    echo "log: $LOG_FILE"
    exit 0
  fi
  sleep 0.2
done

echo "go core failed to become ready: $GO_URL" >&2
tail -80 "$LOG_FILE" >&2 || true
exit 1
