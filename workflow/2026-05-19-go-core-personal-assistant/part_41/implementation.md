# Part 41 Implementation

## Layer 1

Improve review-time observability.

## Layer 2

- Read-only status script.
- Makefile target.
- Doctor guard.
- Documentation links.

## Layer 3

- Added `scripts/review-status.sh`.
- Added `make review-status`.
- Updated doctor to require the script and `100755` Git mode.
- Linked the command from README, RUNBOOK, REVIEW_PACKET, and ACCEPTANCE.

## Verification

```bash
bash -n scripts/review-status.sh
make review-status PYTHON=.venv/bin/python
git ls-files -s scripts/review-status.sh
make acceptance CHECK_LLM=0 PYTHON=.venv/bin/python
```

Result: passed; the worktree correctly showed dirty before this Part was committed.
