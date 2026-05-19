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
require_path docs/RUNBOOK.md

if [ ! -x scripts/smoke.sh ]; then
	echo "scripts/smoke.sh is not executable" >&2
	exit 1
fi
if [ ! -x scripts/start-go-core.sh ]; then
	echo "scripts/start-go-core.sh is not executable" >&2
	exit 1
fi

branch="$(git branch --show-current)"
if [ "$branch" != "$EXPECTED_BRANCH" ]; then
  echo "unexpected branch: $branch (expected $EXPECTED_BRANCH)" >&2
  exit 1
fi

if git grep -nE '(RESEARCHOPS_LLM_API_KEY|OPENAI_API_KEY)=sk-|sk-[A-Za-z0-9]{20,}' -- . ':!frontend/package-lock.json'; then
  echo "tracked secret-like value found" >&2
  exit 1
fi

if git ls-files | grep -E '(^|/)(node_modules|dist|__pycache__|\.pytest_cache)(/|$)|(^data/|^logs/)|\.tsbuildinfo$'; then
  echo "generated or runtime artifact is tracked" >&2
  exit 1
fi

echo "doctor ok"
