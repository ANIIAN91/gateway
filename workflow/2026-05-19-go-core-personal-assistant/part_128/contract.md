# Part 128 Contract

## Objective

Make Memory IDs easy to use from the Web UI when following API or CLI commands.

## Scope

- Show each Memory row's ID in the Memory page.
- Add a copy-ID button with inline copied/failed feedback.
- Add render/source smoke coverage for the copyable ID control.
- Update review guidance and workflow records.

## Non-Goals

- No Memory API changes.
- No deletion behavior changes.
- No bulk memory operations.
- No clipboard dependency beyond the browser Clipboard API already used by Command cards.

## Acceptance

- Frontend build/render/source smoke pass.
- No-secret acceptance passes.
- `make handoff-check CHECK_LLM=0 PYTHON=.venv/bin/python` passes after commit.
- Workflow/final records mention Part 128.
