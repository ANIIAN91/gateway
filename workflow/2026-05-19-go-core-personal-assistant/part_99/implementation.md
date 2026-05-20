# Part 99 Implementation

- Split dashboard refresh internals into `loadDashboardData`, which only fetches and writes state.
- Added `runDashboardAction` for actions that must set busy/error state and rethrow failures.
- Added `runQuietDashboardAction` for actions that should show the global error while keeping the UI handler non-throwing.
- Replaced repeated busy/error/try-finally blocks across task, queue, config, Agent, and LLM prompt actions.
- Kept config save and Agent lifecycle methods returning/rethrowing as before, while successful mutations still use non-throwing `refresh()` for follow-up data loading.

## Verification So Far

```bash
npm run build
# passed

npm run render-check
# passed

make workflow-doctor
# passed

git diff --check
# passed

make handoff-check CHECK_LLM=0 PYTHON=.venv/bin/python
# passed
```
