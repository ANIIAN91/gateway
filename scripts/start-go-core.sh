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

mkdir -p "$LOG_DIR"

if curl -fsS --max-time 2 "$GO_URL/ready" >/dev/null 2>&1; then
  echo "go core already ready: $GO_URL"
  exit 0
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
  nohup setsid "$GO" run ./cmd/researchops-gateway --db "$GO_CORE_DB_FOR_CMD" serve >"$LOG_FILE" 2>&1 < /dev/null &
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
