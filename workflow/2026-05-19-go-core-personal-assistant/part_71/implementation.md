# Part 71 Implementation

- Added `src/researchops_gateway/executor/s3_backup.py`, a standard-library S3/OSS read-only checker.
- Added `S3BackupConfig` and `RESEARCHOPS_S3_*` / AWS-compatible env loading to Python config.
- Added `LocalExecutor.run_s3_backup_check`.
- Added `s3-backup-check` to `/executor/capabilities` and `/executor/run`.
- Added local HTTP server tests for successful and missing S3 backup evidence.
- Extended smoke to require `backup-check` and `s3-backup-check` capabilities.
- Added a local stack startup guard so a stale ready Python executor cannot silently pass acceptance without `s3-backup-check`.

## Verification

```bash
.venv/bin/python -m pytest tests/test_s3_backup_executor.py tests/test_executor_api.py tests/test_executor_policy.py -q
# 9 passed

make smoke CHECK_LLM=0 PYTHON=.venv/bin/python
# smoke ok after restarting the stale Python executor

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# workflow doctor ok, Python 19 passed, Go tests passed, frontend build passed, render check ok, smoke ok
```
