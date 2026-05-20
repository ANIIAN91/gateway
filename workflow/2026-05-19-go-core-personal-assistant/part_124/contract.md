# Part 124 Contract

## Objective

Make Agent memory scope an explicit backend registry contract instead of a frontend-only string convention.

## Scope

- Add non-secret `memory_scope` to `AgentDescriptor`.
- Populate built-in and custom Agent descriptors with `agent:<descriptor-id>`.
- Update frontend Agent typing and shared memory scope controls to prefer `agent.memory_scope`.
- Add backend/smoke coverage for memory scope values.
- Update docs and review-status evidence for the registry memory scope contract.

## Non-Goals

- No Agent profile scanner allowlist changes.
- No persistent schema changes.
- No custom Agent execution framework.
- No credential fields in Agent descriptors.

## Acceptance

- Go server tests pass.
- Frontend build/render/source smoke pass.
- Full no-secret acceptance passes.
- `make handoff-check CHECK_LLM=0 PYTHON=.venv/bin/python` passes after commit.
- Workflow/final records mention Part 124.
