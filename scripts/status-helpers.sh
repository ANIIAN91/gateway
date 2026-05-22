#!/usr/bin/env bash

print_process_status() {
	local label="$1"
	local pid_file="$2"
	local show_pid_file="${3:-0}"
	local pid
	if [ "$show_pid_file" = "1" ]; then
		printf '%s_pid_file: %s\n' "$label" "$pid_file"
	fi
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
