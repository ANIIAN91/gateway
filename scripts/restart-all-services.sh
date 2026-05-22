#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
MAKE="${MAKE:-make}"
PYTHON="${PYTHON:-python}"
RESTART_DELAY_SECONDS="${RESTART_DELAY_SECONDS:-0}"

if [ "$RESTART_DELAY_SECONDS" != "0" ]; then
	sleep "$RESTART_DELAY_SECONDS"
fi

cd "$ROOT"
"$MAKE" local-stop PYTHON="$PYTHON"
"$MAKE" local-start PYTHON="$PYTHON"
"$MAKE" local-status PYTHON="$PYTHON"
