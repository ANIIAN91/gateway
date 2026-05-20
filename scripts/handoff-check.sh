#!/usr/bin/env bash
set -euo pipefail

PYTHON="${PYTHON:-python}"
CHECK_LLM="${CHECK_LLM:-0}"
MAKE="${MAKE:-make}"

"$MAKE" acceptance-live CHECK_LLM="$CHECK_LLM" PYTHON="$PYTHON"
"$MAKE" review-status PYTHON="$PYTHON"
"$MAKE" secret-scan

if [ -n "$(git status --porcelain)" ]; then
	echo "handoff check requires a clean worktree" >&2
	git status --short >&2
	exit 1
fi

echo "handoff check ok"
