# Part 158 Contract

## Objective

Keep final verification evidence reviewable before `verification_evidence.md` exceeds the workflow file-size target.

## Scope

- Split recent MAGI history out of `final/verification_evidence.md`.
- Add `final/recent_magi_evidence.md` as the compact history file.
- Update workflow doctor and final docs to require and reference the new evidence split.
- Update file-size audit and workflow state.

## Non-Goals

- Do not remove current handoff evidence.
- Do not weaken acceptance gates.
- Do not change runtime behavior.
