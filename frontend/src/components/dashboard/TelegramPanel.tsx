import { useState } from "react";

import type { StatusPayload, TelegramConfigPayload, TelegramConfigResponse } from "../../api";
import {
  DashboardConfigSection,
  DashboardSecretField,
  DashboardSettingsCard,
  DashboardStatusGrid,
  DashboardStatusRow as StatusRow,
  DashboardTextField as Field,
} from "./DashboardPrimitives";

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
    <DashboardSettingsCard
      title="Telegram Bot Settings"
      badgeTone={tokenConfigured ? "ok" : "warn"}
      badgeLabel={tokenConfigured ? "Configured" : "Needs token"}
    >
        <DashboardStatusGrid columns="two">
          <StatusRow label="Bot Token" value={tokenConfigured ? "Configured" : "Missing"} tone={tokenConfigured ? "ok" : "warn"} tall />
          <StatusRow label="Chat Filter" value={chatConfigured ? "Configured" : "Not set"} tone={chatConfigured ? "ok" : "warn"} tall />
        </DashboardStatusGrid>

        <DashboardConfigSection
          title="Telegram Runtime Config"
          state={saveState}
          labels={{ saved: "Saved", failed: "Save failed" }}
          onSave={saveRuntimeConfig}
          disabled={busy || (!botToken.trim() && !chatID.trim())}
        >
          <div className="grid gap-3 md:grid-cols-[1fr_220px]">
            <DashboardSecretField label="Bot Token" value={botToken} onChange={setBotToken} placeholder="123456:ABC-DEF..." secretName="bot token" />
            <Field label="Allowed Chat ID" value={chatID} onChange={setChatID} placeholder="Optional" />
          </div>

        </DashboardConfigSection>
    </DashboardSettingsCard>
  );
}
