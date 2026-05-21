# Part 153 Contract

## Objective

Make Web console network failures actionable without masking HTTP/provider error details.

## Scope

- Wrap `fetch` exceptions in the frontend API layer with the Gateway target URL and browser detail.
- Preserve existing HTTP error handling and upstream LLM provider details from Part 152.
- Add render-check coverage for the network-error formatter.
- Update docs and workflow evidence.

## Non-Goals

- Do not change backend routes or CORS policy.
- Do not add retry behavior.
- Do not suppress provider HTTP error bodies.
