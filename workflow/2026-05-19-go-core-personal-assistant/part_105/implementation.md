# Part 105 Implementation

- Updated `SearchMemories` to normalize non-empty `kind` filters through the same helper used by memory creation.
- Extended store tests so a mixed-case `Preference` filter matches saved `preference` memories.
- Added an LLM chat server test proving `include_memory:false` sends only the user prompt and returns an empty `memories` list.

## Verification So Far

```bash
cd go-core && go test ./internal/store ./internal/server
# passed

git diff --check
# passed

make workflow-doctor
# passed

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed

make secret-scan
# passed
```
