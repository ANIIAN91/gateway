# Part 133 Contract

## Objective

Promote Agent scan preview `memory_scope` from UI/API behavior into live diagnostics and acceptance smoke.

## Scope

- Make live smoke validate preview profile `memory_scope` shape when scan profiles are present.
- Make `review-status` report preview memory scope count and the first preview scope.
- Update review packet and workflow/final records.

## Non-Goals

- No Agent API changes.
- No frontend UI changes.
- No scanner import behavior changes.
- No credential handling changes.

## Acceptance

- `make review-status` reports Agent scan memory scope diagnostics.
- `make smoke CHECK_LLM=0 PYTHON=.venv/bin/python` passes.
- No-secret acceptance passes.
- `make handoff-check CHECK_LLM=0 PYTHON=.venv/bin/python` passes after commit.
- Workflow/final records mention Part 133.
