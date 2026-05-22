#!/usr/bin/env python3
from html.parser import HTMLParser
from urllib.error import URLError
from urllib.parse import urljoin
from urllib.request import urlopen
import sys


class ScriptParser(HTMLParser):
    def __init__(self):
        super().__init__()
        self.scripts = []

    def handle_starttag(self, tag, attrs):
        if tag != "script":
            return
        src = dict(attrs).get("src")
        if src:
            self.scripts.append(src)


def fetch(url):
    with urlopen(url, timeout=5) as response:
        return response.read().decode("utf-8", errors="replace")


def fail(message):
    print(message, file=sys.stderr)
    raise SystemExit(1)


def frontend_sources(frontend_url):
    base = frontend_url.rstrip("/") + "/"
    urls = [
        urljoin(base, "src/api.ts"),
        urljoin(base, "src/App.tsx"),
        urljoin(base, "src/hooks/useGatewayDashboard.ts"),
        urljoin(base, "src/components/dashboard/AgentPanel.tsx"),
        urljoin(base, "src/components/dashboard/AgentFileScanCard.tsx"),
        urljoin(base, "src/components/dashboard/AgentProfileCards.tsx"),
        urljoin(base, "src/components/dashboard/DashboardPrimitives.tsx"),
        urljoin(base, "src/components/dashboard/MemoryScopeControls.tsx"),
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
        parser = ScriptParser()
        parser.feed(fetch(base))
        urls.extend(urljoin(base, src) for src in parser.scripts)
    except URLError:
        pass
    for url in urls:
        try:
            yield url, fetch(url)
        except Exception:
            continue


def check_frontend_markers(frontend_url):
    found = {
        "telegram_tab": False,
        "overview_duplicate": False,
        "llm_panel": False,
        "llm_save_api": False,
        "telegram_panel": False,
        "telegram_save_api": False,
        "command_panel": False,
        "core_gateway_overview": False,
        "agent_tab": False,
        "agent_api": False,
        "agent_panel": False,
        "agent_profile_create": False,
        "agent_profile_api": False,
        "agent_profile_update": False,
        "agent_profile_archive": False,
        "agent_profile_restore": False,
        "memory_panel": False,
        "memory_scope_controls": False,
        "memory_api": False,
        "memory_command": False,
        "s3_agent_config": False,
        "bitwarden_agent_config": False,
        "dashboard_primitives": False,
        "s3_backup_page_route": False,
        "queue_cancel": False,
    }

    for url, content in frontend_sources(frontend_url):
        if "Telegram" in content and ("TelegramPanel" in content or "telegram" in content):
            found["telegram_tab"] = True
        if url.endswith("OverviewPanel.tsx") and "TelegramSettingsCard" in content:
            found["overview_duplicate"] = True
        if url.endswith("OverviewPanel.tsx") and "Core Gateway Agent" in content:
            found["core_gateway_overview"] = True
        if all(marker in content for marker in ["LLM Settings", "LLM Runtime Config", "Base URL", "API Key", "OpenAI Responses", "Local Codex", "Codex Command", "LLM Chat", "DashboardConfigSection", "DashboardSettingsCard"]):
            found["llm_panel"] = True
        if ("api.saveLLMConfig" in content and "api.llmConfig" in content) or ("saveLLMConfig" in content and "/agent/config/llm" in content):
            found["llm_save_api"] = True
        if all(marker in content for marker in ["Telegram Bot Settings", "Telegram Runtime Config", "Bot Token", "Allowed Chat ID", "DashboardConfigSection", "DashboardSettingsCard"]):
            found["telegram_panel"] = True
        if "api.saveTelegramConfig" in content or ("saveTelegramConfig" in content and "/agent/config/telegram" in content):
            found["telegram_save_api"] = True
        if all(marker in content for marker in ["LLM Local Check Command", "make llm-check", "Telegram Local Check Command", "make telegram-check", "make telegram-menu-check", "S3 Local Check Command", "make s3-check", "Bitwarden Local Check Command", "make bitwarden-check", "Agent Scan Command", "Agent Profile Template Command", "lab-server-ops.local.json", "make agents-preview", "make agents-scan", "Memory Command", "memory search", "DELETE", "agent:s3-backup-server"]):
            found["command_panel"] = True
        if "Memory Command" in content and "/memory/search" in content and "/memory/<memory-id>" in content and "memory add --scope" in content and "memory search --scope" in content and "memory forget <memory-id>" in content:
            found["memory_command"] = True
        if "Agents" in content and "AgentPanel" in content:
            found["agent_tab"] = True
        if "api.agents" in content and "api.scanAgents" in content and "setAgents" in content:
            found["agent_api"] = True
        if all(marker in content for marker in ["Agent Registry", "Scan Agents", "S3 Backup Server Agent", "Bitwarden SSH Ops Agent", "Open Memory", "Open LLM", "Open Telegram", "Open Commands", "memoryScope"]):
            found["agent_panel"] = True
        if "Agent File Scan" in content and "Detected Profiles" in content and "Copy preview memory scope" in content and "No profiles detected" in content and "memory_scope" in content:
            found["agent_panel"] = True
        if "Create Agent Profile" in content and "Add Agent" in content:
            found["agent_profile_create"] = True
        if "api.createAgent" in content or ("onCreateAgent" in content and "Create Agent Profile" in content):
            found["agent_profile_api"] = True
        if "api.updateAgent" in content or ("onUpdateAgent" in content and "Edit " in content):
            found["agent_profile_update"] = True
        if "api.archiveAgent" in content or ("onArchiveAgent" in content and "Archive" in content):
            found["agent_profile_archive"] = True
        if ("api.archivedAgentProfiles" in content and "api.restoreAgent" in content) or ("Archived Agent Profiles" in content and "onRestoreAgent" in content and "Restore" in content):
            found["agent_profile_restore"] = True
        if all(marker in content for marker in ["S3 Backup Server Agent", "Endpoint URL", "Secret Access Key", "S3 Runtime Config", "DashboardConfigSection", "DashboardSettingsCard"]):
            found["s3_agent_config"] = True
        if "Bitwarden SSH Ops Agent" in content and "SSH Agent Socket" in content and "DashboardSettingsCard" in content:
            found["bitwarden_agent_config"] = True
        if all(marker in content for marker in ["DashboardTextField", "DashboardStatusRow", "DashboardStatusGrid", "DashboardSecretField", "DashboardInlineStateText", "DashboardCopyValue", "DashboardConfigSection", "DashboardSettingsCard", "Save Config"]):
            found["dashboard_primitives"] = True
        if "Memory Core" in content and "Memory Search" in content and "Remember" in content and "Forget" in content and "onForgetMemory" in content and "Copy memory id" in content and "AgentMemoryScopeButtons" in content:
            found["memory_panel"] = True
        if "agentMemoryScopeOptions" in content and "memory_scope" in content and "agent:" in content:
            found["memory_scope_controls"] = True
        if "api.memories" in content and "api.createMemory" in content and "api.searchMemories" in content and "api.forgetMemory" in content:
            found["memory_api"] = True
        if "BackupPanel" in content or "S3 Backup Evidence" in content or "Enqueue Evidence Check" in content:
            found["s3_backup_page_route"] = True
        if "XCircle" in content and "onCancel" in content and "canceled" in content:
            found["queue_cancel"] = True

    required = {
        "telegram_tab": "frontend Telegram tab marker not found",
        "core_gateway_overview": "frontend Overview core gateway agent marker not found",
        "llm_panel": "frontend LLM settings save marker not found",
        "llm_save_api": "frontend LLM config save API marker not found",
        "telegram_panel": "frontend Telegram settings save marker not found",
        "telegram_save_api": "frontend Telegram config save API marker not found",
        "command_panel": "frontend Command local check marker not found",
        "agent_tab": "frontend Agents tab marker not found",
        "agent_api": "frontend Agents API wiring marker not found",
        "agent_panel": "frontend Agent registry marker not found",
        "agent_profile_create": "frontend custom Agent profile create marker not found",
        "agent_profile_api": "frontend custom Agent profile API marker not found",
        "agent_profile_update": "frontend custom Agent profile update marker not found",
        "agent_profile_archive": "frontend custom Agent profile archive marker not found",
        "agent_profile_restore": "frontend custom Agent profile restore marker not found",
        "memory_panel": "frontend Memory panel marker not found",
        "memory_scope_controls": "frontend Memory scope control marker not found",
        "memory_api": "frontend Memory API marker not found",
        "memory_command": "frontend Memory command marker not found",
        "s3_agent_config": "frontend S3 backup server agent config marker not found",
        "bitwarden_agent_config": "frontend Bitwarden SSH ops agent config marker not found",
        "dashboard_primitives": "frontend dashboard primitive marker not found",
        "queue_cancel": "frontend queue cancel marker not found",
    }
    for key, message in required.items():
        if not found[key]:
            fail(message)
    if found["overview_duplicate"]:
        fail("frontend Overview still renders Telegram settings")
    if found["s3_backup_page_route"]:
        fail("frontend S3 Backup page marker should be absent")


def check_api_base(frontend_url, expected_api_url):
    base = frontend_url.rstrip("/") + "/"
    content = fetch(urljoin(base, "src/api.ts"))
    if expected_api_url.rstrip("/") not in content:
        fail(f"frontend API base marker not found: expected {expected_api_url.rstrip('/')}")


if __name__ == "__main__":
    if len(sys.argv) != 3:
        fail("usage: frontend-source-smoke.py FRONTEND_URL GO_URL")
    check_frontend_markers(sys.argv[1])
    check_api_base(sys.argv[1], sys.argv[2])
