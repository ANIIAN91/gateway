# Part 68 Contract

## Goal

Provide a single final handoff command that proves live acceptance, prints review status, runs the tracked secret scan, and requires a clean worktree.

## Scope

- Add `scripts/handoff-check.sh`.
- Add `make handoff-check`.
- Wire the new script into doctor executable checks.
- Update acceptance docs, review packet, runbook, final audit, and workflow records.

## Acceptance

- `make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python` passes before commit.
- `make handoff-check CHECK_LLM=0 PYTHON=.venv/bin/python` passes after commit on a clean worktree.
- `scripts/handoff-check.sh` is tracked executable.
- The final acceptance audit is updated to Part 68.
