# Part 70 Contract

## Objective

Add an S3/OSS backup settings surface so the frontend no longer lacks configuration UI for S3 backup targets.

## Scope

- Add redacted S3 backup configuration status to Go `/status`.
- Add a no-network `backup s3 check` / `make s3-check` preflight.
- Add frontend S3 Backup settings UI with local command generation and no browser persistence.
- Show the S3 settings card on Overview and a dedicated `#backup` tab.
- Extend smoke/render checks and acceptance documentation.

## Out Of Scope

- Real S3 upload, download, listing, or backup verification.
- Persisting S3 credentials in the browser or database.
- Replacing the existing local `backup-check` executor.

## Acceptance

- `make s3-check` returns redacted JSON and does not print secrets.
- `/status.backup.s3` exposes readiness flags and target metadata without credentials.
- `http://127.0.0.1:5173/` and `/#backup` render S3 Backup Settings.
- `make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python` passes.
