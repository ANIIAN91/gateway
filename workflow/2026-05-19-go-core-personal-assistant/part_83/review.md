# Part 83 Review

## Checks

- `cd go-core && go test ./internal/store ./internal/server ./cmd/researchops-gateway`
- `cd go-core && go test ./...`
- `cd frontend && npm run build`
- `cd frontend && npm run render-check`
- CLI temp DB lifecycle check: add, update, archive, `agents archived`, restore, active list
- `make workflow-doctor`
- `make local-stop && make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python`
- `make review-status PYTHON=.venv/bin/python`
- `make secret-scan`
- `git diff --check`

## Findings

- Restore only affects archived custom profiles and keeps built-in Agents immutable.
- Archived profile listing returns non-secret descriptor rows only.
- Active `GET /agents` remains focused on active registry descriptors.
- Live acceptance was run after `make local-stop`, so the new Go restore/list routes were served by the current binary rather than a stale ready process.

## Follow-Up

- Physical deletion remains intentionally absent.
