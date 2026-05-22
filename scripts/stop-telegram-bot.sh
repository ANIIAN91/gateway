#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
LOG_DIR="${LOG_DIR:-$ROOT/logs}"
PID_FILE="${TELEGRAM_BOT_PID_FILE:-$LOG_DIR/telegram-bot.pid}"

if [ ! -f "$PID_FILE" ]; then
	echo "telegram bot already stopped"
	exit 0
fi

pid="$(cat "$PID_FILE" 2>/dev/null || true)"
if [ -z "$pid" ]; then
	rm -f "$PID_FILE"
	echo "removed empty telegram bot pid file"
	exit 0
fi

if ! kill -0 "$pid" 2>/dev/null; then
	rm -f "$PID_FILE"
	echo "removed stale telegram bot pid file: $pid"
	exit 0
fi

kill -- "-$pid" 2>/dev/null || kill "$pid" 2>/dev/null || true

for _ in $(seq 1 50); do
	if ! kill -0 "$pid" 2>/dev/null; then
		rm -f "$PID_FILE"
		echo "telegram bot stopped: $pid"
		exit 0
	fi
	sleep 0.2
done

echo "telegram bot did not stop cleanly: $pid" >&2
exit 1
