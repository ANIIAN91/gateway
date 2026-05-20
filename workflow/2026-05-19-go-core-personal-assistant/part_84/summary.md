# Part 84 Summary

Part 84 adds archived Agent Profile diagnostics.

## Delivered

- `make review-status` prints `agent_archived_profiles`.
- Smoke validates `/agents/archived` response shape and secret hygiene.
- Empty profile lists serialize as arrays.

## Handoff

Use `make review-status PYTHON=.venv/bin/python` to see both active and archived custom Agent Profile counts.
