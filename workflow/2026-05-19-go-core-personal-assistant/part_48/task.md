# Part 48 Task

## Objective

Prevent mismatched readiness URLs and listening addresses when reviewers override local service ports.

## Checklist

- [x] Inspect Makefile URL/host/port variable flow.
- [x] Derive default URLs from host/port variables.
- [x] Pass `RESEARCHOPS_GO_ADDR` into Go start paths.
- [x] Align foreground service targets with the same host/port variables.
- [x] Verify local-status URL derivation with port overrides.
- [x] Verify isolated start/smoke/stop with only port overrides.
- [x] Run final default acceptance and commit.

## Status

Part 48 complete; endpoint consistency fix passed isolated override verification and default `acceptance-live`.
