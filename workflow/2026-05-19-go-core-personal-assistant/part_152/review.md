# Part 152 Review

## Findings

- Remote provider 401/403 bodies now surface useful denial reasons when available.
- Frontend no longer overwrites detailed provider errors with a generic API-key warning.
- Browser DELETE preflight now includes `DELETE`, which addresses the reported task delete network error.

## Residual Risk

- Provider error bodies vary. The helper covers common JSON shapes and falls back to bounded plain text.

## Verification

- `cd go-core && go test ./internal/llm ./internal/server`
