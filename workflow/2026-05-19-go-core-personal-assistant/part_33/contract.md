# Part 33 Contract

## Name

Go core background stop helper.

## MAGI Position

- 审视: Background startup exists, but stopping/restarting still required manual PID handling.
- 执行: Add a paired stop script and Makefile target.
- 提升: Complete the local operational loop for acceptance smoke tests.

## Responsibilities

- Stop Go core started through the pidfile path.
- Remove stale pidfiles.
- Refuse to stop unknown ready processes without a pidfile.
- Add doctor executable/mode coverage.
- Update README and runbook.

## Boundaries

- Local developer/acceptance helper only.
- No production init system.
- No broad port-based process killing.

## Acceptance Criteria

- `make go-stop` stops the background Go core.
- `make go-start` starts it again.
- `make smoke CHECK_LLM=0 PYTHON=.venv/bin/python` passes after restart.
- `make doctor PYTHON=.venv/bin/python` passes.
