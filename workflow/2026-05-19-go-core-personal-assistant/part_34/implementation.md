# Part 34 Implementation

## Layer 1

Strengthen live acceptance smoke coverage.

## Layer 2

- Invalid LLM input check.
- JSON error shape check.

## Layer 3

- Added a `mktemp` response capture in `scripts/smoke.sh`.
- Asserted empty `/llm/chat` returns HTTP 400.
- Reused `require_json_path` to require `error`.

## Verification

```bash
make smoke CHECK_LLM=0 PYTHON=.venv/bin/python
make verify PYTHON=.venv/bin/python
```

Result: passed.
