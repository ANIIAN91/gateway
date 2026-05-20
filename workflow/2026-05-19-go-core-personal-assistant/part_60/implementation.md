# Part 60 Implementation

- `frontend/src/components/dashboard/LLMPanel.tsx` now renders:
  - `LLM Settings`;
  - runtime model from `/status.config.llm_model`;
  - copyable local command block with `make llm-check` and credentialed acceptance command;
  - existing `LLM Chat` form.
- `frontend/src/App.tsx` passes the status payload into `LLMPanel`.
- `scripts/smoke.sh` now checks for `LLM Settings`, `Runtime Model`, and `make llm-check` in the served frontend.

## Verification

```bash
cd frontend && npm run build
make smoke CHECK_LLM=0 PYTHON=.venv/bin/python
```
