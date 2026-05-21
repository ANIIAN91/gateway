#!/usr/bin/env bash
set -euo pipefail

GO_URL="${GO_URL:-http://127.0.0.1:18789}"
PYTHON_EXECUTOR_URL="${PYTHON_EXECUTOR_URL:-http://127.0.0.1:8000}"
FRONTEND_URL="${FRONTEND_URL:-http://127.0.0.1:5173}"
CHECK_LLM="${CHECK_LLM:-0}"
PYTHON="${PYTHON:-python}"
GO="${GO:-go}"

cleanup_paths=()
cleanup() {
  for path in "${cleanup_paths[@]}"; do
    rm -rf "$path"
  done
}
trap cleanup EXIT

json_path() {
  local payload="$1"
  local path="$2"
  printf '%s' "$payload" | "$PYTHON" -c '
import json
import sys

path = sys.argv[1].split(".")
data = json.load(sys.stdin)
try:
    for key in path:
        data = data[int(key)] if isinstance(data, list) else data[key]
except (KeyError, IndexError, TypeError, ValueError) as exc:
    print(exc, file=sys.stderr)
    sys.exit(1)

if isinstance(data, bool):
    print("true" if data else "false")
elif isinstance(data, (dict, list)):
    print(json.dumps(data, separators=(",", ":")))
elif data is None:
    print("null")
else:
    print(data)
' "$path"
}

json_array_length() {
  local payload="$1"
  local path="$2"
  local value
  value="$(json_path "$payload" "$path")"
  printf '%s' "$value" | "$PYTHON" -c '
import json
import sys

data = json.load(sys.stdin)
if not isinstance(data, list):
    print("expected JSON array", file=sys.stderr)
    sys.exit(1)
print(len(data))
'
}

require_json_path() {
  local payload="$1"
  local path="$2"
  if ! json_path "$payload" "$path" >/dev/null; then
    echo "missing JSON path '$path' in response: $payload" >&2
    exit 1
  fi
}

require_json_value() {
  local payload="$1"
  local path="$2"
  local expected="$3"
  local actual
  actual="$(json_path "$payload" "$path")"
  if [ "$actual" != "$expected" ]; then
    echo "expected '$path' to be '$expected', got '$actual'" >&2
    exit 1
  fi
}

ready="$(curl -fsS --max-time 5 "$GO_URL/ready")"
require_json_value "$ready" "ok" "true"

status="$(curl -fsS --max-time 5 "$GO_URL/status")"
require_json_value "$status" "ok" "true"
require_json_path "$status" "queue.by_status.pending"
require_json_path "$status" "queue.by_status.running"
require_json_path "$status" "queue.by_status.success"
require_json_path "$status" "queue.by_status.failed"
require_json_path "$status" "queue.by_status.canceled"
require_json_path "$status" "queue.worker.enabled"
require_json_path "$status" "queue.worker.batch_size"
require_json_path "$status" "config.python_executor_url"
require_json_value "$status" "config.python_executor_url" "$PYTHON_EXECUTOR_URL"
require_json_path "$status" "llm.ready"
require_json_path "$status" "llm.provider"
require_json_path "$status" "llm.base_url_host"
require_json_path "$status" "llm.api_key_configured"
require_json_path "$status" "llm.model"
require_json_path "$status" "llm.codex_available"
require_json_path "$status" "memory.ready"
require_json_path "$status" "memory.total"
require_json_path "$status" "memory.backend"
require_json_path "$status" "memory.search"
require_json_path "$status" "backup.s3.ready"
require_json_path "$status" "backup.s3.endpoint_configured"
require_json_path "$status" "backup.s3.bucket_configured"
require_json_path "$status" "ops.bitwarden.ready"
require_json_path "$status" "ops.bitwarden.ssh_auth_sock_configured"
require_json_path "$status" "ops.bitwarden.ssh_auth_sock_exists"
require_json_path "$status" "ops.bitwarden.bw_session_configured"
pending="$(json_path "$status" "queue.by_status.pending")"

s3_config="$(curl -fsS --max-time 5 "$GO_URL/agent/config/s3")"
require_json_path "$s3_config" "config.endpoint"
require_json_path "$s3_config" "s3.ready"
printf '%s' "$s3_config" | "$PYTHON" -c '
import json
import sys

data = json.load(sys.stdin)
text = json.dumps(data)
if "secret_access_key" in data or "access_key_id" in data:
    print("S3 config response exposes credential fields at response root", file=sys.stderr)
    sys.exit(1)
if "secret_access_key" in data.get("config", {}) or "access_key_id" in data.get("config", {}):
    print("S3 config view exposes credential fields", file=sys.stderr)
    sys.exit(1)
if "secret_access_key" in data.get("s3", {}) or "access_key_id" in data.get("s3", {}):
    print("S3 config status exposes credential fields", file=sys.stderr)
    sys.exit(1)
if "secret-access-key" in text:
    print("S3 config response leaked a secret placeholder", file=sys.stderr)
    sys.exit(1)
'

capabilities="$(curl -fsS --max-time 5 "$GO_URL/executor/capabilities")"
if [ "$(json_array_length "$capabilities" "capabilities")" -lt 1 ]; then
  echo "expected at least one executor capability: $capabilities" >&2
  exit 1
fi
printf '%s' "$capabilities" | "$PYTHON" -c '
import json
import sys

data = json.load(sys.stdin)
job_types = {item.get("job_type") for item in data.get("capabilities", []) if isinstance(item, dict)}
required = {"backup-check", "s3-backup-check"}
missing = sorted(required - job_types)
if missing:
    print("missing executor capabilities: " + ", ".join(missing), file=sys.stderr)
    sys.exit(1)
'

agents="$(curl -fsS --max-time 5 "$GO_URL/agents")"
require_json_path "$agents" "agents.0.id"
printf '%s' "$agents" | "$PYTHON" -c '
import json
import sys

data = json.load(sys.stdin)
agents = data.get("agents", [])
ids = {item.get("id") for item in agents if isinstance(item, dict)}
required = {"core-gateway", "memory-core", "llm-runtime", "telegram-interface", "s3-backup-server", "bitwarden-ssh-ops"}
missing = sorted(required - ids)
if missing:
    print("missing agents: " + ", ".join(missing), file=sys.stderr)
    sys.exit(1)
s3 = next(item for item in agents if item.get("id") == "s3-backup-server")
llm = next(item for item in agents if item.get("id") == "llm-runtime")
telegram = next(item for item in agents if item.get("id") == "telegram-interface")
memory = next(item for item in agents if item.get("id") == "memory-core")
if memory.get("work_route") != "/memory" or memory.get("capability") != "memory_search / memory_get":
    print("unexpected Memory agent descriptor: " + json.dumps(memory, separators=(",", ":")), file=sys.stderr)
    sys.exit(1)
if memory.get("memory_scope") != "agent:memory-core":
    print("unexpected Memory agent scope: " + json.dumps(memory, separators=(",", ":")), file=sys.stderr)
    sys.exit(1)
if llm.get("config_route") != "/agent/config/llm":
    print("unexpected LLM agent descriptor: " + json.dumps(llm, separators=(",", ":")), file=sys.stderr)
    sys.exit(1)
if telegram.get("config_route") != "/agent/config/telegram":
    print("unexpected Telegram agent descriptor: " + json.dumps(telegram, separators=(",", ":")), file=sys.stderr)
    sys.exit(1)
if s3.get("config_route") != "/agent/config/s3" or s3.get("job_type") != "s3-backup-check":
    print("unexpected S3 agent descriptor: " + json.dumps(s3, separators=(",", ":")), file=sys.stderr)
    sys.exit(1)
if s3.get("memory_scope") != "agent:s3-backup-server":
    print("unexpected S3 agent scope: " + json.dumps(s3, separators=(",", ":")), file=sys.stderr)
    sys.exit(1)
bitwarden = next(item for item in agents if item.get("id") == "bitwarden-ssh-ops")
if bitwarden.get("planned") is not True or bitwarden.get("capability") != "ssh operations preflight":
    print("unexpected Bitwarden agent descriptor: " + json.dumps(bitwarden, separators=(",", ":")), file=sys.stderr)
    sys.exit(1)
text = json.dumps(data)
if "secret_access_key" in text or "access_key_id" in text or "api_key" in text or "bw_session" in text:
    print("agents response exposes credential field names", file=sys.stderr)
    sys.exit(1)
'

memory_entries="$(curl -fsS --max-time 5 "$GO_URL/memory")"
printf '%s' "$memory_entries" | "$PYTHON" -c '
import json
import sys

data = json.load(sys.stdin)
memories = data.get("memories")
if not isinstance(memories, list):
    print("expected memories list from /memory", file=sys.stderr)
    sys.exit(1)
'

memory_context="$(curl -fsS --max-time 5 "$GO_URL/memory/context?q=acceptance")"
require_json_path "$memory_context" "memory_context"
printf '%s' "$memory_context" | "$PYTHON" -c '
import json
import sys

data = json.load(sys.stdin)
if not isinstance(data.get("memories"), list):
    print("expected memories list from /memory/context", file=sys.stderr)
    sys.exit(1)
'

archived_agents="$(curl -fsS --max-time 5 "$GO_URL/agents/archived")"
printf '%s' "$archived_agents" | "$PYTHON" -c '
import json
import sys

data = json.load(sys.stdin)
profiles = data.get("agent_profiles")
if profiles is None:
    profiles = []
if not isinstance(profiles, list):
    print("expected agent_profiles list from /agents/archived", file=sys.stderr)
    sys.exit(1)
text = json.dumps(data)
if "secret_access_key" in text or "access_key_id" in text or "api_key" in text or "bw_session" in text:
    print("archived Agent profiles leaked secret-shaped field names", file=sys.stderr)
    sys.exit(1)
'

agent_scan="$(curl -fsS --max-time 5 "$GO_URL/agents/scan")"
require_json_path "$agent_scan" "directory"
require_json_path "$agent_scan" "files"
require_json_path "$agent_scan" "valid"
require_json_path "$agent_scan" "skipped"
require_json_path "$agent_scan" "errors"
require_json_path "$agent_scan" "profiles"
printf '%s' "$agent_scan" | "$PYTHON" -c '
import json
import sys

data = json.load(sys.stdin)
profiles = data.get("profiles")
errors = data.get("errors")
if not isinstance(profiles, list) or not isinstance(errors, list):
    print("expected Agent scan profiles/errors arrays", file=sys.stderr)
    sys.exit(1)
for profile in profiles:
    if not isinstance(profile, dict):
        print("expected Agent scan profile objects", file=sys.stderr)
        sys.exit(1)
    scope = profile.get("memory_scope")
    if not isinstance(scope, str) or not scope.startswith("agent:custom-"):
        print("unexpected Agent scan preview memory_scope: " + json.dumps(profile, separators=(",", ":")), file=sys.stderr)
        sys.exit(1)
text = json.dumps(data)
if "secret_access_key" in text or "access_key_id" in text or "api_key" in text or "bw_session" in text:
    print("Agent scan preview leaked secret-shaped field names", file=sys.stderr)
    sys.exit(1)
'

agent_preview_dir="$(mktemp -d)"
cleanup_paths+=("$agent_preview_dir")
cat > "$agent_preview_dir/lab-server-ops.agent.json" <<'JSON'
{
  "id": "lab-server-ops",
  "name": "Lab Server Ops",
  "kind": "ops",
  "capability": "ssh maintenance"
}
JSON
cli_agent_preview="$(
  cd go-core
  "$GO" run ./cmd/researchops-gateway --db "$agent_preview_dir/gateway.sqlite" agents preview "$agent_preview_dir"
)"
require_json_value "$cli_agent_preview" "files" "1"
require_json_value "$cli_agent_preview" "valid" "1"
require_json_value "$cli_agent_preview" "skipped" "0"
require_json_value "$cli_agent_preview" "profiles.0.id" "file-lab-server-ops"
require_json_value "$cli_agent_preview" "profiles.0.memory_scope" "agent:custom-file-lab-server-ops"
printf '%s' "$cli_agent_preview" | "$PYTHON" -c '
import json
import sys

data = json.load(sys.stdin)
text = json.dumps(data)
if "secret_access_key" in text or "access_key_id" in text or "api_key" in text or "bw_session" in text:
    print("CLI Agent scan preview leaked secret-shaped field names", file=sys.stderr)
    sys.exit(1)
'

llm_empty_file="$(mktemp)"
llm_empty_status="$(curl -sS --max-time 5 -o "$llm_empty_file" -w '%{http_code}' -X POST "$GO_URL/llm/chat" \
  -H 'Content-Type: application/json' \
  -d '{}')"
llm_empty="$(cat "$llm_empty_file")"
rm -f "$llm_empty_file"
if [ "$llm_empty_status" != "400" ]; then
  echo "expected empty LLM request HTTP 400, got $llm_empty_status: $llm_empty" >&2
  exit 1
fi
require_json_path "$llm_empty" "error"

if [ "$pending" = "0" ]; then
  drain="$(curl -fsS --max-time 5 -X POST "$GO_URL/queue/drain?limit=200")"
  require_json_path "$drain" "dispatched"
else
  echo "skip drain smoke: $pending pending jobs"
fi

frontend_status="$(curl -fsS --max-time 5 -o /dev/null -w '%{http_code}' "$FRONTEND_URL/")"
if [ "$frontend_status" != "200" ]; then
  echo "expected frontend HTTP 200, got $frontend_status" >&2
  exit 1
fi

"$PYTHON" scripts/frontend-source-smoke.py "$FRONTEND_URL" "$GO_URL"

if [ "$CHECK_LLM" = "1" ]; then
  llm="$(curl -fsS --max-time 20 -X POST "$GO_URL/llm/chat" \
    -H 'Content-Type: application/json' \
    -d '{"prompt":"Reply exactly: API_OK"}')"
  require_json_value "$llm" "message" "API_OK"
fi

echo "smoke ok"
