import { Terminal } from "lucide-react";

import type { StatusPayload } from "../../api";
import { Badge } from "../ui/badge";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";

export function TelegramPanel({ status }: { status: StatusPayload | null }) {
  const telegram = status?.telegram;
  const tokenConfigured = telegram?.bot_token_configured === true;
  const chatConfigured = telegram?.chat_id_configured === true;

  return (
    <div className="grid gap-4">
      <Card>
        <CardHeader>
          <CardTitle>Telegram Bot</CardTitle>
        </CardHeader>
        <CardContent className="grid gap-4">
          <div className="grid gap-3 sm:grid-cols-2">
            <StatusRow label="Bot Token" value={tokenConfigured ? "Configured" : "Missing"} tone={tokenConfigured ? "ok" : "warn"} />
            <StatusRow label="Chat Filter" value={chatConfigured ? "Configured" : "Not set"} tone={chatConfigured ? "ok" : "warn"} />
          </div>

          <div className="grid gap-2 text-sm">
            <div className="grid gap-1">
              <span className="font-medium text-neutral-700">Runtime Variables</span>
              <code className="rounded-md bg-neutral-100 px-2 py-1 text-xs">RESEARCHOPS_TELEGRAM_TOKEN</code>
              <code className="rounded-md bg-neutral-100 px-2 py-1 text-xs">RESEARCHOPS_TELEGRAM_CHAT_ID</code>
            </div>

            <div className="grid gap-1">
              <span className="font-medium text-neutral-700">Start Command</span>
              <pre className="overflow-auto rounded-md bg-neutral-950 p-3 text-xs text-neutral-50">
                cd go-core{"\n"}go run ./cmd/researchops-gateway --db ../data/gateway.sqlite telegram
              </pre>
            </div>
          </div>

          <div className="flex items-start gap-2 rounded-md border border-amber-200 bg-amber-50 p-3 text-sm text-amber-900">
            <Terminal className="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
            <span>Token values stay in the shell environment or ignored .env file; the browser console does not store Telegram secrets.</span>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}

function StatusRow({ label, value, tone }: { label: string; value: string; tone: "ok" | "warn" }) {
  return (
    <div className="flex min-h-20 items-center justify-between gap-3 rounded-md border border-neutral-200 px-3 py-2">
      <span className="text-sm text-neutral-500">{label}</span>
      <Badge tone={tone}>{value}</Badge>
    </div>
  );
}
