# Part 84 Contract: Archived Agent Diagnostics

## Objective

Make archived custom Agent Profile state visible in the standard review-status and smoke diagnostics.

## Scope

- Add `agent_archived_profiles` to `make review-status`.
- Make smoke assert `/agents/archived` returns a safe list shape.
- Ensure archived profile list responses are empty arrays, not null, when there are no rows.
- Update docs, workflow state, and final audit.

## Non-Goals

- Do not change Agent lifecycle behavior.
- Do not add new UI controls.
- Do not expose secrets or built-in mutable state.

## Acceptance Evidence

- Store/server tests pass.
- `make smoke CHECK_LLM=0 PYTHON=.venv/bin/python` passes.
- `make review-status PYTHON=.venv/bin/python` prints `agent_archived_profiles`.
- Full live acceptance passes after restarting the local stack.
