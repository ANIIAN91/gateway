# Part 153 Implementation

## Changes

- `frontend/src/api.ts` wraps `fetch` exceptions with `gatewayNetworkErrorMessage`.
- The network message includes `API_BASE + path` and the browser's original detail.
- `frontend/scripts/render-check.mjs` imports the formatter and asserts the expected text markers.
- `docs/API.md` documents that the Web console distinguishes no-response network failures from HTTP error responses.

## Safety

- HTTP responses still flow through `readableHTTPError`, so Part 152 upstream LLM details remain intact.
- No backend behavior changed.
- No secrets are included in the network message.
