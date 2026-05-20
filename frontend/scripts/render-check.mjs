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

  assertRendered(App, "http://127.0.0.1:5173/", [
    "ResearchOps Gateway",
    "Agents",
  ]);
  assertNotRendered(App, "http://127.0.0.1:5173/", ["Telegram Bot Settings"]);

  assertRendered(App, "http://127.0.0.1:5173/#agents", [
      "Agent Registry",
      "Archived Agent Profiles",
      "Create Agent Profile",
    "Add Agent",
    "Core Gateway Agent",
    "S3 Backup Server Agent",
    "Bitwarden SSH Ops Agent",
    "LLM Settings",
    "LLM Runtime Config",
    "Base URL",
    "API Key",
    "Telegram Bot Settings",
    "Telegram Runtime Config",
    "Allowed Chat ID",
    "Endpoint URL",
    "Save Config",
    "S3 Runtime Config",
    "make s3-check",
    "Bitwarden SSH Ops Agent",
    "SSH Agent Socket",
    "make bitwarden-check",
  ]);

  assertRendered(App, "http://127.0.0.1:5173/?tab=agents", [
    "Agent Registry",
    "S3 Backup Server Agent",
    "Save Config",
  ]);

  assertRendered(App, "http://127.0.0.1:5173/#queue", [
    "Queue",
    "Enqueue",
    "Drain",
    "Action",
  ]);

  assertRendered(App, "http://127.0.0.1:5173/#telegram", [
    "Telegram Runtime",
    "Bot Token",
    "Chat Filter",
  ]);
  assertNotRendered(App, "http://127.0.0.1:5173/#telegram", ["Telegram Bot Settings"]);

  assertRendered(App, "http://127.0.0.1:5173/?tab=telegram", [
    "Telegram Runtime",
    "Chat Filter",
  ]);
  assertNotRendered(App, "http://127.0.0.1:5173/?tab=telegram", ["Telegram Bot Settings"]);

  assertRendered(App, "http://127.0.0.1:5173/#backup", [
    "S3 Backup Evidence",
    "Needs agent config",
    "S3 Evidence Check Job",
    "Enqueue Evidence Check",
    "s3-backup-check",
  ]);

  assertRendered(App, "http://127.0.0.1:5173/?tab=backup", [
    "S3 Backup Evidence",
    "Object Key",
  ]);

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
      llmConfig: null,
      s3Config: null,
      busy: false,
      onSaveLLMConfig: async () => ({}),
      onSaveTelegramConfig: async () => ({}),
      onSaveS3Config: async () => ({}),
      onCreateAgent: async () => undefined,
      onUpdateAgent: async () => undefined,
      onArchiveAgent: async () => undefined,
      onRestoreAgent: async () => undefined,
    }),
    "AgentPanel custom archive row",
    ["Edit Lab Server Ops", "Archive Lab Server Ops", "Restore Old Lab Server Ops"],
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
      llmConfig: null,
      s3Config: null,
      busy: false,
      onSaveLLMConfig: async () => ({}),
      onSaveTelegramConfig: async () => ({}),
      onSaveS3Config: async () => ({}),
      onCreateAgent: async () => undefined,
      onUpdateAgent: async () => undefined,
      onArchiveAgent: async () => undefined,
      onRestoreAgent: async () => undefined,
    }),
    "AgentPanel built-in archive row",
    ["Edit Core Gateway Agent", "Archive Core Gateway Agent"],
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
