# Part 91 Implementation

- Added `LLM llm.ConfigStatus` to `StatusPayload` and populate it from `llm.CheckConfig`.
- Added `TestStatusIncludesLLMRuntimeReadinessWithoutSecrets`.
- Extended frontend `StatusPayload` typing and `LLMSettingsCard` to show Runtime Ready, Runtime Model, and Base URL Host.
- Extended smoke, local-status, and review-status to assert and print runtime LLM status.
- Updated API and acceptance docs.

## Verification So Far

```bash
cd go-core && go test ./internal/server
# passed

cd go-core && go test ./...
# passed

cd frontend && npm run build
# passed

cd frontend && npm run render-check
# passed

make workflow-doctor
# passed

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# first run failed against stale Go core without status.llm

make local-stop
make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed

make review-status PYTHON=.venv/bin/python
# passed; printed llm_runtime_ready/base_url_host/model fields

make secret-scan
# passed
```
