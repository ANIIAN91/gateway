# Part 36 Implementation

## Layer 1

Align runtime startup configuration with documented `.env` examples.

## Layer 2

- DB path selection.
- Relative path translation.
- Documentation.

## Layer 3

- `GO_CORE_DB` remains the direct override.
- `RESEARCHOPS_DB_PATH` is used when `GO_CORE_DB` is unset.
- Root-relative DB paths are translated to `../...` because the command runs in `go-core/`.

## Verification

```bash
bash -n scripts/start-go-core.sh
make go-stop
ENV_FILE=<temp env with RESEARCHOPS_DB_PATH=data/gateway.sqlite> scripts/start-go-core.sh
make smoke CHECK_LLM=0 PYTHON=.venv/bin/python
make doctor PYTHON=.venv/bin/python
make verify PYTHON=.venv/bin/python
```

Result: passed.
