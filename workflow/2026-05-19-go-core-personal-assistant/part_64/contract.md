# Part 64 Contract

## Goal

Make the final acceptance state auditable without overstating completion before user acceptance.

## Scope

- Add a final acceptance audit matrix mapping requirements to evidence.
- Correct final review wording so engineering readiness and user acceptance are distinct.
- Link the audit from the review packet and acceptance checklist.
- Make workflow doctor require the acceptance audit.

## Acceptance

- `final/acceptance_audit.md` exists and is non-empty.
- `final_review.md` no longer claims the active goal is complete before user acceptance.
- `make workflow-doctor` fails if the final acceptance audit is missing.
- Full no-secret acceptance remains green.
