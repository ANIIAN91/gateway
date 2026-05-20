import { Archive, Bot, CloudUpload, KeyRound, MessageCircle, Plus, Sparkles } from "lucide-react";
import type { LucideIcon } from "lucide-react";
import { useState } from "react";

import type { AgentDescriptor, CreateAgentPayload, LLMConfigPayload, LLMConfigResponse, LLMConfigView, S3ConfigPayload, S3ConfigResponse, S3ConfigView, StatusPayload, TelegramConfigPayload, TelegramConfigResponse } from "../../api";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";
import { Input } from "../ui/input";
import { S3BackupAgentSettingsCard } from "./BackupPanel";
import { LLMSettingsCard } from "./LLMPanel";
import { BitwardenOpsSettingsCard } from "./OpsPanel";
import { TelegramSettingsCard } from "./TelegramPanel";
import type { Tone } from "./task-tone";

export function AgentPanel({
  status,
  agents,
  llmConfig,
  s3Config,
  busy,
  onSaveLLMConfig,
  onSaveTelegramConfig,
  onSaveS3Config,
  onCreateAgent,
  onArchiveAgent,
}: {
  status: StatusPayload | null;
  agents: AgentDescriptor[];
  llmConfig: LLMConfigView | null;
  s3Config: S3ConfigView | null;
  busy: boolean;
  onSaveLLMConfig: (config: LLMConfigPayload) => Promise<LLMConfigResponse>;
  onSaveTelegramConfig: (config: TelegramConfigPayload) => Promise<TelegramConfigResponse>;
  onSaveS3Config: (config: S3ConfigPayload) => Promise<S3ConfigResponse>;
  onCreateAgent: (config: CreateAgentPayload) => Promise<void>;
  onArchiveAgent: (id: string) => Promise<void>;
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
              custom={agent.custom === true}
              onArchive={() => onArchiveAgent(agent.id)}
              busy={busy}
            />
          ))}
        </CardContent>
      </Card>

      <CreateAgentProfileCard busy={busy} onCreateAgent={onCreateAgent} />
      <LLMSettingsCard
        status={status}
        llmConfig={llmConfig}
        busy={busy}
        onSaveConfig={onSaveLLMConfig}
      />
      <TelegramSettingsCard
        status={status}
        busy={busy}
        onSaveConfig={onSaveTelegramConfig}
      />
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

function CreateAgentProfileCard({
  busy,
  onCreateAgent,
}: {
  busy: boolean;
  onCreateAgent: (config: CreateAgentPayload) => Promise<void>;
}) {
  const [name, setName] = useState("");
  const [kind, setKind] = useState("custom");
  const [capability, setCapability] = useState("");
  const [createState, setCreateState] = useState<"idle" | "created" | "failed">("idle");

  async function createProfile() {
    if (!name.trim()) return;
    setCreateState("idle");
    try {
      await onCreateAgent({
        name: name.trim(),
        kind: kind.trim() || "custom",
        capability: capability.trim() || "manual workflow",
      });
      setName("");
      setKind("custom");
      setCapability("");
      setCreateState("created");
    } catch {
      setCreateState("failed");
    }
  }

  return (
    <Card>
      <CardHeader className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <CardTitle>Create Agent Profile</CardTitle>
        <Badge tone="info">Registry only</Badge>
      </CardHeader>
      <CardContent className="grid gap-3">
        <div className="grid gap-3 lg:grid-cols-[1fr_180px_1fr_auto] lg:items-end">
          <Field label="Name" value={name} onChange={setName} placeholder="Server Ops Agent" />
          <Field label="Kind" value={kind} onChange={setKind} placeholder="ops" />
          <Field label="Capability" value={capability} onChange={setCapability} placeholder="ssh maintenance" />
          <div className="flex items-center gap-2">
            {createState === "created" ? <span className="text-xs text-emerald-700">Created</span> : null}
            {createState === "failed" ? <span className="text-xs text-rose-700">Failed</span> : null}
            <Button type="button" onClick={createProfile} disabled={busy || !name.trim()}>
              <Plus className="h-4 w-4" aria-hidden="true" />
              Add Agent
            </Button>
          </div>
        </div>
      </CardContent>
    </Card>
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
  custom,
  onArchive,
  busy,
}: {
  icon: LucideIcon;
  name: string;
  status: string;
  tone: Tone;
  capability: string;
  custom: boolean;
  onArchive: () => Promise<void>;
  busy: boolean;
}) {
  return (
    <div className="grid min-h-16 gap-3 rounded-md border border-neutral-200 px-3 py-3 sm:grid-cols-[1fr_auto_auto] sm:items-center">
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
      {custom ? (
        <Button type="button" variant="secondary" size="icon" onClick={() => void onArchive()} disabled={busy} aria-label={`Archive ${name}`}>
          <Archive className="h-4 w-4" aria-hidden="true" />
        </Button>
      ) : null}
    </div>
  );
}

function Field({ label, value, onChange, placeholder }: { label: string; value: string; onChange: (value: string) => void; placeholder: string }) {
  return (
    <label className="grid gap-1 text-sm">
      <span className="font-medium text-neutral-700">{label}</span>
      <Input value={value} onChange={(event) => onChange(event.target.value)} placeholder={placeholder} autoComplete="off" />
    </label>
  );
}
