# Part 04 Implementation

## Implemented

- Added `RESEARCHOPS_PYTHON_EXECUTOR_URL` and `--python-executor-url`.
- Added Go Python executor client for `POST /executor/run`.
- Added job claim/update methods in the SQLite store.
- Added `Queue.DispatchNext`.
- Added `POST /queue/dispatch`.
- Added CLI `queue dispatch`.
- Added frontend Queue dispatch button.
- Added LLM base URL fallback from root `/chat/completions` to `/v1/chat/completions`.
- Updated docs and acceptance checklist.

## Verification

```bash
cd go-core && go test ./...
.venv/bin/python -m pytest -q
cd frontend && npm run build
```

Observed results:

- Go tests passed.
- Python tests passed: 15 passed.
- Frontend build passed.

## Live Checks

```bash
go run ./cmd/researchops-gateway --db /tmp/researchops-dispatch.sqlite queue add backup-check '{"path":"data/backups"}'
go run ./cmd/researchops-gateway --db /tmp/researchops-dispatch.sqlite --python-executor-url http://127.0.0.1:8000 queue dispatch
curl -sS -X POST http://127.0.0.1:18789/queue/dispatch
curl -sS -X POST http://127.0.0.1:18789/llm/chat -H 'Content-Type: application/json' -d '{"prompt":"Reply exactly: API_OK"}'
```

Observed results:

- Dispatch returned a `success` job with Python executor task/evidence ids.
- LLM API returned `API_OK` using local process environment credentials.

## Secret Handling

The supplied API key was used only through process stdin/environment for local validation. It was not written to tracked files.
