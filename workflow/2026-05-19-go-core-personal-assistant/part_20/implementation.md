# Part 20 Implementation

## Implemented

- Replaced text grep JSON checks in `scripts/smoke.sh`.
- Added `json_path`, `json_array_length`, `require_json_path`, and `require_json_value`.
- Asserted `/ready` has `ok=true`.
- Asserted `/status` has `ok=true`, queue status keys, and worker fields.
- Asserted executor capabilities contains at least one item.
- Preserved conservative drain behavior.
- Updated acceptance wording.

## Verification

```bash
make smoke CHECK_LLM=1 PYTHON=.venv/bin/python
```

Observed result: `smoke ok`.

## File Size Result

- `scripts/smoke.sh`: 103 lines.
- `docs/ACCEPTANCE.md`: 82 lines.
