# Part 50 Implementation

## Changes

- `scripts/local-stack-status.sh` now prints each service's pid file, pid value, and managed state.
- `scripts/review-status.sh` now prints each service's pid value and managed state.
- `docs/RUNBOOK.md` explains that a ready service with `*_managed: false` was started outside the stack scripts and will not be stopped by `make local-stop`.

## Observed Current State

The default local stack currently reports Go core as managed via `logs/go-core.pid`, while Python executor and frontend are ready but unmanaged because they were started before pid-file lifecycle management was added.

## Boundary

The scripts only report ownership. They do not adopt or kill unknown processes.
