# Part 131 Contract

## Objective

Show the resulting Agent memory scope during scan preview before importing custom Agent files.

## Scope

- Add non-secret `memory_scope` to `GET /agents/scan` preview profiles.
- Keep scan preview read-only.
- Show copyable preview `memory_scope` values in the Agents page scan card.
- Update CLI preview regression coverage because it uses the same preview contract.
- Update docs, workflow, and final records.

## Non-Goals

- No scanner file schema changes.
- No custom Agent execution.
- No credential fields in scan output.
- No import behavior changes.

## Acceptance

- Go CLI/server tests pass.
- Frontend build/render/source smoke pass.
- No-secret acceptance passes.
- `make handoff-check CHECK_LLM=0 PYTHON=.venv/bin/python` passes after commit.
- Workflow/final records mention Part 131.
