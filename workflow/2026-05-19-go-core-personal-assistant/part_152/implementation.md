# Part 152 Implementation

## Changes

- `go-core/internal/llm/http_error.go` extracts upstream provider error details from bounded HTTP error bodies.
- `openai_chat.go` and `openai_responses.go` now return provider detail instead of status-only errors.
- `frontend/src/api.ts` keeps upstream-detail LLM errors intact and only uses generic guidance for status-only errors.
- `withCORS` now allows `DELETE` in `Access-Control-Allow-Methods`.
- `client_test.go` covers upstream LLM error detail propagation.
- `server_test.go` covers DELETE preflight for `/tasks/{id}`.
- `docs/API.md` documents LLM upstream error detail and DELETE CORS support.

## Safety

- Error body reads are capped.
- Stored local secrets are still not returned by config/status endpoints.
- DELETE still reaches the same existing task deletion handler and audit path.
