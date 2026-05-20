# Part 73 Contract

## Objective

Close the remaining S3/OSS settings gap by making the frontend S3 Backup Settings panel save runtime S3 configuration through a backend-owned local configuration endpoint.

## Scope

- Add a Go `/config/s3` endpoint that returns non-secret S3 config fields and accepts S3 config updates.
- Persist saved S3 config into the ignored local `.env` when `RESEARCHOPS_ENV_FILE` is configured.
- Update Go runtime S3 status immediately after save.
- Sync saved S3 config into the Python executor runtime so queued `s3-backup-check` jobs can use it without manual JSON credential input.
- Add frontend `Save Config` controls while keeping secrets out of `/status`, `/config/s3` responses, queue job input, and tracked files.
- Add tests and smoke/render markers for the new save path.

## Non-Goals

- Do not commit `.env` or any real S3 credentials.
- Do not add cloud write/delete backup operations.
- Do not expose access key or secret key values through status/read endpoints.

## Acceptance

- Go tests cover `.env` writing, redacted `/config/s3` responses, runtime status update, executor sync, and remote browser Origin rejection.
- Python tests cover runtime S3 config update without returning credentials.
- Frontend build and render check pass with `Save Config` visible in the S3 panel.
- Live smoke verifies `/config/s3` exists and does not expose credential fields.
