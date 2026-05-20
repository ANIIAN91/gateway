import { Archive, Bot, CloudUpload, KeyRound, MessageCircle, Pencil, Plus, RefreshCw, RotateCcw, Save, Sparkles, X } from "lucide-react";
import type { LucideIcon } from "lucide-react";
import { useState } from "react";

import type { AgentDescriptor, AgentProfile, AgentScanPreviewResponse, AgentScanResponse, CreateAgentPayload, S3ConfigPayload, S3ConfigResponse, S3ConfigView, StatusPayload, UpdateAgentPayload } from "../../api";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";
import { Input } from "../ui/input";
import { BitwardenOpsSettingsCard } from "./OpsPanel";
import { S3BackupAgentSettingsCard } from "./S3AgentSettingsCard";
import type { Tone } from "./task-tone";

export function AgentPanel({
  status,
  agents,
  archivedProfiles,
  scanPreview,
  s3Config,
  busy,
  onSaveS3Config,
  onScanAgents,
  onCreateAgent,
  onUpdateAgent,
  onArchiveAgent,
  onRestoreAgent,
}: {
  status: StatusPayload | null;
  agents: AgentDescriptor[];
  archivedProfiles: AgentProfile[];
  scanPreview: AgentScanPreviewResponse | null;
  s3Config: S3ConfigView | null;
  busy: boolean;
  onSaveS3Config: (config: S3ConfigPayload) => Promise<S3ConfigResponse>;
  onScanAgents: () => Promise<AgentScanResponse>;
  onCreateAgent: (config: CreateAgentPayload) => Promise<void>;
  onUpdateAgent: (id: string, config: UpdateAgentPayload) => Promise<void>;
  onArchiveAgent: (id: string) => Promise<void>;
  onRestoreAgent: (id: string) => Promise<void>;
}) {
  const registry = (agents.length > 0 ? agents : fallbackAgents).filter((agent) => agent.id !== "core-gateway");
  const [scanState, setScanState] = useState<"idle" | "scanned" | "failed">("idle");
  const [scanSummary, setScanSummary] = useState("");

  async function scanProfiles() {
    setScanState("idle");
    setScanSummary("");
    try {
      const result = await onScanAgents();
      setScanSummary(`Imported ${result.imported}, updated ${result.updated}, skipped ${result.skipped}`);
      setScanState("scanned");
    } catch {
      setScanState("failed");
    }
  }

  return (
    <div className="grid gap-4">
      <Card>
        <CardHeader className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
          <CardTitle>Agent Registry</CardTitle>
          <div className="flex flex-wrap items-center gap-2">
            {scanState === "scanned" ? <span className="text-xs text-emerald-700">{scanSummary}</span> : null}
            {scanState === "failed" ? <span className="text-xs text-rose-700">Scan failed</span> : null}
            <Button type="button" variant="secondary" onClick={() => void scanProfiles()} disabled={busy}>
              <RefreshCw className="h-4 w-4" aria-hidden="true" />
              Scan Agents
            </Button>
          </div>
        </CardHeader>
        <CardContent className="grid gap-3">
          {registry.map((agent) => (
            <AgentRow
              key={agent.id}
              id={agent.id}
              icon={iconForAgent(agent)}
              name={agent.name}
              kind={agent.kind}
              status={agent.status}
              tone={agent.tone}
              capability={agent.capability}
              custom={agent.custom === true}
              onUpdate={(config) => onUpdateAgent(agent.id, config)}
              onArchive={() => onArchiveAgent(agent.id)}
              busy={busy}
            />
          ))}
        </CardContent>
      </Card>

      <CreateAgentProfileCard busy={busy} onCreateAgent={onCreateAgent} />
      <AgentFileScanCard preview={scanPreview} />
      <ArchivedAgentProfilesCard profiles={archivedProfiles} busy={busy} onRestoreAgent={onRestoreAgent} />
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

function AgentFileScanCard({ preview }: { preview: AgentScanPreviewResponse | null }) {
  const hasErrors = (preview?.errors.length ?? 0) > 0;
  const profiles = preview?.profiles ?? [];
  return (
    <Card>
      <CardHeader className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <CardTitle>Agent File Scan</CardTitle>
        <Badge tone={hasErrors ? "warn" : "ok"}>{hasErrors ? "Needs review" : "Ready"}</Badge>
      </CardHeader>
      <CardContent className="grid gap-3">
        <div className="grid gap-3 sm:grid-cols-4">
          <StatusCell label="Directory" value={preview?.directory || "Unknown"} />
          <StatusCell label="Files" value={String(preview?.files ?? 0)} />
          <StatusCell label="Valid Files" value={String(preview?.valid ?? 0)} />
          <StatusCell label="Scan Errors" value={String(preview?.skipped ?? 0)} />
        </div>
        {profiles.length > 0 ? (
          <div className="grid gap-2">
            <div className="flex items-center justify-between gap-2">
              <div className="text-sm font-medium text-neutral-700">Detected Profiles</div>
              <Badge tone="info">{profiles.length}</Badge>
            </div>
            {profiles.slice(0, 6).map((profile) => (
              <div key={`${profile.id}-${profile.file}`} className="grid gap-2 rounded-md border border-neutral-200 px-3 py-2 sm:grid-cols-[1fr_auto] sm:items-center">
                <div className="min-w-0">
                  <div className="font-medium text-neutral-950">{profile.name}</div>
                  <div className="truncate text-sm text-neutral-500">{profile.kind} / {profile.capability}</div>
                </div>
                <div className="break-all text-xs text-neutral-500">{profile.file}</div>
              </div>
            ))}
          </div>
        ) : null}
        {hasErrors ? (
          <div className="grid gap-2">
            {preview?.errors.slice(0, 4).map((item) => (
              <div key={`${item.file ?? "directory"}-${item.error}`} className="rounded-md border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-900">
                <div className="font-medium">{item.file || "Directory"}</div>
                <div>{item.error}</div>
              </div>
            ))}
          </div>
        ) : null}
      </CardContent>
    </Card>
  );
}

function ArchivedAgentProfilesCard({
  profiles,
  busy,
  onRestoreAgent,
}: {
  profiles: AgentProfile[];
  busy: boolean;
  onRestoreAgent: (id: string) => Promise<void>;
}) {
  return (
    <Card>
      <CardHeader className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <CardTitle>Archived Agent Profiles</CardTitle>
        <Badge tone={profiles.length > 0 ? "info" : "ok"}>{profiles.length}</Badge>
      </CardHeader>
      <CardContent className="grid gap-3">
        {profiles.length === 0 ? (
          <div className="rounded-md border border-neutral-200 px-3 py-3 text-sm text-neutral-500">No archived profiles</div>
        ) : (
          profiles.map((profile) => (
            <div key={profile.id} className="grid min-h-16 gap-3 rounded-md border border-neutral-200 px-3 py-3 sm:grid-cols-[1fr_auto_auto] sm:items-center">
              <div className="min-w-0">
                <div className="font-medium text-neutral-950">{profile.name}</div>
                <div className="truncate text-sm text-neutral-500">{profile.kind} / {profile.capability}</div>
              </div>
              <Badge tone={profile.tone}>{profile.status}</Badge>
              <Button type="button" variant="secondary" size="icon" onClick={() => void onRestoreAgent(profile.id)} disabled={busy} aria-label={`Restore ${profile.name}`}>
                <RotateCcw className="h-4 w-4" aria-hidden="true" />
              </Button>
            </div>
          ))
        )}
      </CardContent>
    </Card>
  );
}

function StatusCell({ label, value }: { label: string; value: string }) {
  return (
    <div className="min-h-20 rounded-md border border-neutral-200 px-3 py-2">
      <div className="text-sm text-neutral-500">{label}</div>
      <div className="mt-1 break-words text-sm font-medium text-neutral-950">{value}</div>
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
  id,
  icon: Icon,
  name,
  kind,
  status,
  tone,
  capability,
  custom,
  onUpdate,
  onArchive,
  busy,
}: {
  id: string;
  icon: LucideIcon;
  name: string;
  kind: string;
  status: string;
  tone: Tone;
  capability: string;
  custom: boolean;
  onUpdate: (config: UpdateAgentPayload) => Promise<void>;
  onArchive: () => Promise<void>;
  busy: boolean;
}) {
  const [editing, setEditing] = useState(false);
  const [editName, setEditName] = useState(name);
  const [editKind, setEditKind] = useState(kind);
  const [editCapability, setEditCapability] = useState(capability);
  const [editState, setEditState] = useState<"idle" | "saved" | "failed">("idle");

  function startEditing() {
    setEditName(name);
    setEditKind(kind);
    setEditCapability(capability);
    setEditState("idle");
    setEditing(true);
  }

  async function saveProfile() {
    if (!editName.trim()) return;
    setEditState("idle");
    try {
      await onUpdate({
        name: editName.trim(),
        kind: editKind.trim() || "custom",
        capability: editCapability.trim() || "manual workflow",
      });
      setEditing(false);
      setEditState("saved");
    } catch {
      setEditState("failed");
    }
  }

  return (
    <div className="grid min-h-16 gap-3 rounded-md border border-neutral-200 px-3 py-3 sm:grid-cols-[1fr_auto_auto_auto] sm:items-center">
      <div className="flex min-w-0 items-center gap-3">
        <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-neutral-100 text-neutral-700">
          <Icon className="h-4 w-4" aria-hidden="true" />
        </div>
        <div className="min-w-0">
          <div className="font-medium text-neutral-950">{name}</div>
          <div className="truncate text-sm text-neutral-500">{kind} / {capability}</div>
        </div>
      </div>
      <Badge tone={tone}>{status}</Badge>
      {custom ? (
        <Button type="button" variant="secondary" size="icon" onClick={startEditing} disabled={busy} aria-label={`Edit ${name}`} data-agent-id={id}>
          <Pencil className="h-4 w-4" aria-hidden="true" />
        </Button>
      ) : null}
      {custom ? (
        <Button type="button" variant="secondary" size="icon" onClick={() => void onArchive()} disabled={busy} aria-label={`Archive ${name}`}>
          <Archive className="h-4 w-4" aria-hidden="true" />
        </Button>
      ) : null}
      {custom && editing ? (
        <div className="grid gap-3 border-t border-neutral-200 pt-3 sm:col-span-4 lg:grid-cols-[1fr_180px_1fr_auto] lg:items-end">
          <Field label="Name" value={editName} onChange={setEditName} placeholder="Server Ops Agent" />
          <Field label="Kind" value={editKind} onChange={setEditKind} placeholder="ops" />
          <Field label="Capability" value={editCapability} onChange={setEditCapability} placeholder="ssh maintenance" />
          <div className="flex items-center gap-2">
            {editState === "saved" ? <span className="text-xs text-emerald-700">Saved</span> : null}
            {editState === "failed" ? <span className="text-xs text-rose-700">Failed</span> : null}
            <Button type="button" variant="secondary" size="icon" onClick={() => setEditing(false)} aria-label={`Cancel edit ${name}`}>
              <X className="h-4 w-4" aria-hidden="true" />
            </Button>
            <Button type="button" size="icon" onClick={() => void saveProfile()} disabled={busy || !editName.trim()} aria-label={`Save ${name}`}>
              <Save className="h-4 w-4" aria-hidden="true" />
            </Button>
          </div>
        </div>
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
