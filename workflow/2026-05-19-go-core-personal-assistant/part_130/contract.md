# Part 130 Contract

## Objective

Keep CLI tests reviewable as Agent and Memory command coverage grows.

## Scope

- Move Memory CLI tests out of `main_test.go`.
- Keep the shared `captureStdout` helper available in the package.
- Preserve all existing Memory CLI assertions.
- Update workflow/final records.

## Non-Goals

- No CLI behavior changes.
- No test assertion changes.
- No production code changes.

## Acceptance

- `go test ./cmd/researchops-gateway` passes.
- No-secret acceptance passes.
- `make handoff-check CHECK_LLM=0 PYTHON=.venv/bin/python` passes after commit.
- Workflow/final records mention Part 130.
