# Part 69 Implementation

- Added `frontend/scripts/render-check.mjs`.
- The script starts Vite in middleware mode, SSR-loads `src/App.tsx`, renders the app with React DOM server, and asserts that Telegram Bot settings markers appear for:
  - `/`
  - `/#telegram`
  - `?tab=telegram`
- Added `npm run render-check`.
- Added `make frontend-render-check` and included it in `make test-all`.

## Verification

```bash
make frontend-render-check
# frontend render check ok

make test-frontend
# frontend build passed, then frontend render check ok

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# workflow doctor ok, Python tests passed, Go tests passed, frontend build passed, frontend render check ok, smoke ok

make secret-scan
# secret scan ok

cd frontend && npm run render-check
# frontend render check ok
```
