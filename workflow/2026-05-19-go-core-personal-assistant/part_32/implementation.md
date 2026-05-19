# Part 32 Implementation

## Layer 1

Improve repository handoff hygiene.

## Layer 2

- Doctor executable checks.
- Git index mode checks.

## Layer 3

- Added `require_tracked_executable`.
- Applied it to `scripts/doctor.sh`, `scripts/smoke.sh`, and `scripts/start-go-core.sh`.

## Verification

```bash
make doctor PYTHON=.venv/bin/python
git ls-files -s scripts/doctor.sh scripts/smoke.sh scripts/start-go-core.sh
make verify PYTHON=.venv/bin/python
```

Result: passed; scripts are tracked as `100755`.
