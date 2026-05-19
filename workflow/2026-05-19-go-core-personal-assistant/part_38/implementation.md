# Part 38 Implementation

## Layer 1

Improve acceptance ergonomics.

## Layer 2

- Makefile target.
- Documentation.
- Verification.

## Layer 3

- Added `acceptance: verify smoke`.
- Documented `make acceptance CHECK_LLM=0 PYTHON=.venv/bin/python`.
- Ran the target successfully.

## Verification

```bash
make acceptance CHECK_LLM=0 PYTHON=.venv/bin/python
```

Result: passed.
