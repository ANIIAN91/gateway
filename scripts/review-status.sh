#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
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

print_process_status() {
	local label="$1"
	local pid_file="$2"
	local pid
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

branch="$(git branch --show-current)"
commit="$(git log -1 --pretty='%h %s')"
if [ -z "$(git status --porcelain)" ]; then
  worktree="clean"
else
  worktree="dirty"
fi

ready="$(curl -fsS --max-time 5 "$GO_URL/ready" 2>/dev/null || true)"
status="$(curl -fsS --max-time 5 "$GO_URL/status" 2>/dev/null || true)"
agents="$(curl -fsS --max-time 5 "$GO_URL/agents" 2>/dev/null || true)"
agent_scan="$(curl -fsS --max-time 5 "$GO_URL/agents/scan" 2>/dev/null || true)"
archived_agents="$(curl -fsS --max-time 5 "$GO_URL/agents/archived" 2>/dev/null || true)"
telegram_check="$(GO="${GO:-go}" "$ROOT/scripts/telegram-check.sh" 2>/dev/null || true)"
llm_check="$(GO="${GO:-go}" "$ROOT/scripts/llm-check.sh" 2>/dev/null || true)"
s3_check="$(GO="${GO:-go}" "$ROOT/scripts/s3-check.sh" 2>/dev/null || true)"
bitwarden_check="$(GO="${GO:-go}" "$ROOT/scripts/bitwarden-check.sh" 2>/dev/null || true)"

printf 'branch: %s\n' "$branch"
printf 'latest_commit: %s\n' "$commit"
printf 'worktree: %s\n' "$worktree"
printf 'go_url: %s\n' "$GO_URL"
printf 'python_executor_url: %s\n' "$PYTHON_EXECUTOR_URL"
printf 'frontend_url: %s\n' "$FRONTEND_URL"

print_process_status "go" "$GO_CORE_PID_FILE"
print_process_status "python_executor" "$PYTHON_EXECUTOR_PID_FILE"
print_process_status "frontend" "$FRONTEND_PID_FILE"
print_process_status "telegram_bot" "$TELEGRAM_BOT_PID_FILE"
print_recent_log_error "telegram_bot" "$TELEGRAM_BOT_LOG_FILE"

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

expected_python_executor_url = sys.argv[1]
data = json.load(sys.stdin)
queue = data.get("queue", {})
queue_by_status = queue.get("by_status", {})
worker = queue.get("worker", {})
tasks = data.get("tasks", {})
telegram = data.get("telegram", {})
llm = data.get("llm", {})
memory = data.get("memory", {})
backup = data.get("backup", {})
s3 = backup.get("s3", {})
ops = data.get("ops", {})
bitwarden = ops.get("bitwarden", {})
config = data.get("config", {})
status_ok = str(data.get("ok") is True).lower()
print("status_ok: " + status_ok)
go_config_python_executor_url = str(config.get("python_executor_url", ""))
print("go_config_python_executor_url: " + str(go_config_python_executor_url or "unknown"))
if not go_config_python_executor_url:
    print("go_config_python_executor_matches_expected: unknown")
else:
    print("go_config_python_executor_matches_expected: " + str(go_config_python_executor_url == expected_python_executor_url).lower())
print("go_config_llm_model: " + str(config.get("llm_model", "") or "unknown"))
print("go_config_llm_provider: " + str(config.get("llm_provider", "") or "unknown"))
print("llm_runtime_ready: " + str(llm.get("ready") is True).lower())
print("llm_runtime_provider: " + str(llm.get("provider", "") or "unknown"))
print("llm_runtime_api_key_configured: " + str(llm.get("api_key_configured") is True).lower())
print("llm_runtime_base_url_host: " + str(llm.get("base_url_host", "") or "unknown"))
print("llm_runtime_model: " + str(llm.get("model", "") or "unknown"))
print("llm_runtime_codex_available: " + str(llm.get("codex_available") is True).lower())
print("memory_runtime_ready: " + str(memory.get("ready") is True).lower())
print("memory_runtime_total: " + str(memory.get("total", 0)))
print("memory_runtime_backend: " + str(memory.get("backend", "") or "unknown"))
print("memory_runtime_search: " + str(memory.get("search", "") or "unknown"))
print("tasks_total: " + str(tasks.get("total", 0)))
print(
    "queue: "
    + "pending=" + str(queue_by_status.get("pending", 0))
    + " running=" + str(queue_by_status.get("running", 0))
    + " success=" + str(queue_by_status.get("success", 0))
    + " failed=" + str(queue_by_status.get("failed", 0))
    + " canceled=" + str(queue_by_status.get("canceled", 0))
)
queue_worker_enabled = str(worker.get("enabled") is True).lower()
print("queue_worker_enabled: " + queue_worker_enabled)
telegram_token_configured = str(telegram.get("bot_token_configured") is True).lower()
telegram_chat_configured = str(telegram.get("chat_id_configured") is True).lower()
print("telegram_bot_token_configured: " + telegram_token_configured)
print("telegram_chat_id_configured: " + telegram_chat_configured)
s3_ready = str(s3.get("ready") is True).lower()
print("s3_runtime_ready: " + s3_ready)
print("s3_runtime_endpoint_host: " + str(s3.get("endpoint_host", "") or "unknown"))
print("s3_runtime_bucket_configured: " + str(s3.get("bucket_configured") is True).lower())
print("bitwarden_runtime_ready: " + str(bitwarden.get("ready") is True).lower())
print("bitwarden_runtime_ssh_auth_sock_configured: " + str(bitwarden.get("ssh_auth_sock_configured") is True).lower())
print("bitwarden_runtime_ssh_auth_sock_exists: " + str(bitwarden.get("ssh_auth_sock_exists") is True).lower())
print("bitwarden_runtime_bw_session_configured: " + str(bitwarden.get("bw_session_configured") is True).lower())
' "$PYTHON_EXECUTOR_URL"
else
	printf 'status_ok: false\n'
	printf 'go_config_python_executor_url: unknown\n'
	printf 'go_config_python_executor_matches_expected: unknown\n'
	printf 'go_config_llm_model: unknown\n'
	printf 'go_config_llm_provider: unknown\n'
	printf 'llm_runtime_ready: unknown\n'
	printf 'llm_runtime_provider: unknown\n'
	printf 'llm_runtime_api_key_configured: unknown\n'
	printf 'llm_runtime_base_url_host: unknown\n'
	printf 'llm_runtime_model: unknown\n'
	printf 'llm_runtime_codex_available: unknown\n'
	printf 'memory_runtime_ready: unknown\n'
	printf 'memory_runtime_total: unknown\n'
	printf 'memory_runtime_backend: unknown\n'
	printf 'memory_runtime_search: unknown\n'
	printf 'tasks_total: unknown\n'
	printf 'queue: pending=unknown running=unknown success=unknown failed=unknown\n'
	printf 'queue_worker_enabled: unknown\n'
	printf 'telegram_bot_token_configured: unknown\n'
	printf 'telegram_chat_id_configured: unknown\n'
	printf 's3_runtime_ready: unknown\n'
	printf 's3_runtime_endpoint_host: unknown\n'
	printf 's3_runtime_bucket_configured: unknown\n'
	printf 'bitwarden_runtime_ready: unknown\n'
	printf 'bitwarden_runtime_ssh_auth_sock_configured: unknown\n'
	printf 'bitwarden_runtime_ssh_auth_sock_exists: unknown\n'
	printf 'bitwarden_runtime_bw_session_configured: unknown\n'
fi

if [ -n "$agents" ]; then
	printf '%s' "$agents" | "$PYTHON" -c '
import json
import sys

data = json.load(sys.stdin)
agents = data.get("agents", [])
by_id = {item.get("id"): item for item in agents if isinstance(item, dict)}
print("agents_total: " + str(len(agents)))
print("agent_custom_profiles: " + str(sum(1 for item in agents if isinstance(item, dict) and item.get("custom") is True)))
print("agent_llm_config_route: " + str(by_id.get("llm-runtime", {}).get("config_route", "unknown")))
print("agent_telegram_config_route: " + str(by_id.get("telegram-interface", {}).get("config_route", "unknown")))
print("agent_memory_status: " + str(by_id.get("memory-core", {}).get("status", "unknown")))
print("agent_memory_work_route: " + str(by_id.get("memory-core", {}).get("work_route", "unknown")))
print("agent_memory_scope: " + str(by_id.get("memory-core", {}).get("memory_scope", "unknown")))
print("agent_s3_status: " + str(by_id.get("s3-backup-server", {}).get("status", "unknown")))
print("agent_s3_config_route: " + str(by_id.get("s3-backup-server", {}).get("config_route", "unknown")))
print("agent_s3_memory_scope: " + str(by_id.get("s3-backup-server", {}).get("memory_scope", "unknown")))
print("agent_bitwarden_status: " + str(by_id.get("bitwarden-ssh-ops", {}).get("status", "unknown")))
'
else
	printf 'agents_total: unknown\n'
	printf 'agent_s3_status: unknown\n'
	printf 'agent_memory_status: unknown\n'
	printf 'agent_memory_work_route: unknown\n'
	printf 'agent_memory_scope: unknown\n'
	printf 'agent_s3_config_route: unknown\n'
	printf 'agent_s3_memory_scope: unknown\n'
	printf 'agent_bitwarden_status: unknown\n'
fi

if [ -n "$archived_agents" ]; then
	printf '%s' "$archived_agents" | "$PYTHON" -c '
import json
import sys

data = json.load(sys.stdin)
profiles = data.get("agent_profiles") or []
print("agent_archived_profiles: " + str(len(profiles)))
'
else
	printf 'agent_archived_profiles: unknown\n'
fi

if [ -n "$agent_scan" ]; then
	printf '%s' "$agent_scan" | "$PYTHON" -c '
import json
import sys

data = json.load(sys.stdin)
print("agent_scan_directory: " + str(data.get("directory", "") or "unknown"))
print("agent_scan_files: " + str(data.get("files", 0)))
print("agent_scan_valid_profiles: " + str(data.get("valid", 0)))
profiles = [item for item in (data.get("profiles") or []) if isinstance(item, dict)]
scopes = [str(item.get("memory_scope")) for item in profiles if str(item.get("memory_scope", "")).startswith("agent:custom-")]
print("agent_scan_memory_scopes: " + str(len(scopes)))
print("agent_scan_first_memory_scope: " + (scopes[0] if scopes else "none"))
errors = data.get("errors") or []
print("agent_scan_errors: " + str(len(errors)))
if errors:
    first = errors[0] if isinstance(errors[0], dict) else {}
    location = first.get("file") or "directory"
    reason = first.get("error") or "unknown"
    print("agent_scan_next_step: inspect " + str(location) + " because " + str(reason))
'
else
	printf 'agent_scan_directory: unknown\n'
	printf 'agent_scan_files: unknown\n'
	printf 'agent_scan_valid_profiles: unknown\n'
	printf 'agent_scan_memory_scopes: unknown\n'
	printf 'agent_scan_first_memory_scope: unknown\n'
	printf 'agent_scan_errors: unknown\n'
fi

if [ -n "$telegram_check" ]; then
	printf '%s' "$telegram_check" | "$PYTHON" -c '
import json
import sys

data = json.load(sys.stdin)
print("telegram_local_ready: " + str(data.get("ready") is True).lower())
print("telegram_local_bot_token_configured: " + str(data.get("bot_token_configured") is True).lower())
print("telegram_local_chat_filter_enabled: " + str(data.get("chat_filter_enabled") is True).lower())
token_format = str(data.get("bot_token_format", "unknown"))
print("telegram_local_token_format: " + token_format)
if data.get("ready") is not True:
    if token_format == "missing":
        print("telegram_next_step: set RESEARCHOPS_TELEGRAM_TOKEN in ignored .env or the shell, then run make telegram-check")
    elif token_format == "unrecognized":
        print("telegram_next_step: verify the BotFather token format, then run make telegram-check")
    else:
        print("telegram_next_step: run make telegram-check")
'
else
	printf 'telegram_local_ready: unknown\n'
	printf 'telegram_local_bot_token_configured: unknown\n'
	printf 'telegram_local_chat_filter_enabled: unknown\n'
	printf 'telegram_local_token_format: unknown\n'
	printf 'telegram_next_step: run make telegram-check\n'
fi

if [ -n "$llm_check" ]; then
	printf '%s' "$llm_check" | "$PYTHON" -c '
import json
import sys

data = json.load(sys.stdin)
print("llm_local_ready: " + str(data.get("ready") is True).lower())
print("llm_local_provider: " + str(data.get("provider", "unknown") or "unknown"))
print("llm_local_api_key_configured: " + str(data.get("api_key_configured") is True).lower())
print("llm_local_model: " + str(data.get("model", "unknown") or "unknown"))
print("llm_local_base_url_host: " + str(data.get("base_url_host", "unknown")))
print("llm_local_codex_available: " + str(data.get("codex_available") is True).lower())
if data.get("ready") is not True:
    if data.get("provider") == "local-codex":
        print("llm_next_step: install or expose the local codex command, then run make llm-check and restart Go")
    else:
        print("llm_next_step: set RESEARCHOPS_LLM_API_KEY in ignored .env, then run make llm-check and restart Go")
'
else
	printf 'llm_local_ready: unknown\n'
	printf 'llm_local_provider: unknown\n'
	printf 'llm_local_api_key_configured: unknown\n'
	printf 'llm_local_model: unknown\n'
	printf 'llm_local_base_url_host: unknown\n'
	printf 'llm_local_codex_available: unknown\n'
	printf 'llm_next_step: run make llm-check\n'
fi

if [ -n "$s3_check" ]; then
	printf '%s' "$s3_check" | "$PYTHON" -c '
import json
import sys

data = json.load(sys.stdin)
print("s3_local_ready: " + str(data.get("ready") is True).lower())
print("s3_local_endpoint_host: " + str(data.get("endpoint_host", "unknown") or "unknown"))
print("s3_local_bucket_configured: " + str(data.get("bucket_configured") is True).lower())
print("s3_local_access_key_id_configured: " + str(data.get("access_key_id_configured") is True).lower())
print("s3_local_secret_access_key_configured: " + str(data.get("secret_access_key_configured") is True).lower())
if data.get("ready") is not True:
    print("s3_next_step: set RESEARCHOPS_S3_ENDPOINT, RESEARCHOPS_S3_BUCKET, RESEARCHOPS_S3_ACCESS_KEY_ID, and RESEARCHOPS_S3_SECRET_ACCESS_KEY in ignored .env, then run make s3-check")
'
else
	printf 's3_local_ready: unknown\n'
	printf 's3_local_endpoint_host: unknown\n'
	printf 's3_local_bucket_configured: unknown\n'
	printf 's3_local_access_key_id_configured: unknown\n'
	printf 's3_local_secret_access_key_configured: unknown\n'
	printf 's3_next_step: run make s3-check\n'
fi

if [ -n "$bitwarden_check" ]; then
	printf '%s' "$bitwarden_check" | "$PYTHON" -c '
import json
import sys

data = json.load(sys.stdin)
print("bitwarden_local_ready: " + str(data.get("ready") is True).lower())
print("bitwarden_local_ssh_auth_sock_configured: " + str(data.get("ssh_auth_sock_configured") is True).lower())
print("bitwarden_local_ssh_auth_sock_exists: " + str(data.get("ssh_auth_sock_exists") is True).lower())
print("bitwarden_local_ssh_auth_sock_is_socket: " + str(data.get("ssh_auth_sock_is_socket") is True).lower())
print("bitwarden_local_bw_session_configured: " + str(data.get("bw_session_configured") is True).lower())
print("bitwarden_local_bw_cli_available: " + str(data.get("bw_cli_available") is True).lower())
if data.get("ready") is not True:
    print("bitwarden_next_step: expose Bitwarden SSH Agent via SSH_AUTH_SOCK or RESEARCHOPS_SSH_AUTH_SOCK, then run make bitwarden-check")
'
else
	printf 'bitwarden_local_ready: unknown\n'
	printf 'bitwarden_local_ssh_auth_sock_configured: unknown\n'
	printf 'bitwarden_local_ssh_auth_sock_exists: unknown\n'
	printf 'bitwarden_local_ssh_auth_sock_is_socket: unknown\n'
	printf 'bitwarden_local_bw_session_configured: unknown\n'
	printf 'bitwarden_local_bw_cli_available: unknown\n'
	printf 'bitwarden_next_step: run make bitwarden-check\n'
fi

printf 'acceptance_command: make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python\n'
printf 'review_packet: docs/REVIEW_PACKET.md\n'
printf 'acceptance_audit: workflow/2026-05-19-go-core-personal-assistant/final/acceptance_audit.md\n'
printf 'final_user_acceptance_state: pending\n'
