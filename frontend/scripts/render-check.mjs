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

  assertRendered(App, "http://127.0.0.1:5173/", [
    "ResearchOps Gateway",
    "Agents",
  ]);
  assertNotRendered(App, "http://127.0.0.1:5173/", ["Telegram Bot Settings"]);

  assertRendered(App, "http://127.0.0.1:5173/#agents", [
    "Agent Registry",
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

function assertNotRendered(App, url, blockedMarkers) {
  setWindowURL(url);
  const html = renderToString(React.createElement(App));

  for (const marker of blockedMarkers) {
    if (html.includes(marker)) {
      throw new Error(`unexpected rendered marker '${marker}' for ${url}`);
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
