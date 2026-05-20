# Part 48 Implementation

## Changes

- `Makefile` now defines `GO_HOST`, `GO_PORT`, and `GO_ADDR`, with `GO_URL` derived from `GO_ADDR`.
- `PYTHON_EXECUTOR_URL` is derived from `PYTHON_EXECUTOR_HOST` and `PYTHON_EXECUTOR_PORT`.
- `FRONTEND_URL` is derived from `FRONTEND_HOST` and `FRONTEND_PORT`.
- `local-start` and `go-start` pass `RESEARCHOPS_GO_ADDR=$(GO_ADDR)` so Go listens where `GO_URL` points.
- `python-serve`, `go-serve`, and `frontend-dev` now use the same host/port variables.

## Verification So Far

- `make local-status PYTHON_EXECUTOR_PORT=18080 FRONTEND_PORT=15174 GO_PORT=18791` reported URLs with the overridden ports.
- A temporary local stack using only port overrides started successfully, passed smoke, and stopped cleanly.

## Boundary

Explicit URL overrides remain supported. For service startup, host/port variables are the preferred way to change listening addresses because they keep URLs and bind addresses aligned.
