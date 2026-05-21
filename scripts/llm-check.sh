#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="${ENV_FILE:-$ROOT/.env}"

capture_existing() {
	local name="$1"
	if [ "${!name+x}" = "x" ]; then
		printf '%s=%s\n' "$name" "${!name}"
	fi
}

existing_env="$(mktemp)"
trap 'rm -f "$existing_env"' EXIT
capture_existing RESEARCHOPS_LLM_BASE_URL >>"$existing_env"
capture_existing OPENAI_BASE_URL >>"$existing_env"
capture_existing RESEARCHOPS_LLM_API_KEY >>"$existing_env"
capture_existing OPENAI_API_KEY >>"$existing_env"
capture_existing RESEARCHOPS_LLM_MODEL >>"$existing_env"
capture_existing OPENAI_MODEL >>"$existing_env"
capture_existing RESEARCHOPS_LLM_PROVIDER >>"$existing_env"
capture_existing RESEARCHOPS_LLM_CODEX_COMMAND >>"$existing_env"
capture_existing RESEARCHOPS_LLM_CODEX_WORKDIR >>"$existing_env"
capture_existing CODEX_COMMAND >>"$existing_env"

if [ -f "$ENV_FILE" ]; then
	set -a
	# shellcheck disable=SC1090
	. "$ENV_FILE"
	set +a
fi

while IFS='=' read -r name value; do
	if [ -n "$name" ]; then
		export "$name=$value"
	fi
done <"$existing_env"

GO="${GO:-go}"

cd "$ROOT/go-core"
"$GO" run ./cmd/researchops-gateway llm check
