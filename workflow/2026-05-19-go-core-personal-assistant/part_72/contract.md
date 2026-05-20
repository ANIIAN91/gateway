# Part 72 Contract

## Objective

Make the S3/OSS backup evidence check directly usable from the frontend S3 settings surface.

## Scope

- Add a browser UI action that enqueues `s3-backup-check` without requiring the user to manually edit Queue JSON.
- Reuse existing queue API and avoid sending S3 credentials through the browser.
- Include prefix/object key input only; credentials remain in ignored `.env` or shell.
- Extend rendered UI and smoke checks so the action cannot disappear silently.
- Update workflow and acceptance evidence.

## Out Of Scope

- Dispatching the check automatically.
- Browser-side credential persistence.
- Live provider S3 validation without local secrets.

## Acceptance

- Overview and `#backup` render an `Enqueue Evidence Check` action.
- The action enqueues `s3-backup-check` with prefix/object key input.
- `make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python` passes.
