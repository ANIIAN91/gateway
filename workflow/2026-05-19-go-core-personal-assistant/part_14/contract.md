# Part 14 Contract

## Name

Hybrid Makefile commands.

## MAGI Position

- 审视: The Makefile still reflects the original Python-only workflow while the project now has Go core and frontend surfaces.
- 执行: Add Make targets for Go tests, frontend build, full verification, Go serve/status, and frontend dev.
- 提升: Make repeatable local operation match the evolved hybrid architecture.

## Responsibilities

- Add configurable command variables.
- Keep existing Python targets usable.
- Add Go and frontend verification targets.
- Add Go core and frontend run targets.
- Update README/workflow.
- Verify the full Make target.

## Boundaries

- No application behavior changes.
- No dependency changes.
- No Docker changes.

## Acceptance Criteria

- `make test-all PYTHON=.venv/bin/python` passes.
- Feature branch receives a new commit.
