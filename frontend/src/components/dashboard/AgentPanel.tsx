import { Bot, CloudUpload, KeyRound, MessageCircle, Sparkles } from "lucide-react";
import type { LucideIcon } from "lucide-react";

import type { AgentDescriptor, S3ConfigPayload, S3ConfigResponse, S3ConfigView, StatusPayload } from "../../api";
import { Badge } from "../ui/badge";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";
import { S3BackupAgentSettingsCard } from "./BackupPanel";
import { LLMSettingsCard } from "./LLMPanel";
import { BitwardenOpsSettingsCard } from "./OpsPanel";
import { TelegramSettingsCard } from "./TelegramPanel";
import type { Tone } from "./task-tone";

export function AgentPanel({
  status,
  agents,
  s3Config,
  busy,
  onSaveS3Config,
}: {
  status: StatusPayload | null;
  agents: AgentDescriptor[];
  s3Config: S3ConfigView | null;
  busy: boolean;
  onSaveS3Config: (config: S3ConfigPayload) => Promise<S3ConfigResponse>;
}) {
  const registry = agents.length > 0 ? agents : fallbackAgents;

  return (
    <div className="grid gap-4">
      <Card>
        <CardHeader>
          <CardTitle>Agent Registry</CardTitle>
        </CardHeader>
        <CardContent className="grid gap-3">
          {registry.map((agent) => (
            <AgentRow
              key={agent.id}
              icon={iconForAgent(agent)}
              name={agent.name}
              status={agent.status}
              tone={agent.tone}
              capability={agent.capability}
            />
          ))}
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
      <BitwardenOpsSettingsCard status={status} />
    </div>
  );
}

const fallbackAgents: AgentDescriptor[] = [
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
    id: "llm-runtime",
    name: "LLM Runtime Agent",
    kind: "llm",
    capability: "llm/chat",
    status: "Needs API key",
    tone: "warn",
    ready: false,
    configured: true,
    available: true,
    planned: false,
  },
  {
    id: "telegram-interface",
    name: "Telegram Interface Agent",
    kind: "telegram",
    capability: "telegram polling",
    status: "Needs token",
    tone: "warn",
    ready: false,
    configured: false,
    available: true,
    planned: false,
  },
  {
    id: "s3-backup-server",
    name: "S3 Backup Server Agent",
    kind: "backup",
    capability: "s3-backup-check",
    status: "Needs config",
    tone: "warn",
    ready: false,
    configured: false,
    available: true,
    planned: false,
    config_route: "/agent/config/s3",
    job_type: "s3-backup-check",
  },
  {
    id: "bitwarden-ssh-ops",
    name: "Bitwarden SSH Ops Agent",
    kind: "ops",
    capability: "ssh operations preflight",
    status: "Needs SSH_AUTH_SOCK",
    tone: "warn",
    ready: false,
    configured: false,
    available: false,
    planned: true,
  },
];

function iconForAgent(agent: AgentDescriptor): LucideIcon {
  if (agent.id === "llm-runtime") return Sparkles;
  if (agent.kind === "telegram") return MessageCircle;
  if (agent.kind === "backup") return CloudUpload;
  if (agent.kind === "ops") return KeyRound;
  return Bot;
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
