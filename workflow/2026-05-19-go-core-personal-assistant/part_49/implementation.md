# Part 49 Implementation

## Changes

- `go-core/internal/server/status.go` exposes `config.python_executor_url`.
- `go-core/internal/server/status_test.go` verifies the field on direct and HTTP status paths.
- `frontend/src/api.ts` includes `python_executor_url` in the typed status config.
- `scripts/smoke.sh` requires `config.python_executor_url`.
- `scripts/review-status.sh` prints `go_config_python_executor_url`.
- `scripts/start-go-core.sh` accepts `EXPECTED_PYTHON_EXECUTOR_URL` and refuses to reuse a ready Go core when its status does not match.
- `scripts/start-local-stack.sh` supplies the expected executor URL to `start-go-core`.
- `docs/API.md` documents the new status config field.

## Operational Finding

The first reuse check against the existing default Go process failed with `actual: unknown`, proving the guard catches an old Go process that predates the new status field. After stopping and restarting Go core, full no-secret acceptance passed.

## Boundary

The executor URL is not a credential. Secret fields remain excluded from `/status`.
