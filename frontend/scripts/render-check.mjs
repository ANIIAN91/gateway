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
    "Telegram Bot Settings",
    "Bot Token",
    "Allowed Chat ID",
    "make telegram-check",
    "make telegram-bot",
    "S3 Backup Settings",
    "Endpoint URL",
    "Save Config",
    "Enqueue Evidence Check",
    "make s3-check",
  ]);

  assertRendered(App, "http://127.0.0.1:5173/#telegram", [
    "Telegram Bot Settings",
    "Local Check &amp; Start Command",
  ]);

  assertRendered(App, "http://127.0.0.1:5173/?tab=telegram", [
    "Telegram Bot Settings",
    "Allowed Chat ID",
  ]);

  assertRendered(App, "http://127.0.0.1:5173/#backup", [
    "S3 Backup Settings",
    "Endpoint URL",
    "Bucket",
    "Secret Access Key",
    "S3 Runtime Config",
    "Save Config",
    "S3 Evidence Check Job",
    "s3-backup-check",
    "make s3-check",
  ]);

  assertRendered(App, "http://127.0.0.1:5173/?tab=backup", [
    "S3 Backup Settings",
    "Local Check Command",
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
