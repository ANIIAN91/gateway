#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ENV_FILE="${ENV_FILE:-$ROOT/.env}"

if [ -f "$ENV_FILE" ]; then
	set -a
	# shellcheck disable=SC1090
	. "$ENV_FILE"
	set +a
fi

GO="${GO:-go}"
GO_CORE_DB="${GO_CORE_DB:-${RESEARCHOPS_DB_PATH:-data/gateway.sqlite}}"
case "$GO_CORE_DB" in
	/* | ../*) GO_CORE_DB_FOR_CMD="$GO_CORE_DB" ;;
	*) GO_CORE_DB_FOR_CMD="../$GO_CORE_DB" ;;
esac

cd "$ROOT/go-core"
exec "$GO" run ./cmd/researchops-gateway --db "$GO_CORE_DB_FOR_CMD" telegram
