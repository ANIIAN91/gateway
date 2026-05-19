# Part 30 Contract

## Name

LLM empty request validation.

## MAGI Position

- 审视: `/llm/chat` accepted empty prompts/messages and delegated the failure to the external LLM provider.
- 执行: Add local validation in the shared Go LLM client and map invalid HTTP input to 400.
- 提升: Make the LLM path fail fast with clearer operator feedback and test coverage.

## Responsibilities

- Reject empty message lists.
- Reject blank message roles or content.
- Keep API key and model configuration errors separate from user input errors.
- Cover client and HTTP behavior with Go tests.

## Boundaries

- Go core LLM input validation only.
- No provider-specific API changes.
- No secret material in code, docs, tests, or command output.

## Acceptance Criteria

- Empty LLM requests fail locally before network calls.
- `/llm/chat` returns HTTP 400 for invalid message input.
- Targeted Go tests pass.
