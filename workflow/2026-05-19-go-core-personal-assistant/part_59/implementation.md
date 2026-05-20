# Part 59 Implementation

- Added `go-core/internal/llm/status.go` and tests for redacted config readiness.
- Added `researchops-gateway llm check`.
- Added `scripts/llm-check.sh` and `make llm-check`.
- Updated `make acceptance` to run LLM preflight before smoke.
- Updated `scripts/review-status.sh` to print:
  - `llm_local_ready`
  - `llm_local_api_key_configured`
  - `llm_local_model`
  - `llm_local_base_url_host`

## Verification

```bash
ENV_FILE=/tmp/researchops-missing-env make llm-check
ENV_FILE=/tmp/researchops-missing-env RESEARCHOPS_LLM_BASE_URL='https://code.aniian.com' RESEARCHOPS_LLM_API_KEY='dummy-secret' RESEARCHOPS_LLM_MODEL='gpt-5.5' make llm-check
ENV_FILE=/tmp/researchops-missing-env RESEARCHOPS_LLM_BASE_URL='https://code.aniian.com' RESEARCHOPS_LLM_API_KEY='dummy-secret' RESEARCHOPS_LLM_MODEL='gpt-5.5' make review-status PYTHON=.venv/bin/python
```
