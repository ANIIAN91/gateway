# Part 51 Contract

## Goal

Strengthen smoke verification so it checks that Go core is configured to use the expected Python executor URL, not only that the field exists.

## Scope

- Pass `PYTHON_EXECUTOR_URL` into the smoke script through the Makefile.
- Make `scripts/smoke.sh` compare `/status.config.python_executor_url` with the expected URL.
- Add workflow and acceptance evidence for the mismatch check.

## Non-Goals

- Do not change service runtime behavior.
- Do not require provider LLM credentials for the default smoke path.
- Do not mark the active goal complete without explicit user acceptance.

## Acceptance Criteria

- `make smoke CHECK_LLM=0 PYTHON=.venv/bin/python` passes with the correct executor URL.
- A deliberate mismatched `PYTHON_EXECUTOR_URL` makes `scripts/smoke.sh` fail with expected/actual output.
- `make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python` passes.
