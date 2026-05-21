import { Activity, Bot, Brain, ClipboardList, Database, ListChecks, MessageCircle, RefreshCw, ShieldCheck, Sparkles, Terminal } from "lucide-react";
import { useEffect, useState } from "react";

import { AgentPanel } from "./components/dashboard/AgentPanel";
import { AuditPanel } from "./components/dashboard/AuditPanel";
import { CommandPanel } from "./components/dashboard/CommandPanel";
import { LLMPanel } from "./components/dashboard/LLMPanel";
import { MemoryPanel } from "./components/dashboard/MemoryPanel";
import { OverviewPanel } from "./components/dashboard/OverviewPanel";
import { QueuePanel } from "./components/dashboard/QueuePanel";
import { TelegramPanel } from "./components/dashboard/TelegramPanel";
import { TasksPanel } from "./components/dashboard/TasksPanel";
import { Badge } from "./components/ui/badge";
import { Button } from "./components/ui/button";
import { useGatewayDashboard } from "./hooks/useGatewayDashboard";

type Tab = "overview" | "agents" | "memory" | "tasks" | "queue" | "audit" | "llm" | "telegram" | "commands";

const tabIDs: Tab[] = ["overview", "agents", "memory", "tasks", "queue", "audit", "llm", "telegram", "commands"];

const nav = [
  { id: "overview" as const, label: "Overview", icon: Activity },
  { id: "agents" as const, label: "Agents", icon: Bot },
  { id: "memory" as const, label: "Memory", icon: Brain },
  { id: "tasks" as const, label: "Tasks", icon: ClipboardList },
  { id: "queue" as const, label: "Queue", icon: ListChecks },
  { id: "audit" as const, label: "Audit", icon: ShieldCheck },
  { id: "llm" as const, label: "LLM", icon: Sparkles },
  { id: "telegram" as const, label: "Telegram Bot", icon: MessageCircle },
  { id: "commands" as const, label: "Command", icon: Terminal },
];

export default function App() {
  const [tab, setTab] = useState<Tab>(() => readTabFromLocation());
  const dashboard = useGatewayDashboard();
  const {
    status,
    tasks,
    jobs,
    audit,
    capabilities,
    agents,
    archivedAgentProfiles,
    agentScanPreview,
    memories,
    llmConfig,
    s3Config,
    taskTitle,
    setTaskTitle,
    taskDue,
    setTaskDue,
    jobType,
    setJobType,
    jobInput,
    setJobInput,
    prompt,
    setPrompt,
    llmReply,
    llmMemories,
    includeMemory,
    setIncludeMemory,
    llmMemoryScope,
    setLlmMemoryScope,
    busy,
    error,
    counts,
    refresh,
    addTask,
    deleteTask,
    enqueueJob,
    saveS3Config,
    saveLLMConfig,
    saveTelegramConfig,
    createAgent,
    updateAgent,
    archiveAgent,
    restoreAgent,
    scanAgentProfiles,
    createMemory,
    searchMemories,
    forgetMemory,
    dispatchQueue,
    cancelJob,
    drainQueue,
    scanDue,
    sendPrompt,
  } = dashboard;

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
          {tab === "memory" ? (
            <MemoryPanel
              status={status}
              agents={agents}
              memories={memories}
              busy={busy}
              onCreateMemory={createMemory}
              onSearchMemories={searchMemories}
              onForgetMemory={forgetMemory}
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
              onDelete={deleteTask}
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
            <LLMPanel
              status={status}
              agents={agents}
              llmConfig={llmConfig}
              prompt={prompt}
              reply={llmReply}
              recalledMemories={llmMemories}
              includeMemory={includeMemory}
              memoryScope={llmMemoryScope}
              onIncludeMemory={setIncludeMemory}
              onMemoryScope={setLlmMemoryScope}
              onPrompt={setPrompt}
              onSend={sendPrompt}
              onSaveConfig={saveLLMConfig}
              busy={busy}
            />
          ) : null}
          {tab === "telegram" ? <TelegramPanel status={status} busy={busy} onSaveConfig={saveTelegramConfig} /> : null}
          {tab === "commands" ? <CommandPanel status={status} /> : null}
        </div>
      </main>
    </div>
  );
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
