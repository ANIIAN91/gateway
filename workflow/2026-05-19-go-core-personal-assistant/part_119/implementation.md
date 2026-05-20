# Part 119 Implementation

- Added an `AgentAction` model to the Agent profile row UI.
- Added action mapping in `AgentPanel` for built-in Agents:
  - `memory-core` -> `#memory`
  - `llm-runtime` -> `#llm`
  - `telegram-interface` -> `#telegram`
  - S3 and Bitwarden operational Agents -> `#commands`
- Kept custom Agent Profiles without action buttons so local profiles remain non-executing descriptors.
- Added rendered and source smoke markers for `Open Memory`, `Open LLM`, `Open Telegram`, and `Open Commands`.

## Verification So Far

```bash
cd frontend && npm run build
# passed

cd frontend && npm run render-check
# passed

make frontend-source-smoke PYTHON=.venv/bin/python
# passed

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed

make workflow-doctor
# passed

make secret-scan
# passed

git diff --check
# passed
```
