# Part 66 Contract

## Goal

Make the final acceptance audit and pending user acceptance state visible directly from `make review-status`.

## Scope

- Add final acceptance audit path to review-status output.
- Add explicit user acceptance state to review-status output.
- Update review packet, acceptance checklist, final audit, and workflow records.
- Keep output secret-free.

## Acceptance

- `make review-status PYTHON=.venv/bin/python` prints `acceptance_audit`.
- `make review-status PYTHON=.venv/bin/python` prints `final_user_acceptance_state: pending`.
- `make workflow-doctor` passes with the updated Part 66 audit.
- Full no-secret acceptance remains green.
