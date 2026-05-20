# Part 100 Contract

## Objective

Simplify the Agents frontend code while preserving current Agent registry behavior, settings ownership, and verification coverage.

## Scope

- Split `AgentPanel` by responsibility:
  - top-level Agents page composition remains in `AgentPanel`.
  - scan preview UI moves to `AgentFileScanCard`.
  - custom Agent Profile lifecycle UI moves to `AgentProfileCards`.
- Keep the same `AgentPanel` props, API callback flow, and rendered markers.
- Update smoke source checks for the new component files.
- Update workflow tooling so Part 100 and later directories are checked by `workflow-doctor`.

## Non-Goals

- Do not change Agent API routes, payloads, profile persistence, or scan semantics.
- Do not change S3, Bitwarden, LLM, or Telegram ownership.
- Do not add execution capability to custom Agent Profiles.

## Acceptance

- `npm run build` passes.
- `npm run render-check` passes.
- `make smoke CHECK_LLM=0 PYTHON=.venv/bin/python` passes.
- `make workflow-doctor` includes `part_100` and passes.
- Full `make handoff-check CHECK_LLM=0 PYTHON=.venv/bin/python` passes after commit.
