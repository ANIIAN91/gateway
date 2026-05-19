#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
GO_URL="${GO_URL:-http://127.0.0.1:18789}"
LOG_DIR="${LOG_DIR:-$ROOT/logs}"
PID_FILE="${GO_CORE_PID_FILE:-$LOG_DIR/go-core.pid}"

if [ ! -f "$PID_FILE" ]; then
  if curl -fsS --max-time 2 "$GO_URL/ready" >/dev/null 2>&1; then
    echo "go core is ready at $GO_URL, but no pid file exists: $PID_FILE" >&2
    echo "stop the unknown process manually or recreate the pid file" >&2
    exit 1
  fi
  echo "go core already stopped"
  exit 0
fi

pid="$(cat "$PID_FILE" 2>/dev/null || true)"
if [ -z "$pid" ]; then
  rm -f "$PID_FILE"
  echo "removed empty pid file"
  exit 0
fi

if ! kill -0 "$pid" 2>/dev/null; then
  rm -f "$PID_FILE"
  echo "removed stale pid file: $pid"
  exit 0
fi

kill -- "-$pid" 2>/dev/null || kill "$pid" 2>/dev/null || true

for _ in $(seq 1 50); do
  if ! kill -0 "$pid" 2>/dev/null; then
    rm -f "$PID_FILE"
    echo "go core stopped: $pid"
    exit 0
  fi
  if ! curl -fsS --max-time 1 "$GO_URL/ready" >/dev/null 2>&1; then
    rm -f "$PID_FILE"
    echo "go core stopped: $pid"
    exit 0
  fi
  sleep 0.2
done

echo "go core did not stop cleanly: $pid" >&2
exit 1
