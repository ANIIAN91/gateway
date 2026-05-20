# Part 98 Contract

## Objective

Update smoke frontend source markers after the Part 97 dashboard hook split.

## Scope

- Include `src/hooks/useGatewayDashboard.ts` in frontend smoke source checks.
- Allow Agent API wiring evidence to come from the hook while UI callback evidence comes from panels.
- Record the handoff failure and fix in workflow state.

## Non-Goals

- Do not change frontend behavior.
- Do not weaken rendered UI checks.
- Do not remove Agent profile API coverage from smoke.

## Acceptance

- `make smoke CHECK_LLM=0 PYTHON=.venv/bin/python` passes.
- `make workflow-doctor` passes.
- Full `make handoff-check CHECK_LLM=0 PYTHON=.venv/bin/python` passes after commit.
