# Part 82 Review

## Checks

- `cd go-core && go test ./internal/store ./internal/server ./cmd/researchops-gateway`
- `cd go-core && go test ./...`
- `cd frontend && npm run build`
- `cd frontend && npm run render-check`
- CLI temp DB lifecycle check: `agents add`, `agents update`, `agents list`, `agents archive`
- `make workflow-doctor`
- `make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python`
- `make review-status PYTHON=.venv/bin/python`
- `make secret-scan`
- `git diff --check`

## Findings

- The update path keeps the custom profile boundary intact: it only changes name, kind, capability, and updated timestamp.
- Built-in Agents remain immutable through the custom profile API.
- No secret-bearing fields are added to Agent Profiles or API responses.
- Acceptance initially failed because the smoke source marker expected update API and edit UI markers in the same fetched file. The smoke marker was adjusted to recognize the split App/API and AgentPanel wiring, then full acceptance passed.

## Follow-Up

- Restoring archived profiles remains intentionally out of scope until there is a clearer operator workflow.
