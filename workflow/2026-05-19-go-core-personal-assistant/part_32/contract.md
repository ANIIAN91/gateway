# Part 32 Contract

## Name

Tracked executable-bit doctor check.

## MAGI Position

- 审视: A script can be executable in the local worktree while Git records it as `100644`.
- 执行: Teach doctor to validate Git index modes for operational scripts.
- 提升: Prevent executable-bit regressions from reappearing after checkout or handoff.

## Responsibilities

- Check local executable permission.
- Check Git tracked mode is `100755`.
- Cover all local operational scripts.
- Keep the check deterministic and offline.

## Boundaries

- Doctor script only.
- No runtime behavior changes.
- No platform-specific shell dependencies beyond existing Git and POSIX tools.

## Acceptance Criteria

- `make doctor PYTHON=.venv/bin/python` passes.
- `git ls-files -s` shows operational scripts as `100755`.
