# Part 153 Task

## Inspect

After allowing DELETE CORS preflight, the remaining weak point was the frontend request boundary. A thrown `fetch` error would still surface as browser wording such as `NetworkError when attempting to fetch resource`, without saying which Gateway URL failed or whether the API responded.

## Execute

- Catch network-level `fetch` failures in `request`.
- Return a clear message that the request failed before the API responded.
- Include the exact Gateway target and browser detail.
- Export the formatter for render-check coverage.
- Add API docs for the distinction between HTTP provider errors and no-response network failures.

## Improve

The Web console now gives operators a direct target URL and readiness/CORS clue when the browser cannot reach Go core, while preserving upstream HTTP error details when the API does respond.
