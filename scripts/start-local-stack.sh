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

PYTHON="${PYTHON:-python}"
NPM="${NPM:-npm}"
GO="${GO:-go}"
LOG_DIR="${LOG_DIR:-$ROOT/logs}"
READY_TIMEOUT_SECONDS="${READY_TIMEOUT_SECONDS:-20}"

PYTHON_EXECUTOR_HOST="${PYTHON_EXECUTOR_HOST:-127.0.0.1}"
PYTHON_EXECUTOR_PORT="${PYTHON_EXECUTOR_PORT:-8000}"
PYTHON_EXECUTOR_URL="${PYTHON_EXECUTOR_URL:-http://$PYTHON_EXECUTOR_HOST:$PYTHON_EXECUTOR_PORT}"
PYTHON_EXECUTOR_PID_FILE="${PYTHON_EXECUTOR_PID_FILE:-$LOG_DIR/python-executor.pid}"
PYTHON_EXECUTOR_LOG_FILE="${PYTHON_EXECUTOR_LOG_FILE:-$LOG_DIR/python-executor.log}"

FRONTEND_HOST="${FRONTEND_HOST:-127.0.0.1}"
FRONTEND_PORT="${FRONTEND_PORT:-5173}"
FRONTEND_URL="${FRONTEND_URL:-http://$FRONTEND_HOST:$FRONTEND_PORT}"
FRONTEND_PID_FILE="${FRONTEND_PID_FILE:-$LOG_DIR/frontend.pid}"
FRONTEND_LOG_FILE="${FRONTEND_LOG_FILE:-$LOG_DIR/frontend.log}"

mkdir -p "$LOG_DIR"

start_detached() {
	local name="$1"
	local url="$2"
	local pid_file="$3"
	local log_file="$4"
	local workdir="$5"
	shift 5

	if curl -fsS --max-time 2 "$url" >/dev/null 2>&1; then
		echo "$name already ready: $url"
		return
	fi

	if [ -f "$pid_file" ]; then
		local pid
		pid="$(cat "$pid_file" 2>/dev/null || true)"
		if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
			echo "$name pid $pid exists but readiness failed: $url" >&2
			echo "check $log_file or stop the process before starting another instance" >&2
			exit 1
		fi
		rm -f "$pid_file"
	fi

	(
		cd "$workdir"
		nohup setsid "$@" >"$log_file" 2>&1 < /dev/null &
		echo $! >"$pid_file"
	)

	local deadline=$((SECONDS + READY_TIMEOUT_SECONDS))
	while [ "$SECONDS" -le "$deadline" ]; do
		if curl -fsS --max-time 2 "$url" >/dev/null 2>&1; then
			echo "$name ready: $url"
			echo "pid: $(cat "$pid_file")"
			echo "log: $log_file"
			return
		fi
		sleep 0.2
	done

	echo "$name failed to become ready: $url" >&2
	tail -80 "$log_file" >&2 || true
	exit 1
}

require_python_executor_capability() {
	local capability="$1"
	local payload
	payload="$(curl -fsS --max-time 5 "$PYTHON_EXECUTOR_URL/executor/capabilities" 2>/dev/null || true)"
	if [ -z "$payload" ]; then
		echo "python executor capabilities endpoint is unavailable: $PYTHON_EXECUTOR_URL/executor/capabilities" >&2
		exit 1
	fi
	if "$PYTHON" - "$capability" "$payload" <<'PY'
import json
import sys

capability = sys.argv[1]
data = json.loads(sys.argv[2])
job_types = {item.get("job_type") for item in data.get("capabilities", []) if isinstance(item, dict)}
raise SystemExit(0 if capability in job_types else 1)
PY
	then
		return
	fi
	echo "python executor is ready but missing capability: $capability" >&2
	if [ -f "$PYTHON_EXECUTOR_PID_FILE" ]; then
		local pid
		pid="$(cat "$PYTHON_EXECUTOR_PID_FILE" 2>/dev/null || true)"
		if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
			echo "restart the managed python executor with make local-stop, then rerun acceptance" >&2
			exit 1
		fi
	fi
	echo "the process appears unmanaged; stop the stale service on $PYTHON_EXECUTOR_URL before rerunning acceptance" >&2
	exit 1
}

start_detached \
	"python executor" \
	"$PYTHON_EXECUTOR_URL/health" \
	"$PYTHON_EXECUTOR_PID_FILE" \
	"$PYTHON_EXECUTOR_LOG_FILE" \
	"$ROOT" \
	"$PYTHON" -m researchops_gateway serve --host "$PYTHON_EXECUTOR_HOST" --port "$PYTHON_EXECUTOR_PORT"
require_python_executor_capability "s3-backup-check"

export GO
export PYTHON
export GO_URL="${GO_URL:-http://${RESEARCHOPS_GO_ADDR:-127.0.0.1:18789}}"
export RESEARCHOPS_PYTHON_EXECUTOR_URL="${RESEARCHOPS_PYTHON_EXECUTOR_URL:-$PYTHON_EXECUTOR_URL}"
export EXPECTED_PYTHON_EXECUTOR_URL="$RESEARCHOPS_PYTHON_EXECUTOR_URL"
"$ROOT/scripts/start-go-core.sh"

start_detached \
	"frontend" \
	"$FRONTEND_URL/" \
	"$FRONTEND_PID_FILE" \
	"$FRONTEND_LOG_FILE" \
	"$ROOT" \
	env VITE_GATEWAY_API_URL="$GO_URL" "$NPM" --prefix "$ROOT/frontend" run dev -- --host "$FRONTEND_HOST" --port "$FRONTEND_PORT"

echo "local stack ready"
