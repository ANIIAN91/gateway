import { Clipboard, Terminal } from "lucide-react";
import { useMemo, useState } from "react";

import type { StatusPayload } from "../../api";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";
import { DashboardInlineStateText } from "./DashboardPrimitives";

export function CommandPanel({ status }: { status: StatusPayload | null }) {
  const bitwardenSock = status?.ops?.bitwarden?.ssh_auth_sock_path ?? "";
  const commands = useMemo(
    () => [
      {
        title: "LLM Local Check Command",
        badge: status?.config?.llm_model ? status.config.llm_model : "llm",
        command: "make llm-check",
      },
      {
        title: "Telegram Local Check Command",
        badge: status?.telegram?.bot_token_configured ? "configured" : "telegram",
        command: "make telegram-check\nmake telegram-menu-check\nmake telegram-menu-sync\nmake telegram-start\nmake telegram-stop\nmake local-restart PYTHON=.venv/bin/python\nmake local-status PYTHON=.venv/bin/python\nmake telegram-bot",
      },
      {
        title: "S3 Local Check Command",
        badge: status?.backup?.s3?.ready ? "ready" : "s3",
        command: "make s3-check",
      },
      {
        title: "Bitwarden Local Check Command",
        badge: status?.ops?.bitwarden?.ready ? "ready" : "ssh",
        command: bitwardenSock.trim() ? `export SSH_AUTH_SOCK=${shellQuote(bitwardenSock.trim())}\nmake bitwarden-check` : "make bitwarden-check",
      },
      {
        title: "Memory Command",
        badge: status?.memory?.total ? `${status.memory.total}` : "memory",
        command: [
          "curl -sS http://127.0.0.1:18789/memory",
          "curl -sS 'http://127.0.0.1:18789/memory/search?q=s3'",
          "curl -sS 'http://127.0.0.1:18789/memory/search?q=backup&scope=agent:s3-backup-server'",
          "curl -sS -X POST http://127.0.0.1:18789/memory -H 'Content-Type: application/json' -d '{\"kind\":\"preference\",\"title\":\"Shell style\",\"content\":\"Prefer explicit Make targets for local checks.\",\"tags\":[\"ops\"]}'",
          "curl -sS -X POST http://127.0.0.1:18789/memory -H 'Content-Type: application/json' -d '{\"scope\":\"agent:s3-backup-server\",\"kind\":\"decision\",\"title\":\"S3 backup owner\",\"content\":\"Keep S3 server settings under the S3 Backup Server Agent.\",\"tags\":[\"agent\",\"s3\"]}'",
          "curl -sS -X DELETE http://127.0.0.1:18789/memory/<memory-id>",
          "cd go-core",
          "go run ./cmd/researchops-gateway --db ../data/gateway.sqlite memory add --scope agent:s3-backup-server decision \"S3 backup owner\" \"Keep S3 server settings under the S3 Backup Server Agent.\" agent,s3",
          "go run ./cmd/researchops-gateway --db ../data/gateway.sqlite memory search s3",
          "go run ./cmd/researchops-gateway --db ../data/gateway.sqlite memory search --scope agent:s3-backup-server --kind decision s3",
          "go run ./cmd/researchops-gateway --db ../data/gateway.sqlite memory forget <memory-id> \"stale recall\"",
        ].join("\n"),
      },
      {
        title: "Acceptance Command",
        badge: "handoff",
        command: "make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python\nmake review-status PYTHON=.venv/bin/python",
      },
      {
        title: "Agent Scan Command",
        badge: "agents",
        command: [
          "make agents-preview",
          "make agents-scan",
          "curl -sS http://127.0.0.1:18789/agents/scan",
          "curl -sS -X POST http://127.0.0.1:18789/agents/scan",
          "curl -sS http://127.0.0.1:18789/agents",
          "curl -sS http://127.0.0.1:18789/agents/archived",
          "cd go-core",
          "go run ./cmd/researchops-gateway --db ../data/gateway.sqlite agents preview ../agents",
          "go run ./cmd/researchops-gateway --db ../data/gateway.sqlite agents scan ../agents",
        ].join("\n"),
      },
      {
        title: "Agent Profile Template Command",
        badge: "profile",
        command: [
          "mkdir -p agents",
          "cat > agents/lab-server-ops.local.json <<'JSON'",
          "{\"id\":\"lab-server-ops\",\"name\":\"Lab Server Ops\",\"kind\":\"ops\",\"capability\":\"ssh maintenance\"}",
          "JSON",
          "make agents-preview",
          "make agents-scan",
          "curl -sS http://127.0.0.1:18789/agents",
        ].join("\n"),
      },
    ],
    [bitwardenSock, status],
  );

  return (
    <div className="grid gap-4">
      {commands.map((item) => (
        <CommandCard key={item.title} title={item.title} badge={item.badge} command={item.command} />
      ))}
    </div>
  );
}

function CommandCard({ title, badge, command }: { title: string; badge: string; command: string }) {
  const [copyState, setCopyState] = useState<"idle" | "copied" | "failed">("idle");

  async function copyCommand() {
    setCopyState("idle");
    try {
      await navigator.clipboard.writeText(command);
      setCopyState("copied");
    } catch {
      setCopyState("failed");
    }
  }

  return (
    <Card>
      <CardHeader className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <CardTitle>{title}</CardTitle>
        <Badge tone="info">{badge}</Badge>
      </CardHeader>
      <CardContent className="grid gap-3">
        <div className="flex items-center justify-between gap-3">
          <div className="flex items-center gap-2 text-sm text-neutral-600">
            <Terminal className="h-4 w-4" aria-hidden="true" />
            <span>Local shell</span>
          </div>
          <div className="flex items-center gap-2">
            <DashboardInlineStateText state={copyState} labels={{ copied: "Copied", failed: "Copy failed" }} />
            <Button type="button" variant="secondary" onClick={copyCommand}>
              <Clipboard className="h-4 w-4" aria-hidden="true" />
              Copy
            </Button>
          </div>
        </div>
        <pre className="overflow-auto rounded-md bg-neutral-950 p-3 text-xs text-neutral-50">{command}</pre>
      </CardContent>
    </Card>
  );
}

function shellQuote(value: string) {
  return `'${value.replace(/'/g, "'\\''")}'`;
}
