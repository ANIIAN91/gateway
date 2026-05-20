#!/usr/bin/env bash
set -euo pipefail

GO_URL="${GO_URL:-http://127.0.0.1:18789}"
PYTHON_EXECUTOR_URL="${PYTHON_EXECUTOR_URL:-http://127.0.0.1:8000}"
FRONTEND_URL="${FRONTEND_URL:-http://127.0.0.1:5173}"
CHECK_LLM="${CHECK_LLM:-0}"
PYTHON="${PYTHON:-python}"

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
require_json_path "$status" "llm.base_url_host"
require_json_path "$status" "llm.api_key_configured"
require_json_path "$status" "llm.model"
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
if llm.get("config_route") != "/agent/config/llm":
    print("unexpected LLM agent descriptor: " + json.dumps(llm, separators=(",", ":")), file=sys.stderr)
    sys.exit(1)
if telegram.get("config_route") != "/agent/config/telegram":
    print("unexpected Telegram agent descriptor: " + json.dumps(telegram, separators=(",", ":")), file=sys.stderr)
    sys.exit(1)
if s3.get("config_route") != "/agent/config/s3" or s3.get("job_type") != "s3-backup-check":
    print("unexpected S3 agent descriptor: " + json.dumps(s3, separators=(",", ":")), file=sys.stderr)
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
text = json.dumps(data)
if "secret_access_key" in text or "access_key_id" in text or "api_key" in text or "bw_session" in text:
    print("Agent scan preview leaked secret-shaped field names", file=sys.stderr)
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

"$PYTHON" - "$FRONTEND_URL" "$GO_URL" <<'PY'
from html.parser import HTMLParser
from urllib.error import URLError
from urllib.parse import urljoin
from urllib.request import urlopen
import sys

base = sys.argv[1].rstrip("/") + "/"


class ScriptParser(HTMLParser):
    def __init__(self):
        super().__init__()
        self.scripts = []

    def handle_starttag(self, tag, attrs):
        if tag != "script":
            return
        values = dict(attrs)
        src = values.get("src")
        if src:
            self.scripts.append(src)


def fetch(url):
    with urlopen(url, timeout=5) as response:
        return response.read().decode("utf-8", errors="replace")


urls = [
    urljoin(base, "src/api.ts"),
    urljoin(base, "src/App.tsx"),
    urljoin(base, "src/hooks/useGatewayDashboard.ts"),
    urljoin(base, "src/components/dashboard/AgentPanel.tsx"),
    urljoin(base, "src/components/dashboard/AgentFileScanCard.tsx"),
    urljoin(base, "src/components/dashboard/AgentProfileCards.tsx"),
    urljoin(base, "src/components/dashboard/MemoryPanel.tsx"),
    urljoin(base, "src/components/dashboard/OverviewPanel.tsx"),
    urljoin(base, "src/components/dashboard/CommandPanel.tsx"),
    urljoin(base, "src/components/dashboard/S3AgentSettingsCard.tsx"),
    urljoin(base, "src/components/dashboard/QueuePanel.tsx"),
    urljoin(base, "src/components/dashboard/LLMPanel.tsx"),
    urljoin(base, "src/components/dashboard/TelegramPanel.tsx"),
    urljoin(base, "src/components/dashboard/OpsPanel.tsx"),
]
try:
    html = fetch(base)
    parser = ScriptParser()
    parser.feed(html)
    urls.extend(urljoin(base, src) for src in parser.scripts)
except URLError:
    pass

found_tab = False
found_overview_duplicate = False
found_llm_panel = False
found_llm_save_api = False
found_panel = False
found_telegram_save_api = False
found_command_panel = False
found_core_gateway_overview = False
found_agent_tab = False
found_agent_api = False
found_agent_panel = False
found_agent_profile_create = False
found_agent_profile_api = False
found_agent_profile_update = False
found_agent_profile_archive = False
found_agent_profile_restore = False
found_memory_panel = False
found_memory_api = False
found_memory_command = False
found_s3_agent_config = False
found_bitwarden_agent_config = False
found_s3_backup_page_route = False
found_queue_cancel = False

for url in urls:
    try:
        content = fetch(url)
    except Exception:
        continue
    if "Telegram" in content and ("TelegramPanel" in content or "telegram" in content):
        found_tab = True
    if url.endswith("OverviewPanel.tsx") and "TelegramSettingsCard" in content:
        found_overview_duplicate = True
    if url.endswith("OverviewPanel.tsx") and "Core Gateway Agent" in content:
        found_core_gateway_overview = True
    if "LLM Settings" in content and "LLM Runtime Config" in content and "Base URL" in content and "API Key" in content and "Save Config" in content and "LLM Chat" in content:
        found_llm_panel = True
    if ("api.saveLLMConfig" in content and "api.llmConfig" in content) or ("saveLLMConfig" in content and "/agent/config/llm" in content):
        found_llm_save_api = True
    if "Telegram Bot Settings" in content and "Telegram Runtime Config" in content and "Bot Token" in content and "Allowed Chat ID" in content and "Save Config" in content:
        found_panel = True
    if ("api.saveTelegramConfig" in content) or ("saveTelegramConfig" in content and "/agent/config/telegram" in content):
        found_telegram_save_api = True
    if "LLM Local Check Command" in content and "make llm-check" in content and "Telegram Local Check Command" in content and "make telegram-check" in content and "S3 Local Check Command" in content and "make s3-check" in content and "Bitwarden Local Check Command" in content and "make bitwarden-check" in content and "Agent Scan Command" in content and "agents preview" in content and "Memory Command" in content and "memory search" in content:
        found_command_panel = True
    if "Memory Command" in content and "/memory/search" in content:
        found_memory_command = True
    if "Agents" in content and "AgentPanel" in content:
        found_agent_tab = True
    if "api.agents" in content and "api.scanAgents" in content and "setAgents" in content:
        found_agent_api = True
    if "Agent Registry" in content and "Scan Agents" in content and "S3 Backup Server Agent" in content and "Bitwarden SSH Ops Agent" in content:
        found_agent_panel = True
    if "Create Agent Profile" in content and "Add Agent" in content:
        found_agent_profile_create = True
    if ("api.createAgent" in content) or ("onCreateAgent" in content and "Create Agent Profile" in content):
        found_agent_profile_api = True
    if ("api.updateAgent" in content) or ("onUpdateAgent" in content and "Edit " in content):
        found_agent_profile_update = True
    if ("api.archiveAgent" in content) or ("onArchiveAgent" in content and "Archive" in content):
        found_agent_profile_archive = True
    if ("api.archivedAgentProfiles" in content and "api.restoreAgent" in content) or ("Archived Agent Profiles" in content and "onRestoreAgent" in content and "Restore" in content):
        found_agent_profile_restore = True
    if "S3 Backup Server Agent" in content and "Endpoint URL" in content and "Secret Access Key" in content and "Save Config" in content and "S3 Runtime Config" in content:
        found_s3_agent_config = True
    if "Bitwarden SSH Ops Agent" in content and "SSH Agent Socket" in content:
        found_bitwarden_agent_config = True
    if "Memory Core" in content and "Memory Search" in content and "Remember" in content:
        found_memory_panel = True
    if "api.memories" in content and "api.createMemory" in content and "api.searchMemories" in content:
        found_memory_api = True
    if "BackupPanel" in content or "S3 Backup Evidence" in content or "Enqueue Evidence Check" in content:
        found_s3_backup_page_route = True
    if "XCircle" in content and "onCancel" in content and "canceled" in content:
        found_queue_cancel = True

if not found_tab:
    print("frontend Telegram tab marker not found", file=sys.stderr)
    raise SystemExit(1)
if found_overview_duplicate:
    print("frontend Overview still renders Telegram settings", file=sys.stderr)
    raise SystemExit(1)
if not found_core_gateway_overview:
    print("frontend Overview core gateway agent marker not found", file=sys.stderr)
    raise SystemExit(1)
if not found_llm_panel:
    print("frontend LLM settings save marker not found", file=sys.stderr)
    raise SystemExit(1)
if not found_llm_save_api:
    print("frontend LLM config save API marker not found", file=sys.stderr)
    raise SystemExit(1)
if not found_panel:
    print("frontend Telegram settings save marker not found", file=sys.stderr)
    raise SystemExit(1)
if not found_telegram_save_api:
    print("frontend Telegram config save API marker not found", file=sys.stderr)
    raise SystemExit(1)
if not found_command_panel:
    print("frontend Command local check marker not found", file=sys.stderr)
    raise SystemExit(1)
if not found_agent_tab:
    print("frontend Agents tab marker not found", file=sys.stderr)
    raise SystemExit(1)
if not found_agent_api:
    print("frontend Agents API wiring marker not found", file=sys.stderr)
    raise SystemExit(1)
if not found_agent_panel:
    print("frontend Agent registry marker not found", file=sys.stderr)
    raise SystemExit(1)
if not found_agent_profile_create:
    print("frontend custom Agent profile create marker not found", file=sys.stderr)
    raise SystemExit(1)
if not found_agent_profile_api:
    print("frontend custom Agent profile API marker not found", file=sys.stderr)
    raise SystemExit(1)
if not found_agent_profile_update:
    print("frontend custom Agent profile update marker not found", file=sys.stderr)
    raise SystemExit(1)
if not found_agent_profile_archive:
    print("frontend custom Agent profile archive marker not found", file=sys.stderr)
    raise SystemExit(1)
if not found_agent_profile_restore:
    print("frontend custom Agent profile restore marker not found", file=sys.stderr)
    raise SystemExit(1)
if not found_memory_panel:
    print("frontend Memory panel marker not found", file=sys.stderr)
    raise SystemExit(1)
if not found_memory_api:
    print("frontend Memory API marker not found", file=sys.stderr)
    raise SystemExit(1)
if not found_memory_command:
    print("frontend Memory command marker not found", file=sys.stderr)
    raise SystemExit(1)
if not found_s3_agent_config:
    print("frontend S3 backup server agent config marker not found", file=sys.stderr)
    raise SystemExit(1)
if not found_bitwarden_agent_config:
    print("frontend Bitwarden SSH ops agent config marker not found", file=sys.stderr)
    raise SystemExit(1)
if found_s3_backup_page_route:
    print("frontend S3 Backup page marker should be absent", file=sys.stderr)
    raise SystemExit(1)
if not found_queue_cancel:
    print("frontend queue cancel marker not found", file=sys.stderr)
    raise SystemExit(1)
PY

"$PYTHON" - "$FRONTEND_URL" "$GO_URL" <<'PY'
from urllib.parse import urljoin
from urllib.request import urlopen
import sys

base = sys.argv[1].rstrip("/") + "/"
expected_api_url = sys.argv[2].rstrip("/")

with urlopen(urljoin(base, "src/api.ts"), timeout=5) as response:
    content = response.read().decode("utf-8", errors="replace")

if expected_api_url not in content:
    print(f"frontend API base marker not found: expected {expected_api_url}", file=sys.stderr)
    raise SystemExit(1)
PY

if [ "$CHECK_LLM" = "1" ]; then
  llm="$(curl -fsS --max-time 20 -X POST "$GO_URL/llm/chat" \
    -H 'Content-Type: application/json' \
    -d '{"prompt":"Reply exactly: API_OK"}')"
  require_json_value "$llm" "message" "API_OK"
fi

echo "smoke ok"
