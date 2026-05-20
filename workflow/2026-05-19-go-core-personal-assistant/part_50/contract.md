# Part 50 Contract

## Goal

Make local stack process ownership visible so reviewers can tell whether `make local-stop` can manage each ready service.

## Scope

- Add pid file / managed-state output to `make local-status`.
- Add concise managed-state output to `make review-status`.
- Document the meaning of ready-but-unmanaged services.
- Preserve current safe behavior: do not kill unknown processes.

## Non-Goals

- Do not add process adoption.
- Do not kill processes that lack a trusted pid file.
- Do not mark the active goal complete before explicit user acceptance.

## Acceptance Criteria

- `make local-status` reports readiness and managed state for Go core, Python executor, and frontend.
- `make review-status` reports managed state without failing.
- `make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python` passes.
