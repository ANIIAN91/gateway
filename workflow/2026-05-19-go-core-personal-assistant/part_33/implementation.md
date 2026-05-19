# Part 33 Implementation

## Layer 1

Complete the local Go core process lifecycle.

## Layer 2

- Stop script.
- Makefile target.
- Doctor coverage.
- Operator docs.

## Layer 3

- Added `scripts/stop-go-core.sh`.
- Added `make go-stop`.
- Added stop script to doctor script list and Git executable-mode check.
- Documented stop usage in README and runbook.

## Verification

```bash
make go-stop
make go-start
make smoke CHECK_LLM=0 PYTHON=.venv/bin/python
make doctor PYTHON=.venv/bin/python
make verify PYTHON=.venv/bin/python
```

Result: passed.
