# Part 142 Review

## Findings

- Task deletion removes task rows but keeps audit evidence through `delete_task`.
- Deleting a task cascades task events through the existing schema and clears the generated template only when no task instances still use it.
- LLM credential validation remains request-time provider behavior; the UI now shows actionable wording for 401 failures.

## Residual Risk

- There is no undo for task deletion yet. Audit evidence remains, but restoring a deleted task would require a separate recovery flow.

## Verification

- `cd go-core && go test ./cmd/researchops-gateway ./internal/store ./internal/tasks ./internal/server`
- `cd frontend && npm run build`
- `cd frontend && npm run render-check`
- `make workflow-doctor`
- `make secret-scan`
- `make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python`
