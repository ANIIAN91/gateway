# Part 31 Contract

## Name

Go core background startup script.

## MAGI Position

- 审视: Manual background startup is error-prone and does not provide a stable PID/log/readiness handoff.
- 执行: Add a local startup script and Makefile target that inherit the caller's environment without taking secrets as arguments.
- 提升: Make local acceptance startup repeatable and safer for operators.

## Responsibilities

- Start Go core in the background with logs and a PID file.
- Return successfully if Go core is already ready.
- Fail clearly when a stale/running PID conflicts with readiness.
- Add doctor coverage for script presence and executable mode.
- Update operator documentation.

## Boundaries

- Local development/acceptance startup only.
- No secret persistence.
- No production process manager or container orchestration.

## Acceptance Criteria

- `make go-start` works when the service is already ready.
- `make doctor PYTHON=.venv/bin/python` passes.
- Documentation names the background startup path.
