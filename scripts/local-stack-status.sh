#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="${ENV_FILE:-$ROOT/.env}"
LOG_DIR="${LOG_DIR:-$ROOT/logs}"

GO_URL="${GO_URL:-http://127.0.0.1:18789}"
GO_CORE_PID_FILE="${GO_CORE_PID_FILE:-$LOG_DIR/go-core.pid}"
PYTHON_EXECUTOR_URL="${PYTHON_EXECUTOR_URL:-http://127.0.0.1:8000}"
PYTHON_EXECUTOR_PID_FILE="${PYTHON_EXECUTOR_PID_FILE:-$LOG_DIR/python-executor.pid}"
FRONTEND_URL="${FRONTEND_URL:-http://127.0.0.1:5173}"
FRONTEND_PID_FILE="${FRONTEND_PID_FILE:-$LOG_DIR/frontend.pid}"
TELEGRAM_BOT_PID_FILE="${TELEGRAM_BOT_PID_FILE:-$LOG_DIR/telegram-bot.pid}"
TELEGRAM_BOT_LOG_FILE="${TELEGRAM_BOT_LOG_FILE:-$LOG_DIR/telegram-bot.log}"
PYTHON="${PYTHON:-python}"
if ! command -v "$PYTHON" >/dev/null 2>&1; then
	if [ -x "$ROOT/.venv/bin/python" ]; then
		PYTHON="$ROOT/.venv/bin/python"
	fi
fi

if [ -f "$ENV_FILE" ]; then
	set -a
	# shellcheck disable=SC1090
	. "$ENV_FILE"
	set +a
fi

print_status() {
	local label="$1"
	local url="$2"
	if curl -fsS --max-time 3 "$url" >/dev/null 2>&1; then
		printf '%s_ready: true\n' "$label"
	else
		printf '%s_ready: false\n' "$label"
	fi
}

print_process_status() {
	local label="$1"
	local pid_file="$2"
	local pid
	printf '%s_pid_file: %s\n' "$label" "$pid_file"
	if [ ! -f "$pid_file" ]; then
		printf '%s_pid: unknown\n' "$label"
		printf '%s_managed: false\n' "$label"
		return
	fi
	pid="$(cat "$pid_file" 2>/dev/null || true)"
	if [ -z "$pid" ]; then
		printf '%s_pid: empty\n' "$label"
		printf '%s_managed: false\n' "$label"
		return
	fi
	printf '%s_pid: %s\n' "$label" "$pid"
	if kill -0 "$pid" 2>/dev/null; then
		printf '%s_managed: true\n' "$label"
	else
		printf '%s_managed: false\n' "$label"
	fi
}

print_recent_log_error() {
	local label="$1"
	local log_file="$2"
	local recent
	printf '%s_log_file: %s\n' "$label" "$log_file"
	if [ ! -f "$log_file" ]; then
		printf '%s_recent_error: none\n' "$label"
		return
	fi
	recent="$(tail -80 "$log_file" 2>/dev/null | grep -E '(telegram .*(failed|Conflict)|setMyCommands failed|telegram bot failed)' | tail -1 || true)"
	recent="${recent//$'\r'/ }"
	recent="${recent//$'\n'/ }"
	recent="${recent:0:300}"
	if [ -z "$recent" ]; then
		printf '%s_recent_error: none\n' "$label"
	else
		printf '%s_recent_error: %s\n' "$label" "$recent"
	fi
}

print_go_executor_config() {
	local status
	status="$(curl -fsS --max-time 3 "$GO_URL/status" 2>/dev/null || true)"
	if [ -z "$status" ]; then
		printf 'go_config_python_executor_url: unknown\n'
		printf 'go_config_python_executor_matches_expected: unknown\n'
		return
	fi
	printf '%s' "$status" | "$PYTHON" -c '
import json
import sys

expected = sys.argv[1]
data = json.load(sys.stdin)
actual = data.get("config", {}).get("python_executor_url", "")
print("go_config_python_executor_url: " + str(actual or "unknown"))
if not actual:
    print("go_config_python_executor_matches_expected: unknown")
else:
    print("go_config_python_executor_matches_expected: " + str(actual == expected).lower())
print("go_config_llm_model: " + str(data.get("config", {}).get("llm_model", "") or "unknown"))
print("go_config_llm_provider: " + str(data.get("config", {}).get("llm_provider", "") or "unknown"))
llm = data.get("llm", {})
print("llm_runtime_ready: " + str(llm.get("ready") is True).lower())
print("llm_runtime_provider: " + str(llm.get("provider", "") or "unknown"))
print("llm_runtime_base_url_host: " + str(llm.get("base_url_host", "") or "unknown"))
print("llm_runtime_codex_available: " + str(llm.get("codex_available") is True).lower())
' "$PYTHON_EXECUTOR_URL"
}

printf 'go_url: %s\n' "$GO_URL"
printf 'python_executor_url: %s\n' "$PYTHON_EXECUTOR_URL"
printf 'frontend_url: %s\n' "$FRONTEND_URL"
if [ -n "${RESEARCHOPS_TELEGRAM_TOKEN:-}" ]; then
	printf 'telegram_bot_configured: true\n'
else
	printf 'telegram_bot_configured: false\n'
fi
print_status "go" "$GO_URL/ready"
print_process_status "go" "$GO_CORE_PID_FILE"
print_go_executor_config
print_status "python_executor" "$PYTHON_EXECUTOR_URL/health"
print_process_status "python_executor" "$PYTHON_EXECUTOR_PID_FILE"
print_status "frontend" "$FRONTEND_URL/"
print_process_status "frontend" "$FRONTEND_PID_FILE"
print_process_status "telegram_bot" "$TELEGRAM_BOT_PID_FILE"
print_recent_log_error "telegram_bot" "$TELEGRAM_BOT_LOG_FILE"
