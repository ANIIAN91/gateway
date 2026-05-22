#!/usr/bin/env bash
set -euo pipefail

require_command() {
  local name="$1"
  if ! command -v "$name" >/dev/null 2>&1; then
    echo "missing command: $name" >&2
    exit 1
  fi
}

require_path() {
	local path="$1"
	if [ ! -e "$path" ]; then
		echo "missing path: $path" >&2
		exit 1
	fi
}

require_tracked_executable() {
	local path="$1"
	local mode
	mode="$(git ls-files -s -- "$path" | awk '{print $1}')"
	if [ "$mode" != "100755" ]; then
		echo "$path is not tracked as executable in Git (mode: ${mode:-untracked})" >&2
		exit 1
	fi
}

require_command git
require_command curl
require_command go
require_command npm
require_command "${PYTHON:-python}"
EXPECTED_BRANCH="${EXPECTED_BRANCH:-feature/go-core-personal-assistant}"

require_path go-core/go.mod
require_path frontend/package.json
require_path pyproject.toml
require_path scripts/smoke.sh
require_path scripts/start-go-core.sh
require_path scripts/stop-go-core.sh
require_path scripts/start-local-stack.sh
require_path scripts/stop-local-stack.sh
require_path scripts/local-stack-status.sh
require_path scripts/status-helpers.sh
require_path scripts/review-status.sh
require_path scripts/handoff-check.sh
require_path scripts/telegram-check.sh
require_path scripts/telegram-menu-check.sh
require_path scripts/telegram-bot.sh
require_path scripts/start-telegram-bot.sh
require_path scripts/stop-telegram-bot.sh
require_path scripts/restart-all-services.sh
require_path scripts/llm-check.sh
require_path scripts/s3-check.sh
require_path scripts/secret-scan.sh
require_path scripts/workflow-doctor.sh
require_path docs/RUNBOOK.md

for script in scripts/doctor.sh scripts/smoke.sh scripts/frontend-source-smoke.py scripts/start-go-core.sh scripts/stop-go-core.sh scripts/start-local-stack.sh scripts/stop-local-stack.sh scripts/local-stack-status.sh scripts/review-status.sh scripts/handoff-check.sh scripts/telegram-check.sh scripts/telegram-menu-check.sh scripts/telegram-bot.sh scripts/start-telegram-bot.sh scripts/stop-telegram-bot.sh scripts/restart-all-services.sh scripts/llm-check.sh scripts/s3-check.sh scripts/secret-scan.sh scripts/workflow-doctor.sh; do
	if [ ! -x "$script" ]; then
		echo "$script is not executable" >&2
		exit 1
	fi
	require_tracked_executable "$script"
done

branch="$(git branch --show-current)"
if [ "$branch" != "$EXPECTED_BRANCH" ]; then
  echo "unexpected branch: $branch (expected $EXPECTED_BRANCH)" >&2
  exit 1
fi

./scripts/secret-scan.sh >/dev/null

if git ls-files | grep -E '(^|/)(node_modules|dist|__pycache__|\.pytest_cache)(/|$)|(^data/|^logs/)|\.tsbuildinfo$'; then
  echo "generated or runtime artifact is tracked" >&2
  exit 1
fi

./scripts/workflow-doctor.sh

echo "doctor ok"
