import React from "react";
import { renderToString } from "react-dom/server";
import { createServer } from "vite";

const server = await createServer({
  appType: "custom",
  logLevel: "silent",
  server: { middlewareMode: true },
});

const originalWindow = globalThis.window;

try {
  const { default: App } = await server.ssrLoadModule("/src/App.tsx");
  const { AgentPanel } = await server.ssrLoadModule("/src/components/dashboard/AgentPanel.tsx");
  const { LLMPanel } = await server.ssrLoadModule("/src/components/dashboard/LLMPanel.tsx");
  const { MemoryPanel } = await server.ssrLoadModule("/src/components/dashboard/MemoryPanel.tsx");

  assertRendered(App, "http://127.0.0.1:5173/", [
    "ResearchOps Gateway",
    "Agents",
    "Core Gateway Agent",
  ]);
  assertNotRendered(App, "http://127.0.0.1:5173/", ["Telegram Bot Settings", "S3 Backup Evidence"]);

  assertRendered(App, "http://127.0.0.1:5173/#agents", [
    "Agent Registry",
    "Scan Agents",
    "Memory Core Agent",
    "Agent File Scan",
    "Valid Files",
    "Scan Errors",
    "Archived Agent Profiles",
    "Create Agent Profile",
    "Add Agent",
    "S3 Backup Server Agent",
    "Bitwarden SSH Ops Agent",
    "Memory Scope",
    "agent:memory-core",
    "Open Memory",
    "Open LLM",
    "Open Telegram",
    "Open Commands",
    "Endpoint URL",
    "Save Config",
    "S3 Runtime Config",
    "Show secret access key",
    "SSH Agent Socket",
  ]);
  assertNotRendered(App, "http://127.0.0.1:5173/#agents", [
    "Core Gateway Agent",
    "LLM Settings",
    "Telegram Bot Settings",
    "LLM Local Check Command",
    "Telegram Local Check Command",
    "make s3-check",
    "make bitwarden-check",
  ]);

  assertRendered(App, "http://127.0.0.1:5173/?tab=agents", [
    "Agent Registry",
    "Scan Agents",
    "Memory Core Agent",
    "Open Memory",
    "S3 Backup Server Agent",
    "Save Config",
  ]);

  assertRendered(App, "http://127.0.0.1:5173/#memory", [
    "Memory Core",
    "Memory Search",
    "Remember",
    "Content",
    "Agent Scope",
    "Global",
      "Scope Filter",
      "Kind Filter",
      "Tags",
    ]);

  assertRendered(App, "http://127.0.0.1:5173/?tab=memory", [
    "Memory Core",
    "Memory Search",
    "Agent Scope",
  ]);

  assertRendered(App, "http://127.0.0.1:5173/#llm", [
    "LLM Settings",
    "LLM Runtime Config",
    "Runtime Ready",
    "Base URL Host",
    "Base URL",
    "API Key",
    "Save Config",
    "Show API key",
    "LLM Chat",
    "Use Memory",
    "Memory Scope",
    "All Memory",
  ]);
  assertNotRendered(App, "http://127.0.0.1:5173/#llm", ["Local Check Command"]);

  assertRendered(App, "http://127.0.0.1:5173/?tab=llm", [
    "LLM Settings",
    "LLM Chat",
  ]);

  assertRendered(App, "http://127.0.0.1:5173/#queue", [
    "Queue",
    "Enqueue",
    "Drain",
    "Action",
  ]);

  assertRendered(App, "http://127.0.0.1:5173/#telegram", [
    "Telegram Bot Settings",
    "Telegram Runtime Config",
    "Bot Token",
    "Allowed Chat ID",
    "Save Config",
    "Show bot token",
  ]);
  assertNotRendered(App, "http://127.0.0.1:5173/#telegram", ["Local Check Command", "make telegram-check"]);

  assertRendered(App, "http://127.0.0.1:5173/?tab=telegram", [
    "Telegram Bot Settings",
    "Allowed Chat ID",
  ]);
  assertNotRendered(App, "http://127.0.0.1:5173/?tab=telegram", ["Local Check Command"]);

  assertRendered(App, "http://127.0.0.1:5173/#commands", [
    "LLM Local Check Command",
    "make llm-check",
    "Telegram Local Check Command",
    "make telegram-check",
    "make telegram-bot",
    "S3 Local Check Command",
    "make s3-check",
    "Bitwarden Local Check Command",
    "make bitwarden-check",
    "Acceptance Command",
    "Memory Command",
    "/memory/search",
    "agent:s3-backup-server",
    "memory add --scope agent:s3-backup-server",
    "memory search --scope agent:s3-backup-server --kind decision",
    "DELETE http://127.0.0.1:18789/memory/&lt;memory-id&gt;",
    "memory forget &lt;memory-id&gt;",
    "Agent Scan Command",
    "Agent Profile Template Command",
    "lab-server-ops.local.json",
    "/agents/scan",
    "agents preview",
    "/agents/archived",
  ]);

  assertRendered(App, "http://127.0.0.1:5173/?tab=commands", [
    "Agent Scan Command",
    "agents preview",
    "curl -sS http://127.0.0.1:18789/agents",
  ]);

  assertRendered(App, "http://127.0.0.1:5173/#backup", ["Core Gateway Agent"]);
  assertNotRendered(App, "http://127.0.0.1:5173/#backup", ["S3 Backup Evidence", "Enqueue Evidence Check"]);

  assertRenderedElement(
    React.createElement(AgentPanel, {
      status: null,
      agents: [
        {
          id: "core-gateway",
          name: "Core Gateway Agent",
          kind: "core",
          capability: "tasks / queue / audit",
          status: "Active",
          tone: "ok",
          ready: true,
          configured: true,
          available: true,
          planned: false,
          memory_scope: "agent:memory-core",
        },
        {
          id: "custom-lab-server-ops",
          name: "Lab Server Ops",
          kind: "ops",
          capability: "ssh maintenance",
          status: "Profiled",
          tone: "info",
          ready: false,
          configured: true,
          available: false,
          planned: true,
          custom: true,
          memory_scope: "agent:custom-lab-server-ops",
        },
      ],
      archivedProfiles: [
        {
          id: "archived-lab-server-ops",
          name: "Old Lab Server Ops",
          kind: "ops",
          capability: "old ssh maintenance",
          status: "Archived",
          tone: "info",
          enabled: false,
          created_at: "2026-05-20T00:00:00Z",
          updated_at: "2026-05-20T00:00:00Z",
        },
      ],
      scanPreview: {
        directory: "../agents",
        files: 1,
        valid: 1,
        skipped: 0,
        errors: [],
        profiles: [
          {
            id: "file-preview-lab-server-ops",
            name: "Preview Lab Server Ops",
            kind: "ops",
            capability: "ssh maintenance",
            file: "../agents/lab-server-ops.agent.json",
            memory_scope: "agent:custom-file-preview-lab-server-ops",
          },
        ],
      },
      s3Config: null,
      busy: false,
      onSaveS3Config: async () => ({}),
      onScanAgents: async () => ({ directory: "../agents", files: 1, valid: 1, imported: 0, updated: 0, skipped: 0, errors: [], agent_profiles: [] }),
      onCreateAgent: async () => undefined,
      onUpdateAgent: async () => undefined,
      onArchiveAgent: async () => undefined,
      onRestoreAgent: async () => undefined,
    }),
    "AgentPanel custom archive row",
    ["agent:custom-lab-server-ops", "Copy memory scope Lab Server Ops", "Edit Lab Server Ops", "Archive Lab Server Ops", "Restore Old Lab Server Ops", "Detected Profiles", "Preview Lab Server Ops", "agent:custom-file-preview-lab-server-ops", "Copy preview memory scope Preview Lab Server Ops", "lab-server-ops.agent.json"],
  );
  assertNotRenderedElement(
    React.createElement(AgentPanel, {
      status: null,
      agents: [
        {
          id: "core-gateway",
          name: "Core Gateway Agent",
          kind: "core",
          capability: "tasks / queue / audit",
          status: "Active",
          tone: "ok",
          ready: true,
          configured: true,
          available: true,
          planned: false,
        },
      ],
      archivedProfiles: [],
      scanPreview: { directory: "../agents", files: 0, valid: 0, skipped: 0, errors: [], profiles: [] },
      s3Config: null,
      busy: false,
      onSaveS3Config: async () => ({}),
      onScanAgents: async () => ({ directory: "../agents", files: 0, valid: 0, imported: 0, updated: 0, skipped: 0, errors: [], agent_profiles: [] }),
      onCreateAgent: async () => undefined,
      onUpdateAgent: async () => undefined,
      onArchiveAgent: async () => undefined,
      onRestoreAgent: async () => undefined,
    }),
    "AgentPanel built-in archive row",
    ["Edit Core Gateway Agent", "Archive Core Gateway Agent"],
  );
  assertRenderedElement(
    React.createElement(AgentPanel, {
      status: null,
      agents: [
        {
          id: "core-gateway",
          name: "Core Gateway Agent",
          kind: "core",
          capability: "tasks / queue / audit",
          status: "Active",
          tone: "ok",
          ready: true,
          configured: true,
          available: true,
          planned: false,
        },
      ],
      archivedProfiles: [],
      scanPreview: { directory: "../agents", files: 0, valid: 0, skipped: 0, errors: [], profiles: [] },
      s3Config: null,
      busy: false,
      onSaveS3Config: async () => ({}),
      onScanAgents: async () => ({ directory: "../agents", files: 0, valid: 0, imported: 0, updated: 0, skipped: 0, errors: [], agent_profiles: [] }),
      onCreateAgent: async () => undefined,
      onUpdateAgent: async () => undefined,
      onArchiveAgent: async () => undefined,
      onRestoreAgent: async () => undefined,
    }),
    "AgentPanel empty scan action",
    ["No profiles", "No profiles detected", "Open Commands"],
  );

  assertRenderedElement(
    React.createElement(LLMPanel, {
      agents: [
        {
          id: "s3-backup-server",
          name: "S3 Backup Server Agent",
          kind: "backup",
          capability: "s3-backup-check",
          status: "Needs config",
          tone: "warn",
          ready: false,
          configured: false,
          available: true,
          planned: false,
        },
      ],
      prompt: "summarize s3 backup",
      reply: "ok",
      recalledMemories: [
        {
          id: "memory-1",
          scope: "agent:s3-backup-server",
          kind: "decision",
          title: "S3 Agent Ownership",
          content: "S3 backup server settings belong under the Agent page.",
          tags: ["s3"],
          source: "test",
          created_at: "2026-05-20T00:00:00Z",
          updated_at: "2026-05-20T00:00:00Z",
        },
      ],
      includeMemory: true,
      memoryScope: "agent:s3-backup-server",
      onIncludeMemory: () => undefined,
      onMemoryScope: () => undefined,
      onPrompt: () => undefined,
      onSend: () => undefined,
      status: null,
      llmConfig: null,
      onSaveConfig: async () => ({ config: { base_url: "", model: "" }, llm: { base_url_configured: false, base_url_host: "", api_key_configured: false, model_configured: false, model: "", ready: false }, env_file_configured: false, env_file_updated: false }),
      busy: false,
    }),
    "LLMPanel recalled memory",
    ["Use Memory", "Memory Scope", "S3 Backup Server Agent", "Recalled Memory", "S3 Agent Ownership", "agent:s3-backup-server"],
  );

  assertRenderedElement(
    React.createElement(MemoryPanel, {
      status: null,
      agents: [
        {
          id: "memory-core",
          name: "Memory Core Agent",
          kind: "memory",
          capability: "memory_search / memory_get",
          status: "Ready",
          tone: "ok",
          ready: true,
          configured: true,
          available: true,
          planned: false,
        },
        {
          id: "custom-lab-server-ops",
          name: "Lab Server Ops",
          kind: "ops",
          capability: "ssh maintenance",
          status: "Profiled",
          tone: "info",
          ready: false,
          configured: true,
          available: false,
          planned: true,
          custom: true,
        },
      ],
      memories: [],
      busy: false,
      onCreateMemory: async () => undefined,
      onSearchMemories: async () => undefined,
      onForgetMemory: async () => undefined,
    }),
    "MemoryPanel agent scopes",
    ["Agent Scope", "Global", "Memory Core Agent", "Lab Server Ops"],
  );

  assertRenderedElement(
    React.createElement(MemoryPanel, {
      status: null,
      agents: [],
      memories: [
        {
          id: "memory-1",
          scope: "agent:s3-backup-server",
          kind: "decision",
          title: "Stale S3 note",
          content: "Old endpoint preference.",
          tags: ["s3"],
          source: "test",
          created_at: "2026-05-20T00:00:00Z",
          updated_at: "2026-05-20T00:00:00Z",
        },
      ],
      busy: false,
      onCreateMemory: async () => undefined,
      onSearchMemories: async () => undefined,
      onForgetMemory: async () => undefined,
    }),
    "MemoryPanel forget memory",
    ["Stale S3 note", "agent:s3-backup-server", "memory-1", "Copy memory id Stale S3 note", "Forget"],
  );

  console.log("frontend render check ok");
} finally {
  restoreWindow();
  await server.close();
}

function assertRendered(App, url, expectedMarkers) {
  setWindowURL(url);
  const html = renderToString(React.createElement(App));

  for (const marker of expectedMarkers) {
    if (!html.includes(marker)) {
      throw new Error(`missing rendered marker '${marker}' for ${url}`);
    }
  }
}

function assertRenderedElement(element, label, expectedMarkers) {
  const html = renderToString(element);

  for (const marker of expectedMarkers) {
    if (!html.includes(marker)) {
      throw new Error(`missing rendered marker '${marker}' for ${label}`);
    }
  }
}

function assertNotRendered(App, url, blockedMarkers) {
  setWindowURL(url);
  const html = renderToString(React.createElement(App));

  for (const marker of blockedMarkers) {
    if (html.includes(marker)) {
      throw new Error(`unexpected rendered marker '${marker}' for ${url}`);
    }
  }
}

function assertNotRenderedElement(element, label, blockedMarkers) {
  const html = renderToString(element);

  for (const marker of blockedMarkers) {
    if (html.includes(marker)) {
      throw new Error(`unexpected rendered marker '${marker}' for ${label}`);
    }
  }
}

function setWindowURL(value) {
  const url = new URL(value);
  globalThis.window = {
    location: {
      href: url.href,
      search: url.search,
      hash: url.hash,
    },
    history: {
      replaceState() {},
    },
  };
}

function restoreWindow() {
  if (originalWindow === undefined) {
    delete globalThis.window;
    return;
  }
  globalThis.window = originalWindow;
}
