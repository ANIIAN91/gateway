#!/usr/bin/env bash
set -euo pipefail

GO_URL="${GO_URL:-http://127.0.0.1:18789}"
PYTHON_EXECUTOR_URL="${PYTHON_EXECUTOR_URL:-http://127.0.0.1:8000}"
FRONTEND_URL="${FRONTEND_URL:-http://127.0.0.1:5173}"

print_status() {
	local label="$1"
	local url="$2"
	if curl -fsS --max-time 3 "$url" >/dev/null 2>&1; then
		printf '%s_ready: true\n' "$label"
	else
		printf '%s_ready: false\n' "$label"
	fi
}

printf 'go_url: %s\n' "$GO_URL"
printf 'python_executor_url: %s\n' "$PYTHON_EXECUTOR_URL"
printf 'frontend_url: %s\n' "$FRONTEND_URL"
print_status "go" "$GO_URL/ready"
print_status "python_executor" "$PYTHON_EXECUTOR_URL/health"
print_status "frontend" "$FRONTEND_URL/"
