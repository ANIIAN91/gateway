# Part 52 Task

## Objective

Close the frontend API base drift gap for local acceptance stacks with custom Go ports.

## Checklist

- [x] Inspect frontend API base and local stack frontend startup.
- [x] Inject `VITE_GATEWAY_API_URL=$GO_URL` into local stack frontend startup.
- [x] Inject `VITE_GATEWAY_API_URL=$(GO_URL)` into `make frontend-dev`.
- [x] Extend smoke to verify served frontend API module contains the expected Go URL.
- [x] Verify default smoke.
- [x] Verify custom-port local stack start, frontend API marker, smoke, and stop.
- [x] Run final acceptance and commit.

## Status

Part 52 complete; focused default/custom-port checks and full `acceptance-live` passed.
