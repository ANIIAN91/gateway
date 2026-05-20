# Part 81 Implementation

- Updated `frontend/scripts/render-check.mjs` to load `AgentPanel` through Vite SSR.
- Added `assertRenderedElement` and `assertNotRenderedElement` helpers for component-level SSR checks.
- Rendered `AgentPanel` with a custom `Lab Server Ops` profile and asserted the archive aria-label marker.
- Rendered `AgentPanel` with only a built-in `Core Gateway Agent` and asserted no built-in archive marker.

No production runtime code changed in this Part.
