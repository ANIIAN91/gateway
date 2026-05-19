# Part 19 Implementation

## Implemented

- Added `scripts/smoke.sh`.
- Added `make smoke`.
- Kept LLM smoke optional via `CHECK_LLM=1`.
- Made queue drain smoke conservative: it only drains when pending count is zero.
- Updated README, runbook, and acceptance checklist.

## Verification

```bash
make smoke CHECK_LLM=1 PYTHON=.venv/bin/python
```

Observed result: `smoke ok`.

## File Size Result

- `scripts/smoke.sh`: 49 lines.
- `Makefile`: 57 lines.
- `docs/RUNBOOK.md`: 113 lines.
- `README.md`: 244 lines.
