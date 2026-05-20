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
capture_existing SSH_AUTH_SOCK >>"$existing_env"
capture_existing RESEARCHOPS_SSH_AUTH_SOCK >>"$existing_env"
capture_existing BW_SESSION >>"$existing_env"
capture_existing RESEARCHOPS_BW_SESSION >>"$existing_env"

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
"$GO" run ./cmd/researchops-gateway bitwarden check
