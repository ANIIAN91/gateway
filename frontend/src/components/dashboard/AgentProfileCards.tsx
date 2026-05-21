import { Archive, ArrowRight, Pencil, Plus, RotateCcw, Save, X } from "lucide-react";
import type { LucideIcon } from "lucide-react";
import { useState } from "react";

import type { AgentProfile, CreateAgentPayload, UpdateAgentPayload } from "../../api";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";
import { DashboardCopyValue, DashboardInlineStateText, DashboardTextField as Field } from "./DashboardPrimitives";
import type { Tone } from "./task-tone";

export type AgentAction = {
  label: string;
  targetHash: string;
};

export function ArchivedAgentProfilesCard({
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

export function CreateAgentProfileCard({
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
            <DashboardInlineStateText state={createState} labels={{ created: "Created", failed: "Failed" }} />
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

export function AgentRow({
  id,
  icon: Icon,
  name,
  kind,
  status,
  tone,
  capability,
  memoryScope,
  custom,
  action,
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
  memoryScope?: string;
  custom: boolean;
  action?: AgentAction;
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
          {memoryScope ? <DashboardCopyValue label="Memory Scope" value={memoryScope} copyLabel={`Copy memory scope ${name}`} /> : null}
        </div>
      </div>
      <Badge tone={tone}>{status}</Badge>
      {action ? (
        <Button type="button" variant="secondary" onClick={() => openAgentAction(action)} disabled={busy} aria-label={action.label}>
          <ArrowRight className="h-4 w-4" aria-hidden="true" />
          {action.label}
        </Button>
      ) : null}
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
            <DashboardInlineStateText state={editState} labels={{ saved: "Saved", failed: "Failed" }} />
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

function openAgentAction(action: AgentAction) {
  if (typeof window === "undefined") return;
  window.location.hash = action.targetHash;
}
