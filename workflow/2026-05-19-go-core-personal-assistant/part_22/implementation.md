# Part 22 Implementation

## Implemented

- Added `scripts/doctor.sh`.
- Added `make doctor`.
- Doctor checks required tools, key project paths, executable smoke script, expected branch, and tracked secret-like values.
- Updated README, runbook, and acceptance checklist.

## Verification

```bash
make doctor PYTHON=.venv/bin/python
```

Observed result: `doctor ok`.

## File Size Result

- `scripts/doctor.sh`: 48 lines.
- `Makefile`: 60 lines.
- `docs/RUNBOOK.md`: 114 lines.
- `docs/ACCEPTANCE.md`: 83 lines.
