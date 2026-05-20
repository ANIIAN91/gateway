# Local Agent Profiles

Put non-secret Agent profile JSON files in this directory, then click `Scan Agents` on the frontend `Agents` page or run:

```bash
cd go-core
go run ./cmd/researchops-gateway --db ../data/gateway.sqlite agents preview
go run ./cmd/researchops-gateway --db ../data/gateway.sqlite agents scan
```

Preview without importing through the running Go core:

```bash
curl -sS http://127.0.0.1:18789/agents/scan
```

The scanner imports `*.json` files from `RESEARCHOPS_AGENT_PROFILE_DIR`, defaulting to this directory when the Go core runs from `go-core/`.

Only these fields are allowed:

```json
{
  "id": "lab-server-ops",
  "name": "Lab Server Ops",
  "kind": "ops",
  "capability": "ssh maintenance"
}
```

Do not put tokens, API keys, passwords, S3 access keys, Bitwarden sessions, SSH private keys, or server credentials in Agent profile files. Files with unsupported fields are skipped by the scanner. Use `*.local.json` for private local profile files; those are ignored by Git.
