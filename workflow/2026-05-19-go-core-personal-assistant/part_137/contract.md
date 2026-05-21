# Part 137 Contract

## Goal

Split Agent CLI command handling out of the growing Go CLI entrypoint.

## Scope

- Move `agentsCommand` from `main.go` into a focused `agents.go`.
- Preserve CLI behavior, JSON output shapes, and validation.
- Keep `main.go` as command routing, server startup, and shared command utilities.
- Update workflow and file-size evidence.

## Non-Goals

- Do not change Agent profile APIs or storage.
- Do not add new Agent CLI behavior.
- Do not alter memory, queue, task, Telegram, LLM, or backup commands.

## Acceptance

- `cd go-core && go test ./cmd/researchops-gateway` passes.
- `main.go` is materially smaller.
- Workflow doctor passes after documentation updates.
