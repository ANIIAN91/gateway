# Part 21 Implementation

## Implemented

- Replaced frontend response header grep with exact HTTP status code assertion.
- Replaced LLM response text grep with JSON `message == API_OK` assertion.

## Verification

```bash
make smoke CHECK_LLM=1 PYTHON=.venv/bin/python
```

Observed result: `smoke ok`.

## File Size Result

- `scripts/smoke.sh`: 104 lines.
