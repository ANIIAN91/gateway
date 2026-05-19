# Part 02 Contract

## Name

Python executor/tool boundary.

## Responsibilities

- Preserve existing Python FastAPI and CLI behavior.
- Add a clear executor backend surface.
- Ensure executor endpoints call existing policy-checked local automation.
- Add tests and docs.

## Acceptance Criteria

- Python tests pass.
- `/executor/capabilities` lists available jobs.
- `/executor/run` can execute at least one controlled job in tests.
- Go core remains separate from Python internals.
