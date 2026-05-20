# Part 73 Implementation

## Backend

- `go-core/internal/server/s3_config.go` adds local `/config/s3`.
- `GET /config/s3` returns endpoint, bucket, region, prefix, readiness flags, and credential-present booleans only.
- `POST /config/s3` applies provided fields to Go runtime config, writes `RESEARCHOPS_S3_*` values to `RESEARCHOPS_ENV_FILE` when available, and posts the same runtime values to the Python executor `/config/s3`.
- The config write endpoint rejects non-local browser `Origin` values while allowing CLI/curl and the local Vite console.
- `go-core/internal/config/localenv.go` updates only requested env keys and shell-quotes values.
- `scripts/start-go-core.sh` and `make go-serve` set `RESEARCHOPS_ENV_FILE` to the repo-root ignored `.env`.

## Python Executor

- `src/researchops_gateway/api.py` adds `GET/POST /config/s3` and mutates `services["config"].s3_backup` at runtime.
- The Python response does not include access key or secret key values.

## Frontend

- `frontend/src/api.ts` adds typed `s3Config` and `saveS3Config` calls.
- `frontend/src/App.tsx` fetches non-secret S3 config during refresh and passes save handlers to Overview and `#backup`.
- `BackupPanel` renders `S3 Runtime Config` and `Save Config`, clears credential entry fields after save, and keeps `s3-backup-check` queue input limited to prefix/object key.

## Verification Added

- Go config tests for env file path and env writer behavior.
- Go server tests for redaction, persistence, runtime status update, executor sync, and remote Origin rejection.
- Python executor API test for runtime S3 config update redaction.
- Smoke check for `/config/s3` redaction and frontend Save Config marker.
- Render check for `Save Config` markers.
