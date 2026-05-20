# Part 52 Implementation

## Changes

- `scripts/start-local-stack.sh` starts Vite with `VITE_GATEWAY_API_URL="$GO_URL"`.
- `Makefile` starts `frontend-dev` with `VITE_GATEWAY_API_URL=$(GO_URL)`.
- `scripts/smoke.sh` fetches `src/api.ts` from the live Vite frontend and asserts the expected `GO_URL` is present.

## Focused Verification

- Default `make smoke CHECK_LLM=0 PYTHON=.venv/bin/python` passed.
- A custom stack with `GO_PORT=18792`, `PYTHON_EXECUTOR_PORT=18082`, and `FRONTEND_PORT=15175` served `src/api.ts` containing `VITE_GATEWAY_API_URL: http://127.0.0.1:18792`.
- The same custom stack passed smoke and stopped cleanly.

## Boundary

The smoke check validates the Vite development server used for local acceptance. Production deployment configuration remains explicit environment responsibility.
