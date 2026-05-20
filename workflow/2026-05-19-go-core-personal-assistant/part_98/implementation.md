# Part 98 Implementation

- Added `src/hooks/useGatewayDashboard.ts` to the frontend source URLs fetched by `scripts/smoke.sh`.
- Kept the Agent registry API wiring marker tied to `api.agents`, `api.scanAgents`, and `setAgents` in the hook.
- Updated custom Agent create/update/archive marker logic so API calls can live in the hook while panel callbacks remain in `AgentPanel`.

## Verification So Far

```bash
make smoke CHECK_LLM=0 PYTHON=.venv/bin/python
# passed

make workflow-doctor
# passed

git diff --check
# passed
```
