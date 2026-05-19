# Part 46 Contract

## Goal

Make live acceptance self-starting instead of depending on manually managed foreground terminals.

## Scope

- Add background lifecycle scripts for the local stack.
- Add Makefile targets for local stack start, stop, status, and acceptance with startup.
- Keep existing foreground service targets intact.
- Update acceptance and runbook documentation.
- Verify the new lifecycle with isolated ports before touching default services.

## Non-Goals

- Do not add a process supervisor or Docker deployment.
- Do not change runtime product behavior.
- Do not mark the active goal complete before explicit user acceptance.

## Acceptance Criteria

- Isolated-port local stack start, smoke, and stop pass.
- `make local-status` reports the default stack state.
- `make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python` passes.
- New operational scripts are executable and tracked as `100755`.
