# Part 34 Contract

## Name

LLM invalid-input live smoke assertion.

## MAGI Position

- 审视: Empty LLM request validation existed in tests, but live smoke did not guard it.
- 执行: Add a no-key-required smoke assertion for `POST /llm/chat` with `{}` returning HTTP 400.
- 提升: Make a previously manual live check repeatable in the acceptance script.

## Responsibilities

- Check invalid LLM input without requiring API credentials.
- Preserve `CHECK_LLM=1` for real provider calls.
- Assert the error response is JSON-shaped.

## Boundaries

- Smoke script only.
- No model-provider request unless `CHECK_LLM=1`.
- No secret output.

## Acceptance Criteria

- `make smoke CHECK_LLM=0 PYTHON=.venv/bin/python` passes.
- Full offline verification passes.
