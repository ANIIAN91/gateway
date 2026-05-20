# Part 107 Contract

## Objective

Keep final verification evidence reviewable before it reaches the workflow file-size limit, while preserving current acceptance evidence and residual scope notes.

## Scope

- Condense `final/verification_evidence.md` into current handoff evidence, recent MAGI evidence, and residual scope notes.
- Update final output wording to describe the condensed evidence role.
- Add workflow-doctor checks for the condensed evidence structure.
- Update file-size audit and workflow records.

## Non-Goals

- Do not remove acceptance audit requirements.
- Do not change runtime code or test behavior.
- Do not mark the active goal complete without user acceptance.

## Acceptance

- `verification_evidence.md` stays well below 600 lines.
- Workflow doctor passes and checks the new evidence headings.
- Full handoff passes after commit.
