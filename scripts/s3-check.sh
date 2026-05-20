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
capture_existing RESEARCHOPS_S3_ENDPOINT >>"$existing_env"
capture_existing AWS_ENDPOINT_URL >>"$existing_env"
capture_existing RESEARCHOPS_S3_BUCKET >>"$existing_env"
capture_existing RESEARCHOPS_S3_REGION >>"$existing_env"
capture_existing AWS_REGION >>"$existing_env"
capture_existing RESEARCHOPS_S3_PREFIX >>"$existing_env"
capture_existing RESEARCHOPS_S3_ACCESS_KEY_ID >>"$existing_env"
capture_existing AWS_ACCESS_KEY_ID >>"$existing_env"
capture_existing RESEARCHOPS_S3_SECRET_ACCESS_KEY >>"$existing_env"
capture_existing AWS_SECRET_ACCESS_KEY >>"$existing_env"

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
"$GO" run ./cmd/researchops-gateway backup s3 check
