# Part 147 Review

## Findings

- Provider selection is now explicit enough to avoid treating Local Codex as an OpenAI API call.
- OpenAI-compatible API handling covers both chat-completions and responses style endpoints.
- Removing Memory Scope from the LLM page reduces UI coupling while keeping Agent-scoped memory available through Memory, Agent registry scopes, CLI, and API.

## Residual Risk

- A running old Go core can still show old API-key errors until restarted; this Part requires restarting the local Go service after commit.
- Real provider behavior depends on the selected remote API's exact compatibility with OpenAI response shapes.

## Verification

- `cd go-core && go test ./internal/llm ./internal/config ./internal/server ./cmd/researchops-gateway`
- `cd frontend && npm run build`
- `cd frontend && npm run render-check`
- `make frontend-source-smoke PYTHON=.venv/bin/python`
- `make llm-check`
- `RESEARCHOPS_LLM_PROVIDER=local-codex make llm-check`
- `RESEARCHOPS_LLM_PROVIDER=openai-responses make llm-check`
