# Part 49 Contract

## Goal

Make the Go core's configured Python executor URL visible and prevent local stack startup from silently reusing a mismatched Go process.

## Scope

- Add `config.python_executor_url` to Go `/status`.
- Add Go tests for the status field.
- Update frontend status typing and API documentation.
- Make smoke assert the field exists.
- Make `start-go-core` verify an existing ready process against the expected Python executor URL when the local stack supplies one.
- Make `review-status` print the Go core's configured executor URL.

## Non-Goals

- Do not expose secrets.
- Do not auto-kill unknown Go processes.
- Do not mark the active goal complete before explicit user acceptance.

## Acceptance Criteria

- `go test ./internal/server` passes.
- `npm run build` passes.
- `make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python` passes after restarting Go core with the new status field.
- `make review-status` prints `go_config_python_executor_url`.
- A stale or old ready Go core without the expected field fails local stack reuse with an explicit mismatch message.
