# Part 133 Implementation

- Updated `scripts/smoke.sh` to validate every preview profile's `memory_scope` shape when profiles are present.
- Updated `scripts/review-status.sh` to print `agent_scan_memory_scopes` and `agent_scan_first_memory_scope`.
- Updated `docs/REVIEW_PACKET.md` to mention the new review-status fields.

## Verification So Far

```bash
make review-status PYTHON=.venv/bin/python
# passed and prints agent_scan_memory_scopes / agent_scan_first_memory_scope

make smoke CHECK_LLM=0 PYTHON=.venv/bin/python
# smoke ok

make workflow-doctor
# passed

make secret-scan
# secret scan ok

make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
# passed
```
