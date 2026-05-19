# Part 30 Implementation

## Layer 1

Improve Go core LLM request reliability.

## Layer 2

- Shared LLM client validation.
- HTTP error mapping.
- Focused tests.

## Layer 3

- Added `llm.ErrInvalidMessages`.
- Added `normalizeMessages` to trim and validate roles/content.
- Updated `/llm/chat` to return `400 Bad Request` for invalid message input.
- Added client tests for missing messages and blank content.
- Added server tests for empty request and blank prompt.

## Verification

```bash
cd go-core && go test ./internal/llm ./internal/server
make verify PYTHON=.venv/bin/python
```

Result: passed.
