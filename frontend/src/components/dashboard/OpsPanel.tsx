import { Clipboard, KeyRound } from "lucide-react";
import { useMemo, useState } from "react";

import type { StatusPayload } from "../../api";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";

export function BitwardenOpsSettingsCard({ status }: { status: StatusPayload | null }) {
  const bitwarden = status?.ops?.bitwarden;
  const ready = bitwarden?.ready === true;
  const command = useMemo(() => buildRuntimeCommand(bitwarden?.ssh_auth_sock_path ?? ""), [bitwarden?.ssh_auth_sock_path]);
  const [copyState, setCopyState] = useState<"idle" | "copied" | "failed">("idle");

  async function copyRuntimeCommand() {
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
        <CardTitle>Bitwarden SSH Ops Agent</CardTitle>
        <Badge tone={ready ? "ok" : "warn"}>{ready ? "SSH agent ready" : "Needs SSH agent"}</Badge>
      </CardHeader>
      <CardContent className="grid gap-4">
        <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
          <StatusRow label="SSH_AUTH_SOCK" value={bitwarden?.ssh_auth_sock_configured ? "Configured" : "Missing"} tone={bitwarden?.ssh_auth_sock_configured ? "ok" : "warn"} />
          <StatusRow label="Socket" value={socketValue(bitwarden)} tone={ready ? "ok" : "warn"} />
          <StatusRow label="BW_SESSION" value={bitwarden?.bw_session_configured ? "Configured" : "Not set"} tone={bitwarden?.bw_session_configured ? "ok" : "warn"} />
          <StatusRow label="bw CLI" value={bitwarden?.bw_cli_available ? "Available" : "Not found"} tone={bitwarden?.bw_cli_available ? "ok" : "warn"} />
        </div>

        <div className="grid gap-3 rounded-md border border-neutral-200 p-3">
          <div className="grid gap-1">
            <span className="text-sm font-medium text-neutral-700">SSH Agent Socket</span>
            <code className="overflow-auto rounded-md bg-neutral-100 px-3 py-2 text-xs text-neutral-800">
              {bitwarden?.ssh_auth_sock_path || "Missing"}
            </code>
          </div>

          <div className="grid gap-1">
            <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
              <span className="text-sm font-medium text-neutral-700">Local Check Command</span>
              <div className="flex items-center gap-2">
                {copyState === "copied" ? <span className="text-xs text-emerald-700">Copied</span> : null}
                {copyState === "failed" ? <span className="text-xs text-rose-700">Copy failed</span> : null}
                <Button type="button" variant="secondary" onClick={copyRuntimeCommand}>
                  <Clipboard className="h-4 w-4" aria-hidden="true" />
                  Copy
                </Button>
              </div>
            </div>
            <pre className="overflow-auto rounded-md bg-neutral-950 p-3 text-xs text-neutral-50">{command}</pre>
          </div>
        </div>

        <div className="flex items-start gap-2 rounded-md border border-sky-200 bg-sky-50 p-3 text-sm text-sky-900">
          <KeyRound className="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
          <span>Status responses return only local readiness flags. The Bitwarden session value is never returned by /status or /agents.</span>
        </div>
      </CardContent>
    </Card>
  );
}

type BitwardenStatus = StatusPayload["ops"]["bitwarden"] | undefined;

function StatusRow({ label, value, tone }: { label: string; value: string; tone: "ok" | "warn" }) {
  return (
    <div className="flex min-h-16 items-center justify-between gap-3 rounded-md border border-neutral-200 px-3 py-2">
      <span className="text-sm text-neutral-500">{label}</span>
      <Badge tone={tone}>{value}</Badge>
    </div>
  );
}

function socketValue(bitwarden: BitwardenStatus) {
  if (!bitwarden?.ssh_auth_sock_configured) return "Missing";
  if (!bitwarden.ssh_auth_sock_exists) return "Not found";
  if (!bitwarden.ssh_auth_sock_is_socket) return "Not socket";
  return "Socket";
}

function buildRuntimeCommand(sshAuthSock: string) {
  const lines = [];
  if (sshAuthSock.trim()) {
    lines.push(`export SSH_AUTH_SOCK=${shellQuote(sshAuthSock.trim())}`);
  }
  lines.push("make bitwarden-check");
  return lines.join("\n");
}

function shellQuote(value: string) {
  return `'${value.replace(/'/g, "'\\''")}'`;
}
