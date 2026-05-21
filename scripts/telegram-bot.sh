#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="${ENV_FILE:-$ROOT/.env}"
HAD_TELEGRAM_TOKEN=0
HAD_TELEGRAM_CHAT_ID=0
if [ "${RESEARCHOPS_TELEGRAM_TOKEN+x}" = "x" ]; then
	HAD_TELEGRAM_TOKEN=1
	EXISTING_TELEGRAM_TOKEN="$RESEARCHOPS_TELEGRAM_TOKEN"
fi
if [ "${RESEARCHOPS_TELEGRAM_CHAT_ID+x}" = "x" ]; then
	HAD_TELEGRAM_CHAT_ID=1
	EXISTING_TELEGRAM_CHAT_ID="$RESEARCHOPS_TELEGRAM_CHAT_ID"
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
if [ "$HAD_TELEGRAM_CHAT_ID" = "1" ]; then
	export RESEARCHOPS_TELEGRAM_CHAT_ID="$EXISTING_TELEGRAM_CHAT_ID"
fi

GO="${GO:-go}"
GO_CORE_DB="${GO_CORE_DB:-${RESEARCHOPS_DB_PATH:-data/gateway.sqlite}}"
case "$GO_CORE_DB" in
	/* | ../*) GO_CORE_DB_FOR_CMD="$GO_CORE_DB" ;;
	*) GO_CORE_DB_FOR_CMD="../$GO_CORE_DB" ;;
esac

cd "$ROOT/go-core"
exec env RESEARCHOPS_ENV_FILE="$ENV_FILE" "$GO" run ./cmd/researchops-gateway --db "$GO_CORE_DB_FOR_CMD" telegram
