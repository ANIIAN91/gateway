# File Size Audit

## Rule

Keep generated and modified files under 600 lines unless an exception is documented.

## Current Watch List

- Existing `src/researchops_gateway/storage/database.py`: 363 lines, below limit.
- New Go and frontend files should be split before 500 lines.
- `go-core/internal/store/store.go`: 518 lines after Part 04; still below 600, split before adding schema-heavy features.
- `frontend/src/App.tsx`: 462 lines after Part 05; still below 600, split into view components before adding session/memory UI.
- `go-core/internal/server/server.go`: 342 lines after Part 05, below limit.

## Exceptions

- `docs/ORIGINAL_PLAN.md`: pre-existing 1483-line historical source document; not modified in this round.
- `frontend/package-lock.json`: generated npm lockfile, 2220 lines; kept as a reproducible dependency artifact rather than manually split.
