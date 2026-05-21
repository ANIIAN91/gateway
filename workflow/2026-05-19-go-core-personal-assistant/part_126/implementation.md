# Part 126 Implementation

- Added CLI `memory forget ID [REASON]`.
- CLI uses the existing transactional `Store.ForgetMemory` path, so deletion and audit evidence stay consistent with `DELETE /memory/{id}`.
- Added a CLI regression test that creates a memory, forgets it, verifies search no longer returns it, and checks the `forget_memory` audit reason.
- Added Command page and Runbook examples for the CLI Forget path.
- Updated API and review packet wording so users can choose Web, API, or CLI removal.

## Verification So Far

```bash
cd go-core && go test ./cmd/researchops-gateway ./internal/store ./internal/server
# passed

cd frontend && npm run build
# passed

cd frontend && npm run render-check
# passed

make frontend-source-smoke PYTHON=.venv/bin/python
# passed

make workflow-doctor
# passed

make secret-scan
# secret scan ok

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed
```
