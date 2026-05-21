import { Bot, CloudUpload, KeyRound, MessageCircle, RefreshCw, Sparkles } from "lucide-react";
import type { LucideIcon } from "lucide-react";
import { useState } from "react";

import type { AgentDescriptor, AgentProfile, AgentScanPreviewResponse, AgentScanResponse, CreateAgentPayload, S3ConfigPayload, S3ConfigResponse, S3ConfigView, StatusPayload, UpdateAgentPayload } from "../../api";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";
import { AgentFileScanCard } from "./AgentFileScanCard";
import { AgentRow, ArchivedAgentProfilesCard, CreateAgentProfileCard } from "./AgentProfileCards";
import type { AgentAction } from "./AgentProfileCards";
import { DashboardInlineStateText } from "./DashboardPrimitives";
import { openDashboardHash } from "./dashboardNavigation";
import { BitwardenOpsSettingsCard } from "./OpsPanel";
import { S3BackupAgentSettingsCard } from "./S3AgentSettingsCard";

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
            <DashboardInlineStateText state={scanState} labels={{ scanned: scanSummary, failed: "Scan failed" }} />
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
              memoryScope={agent.memory_scope}
              custom={agent.custom === true}
              action={actionForAgent(agent)}
              onUpdate={(config) => onUpdateAgent(agent.id, config)}
              onArchive={() => onArchiveAgent(agent.id)}
              busy={busy}
            />
          ))}
        </CardContent>
      </Card>

      <CreateAgentProfileCard busy={busy} onCreateAgent={onCreateAgent} />
      <AgentFileScanCard preview={scanPreview} onOpenCommands={() => openDashboardHash("commands")} />
      <ArchivedAgentProfilesCard profiles={archivedProfiles} busy={busy} onRestoreAgent={onRestoreAgent} />
      <div data-dashboard-section="s3-config">
        <S3BackupAgentSettingsCard
          status={status}
          s3Config={s3Config}
          busy={busy}
          onSaveConfig={onSaveS3Config}
        />
      </div>
      <div data-dashboard-section="bitwarden-config">
        <BitwardenOpsSettingsCard status={status} />
      </div>
    </div>
  );
}

const fallbackAgents: AgentDescriptor[] = [
  {
    id: "memory-core",
    name: "Memory Core Agent",
    kind: "memory",
    capability: "memory_search / memory_get",
    status: "Ready, empty",
    tone: "info",
    ready: true,
    configured: true,
    available: true,
    planned: false,
    work_route: "/memory",
    memory_scope: "agent:memory-core",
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
    memory_scope: "agent:llm-runtime",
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
    memory_scope: "agent:telegram-interface",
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
    memory_scope: "agent:s3-backup-server",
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
    memory_scope: "agent:bitwarden-ssh-ops",
  },
];

function iconForAgent(agent: AgentDescriptor): LucideIcon {
  if (agent.id === "llm-runtime") return Sparkles;
  if (agent.kind === "telegram") return MessageCircle;
  if (agent.kind === "backup") return CloudUpload;
  if (agent.kind === "ops") return KeyRound;
  return Bot;
}

function actionForAgent(agent: AgentDescriptor): AgentAction | undefined {
  if (agent.custom) return undefined;
  if (agent.id === "memory-core") return { label: "Open Memory", targetHash: "memory" };
  if (agent.id === "llm-runtime") return { label: "Open LLM", targetHash: "llm" };
  if (agent.id === "telegram-interface") return { label: "Open Telegram", targetHash: "telegram" };
  if (agent.id === "s3-backup-server") return { label: "Open S3 Config", targetHash: "agents:s3-config" };
  if (agent.id === "bitwarden-ssh-ops") return { label: "Open SSH Status", targetHash: "agents:bitwarden-config" };
  if (agent.job_type) return { label: "Open Commands", targetHash: "commands" };
  return undefined;
}
