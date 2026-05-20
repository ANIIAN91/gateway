# Part 51 Implementation

## Changes

- `Makefile` now passes `PYTHON_EXECUTOR_URL` to `scripts/smoke.sh`.
- `scripts/smoke.sh` defaults `PYTHON_EXECUTOR_URL` to `http://127.0.0.1:8000`.
- Smoke now requires `/status.config.python_executor_url` to equal the expected `PYTHON_EXECUTOR_URL`.

## Focused Verification

- `make smoke CHECK_LLM=0 PYTHON=.venv/bin/python` passed with the default executor URL.
- A deliberate mismatch using `PYTHON_EXECUTOR_URL=http://127.0.0.1:18080` failed with an expected/actual message.

## Boundary

The check is local acceptance evidence only. It does not mutate the Go core configuration or start/stop services.
