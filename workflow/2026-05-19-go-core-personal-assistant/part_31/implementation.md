# Part 31 Implementation

## Layer 1

Improve local operator startup reliability for Go core.

## Layer 2

- Background startup script.
- Makefile integration.
- Doctor guard.
- Documentation.

## Layer 3

- Added `scripts/start-go-core.sh`.
- Added `make go-start`.
- Parameterized `GO_CORE_DB` for `go-serve` and `go-status`.
- Updated doctor to require the startup script and executable mode.
- Added background startup notes to README and runbook.

## Verification

```bash
scripts/start-go-core.sh
make go-start
make doctor PYTHON=.venv/bin/python
make verify PYTHON=.venv/bin/python
```

Result: passed.
