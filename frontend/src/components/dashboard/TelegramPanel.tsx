import { useState } from "react";
import { Eye, EyeOff, Save } from "lucide-react";

import type { StatusPayload, TelegramConfigPayload, TelegramConfigResponse } from "../../api";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";
import { Input } from "../ui/input";

export function TelegramPanel({
  status,
  busy = false,
  onSaveConfig,
}: {
  status: StatusPayload | null;
  busy?: boolean;
  onSaveConfig: (config: TelegramConfigPayload) => Promise<TelegramConfigResponse>;
}) {
  return (
    <div className="grid gap-4">
      <TelegramSettingsCard status={status} busy={busy} onSaveConfig={onSaveConfig} />
    </div>
  );
}

export function TelegramSettingsCard({
  status,
  busy = false,
  onSaveConfig,
}: {
  status: StatusPayload | null;
  busy?: boolean;
  onSaveConfig: (config: TelegramConfigPayload) => Promise<TelegramConfigResponse>;
}) {
  const telegram = status?.telegram;
  const tokenConfigured = telegram?.bot_token_configured === true;
  const chatConfigured = telegram?.chat_id_configured === true;
  const [botToken, setBotToken] = useState("");
  const [chatID, setChatID] = useState("");
  const [showToken, setShowToken] = useState(false);
  const [saveState, setSaveState] = useState<"idle" | "saved" | "failed">("idle");

  async function saveRuntimeConfig() {
    setSaveState("idle");
    try {
      const payload: TelegramConfigPayload = {};
      if (botToken.trim()) {
        payload.bot_token = botToken.trim();
      }
      if (chatID.trim()) {
        payload.chat_id = chatID.trim();
      }
      await onSaveConfig(payload);
      setBotToken("");
      setChatID("");
      setSaveState("saved");
    } catch {
      setSaveState("failed");
    }
  }

  return (
    <Card>
      <CardHeader className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <CardTitle>Telegram Bot Settings</CardTitle>
        <Badge tone={tokenConfigured ? "ok" : "warn"}>{tokenConfigured ? "Configured" : "Needs token"}</Badge>
      </CardHeader>
      <CardContent className="grid gap-4">
        <div className="grid gap-3 sm:grid-cols-2">
          <StatusRow label="Bot Token" value={tokenConfigured ? "Configured" : "Missing"} tone={tokenConfigured ? "ok" : "warn"} />
          <StatusRow label="Chat Filter" value={chatConfigured ? "Configured" : "Not set"} tone={chatConfigured ? "ok" : "warn"} />
        </div>

        <div className="grid gap-3 rounded-md border border-neutral-200 p-3">
          <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
            <span className="text-sm font-medium text-neutral-700">Telegram Runtime Config</span>
            <div className="flex items-center gap-2">
              {saveState === "saved" ? <span className="text-xs text-emerald-700">Saved</span> : null}
              {saveState === "failed" ? <span className="text-xs text-rose-700">Save failed</span> : null}
              <Button type="button" onClick={saveRuntimeConfig} disabled={busy || (!botToken.trim() && !chatID.trim())}>
                <Save className="h-4 w-4" aria-hidden="true" />
                Save Config
              </Button>
            </div>
          </div>
          <div className="grid gap-3 md:grid-cols-[1fr_220px]">
            <label className="grid gap-1 text-sm">
              <span className="font-medium text-neutral-700">Bot Token</span>
              <div className="flex gap-2">
                <Input
                  type={showToken ? "text" : "password"}
                  value={botToken}
                  onChange={(event) => setBotToken(event.target.value)}
                  placeholder="123456:ABC-DEF..."
                  autoComplete="off"
                />
                <Button type="button" variant="secondary" size="icon" onClick={() => setShowToken((value) => !value)} aria-label={showToken ? "Hide bot token" : "Show bot token"}>
                  {showToken ? <EyeOff className="h-4 w-4" aria-hidden="true" /> : <Eye className="h-4 w-4" aria-hidden="true" />}
                </Button>
              </div>
            </label>

            <label className="grid gap-1 text-sm">
              <span className="font-medium text-neutral-700">Allowed Chat ID</span>
              <Input value={chatID} onChange={(event) => setChatID(event.target.value)} placeholder="Optional" autoComplete="off" />
            </label>
          </div>

        </div>
      </CardContent>
    </Card>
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
