import { Activity, Bot, ClipboardList, Database, ListChecks, MessageCircle, RefreshCw, ShieldCheck, Sparkles, Terminal } from "lucide-react";
import { useEffect, useMemo, useState } from "react";

import { api, type AgentDescriptor, type AgentProfile, type AgentScanPreviewResponse, type AgentScanResponse, type AuditLog, type Capability, type CreateAgentPayload, type Job, type LLMConfigPayload, type LLMConfigResponse, type LLMConfigView, type S3ConfigPayload, type S3ConfigResponse, type S3ConfigView, type StatusPayload, type Task, type TelegramConfigPayload, type TelegramConfigResponse, type UpdateAgentPayload } from "./api";
import { AgentPanel } from "./components/dashboard/AgentPanel";
import { AuditPanel } from "./components/dashboard/AuditPanel";
import { CommandPanel } from "./components/dashboard/CommandPanel";
import { LLMPanel } from "./components/dashboard/LLMPanel";
import { OverviewPanel } from "./components/dashboard/OverviewPanel";
import { QueuePanel } from "./components/dashboard/QueuePanel";
import { TelegramPanel } from "./components/dashboard/TelegramPanel";
import { TasksPanel } from "./components/dashboard/TasksPanel";
import { Badge } from "./components/ui/badge";
import { Button } from "./components/ui/button";

type Tab = "overview" | "agents" | "tasks" | "queue" | "audit" | "llm" | "telegram" | "commands";

const tabIDs: Tab[] = ["overview", "agents", "tasks", "queue", "audit", "llm", "telegram", "commands"];

const nav = [
  { id: "overview" as const, label: "Overview", icon: Activity },
  { id: "agents" as const, label: "Agents", icon: Bot },
  { id: "tasks" as const, label: "Tasks", icon: ClipboardList },
  { id: "queue" as const, label: "Queue", icon: ListChecks },
  { id: "audit" as const, label: "Audit", icon: ShieldCheck },
  { id: "llm" as const, label: "LLM", icon: Sparkles },
  { id: "telegram" as const, label: "Telegram Bot", icon: MessageCircle },
  { id: "commands" as const, label: "Command", icon: Terminal },
];

export default function App() {
  const [tab, setTab] = useState<Tab>(() => readTabFromLocation());
  const [status, setStatus] = useState<StatusPayload | null>(null);
  const [tasks, setTasks] = useState<Task[]>([]);
  const [jobs, setJobs] = useState<Job[]>([]);
  const [audit, setAudit] = useState<AuditLog[]>([]);
  const [capabilities, setCapabilities] = useState<Capability[]>([]);
  const [agents, setAgents] = useState<AgentDescriptor[]>([]);
  const [archivedAgentProfiles, setArchivedAgentProfiles] = useState<AgentProfile[]>([]);
  const [agentScanPreview, setAgentScanPreview] = useState<AgentScanPreviewResponse | null>(null);
  const [llmConfig, setLlmConfig] = useState<LLMConfigView | null>(null);
  const [s3Config, setS3Config] = useState<S3ConfigView | null>(null);
  const [taskTitle, setTaskTitle] = useState("");
  const [taskDue, setTaskDue] = useState("");
  const [jobType, setJobType] = useState("script");
  const [jobInput, setJobInput] = useState("{}");
  const [prompt, setPrompt] = useState("");
  const [llmReply, setLlmReply] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const counts = useMemo(() => summarizeTasks(tasks), [tasks]);

  async function refresh() {
    setBusy(true);
    setError("");
    try {
      const [statusData, taskData, jobData, auditData, llmConfigData, s3ConfigData] = await Promise.all([
        api.status(),
        api.tasks(),
        api.jobs(),
        api.audit(),
        api.llmConfig().catch(() => null),
        api.s3Config().catch(() => null),
      ]);
      const [capabilityData, agentData] = await Promise.all([
        api.capabilities().catch(() => ({ capabilities: [] as Capability[] })),
        api.agents().catch(() => ({ agents: [] as AgentDescriptor[] })),
      ]);
      const [archivedAgentData, scanPreviewData] = await Promise.all([
        api.archivedAgentProfiles().catch(() => ({ agent_profiles: [] as AgentProfile[] })),
        api.agentScanPreview().catch(() => null),
      ]);
      setStatus(statusData);
      setTasks(taskData.tasks ?? []);
      setJobs(jobData.jobs ?? []);
      setAudit(auditData.audit_logs ?? []);
      setLlmConfig(llmConfigData?.config ?? null);
      setS3Config(s3ConfigData?.config ?? null);
      setCapabilities(capabilityData.capabilities ?? []);
      setAgents(agentData.agents ?? []);
      setArchivedAgentProfiles(archivedAgentData.agent_profiles ?? []);
      setAgentScanPreview(scanPreviewData);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Request failed");
    } finally {
      setBusy(false);
    }
  }

  useEffect(() => {
    void refresh();
  }, []);

  useEffect(() => {
    function syncTabFromLocation() {
      setTab(readTabFromLocation());
    }

    window.addEventListener("hashchange", syncTabFromLocation);
    window.addEventListener("popstate", syncTabFromLocation);
    return () => {
      window.removeEventListener("hashchange", syncTabFromLocation);
      window.removeEventListener("popstate", syncTabFromLocation);
    };
  }, []);

  function selectTab(nextTab: Tab) {
    setTab(nextTab);
    const url = new URL(window.location.href);
    url.searchParams.delete("tab");
    url.hash = nextTab === "overview" ? "" : nextTab;
    window.history.replaceState(null, "", url);
  }

  async function addTask() {
    if (!taskTitle.trim()) return;
    setBusy(true);
    setError("");
    try {
      await api.createTask(taskTitle, taskDue);
      setTaskTitle("");
      setTaskDue("");
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Create task failed");
    } finally {
      setBusy(false);
    }
  }

  async function enqueueJob() {
    if (!jobType.trim()) return;
    setBusy(true);
    setError("");
    try {
      await api.enqueueJob(jobType, jobInput);
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Enqueue failed");
    } finally {
      setBusy(false);
    }
  }

  async function saveS3Config(config: S3ConfigPayload): Promise<S3ConfigResponse> {
    setBusy(true);
    setError("");
    try {
      const saved = await api.saveS3Config(config);
      setS3Config(saved.config);
      await refresh();
      return saved;
    } catch (err) {
      setError(err instanceof Error ? err.message : "Save S3 config failed");
      throw err;
    } finally {
      setBusy(false);
    }
  }

  async function saveLLMConfig(config: LLMConfigPayload): Promise<LLMConfigResponse> {
    setBusy(true);
    setError("");
    try {
      const saved = await api.saveLLMConfig(config);
      setLlmConfig(saved.config);
      await refresh();
      return saved;
    } catch (err) {
      setError(err instanceof Error ? err.message : "Save LLM config failed");
      throw err;
    } finally {
      setBusy(false);
    }
  }

  async function saveTelegramConfig(config: TelegramConfigPayload): Promise<TelegramConfigResponse> {
    setBusy(true);
    setError("");
    try {
      const saved = await api.saveTelegramConfig(config);
      await refresh();
      return saved;
    } catch (err) {
      setError(err instanceof Error ? err.message : "Save Telegram config failed");
      throw err;
    } finally {
      setBusy(false);
    }
  }

  async function createAgent(config: CreateAgentPayload) {
    setBusy(true);
    setError("");
    try {
      await api.createAgent(config);
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Create agent failed");
      throw err;
    } finally {
      setBusy(false);
    }
  }

  async function updateAgent(id: string, config: UpdateAgentPayload) {
    setBusy(true);
    setError("");
    try {
      await api.updateAgent(id, config);
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Update agent failed");
      throw err;
    } finally {
      setBusy(false);
    }
  }

  async function archiveAgent(id: string) {
    setBusy(true);
    setError("");
    try {
      await api.archiveAgent(id, "manual archive from console");
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Archive agent failed");
      throw err;
    } finally {
      setBusy(false);
    }
  }

  async function restoreAgent(id: string) {
    setBusy(true);
    setError("");
    try {
      await api.restoreAgent(id, "manual restore from console");
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Restore agent failed");
      throw err;
    } finally {
      setBusy(false);
    }
  }

  async function scanAgentProfiles(): Promise<AgentScanResponse> {
    setBusy(true);
    setError("");
    try {
      const scanned = await api.scanAgents();
      await refresh();
      return scanned;
    } catch (err) {
      setError(err instanceof Error ? err.message : "Scan agents failed");
      throw err;
    } finally {
      setBusy(false);
    }
  }

  async function dispatchQueue() {
    setBusy(true);
    setError("");
    try {
      await api.dispatchQueue();
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Dispatch failed");
    } finally {
      setBusy(false);
    }
  }

  async function cancelJob(id: string) {
    setBusy(true);
    setError("");
    try {
      await api.cancelJob(id, "manual cancel from console");
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Cancel job failed");
    } finally {
      setBusy(false);
    }
  }

  async function drainQueue() {
    setBusy(true);
    setError("");
    try {
      await api.drainQueue();
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Drain failed");
    } finally {
      setBusy(false);
    }
  }

  async function scanDue() {
    setBusy(true);
    setError("");
    try {
      await api.scan();
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Scan failed");
    } finally {
      setBusy(false);
    }
  }

  async function sendPrompt() {
    if (!prompt.trim()) return;
    setBusy(true);
    setError("");
    setLlmReply("");
    try {
      const response = await api.chat(prompt);
      setLlmReply(response.message);
    } catch (err) {
      setError(err instanceof Error ? err.message : "LLM request failed");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="min-h-screen bg-stone-100 text-neutral-950">
      <header className="border-b border-neutral-200 bg-white">
        <div className="mx-auto flex max-w-7xl flex-col gap-3 px-4 py-4 md:flex-row md:items-center md:justify-between">
          <div className="flex items-center gap-3">
            <div className="flex h-10 w-10 items-center justify-center rounded-md bg-neutral-950 text-white">
              <Database className="h-5 w-5" aria-hidden="true" />
            </div>
            <div>
              <h1 className="text-lg font-semibold">ResearchOps Gateway</h1>
              <p className="text-sm text-neutral-500">Go core control console</p>
            </div>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <Badge tone={error ? "risk" : "ok"}>{error ? "Error" : "Connected"}</Badge>
            <Button variant="secondary" onClick={refresh} disabled={busy}>
              <RefreshCw className="h-4 w-4" aria-hidden="true" />
              Refresh
            </Button>
          </div>
        </div>
      </header>

      <main className="mx-auto grid max-w-7xl gap-4 px-4 py-4 lg:grid-cols-[220px_1fr]">
        <nav className="flex gap-2 overflow-x-auto lg:flex-col lg:overflow-visible">
          {nav.map((item) => {
            const Icon = item.icon;
            return (
              <Button
                key={item.id}
                variant={tab === item.id ? "default" : "ghost"}
                className="justify-start"
                onClick={() => selectTab(item.id)}
              >
                <Icon className="h-4 w-4" aria-hidden="true" />
                {item.label}
              </Button>
            );
          })}
        </nav>

        <div className="grid gap-4">
          {error ? (
            <div className="rounded-md border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-800">{error}</div>
          ) : null}
          {tab === "overview" ? (
            <OverviewPanel
              status={status}
              coreAgent={agents.find((agent) => agent.id === "core-gateway") ?? null}
              counts={counts}
              jobs={jobs}
              onScan={scanDue}
              busy={busy}
            />
          ) : null}
          {tab === "agents" ? (
            <AgentPanel
              status={status}
              agents={agents}
              archivedProfiles={archivedAgentProfiles}
              scanPreview={agentScanPreview}
              s3Config={s3Config}
              busy={busy}
              onSaveS3Config={saveS3Config}
              onScanAgents={scanAgentProfiles}
              onCreateAgent={createAgent}
              onUpdateAgent={updateAgent}
              onArchiveAgent={archiveAgent}
              onRestoreAgent={restoreAgent}
            />
          ) : null}
          {tab === "tasks" ? (
            <TasksPanel
              tasks={tasks}
              title={taskTitle}
              due={taskDue}
              onTitle={setTaskTitle}
              onDue={setTaskDue}
              onAdd={addTask}
              busy={busy}
            />
          ) : null}
          {tab === "queue" ? (
            <QueuePanel
              jobs={jobs}
              capabilities={capabilities}
              jobType={jobType}
              input={jobInput}
              onJobType={setJobType}
              onInput={setJobInput}
              onAdd={enqueueJob}
              onCancel={cancelJob}
              onDispatch={dispatchQueue}
              onDrain={drainQueue}
              busy={busy}
            />
          ) : null}
          {tab === "audit" ? <AuditPanel logs={audit} /> : null}
          {tab === "llm" ? (
            <LLMPanel status={status} llmConfig={llmConfig} prompt={prompt} reply={llmReply} onPrompt={setPrompt} onSend={sendPrompt} onSaveConfig={saveLLMConfig} busy={busy} />
          ) : null}
          {tab === "telegram" ? <TelegramPanel status={status} busy={busy} onSaveConfig={saveTelegramConfig} /> : null}
          {tab === "commands" ? <CommandPanel status={status} /> : null}
        </div>
      </main>
    </div>
  );
}

function summarizeTasks(tasks: Task[]) {
  return tasks.reduce<Record<string, number>>((acc, task) => {
    acc[task.status] = (acc[task.status] ?? 0) + 1;
    return acc;
  }, {});
}

function readTabFromLocation(): Tab {
  if (typeof window === "undefined") return "overview";

  const params = new URLSearchParams(window.location.search);
  const queryTab = params.get("tab");
  if (isTab(queryTab)) return queryTab;

  const hashTab = window.location.hash.replace(/^#/, "");
  if (isTab(hashTab)) return hashTab;

  return "overview";
}

function isTab(value: string | null): value is Tab {
  return value !== null && tabIDs.includes(value as Tab);
}
