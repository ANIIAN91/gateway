# Part 42 Contract

## Name

Explicit acceptance decision guidance.

## MAGI Position

- 审视: The review packet explains checks, but does not explicitly define the user's decision options.
- 执行: Add acceptance decision options to make the goal completion trigger unambiguous.
- 提升: Reduce ambiguity between engineering readiness and actual user acceptance.

## Responsibilities

- Add explicit accept / request-changes / credentialed-LLM paths.
- State that completion requires an explicit accept decision.
- Keep the change documentation-only.
- Verify acceptance still passes.

## Boundaries

- Documentation and workflow records only.
- No code behavior changes.
- No `update_goal` call before user acceptance.

## Acceptance Criteria

- `docs/REVIEW_PACKET.md` includes an acceptance decision section.
- `make acceptance CHECK_LLM=0 PYTHON=.venv/bin/python` passes.
- The Part is committed.
