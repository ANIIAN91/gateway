# Part 26 Implementation

## Implemented

- Tightened `json_array_length` in `scripts/smoke.sh`.
- The helper now fails if the selected JSON value is not an array.

## Verification

```bash
make smoke CHECK_LLM=1 PYTHON=.venv/bin/python
```

Observed result: `smoke ok`.

## File Size Result

- `scripts/smoke.sh`: 113 lines.
