# File Size Audit

## Rule

Keep generated and modified files under 600 lines unless an exception is documented.

## Current Watch List

- Existing `src/researchops_gateway/storage/database.py`: 363 lines, below limit.
- New Go and frontend files should be split before 500 lines.
- `go-core/internal/store/store.go`: 470 lines, below limit but watch on future schema expansion.
- `frontend/src/App.tsx`: 420 lines, below limit but should split by view before major UI expansion.

## Exceptions

- `docs/ORIGINAL_PLAN.md`: pre-existing 1483-line historical source document; not modified in this round.
- `frontend/package-lock.json`: generated npm lockfile, 2220 lines; kept as a reproducible dependency artifact rather than manually split.
