# Part 127 Contract

## Objective

Make Agent-scoped Memory usable from the CLI without falling back to curl.

## Scope

- Add `--scope` to CLI `memory add`, `memory list`, `memory search`, and `memory context`.
- Add `--kind` to CLI `memory list`, `memory search`, and `memory context`.
- Preserve existing positional command compatibility.
- Add CLI regression coverage for scoped add/list/search/context.
- Update Command page, Runbook, API, review packet, and workflow records.

## Non-Goals

- No Memory API shape changes.
- No storage schema changes.
- No embeddings or vector search.
- No Agent execution changes.
- No credential handling changes.

## Acceptance

- Go CLI/store/server tests pass.
- Frontend build/render/source smoke pass.
- No-secret acceptance passes.
- `make handoff-check CHECK_LLM=0 PYTHON=.venv/bin/python` passes after commit.
- Workflow/final records mention Part 127.
