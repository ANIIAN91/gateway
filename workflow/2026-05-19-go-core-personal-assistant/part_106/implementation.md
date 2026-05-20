# Part 106 Implementation

- Added `memoryLLMChatHarness` and `newMemoryLLMChatHarness` in `memory_test.go`.
- Reused the helper from both LLM memory injection and memory opt-out tests.
- Reduced `go-core/internal/server/memory_test.go` from 197 to 188 lines.

## Verification So Far

```bash
cd go-core && go test ./internal/server
# passed

make workflow-doctor
# passed

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed

make secret-scan
# passed
```
