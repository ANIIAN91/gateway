# Part 24 Implementation

## Implemented

- Added a doctor check for tracked generated/runtime artifacts.
- The check fails on tracked `node_modules`, `dist`, `__pycache__`, `.pytest_cache`, `data`, `logs`, or `*.tsbuildinfo`.

## Verification

```bash
make doctor PYTHON=.venv/bin/python
```

Observed result: `doctor ok`.

## File Size Result

- `scripts/doctor.sh`: 54 lines.
