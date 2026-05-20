# Part 93 Contract

## Objective

Split the oversized final handoff output before it crosses the workflow file-size threshold.

## Scope

- Move detailed command evidence out of `final/final_output.md`.
- Keep `final/final_output.md` as a prompt-to-artifact checklist and index.
- Add `final/verification_evidence.md` as the detailed command evidence file.
- Require the new evidence file in workflow doctor.

## Non-Goals

- Do not remove evidence.
- Do not change runtime code or acceptance semantics.
- Do not rewrite old Part artifacts.

## Acceptance

- `final/final_output.md` and `final/verification_evidence.md` are both below 600 lines.
- Workflow doctor requires both final files.
- Final review and review packet point to the split evidence file.
