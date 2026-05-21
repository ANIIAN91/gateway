#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="${ENV_FILE:-$ROOT/.env}"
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

GO="${GO:-go}"

cd "$ROOT/go-core"
"$GO" run ./cmd/researchops-gateway telegram commands "$@"
