import React from "react";
import { renderToString } from "react-dom/server";
import { createServer } from "vite";
import {
  agentPanelEmptyScanProps,
  agentPanelWithPreviewProps,
  llmPanelLocalCodexProps,
  llmPanelRecalledMemoryProps,
  memoryPanelAgentScopesProps,
  memoryPanelForgetProps,
} from "./render-check-fixtures.mjs";

const server = await createServer({
  appType: "custom",
  logLevel: "silent",
  server: { middlewareMode: true },
});

const originalWindow = globalThis.window;

try {
  const { default: App } = await server.ssrLoadModule("/src/App.tsx");
  const { AgentPanel } = await server.ssrLoadModule("/src/components/dashboard/AgentPanel.tsx");
  const { LLMPanel, buildLLMConfigPayload } = await server.ssrLoadModule("/src/components/dashboard/LLMPanel.tsx");
  const { MemoryPanel } = await server.ssrLoadModule("/src/components/dashboard/MemoryPanel.tsx");
  const { TasksPanel } = await server.ssrLoadModule("/src/components/dashboard/TasksPanel.tsx");
  const { gatewayNetworkErrorMessage } = await server.ssrLoadModule("/src/api.ts");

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
    "Open S3 Config",
    "Open SSH Status",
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

  assertRendered(App, "http://127.0.0.1:5173/#agents:s3-config", [
    "Agent Registry",
    "S3 Backup Server Agent",
    "S3 Runtime Config",
    "Endpoint URL",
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
    "Local Config Status",
    "Provider",
    "OpenAI Responses",
    "Local Codex",
    "Base URL Host",
    "Base URL",
    "API Key",
    "Save Config",
    "Show API key",
    "LLM Chat",
    "Use Memory",
  ]);
  assertNotRendered(App, "http://127.0.0.1:5173/#llm", ["Local Check Command", "Memory Scope", "Agent Scope"]);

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

  assertRendered(App, "http://127.0.0.1:5173/#tasks", ["Tasks", "Action"]);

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
    "make telegram-menu-check",
    "make telegram-menu-sync",
    "make telegram-start",
    "make telegram-stop",
    "make local-restart PYTHON=.venv/bin/python",
    "make local-status PYTHON=.venv/bin/python",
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
    "make agents-preview",
    "make agents-scan",
    "/agents/scan",
    "agents preview",
    "/agents/archived",
  ]);

  assertRendered(App, "http://127.0.0.1:5173/?tab=commands", [
    "Agent Scan Command",
    "make agents-preview",
    "make agents-scan",
    "curl -sS http://127.0.0.1:18789/agents",
  ]);

  assertRendered(App, "http://127.0.0.1:5173/#backup", ["Core Gateway Agent"]);
  assertNotRendered(App, "http://127.0.0.1:5173/#backup", ["S3 Backup Evidence", "Enqueue Evidence Check"]);

  assertRenderedElement(
    React.createElement(AgentPanel, agentPanelWithPreviewProps()),
    "AgentPanel custom archive row",
    ["agent:custom-lab-server-ops", "Copy memory scope Lab Server Ops", "Edit Lab Server Ops", "Archive Lab Server Ops", "Restore Old Lab Server Ops", "Detected Profiles", "Preview Lab Server Ops", "agent:custom-file-preview-lab-server-ops", "Copy preview memory scope Preview Lab Server Ops", "lab-server-ops.agent.json"],
  );
  assertNotRenderedElement(
    React.createElement(AgentPanel, agentPanelEmptyScanProps()),
    "AgentPanel built-in archive row",
    ["Edit Core Gateway Agent", "Archive Core Gateway Agent"],
  );
  assertRenderedElement(
    React.createElement(AgentPanel, agentPanelEmptyScanProps()),
    "AgentPanel empty scan action",
    ["No profiles", "No profiles detected", "Open Commands"],
  );

  assertRenderedElement(
    React.createElement(LLMPanel, llmPanelRecalledMemoryProps()),
    "LLMPanel recalled memory",
    ["Use Memory", "Recalled Memory", "S3 Agent Ownership", "agent:s3-backup-server"],
  );

  assertRenderedElement(
    React.createElement(LLMPanel, llmPanelLocalCodexProps()),
    "LLMPanel local codex fields",
    ["Local Codex", "Codex CLI", "Codex Command", "Codex Workdir", "Configured locally"],
  );
  assertNotRenderedElement(
    React.createElement(LLMPanel, llmPanelLocalCodexProps()),
    "LLMPanel local codex remote fields",
    ["API Key", "Show API key", "Base URL", "Base URL Host"],
  );

  const localCodexPayload = buildLLMConfigPayload("local-codex", {
    baseURL: "https://remote.example/v1",
    model: "gpt-5.5",
    codexCommand: "codex",
    codexWorkdir: "..",
    apiKey: "typed-but-hidden",
  });
  assertText(JSON.stringify(localCodexPayload), "Local Codex payload", ["local-codex", "codex"]);
  assertNotText(JSON.stringify(localCodexPayload), "Local Codex payload remote fields", ["base_url", "api_key", "typed-but-hidden"]);

  assertRenderedElement(
    React.createElement(TasksPanel, {
      tasks: [{ id: "task-1", title: "Follow up", status: "waiting_confirm", created_at: "2026-05-21T00:00:00Z" }],
      title: "",
      due: "",
      onTitle: () => undefined,
      onDue: () => undefined,
      onAdd: () => undefined,
      onDelete: () => undefined,
      busy: false,
    }),
    "TasksPanel natural status",
    ["Waiting for confirmation", "Delete Follow up"],
  );

  assertRenderedElement(
    React.createElement(MemoryPanel, memoryPanelAgentScopesProps()),
    "MemoryPanel agent scopes",
    ["Agent Scope", "Global", "Memory Core Agent", "Lab Server Ops"],
  );

  assertRenderedElement(
    React.createElement(MemoryPanel, memoryPanelForgetProps()),
    "MemoryPanel forget memory",
    ["Stale S3 note", "agent:s3-backup-server", "memory-1", "Copy memory id Stale S3 note", "Forget"],
  );

  assertText(
    gatewayNetworkErrorMessage("/tasks/task-1", new TypeError("NetworkError when attempting to fetch resource")),
    "API network error guidance",
    ["Gateway request failed before the API responded", "http://127.0.0.1:18789/tasks/task-1", "NetworkError when attempting to fetch resource"],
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

function assertText(text, label, expectedMarkers) {
  for (const marker of expectedMarkers) {
    if (!text.includes(marker)) {
      throw new Error(`missing text marker '${marker}' for ${label}`);
    }
  }
}

function assertNotText(text, label, blockedMarkers) {
  for (const marker of blockedMarkers) {
    if (text.includes(marker)) {
      throw new Error(`unexpected text marker '${marker}' for ${label}`);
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
