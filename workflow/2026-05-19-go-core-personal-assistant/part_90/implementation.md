# Part 90 Implementation

- Extended `TestS3ConfigEndpointPersistsAndRedactsSecrets` to run `backup.CheckS3Config` against the saved runtime config.
- Extended `TestLLMConfigEndpointPersistsAndRedactsSecrets` with a fake OpenAI-compatible server and a `/llm/chat` request after saving config.
- Extended `TestTelegramConfigEndpointPersistsAndRedactsToken` with `telegram.CheckConfig` and `/status` assertions after saving config.

## Verification So Far

```bash
cd go-core && go test ./internal/server
# passed

cd go-core && go test ./...
# passed

make workflow-doctor
# workflow doctor ok

git diff --check
# passed

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed; smoke ok

make review-status PYTHON=.venv/bin/python
# printed current no-secret integration readiness and handoff state

make secret-scan
# secret scan ok
```
