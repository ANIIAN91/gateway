# Part 70 Implementation

- Added `go-core/internal/backup/status.go` with redacted S3/OSS configuration readiness.
- Added S3 fields to Go config using `RESEARCHOPS_S3_*` and compatible AWS environment variables where appropriate.
- Added `backup s3 check`, `scripts/s3-check.sh`, and `make s3-check`.
- Added `/status.backup.s3` runtime status and review-status S3 fields.
- Added `BackupPanel` / `S3BackupSettingsCard`, rendered on Overview and `#backup`.
- Extended smoke and Vite SSR render checks for S3 Backup Settings.

## Verification

```bash
cd go-core && go test ./internal/backup ./internal/config ./internal/server
# passed

make s3-check
# returned ready=false without printing secret values

ENV_FILE=<missing env> RESEARCHOPS_S3_ENDPOINT='https://s3.example.test' RESEARCHOPS_S3_BUCKET='researchops' RESEARCHOPS_S3_ACCESS_KEY_ID='dummy-access' RESEARCHOPS_S3_SECRET_ACCESS_KEY='<dummy secret>' make s3-check
# returned ready=true with credential flags only

make frontend-render-check
# frontend render check ok

make smoke CHECK_LLM=0 PYTHON=.venv/bin/python
# smoke ok

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# workflow doctor ok, Python tests passed, Go tests passed, frontend build passed, render check ok, S3 check ready=false, smoke ok
```
