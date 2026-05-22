#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="${ENV_FILE:-$ROOT/.env}"
LOG_DIR="${LOG_DIR:-$ROOT/logs}"
PID_FILE="${TELEGRAM_BOT_PID_FILE:-$LOG_DIR/telegram-bot.pid}"
LOG_FILE="${TELEGRAM_BOT_LOG_FILE:-$LOG_DIR/telegram-bot.log}"
STARTUP_WAIT_SECONDS="${TELEGRAM_BOT_STARTUP_WAIT_SECONDS:-2}"

HAD_TELEGRAM_TOKEN=0
if [ "${RESEARCHOPS_TELEGRAM_TOKEN+x}" = "x" ]; then
	HAD_TELEGRAM_TOKEN=1
	EXISTING_TELEGRAM_TOKEN="$RESEARCHOPS_TELEGRAM_TOKEN"
fi

if [ -f "$ENV_FILE" ]; then
	set -a
	# shellcheck disable=SC1090
	. "$ENV_FILE"
	set +a
fi
if [ "$HAD_TELEGRAM_TOKEN" = "1" ]; then
	export RESEARCHOPS_TELEGRAM_TOKEN="$EXISTING_TELEGRAM_TOKEN"
fi

if [ -z "${RESEARCHOPS_TELEGRAM_TOKEN:-}" ]; then
	echo "telegram bot skipped: token is not configured"
	exit 0
fi

GO="${GO:-go}"
GO_CORE_DB="${GO_CORE_DB:-${RESEARCHOPS_DB_PATH:-data/gateway.sqlite}}"
mkdir -p "$LOG_DIR"

if [ -f "$PID_FILE" ]; then
	pid="$(cat "$PID_FILE" 2>/dev/null || true)"
	if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
		echo "telegram bot already running: $pid"
		echo "log: $LOG_FILE"
		exit 0
	fi
	rm -f "$PID_FILE"
fi

(
	cd "$ROOT"
	nohup setsid env ENV_FILE="$ENV_FILE" GO="$GO" GO_CORE_DB="$GO_CORE_DB" "$ROOT/scripts/telegram-bot.sh" >"$LOG_FILE" 2>&1 < /dev/null &
	echo $! >"$PID_FILE"
)

pid="$(cat "$PID_FILE")"
sleep "$STARTUP_WAIT_SECONDS"
if ! kill -0 "$pid" 2>/dev/null; then
	rm -f "$PID_FILE"
	echo "telegram bot failed to stay running" >&2
	tail -80 "$LOG_FILE" >&2 || true
	exit 1
fi

echo "telegram bot started: $pid"
echo "log: $LOG_FILE"
