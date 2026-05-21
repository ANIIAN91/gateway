# Part 129 Contract

## Objective

Expose Agent memory scopes directly in the Agent Registry UI while reducing duplicated clipboard code.

## Scope

- Extract a shared dashboard copy-value primitive.
- Replace Memory row copy-ID code with the shared primitive.
- Show copyable `memory_scope` values on Agent Registry rows.
- Add frontend render/source coverage for Agent memory scope copy controls.
- Update review and workflow records.

## Non-Goals

- No Agent Registry API changes.
- No scanner schema changes.
- No custom Agent execution.
- No credential handling changes.

## Acceptance

- Frontend build/render/source smoke pass.
- No-secret acceptance passes.
- `make handoff-check CHECK_LLM=0 PYTHON=.venv/bin/python` passes after commit.
- Workflow/final records mention Part 129.
