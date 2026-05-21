# Part 151 Review

## Findings

- Local Codex readiness is now represented by `codex_available` and `ready`.
- Remote API key and base URL configured flags no longer appear true just because old remote settings exist.
- Model override visibility remains intact for Codex users who select a specific model.

## Residual Risk

- Running Go core must be restarted before `/status` reflects this backend status change.

## Verification

- `cd go-core && go test ./internal/llm ./internal/server`
- `make llm-check`
