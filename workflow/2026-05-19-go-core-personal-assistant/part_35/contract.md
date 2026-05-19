# Part 35 Contract

## Name

Go core startup `.env` loading.

## MAGI Position

- 审视: `go-start` inherited shell variables, but did not load the project's ignored `.env` runtime configuration.
- 执行: Load `.env` before starting Go core and document the workflow.
- 提升: Provide a safer local path for LLM credentials without command-line secrets or tracked files.

## Responsibilities

- Load `ENV_FILE`, defaulting to repo-root `.env`, before startup.
- Keep `.env` ignored and never print its values.
- Let direct script use derive `GO_URL` from `RESEARCHOPS_GO_ADDR`.
- Document `.env` use for LLM configuration.

## Boundaries

- Startup helper and docs only.
- No `.env` creation with real secrets.
- No secret persistence in tracked files.

## Acceptance Criteria

- `bash -n scripts/start-go-core.sh` passes.
- `ENV_FILE=<temp> scripts/start-go-core.sh` works for a nonsecret env file.
- `make doctor PYTHON=.venv/bin/python` passes.
- Full verification passes.
