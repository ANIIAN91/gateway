#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
LOG_DIR="${LOG_DIR:-$ROOT/logs}"

PYTHON_EXECUTOR_URL="${PYTHON_EXECUTOR_URL:-http://127.0.0.1:8000}"
PYTHON_EXECUTOR_PID_FILE="${PYTHON_EXECUTOR_PID_FILE:-$LOG_DIR/python-executor.pid}"
FRONTEND_URL="${FRONTEND_URL:-http://127.0.0.1:5173}"
FRONTEND_PID_FILE="${FRONTEND_PID_FILE:-$LOG_DIR/frontend.pid}"
GO_URL="${GO_URL:-http://127.0.0.1:18789}"

stop_detached() {
	local name="$1"
	local url="$2"
	local pid_file="$3"

	if [ ! -f "$pid_file" ]; then
		if curl -fsS --max-time 2 "$url" >/dev/null 2>&1; then
			echo "$name is ready at $url, but no pid file exists: $pid_file" >&2
			echo "leaving unknown process running" >&2
			return
		fi
		echo "$name already stopped"
		return
	fi

	local pid
	pid="$(cat "$pid_file" 2>/dev/null || true)"
	if [ -z "$pid" ]; then
		rm -f "$pid_file"
		echo "removed empty $name pid file"
		return
	fi

	if ! kill -0 "$pid" 2>/dev/null; then
		rm -f "$pid_file"
		echo "removed stale $name pid file: $pid"
		return
	fi

	kill -- "-$pid" 2>/dev/null || kill "$pid" 2>/dev/null || true

	for _ in $(seq 1 50); do
		if ! kill -0 "$pid" 2>/dev/null; then
			rm -f "$pid_file"
			echo "$name stopped: $pid"
			return
		fi
		if ! curl -fsS --max-time 1 "$url" >/dev/null 2>&1; then
			rm -f "$pid_file"
			echo "$name stopped: $pid"
			return
		fi
		sleep 0.2
	done

	echo "$name did not stop cleanly: $pid" >&2
	exit 1
}

stop_detached "frontend" "$FRONTEND_URL/" "$FRONTEND_PID_FILE"
stop_detached "python executor" "$PYTHON_EXECUTOR_URL/health" "$PYTHON_EXECUTOR_PID_FILE"
GO_URL="$GO_URL" "$ROOT/scripts/stop-go-core.sh"
