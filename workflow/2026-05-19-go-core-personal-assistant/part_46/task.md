# Part 46 Task

## Objective

Reduce live acceptance fragility by scripting Go core, Python executor, and frontend lifecycle management.

## Checklist

- [x] Inspect current Go start/stop, review-status, runbook, and review packet.
- [x] Add local stack start/stop/status scripts.
- [x] Add Makefile targets: `local-start`, `local-stop`, `local-status`, and `acceptance-live`.
- [x] Extend review status with Python executor and frontend readiness.
- [x] Verify lifecycle on isolated ports.
- [x] Update runbook, review packet, acceptance checklist, README, and workflow records.
- [x] Run final verification and commit.

## Status

Part 46 complete; local stack lifecycle is implemented and `make acceptance-live` passed.
