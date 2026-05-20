# Part 98 Summary

Smoke now matches the frontend dashboard hook split:

- It fetches `src/hooks/useGatewayDashboard.ts`.
- It accepts Agent API wiring in the hook and UI callbacks in panels.
- `make smoke CHECK_LLM=0 PYTHON=.venv/bin/python` passes again.
