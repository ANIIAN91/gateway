# Part 152 Task

## Inspect

The LLM client returned only `llm request failed: 401 Unauthorized`, dropping provider response bodies. The frontend then converted that to a generic API-key warning, hiding the real provider reason.

The Web task delete request used `DELETE`, but CORS preflight responses allowed only `GET, POST, OPTIONS`, causing browsers to report a network error before the request reached the API.

## Execute

- Add a shared LLM HTTP error helper that extracts provider error text from common JSON shapes and bounded plain text.
- Use that helper in both OpenAI Chat and OpenAI Responses provider paths.
- Narrow frontend generic LLM 401/403/404 mapping to exact no-detail errors.
- Add `DELETE` to CORS allowed methods.
- Cover both fixes with Go tests.

## Improve

Operator feedback now points at the provider's actual rejection reason when available, and destructive Web actions can pass local browser preflight without weakening task deletion rules.
