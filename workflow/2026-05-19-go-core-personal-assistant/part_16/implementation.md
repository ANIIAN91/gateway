# Part 16 Implementation

## Implemented

- Clarified README Docker section.
- Added Docker scope note to `docs/RUNBOOK.md`.
- Stated that current Compose starts the Python compatibility API / executor, while Go core and frontend run through local commands.

## Verification

```bash
rg -n "Docker|docker compose|Go core|Python" README.md docs/RUNBOOK.md
```

Observed result: both docs now state the current Docker scope.

## File Size Result

- `docs/RUNBOOK.md`: 112 lines.
- `README.md`: 243 lines.
