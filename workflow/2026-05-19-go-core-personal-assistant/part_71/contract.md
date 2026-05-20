# Part 71 Contract

## Objective

Add a read-only S3/OSS backup evidence check so S3 configuration can lead to an executor-verifiable backup signal.

## Scope

- Add Python configuration for S3/OSS backup target values from ignored environment variables.
- Add a standard-library S3 client that performs signed read-only HEAD or list-prefix checks.
- Add executor capability/job type `s3-backup-check`.
- Ensure secrets are never stored in job input, evidence, API responses, or logs.
- Add tests using a local HTTP server, not a real S3 provider.
- Update docs/workflow evidence.

## Out Of Scope

- Uploading, deleting, restoring, or migrating backups.
- Provider-specific SDK dependencies.
- Live credentialed S3 acceptance without user-provided secrets.

## Acceptance

- Python tests cover successful and missing S3 backup evidence checks.
- `/executor/capabilities` includes `s3-backup-check`.
- `/executor/run` supports `s3-backup-check`.
- `make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python` passes.
