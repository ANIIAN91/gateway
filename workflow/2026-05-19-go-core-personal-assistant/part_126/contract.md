# Part 126 Contract

## Objective

Close the terminal workflow gap by adding a CLI path for audited Memory Forget.

## Scope

- Add `memory forget ID [REASON]` to the Go CLI.
- Reuse the existing `Store.ForgetMemory` audit behavior.
- Add a CLI regression test proving the memory is removed and `forget_memory` audit evidence is written.
- Add Command page, Runbook, API, and review packet examples.
- Keep the Web/API Forget behavior unchanged.

## Non-Goals

- No memory schema changes.
- No bulk delete or soft delete.
- No Agent execution changes.
- No credential handling changes.

## Acceptance

- Go CLI/store/server tests pass.
- Frontend build/render/source smoke pass.
- No-secret acceptance passes.
- `make handoff-check CHECK_LLM=0 PYTHON=.venv/bin/python` passes after commit.
- Workflow/final records mention Part 126.
