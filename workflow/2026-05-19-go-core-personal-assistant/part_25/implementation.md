# Part 25 Implementation

## Implemented

- Added `make verify`.
- `verify` runs `doctor` and `test-all`.
- Updated README, runbook, and acceptance checklist.

## Verification

```bash
make verify PYTHON=.venv/bin/python
```

Observed result: doctor passed, Python tests passed, Go tests passed, and frontend build passed.

## File Size Result

- `Makefile`: 63 lines.
- `README.md`: 246 lines.
- `docs/RUNBOOK.md`: 117 lines.
- `docs/ACCEPTANCE.md`: 84 lines.
