import { Bot, CloudUpload, KeyRound, MessageCircle } from "lucide-react";
import type { LucideIcon } from "lucide-react";

import type { Capability, S3ConfigPayload, S3ConfigResponse, S3ConfigView, StatusPayload } from "../../api";
import { Badge } from "../ui/badge";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";
import { S3BackupAgentSettingsCard } from "./BackupPanel";
import { LLMSettingsCard } from "./LLMPanel";
import { TelegramSettingsCard } from "./TelegramPanel";
import type { Tone } from "./task-tone";

export function AgentPanel({
  status,
  capabilities,
  s3Config,
  busy,
  onSaveS3Config,
}: {
  status: StatusPayload | null;
  capabilities: Capability[];
  s3Config: S3ConfigView | null;
  busy: boolean;
  onSaveS3Config: (config: S3ConfigPayload) => Promise<S3ConfigResponse>;
}) {
  const hasS3BackupCheck = capabilities.some((capability) => capability.job_type === "s3-backup-check");
  const s3Ready = status?.backup?.s3?.ready === true;
  const telegramReady = status?.telegram?.bot_token_configured === true;
  const llmReady = Boolean(status?.config?.llm_model);

  return (
    <div className="grid gap-4">
      <Card>
        <CardHeader>
          <CardTitle>Agent Registry</CardTitle>
        </CardHeader>
        <CardContent className="grid gap-3">
          <AgentRow icon={Bot} name="Core Gateway Agent" status="Active" tone="ok" capability="tasks / queue / audit" />
          <AgentRow icon={Bot} name="LLM Runtime Agent" status={llmReady ? "Configured" : "Needs model"} tone={llmReady ? "ok" : "warn"} capability="llm/chat" />
          <AgentRow icon={MessageCircle} name="Telegram Interface Agent" status={telegramReady ? "Configured" : "Needs token"} tone={telegramReady ? "ok" : "warn"} capability="telegram polling" />
          <AgentRow
            icon={CloudUpload}
            name="S3 Backup Server Agent"
            status={s3Ready && hasS3BackupCheck ? "Ready" : hasS3BackupCheck ? "Needs config" : "Missing executor"}
            tone={s3Ready && hasS3BackupCheck ? "ok" : "warn"}
            capability="s3-backup-check"
          />
          <AgentRow icon={KeyRound} name="Bitwarden SSH Ops Agent" status="Planned" tone="info" capability="ssh operations" />
        </CardContent>
      </Card>

      <LLMSettingsCard status={status} />
      <TelegramSettingsCard status={status} />
      <S3BackupAgentSettingsCard
        status={status}
        s3Config={s3Config}
        busy={busy}
        onSaveConfig={onSaveS3Config}
      />
    </div>
  );
}

function AgentRow({
  icon: Icon,
  name,
  status,
  tone,
  capability,
}: {
  icon: LucideIcon;
  name: string;
  status: string;
  tone: Tone;
  capability: string;
}) {
  return (
    <div className="grid min-h-16 gap-3 rounded-md border border-neutral-200 px-3 py-3 sm:grid-cols-[1fr_auto] sm:items-center">
      <div className="flex min-w-0 items-center gap-3">
        <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-neutral-100 text-neutral-700">
          <Icon className="h-4 w-4" aria-hidden="true" />
        </div>
        <div className="min-w-0">
          <div className="font-medium text-neutral-950">{name}</div>
          <div className="truncate text-sm text-neutral-500">{capability}</div>
        </div>
      </div>
      <Badge tone={tone}>{status}</Badge>
    </div>
  );
}
