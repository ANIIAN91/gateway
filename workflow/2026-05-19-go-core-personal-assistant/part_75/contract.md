# Part 75 Contract: Backend Agent Registry

## Objective

Move the multi-Agent registry from frontend-only structure to a backend-owned, redacted Go API so future operational agents can be added through a stable contract.

## Scope

- Add `GET /agents` in Go core.
- Return current Agent descriptors for:
  - `core-gateway`
  - `llm-runtime`
  - `telegram-interface`
  - `s3-backup-server`
  - `bitwarden-ssh-ops` as planned only
- Derive status from current Go config, S3 readiness, and Python executor capabilities.
- Do not expose secret field names or secret values.
- Make frontend `Agents` page consume `/agents`, while keeping static fallback descriptors for first render/loading.
- Extend smoke to validate `/agents` and frontend API wiring.

## Non-Goals

- Do not implement Bitwarden SSH operations.
- Do not create a persistent Agent database table yet.
- Do not make `/agents` mutate configuration.
- Do not remove existing `/status`, `/executor/capabilities`, or `/agent/config/s3` APIs.

## Acceptance Evidence

- Go server tests cover ready registry, planned Bitwarden descriptor, S3 capability mapping, and executor failure survival.
- Frontend build and render check pass.
- Live smoke checks `/agents` required ids, S3 config route/job type, Bitwarden planned state, and absence of credential field names.
- Workflow final audit mentions Part 75.
