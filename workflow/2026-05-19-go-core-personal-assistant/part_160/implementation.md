# Part 160 Implementation

## Changes

- Added `scripts/status-helpers.sh`.
- `local-stack-status.sh` and `review-status.sh` now source the shared helper and removed duplicated function bodies.
- `doctor.sh` now requires the shared helper path.
- File-size audit records the reduced status script sizes.

## Safety

- Field names and public status semantics are preserved.
- The helper does not read `.env` or secret-bearing config.
