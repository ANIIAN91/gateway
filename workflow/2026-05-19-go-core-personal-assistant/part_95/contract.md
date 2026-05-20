# Part 95 Contract

## Objective

Remove stale exact Python test-count wording from current final handoff files and guard against recurrence.

## Scope

- Update current final handoff files from `Python 19 passed` to count-agnostic `Python tests passed`.
- Add workflow-doctor checks that require the current wording and reject the stale count in final files.
- Update workflow state, change log, file-size audit, final audit, integration, and final output.

## Non-Goals

- Do not rewrite historical Part files that accurately recorded earlier command output.
- Do not change runtime code.
- Do not change test commands.

## Acceptance

- Current final files no longer contain `Python 19 passed`.
- `make workflow-doctor` passes with the new guard.
- `git diff --check` passes.
