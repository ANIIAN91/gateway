# Part 130 Implementation

- Added `go-core/cmd/researchops-gateway/memory_cli_test.go`.
- Moved Memory Forget and scoped filter CLI tests into that file.
- Left `main_test.go` focused on Agent preview behavior and the shared stdout capture helper.
- Did not change CLI implementation or test assertions.

## Verification So Far

```bash
cd go-core && go test ./cmd/researchops-gateway
# passed

make workflow-doctor
# passed

make secret-scan
# secret scan ok

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed
```
