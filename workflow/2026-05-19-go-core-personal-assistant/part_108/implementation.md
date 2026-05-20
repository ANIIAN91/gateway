# Part 108 Implementation

- Added `scripts/frontend-source-smoke.py` for frontend source marker and API base checks.
- Replaced the long embedded Python block in `scripts/smoke.sh` with a helper invocation.
- Reduced `scripts/smoke.sh` from 500 lines to 286 lines.
- Added `scripts/frontend-source-smoke.py` to doctor path checks.

## Verification So Far

```bash
PYTHON=.venv/bin/python scripts/frontend-source-smoke.py http://127.0.0.1:5173 http://127.0.0.1:18789
# passed

make smoke CHECK_LLM=0 PYTHON=.venv/bin/python
# passed

make workflow-doctor
# passed

make doctor PYTHON=.venv/bin/python
# passed

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed

make secret-scan
# passed
```
