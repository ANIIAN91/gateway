# Part 40 Contract

## Name

User review packet.

## MAGI Position

- 审视: The implementation is acceptance-ready, but review instructions are spread across several documents.
- 执行: Add a concise review packet that tells the user exactly what to run and inspect.
- 提升: Convert readiness evidence into an explicit handoff without marking the goal complete before user acceptance.

## Responsibilities

- Create a user-facing acceptance handoff.
- Link the handoff from README, RUNBOOK, and acceptance checklist.
- Preserve credential safety guidance for real LLM smoke.
- Record the Part in workflow state and final output.

## Boundaries

- Documentation and workflow records only.
- No product behavior changes.
- No `update_goal` call before user acceptance.

## Acceptance Criteria

- `docs/REVIEW_PACKET.md` exists.
- The packet names the primary acceptance command.
- The packet names optional credentialed LLM validation without exposing secrets.
- Verification still passes.
