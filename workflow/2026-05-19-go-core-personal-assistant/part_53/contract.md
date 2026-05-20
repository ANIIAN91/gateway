# Part 53 Contract

## Goal

Make executor target drift visible in operator status commands.

## Scope

- Add an explicit comparison field to `make local-status` and `make review-status`.
- Keep secrets out of status output.
- Preserve existing readiness and pid ownership diagnostics.

## Acceptance

- Matching local stack prints `go_config_python_executor_matches_expected: true`.
- Mismatched `PYTHON_EXECUTOR_URL` prints `go_config_python_executor_matches_expected: false`.
- Status commands work even when the system has `.venv/bin/python` but no plain `python` executable.
