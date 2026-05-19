import {
  Activity,
  Bot,
  ClipboardList,
  Database,
  ListChecks,
  Plus,
  RefreshCw,
  Send,
  ShieldCheck,
} from "lucide-react";
import { useEffect, useMemo, useState } from "react";

import { api, type AuditLog, type Capability, type Job, type Task } from "./api";
import { Badge } from "./components/ui/badge";
import { Button } from "./components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "./components/ui/card";
import { Input } from "./components/ui/input";
import { Textarea } from "./components/ui/textarea";

type Tab = "overview" | "tasks" | "queue" | "audit" | "llm";

const nav = [
  { id: "overview" as const, label: "Overview", icon: Activity },
  { id: "tasks" as const, label: "Tasks", icon: ClipboardList },
  { id: "queue" as const, label: "Queue", icon: ListChecks },
  { id: "audit" as const, label: "Audit", icon: ShieldCheck },
  { id: "llm" as const, label: "LLM", icon: Bot },
];

export default function App() {
  const [tab, setTab] = useState<Tab>("overview");
  const [status, setStatus] = useState<Record<string, unknown> | null>(null);
  const [tasks, setTasks] = useState<Task[]>([]);
  const [jobs, setJobs] = useState<Job[]>([]);
  const [audit, setAudit] = useState<AuditLog[]>([]);
  const [capabilities, setCapabilities] = useState<Capability[]>([]);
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
      const [statusData, taskData, jobData, auditData] = await Promise.all([
        api.status(),
        api.tasks(),
        api.jobs(),
        api.audit(),
      ]);
      const capabilityData = await api.capabilities().catch(() => ({ capabilities: [] as Capability[] }));
      setStatus(statusData);
      setTasks(taskData.tasks ?? []);
      setJobs(jobData.jobs ?? []);
      setAudit(auditData.audit_logs ?? []);
      setCapabilities(capabilityData.capabilities ?? []);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Request failed");
    } finally {
      setBusy(false);
    }
  }

  useEffect(() => {
    void refresh();
  }, []);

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
                onClick={() => setTab(item.id)}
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
            <Overview status={status} counts={counts} jobs={jobs} audit={audit} onScan={scanDue} busy={busy} />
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
              onDispatch={dispatchQueue}
              onDrain={drainQueue}
              busy={busy}
            />
          ) : null}
          {tab === "audit" ? <AuditPanel logs={audit} /> : null}
          {tab === "llm" ? (
            <LLMPanel prompt={prompt} reply={llmReply} onPrompt={setPrompt} onSend={sendPrompt} busy={busy} />
          ) : null}
        </div>
      </main>
    </div>
  );
}

function Overview({
  status,
  counts,
  jobs,
  audit,
  onScan,
  busy,
}: {
  status: Record<string, unknown> | null;
  counts: Record<string, number>;
  jobs: Job[];
  audit: AuditLog[];
  onScan: () => void;
  busy: boolean;
}) {
  return (
    <div className="grid gap-4">
      <div className="grid gap-3 md:grid-cols-4">
        <Metric label="Open Tasks" value={String(Object.values(counts).reduce((sum, value) => sum + value, 0))} tone="info" />
        <Metric label="Risk" value={String((counts.risk ?? 0) + (counts.overdue ?? 0) + (counts.failed ?? 0))} tone="risk" />
        <Metric label="Queued Jobs" value={String(jobs.length)} tone="warn" />
        <Metric label="Audit Logs" value={String(audit.length)} tone="ok" />
      </div>
      <Card>
        <CardHeader className="flex flex-row items-center justify-between gap-3">
          <CardTitle>Gateway Status</CardTitle>
          <Button variant="secondary" onClick={onScan} disabled={busy}>
            <RefreshCw className="h-4 w-4" aria-hidden="true" />
            Scan
          </Button>
        </CardHeader>
        <CardContent>
          <pre className="max-h-96 overflow-auto rounded-md bg-neutral-950 p-3 text-xs text-neutral-50">
            {JSON.stringify(status ?? {}, null, 2)}
          </pre>
        </CardContent>
      </Card>
    </div>
  );
}

function Metric({ label, value, tone }: { label: string; value: string; tone: "ok" | "warn" | "risk" | "info" }) {
  return (
    <Card>
      <CardContent className="flex min-h-24 flex-col justify-between">
        <span className="text-sm text-neutral-500">{label}</span>
        <div className="flex items-end justify-between gap-3">
          <strong className="text-3xl font-semibold">{value}</strong>
          <Badge tone={tone}>{tone}</Badge>
        </div>
      </CardContent>
    </Card>
  );
}

function TasksPanel(props: {
  tasks: Task[];
  title: string;
  due: string;
  onTitle: (value: string) => void;
  onDue: (value: string) => void;
  onAdd: () => void;
  busy: boolean;
}) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>Tasks</CardTitle>
      </CardHeader>
      <CardContent className="grid gap-4">
        <div className="grid gap-2 md:grid-cols-[1fr_240px_auto]">
          <Input value={props.title} onChange={(event) => props.onTitle(event.target.value)} placeholder="Task title" />
          <Input value={props.due} onChange={(event) => props.onDue(event.target.value)} placeholder="RFC3339 due_at" />
          <Button onClick={props.onAdd} disabled={props.busy}>
            <Plus className="h-4 w-4" aria-hidden="true" />
            Add
          </Button>
        </div>
        <div className="overflow-x-auto">
          <div className="table-grid grid-cols-[minmax(220px,1fr)_140px_220px] border-b border-neutral-200 px-2 py-2 text-xs font-medium text-neutral-500">
            <span>Title</span>
            <span>Status</span>
            <span>Created</span>
          </div>
          {props.tasks.map((task) => (
            <div key={task.id} className="table-grid grid-cols-[minmax(220px,1fr)_140px_220px] border-b border-neutral-100 px-2 py-3 text-sm">
              <span className="truncate font-medium">{task.title}</span>
              <Badge tone={taskTone(task.status)}>{task.status}</Badge>
              <span className="text-neutral-500">{task.created_at}</span>
            </div>
          ))}
        </div>
      </CardContent>
    </Card>
  );
}

function QueuePanel(props: {
  jobs: Job[];
  capabilities: Capability[];
  jobType: string;
  input: string;
  onJobType: (value: string) => void;
  onInput: (value: string) => void;
  onAdd: () => void;
  onDispatch: () => void;
  onDrain: () => void;
  busy: boolean;
}) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>Queue</CardTitle>
      </CardHeader>
      <CardContent className="grid gap-4">
        <div className="grid gap-2 md:grid-cols-[220px_1fr_auto]">
          <div className="grid gap-2">
            <select
              className="h-9 w-full rounded-md border border-neutral-300 bg-white px-3 text-sm text-neutral-950 outline-none transition-colors focus:border-neutral-950 focus:ring-2 focus:ring-neutral-200"
              value={props.jobType}
              onChange={(event) => props.onJobType(event.target.value)}
            >
              <option value={props.jobType}>{props.jobType}</option>
              {props.capabilities
                .filter((capability) => capability.job_type !== props.jobType)
                .map((capability) => (
                  <option key={capability.job_type} value={capability.job_type}>
                    {capability.job_type}
                  </option>
                ))}
            </select>
            <Input value={props.jobType} onChange={(event) => props.onJobType(event.target.value)} />
          </div>
          <Input value={props.input} onChange={(event) => props.onInput(event.target.value)} />
          <Button onClick={props.onAdd} disabled={props.busy}>
            <Plus className="h-4 w-4" aria-hidden="true" />
            Enqueue
          </Button>
        </div>
        <div>
          <Button variant="secondary" onClick={props.onDispatch} disabled={props.busy}>
            <RefreshCw className="h-4 w-4" aria-hidden="true" />
            Dispatch
          </Button>
          <Button variant="secondary" className="ml-2" onClick={props.onDrain} disabled={props.busy}>
            <ListChecks className="h-4 w-4" aria-hidden="true" />
            Drain
          </Button>
        </div>
        <div className="overflow-x-auto">
          <div className="table-grid grid-cols-[180px_120px_140px_220px] border-b border-neutral-200 px-2 py-2 text-xs font-medium text-neutral-500">
            <span>Type</span>
            <span>Status</span>
            <span>Executor</span>
            <span>Created</span>
          </div>
          {props.jobs.map((job) => (
            <div key={job.id} className="table-grid grid-cols-[180px_120px_140px_220px] border-b border-neutral-100 px-2 py-3 text-sm">
              <span className="truncate font-medium">{job.job_type}</span>
              <Badge tone={job.status === "pending" ? "warn" : "ok"}>{job.status}</Badge>
              <span>{job.executor}</span>
              <span className="text-neutral-500">{job.created_at}</span>
            </div>
          ))}
        </div>
      </CardContent>
    </Card>
  );
}

function AuditPanel({ logs }: { logs: AuditLog[] }) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>Audit</CardTitle>
      </CardHeader>
      <CardContent>
        <div className="overflow-x-auto">
          <div className="table-grid grid-cols-[120px_160px_140px_minmax(220px,1fr)_220px] border-b border-neutral-200 px-2 py-2 text-xs font-medium text-neutral-500">
            <span>Actor</span>
            <span>Action</span>
            <span>Decision</span>
            <span>Reason</span>
            <span>Created</span>
          </div>
          {logs.map((log) => (
            <div key={log.id} className="table-grid grid-cols-[120px_160px_140px_minmax(220px,1fr)_220px] border-b border-neutral-100 px-2 py-3 text-sm">
              <span>{log.actor}</span>
              <span className="truncate font-medium">{log.action}</span>
              <Badge tone={log.decision === "allow" ? "ok" : "risk"}>{log.decision}</Badge>
              <span className="truncate text-neutral-600">{log.reason}</span>
              <span className="text-neutral-500">{log.created_at}</span>
            </div>
          ))}
        </div>
      </CardContent>
    </Card>
  );
}

function LLMPanel(props: {
  prompt: string;
  reply: string;
  onPrompt: (value: string) => void;
  onSend: () => void;
  busy: boolean;
}) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>LLM</CardTitle>
      </CardHeader>
      <CardContent className="grid gap-3">
        <Textarea value={props.prompt} onChange={(event) => props.onPrompt(event.target.value)} placeholder="Prompt" />
        <div>
          <Button onClick={props.onSend} disabled={props.busy}>
            <Send className="h-4 w-4" aria-hidden="true" />
            Send
          </Button>
        </div>
        {props.reply ? <pre className="whitespace-pre-wrap rounded-md bg-neutral-950 p-3 text-sm text-neutral-50">{props.reply}</pre> : null}
      </CardContent>
    </Card>
  );
}

function summarizeTasks(tasks: Task[]) {
  return tasks.reduce<Record<string, number>>((acc, task) => {
    acc[task.status] = (acc[task.status] ?? 0) + 1;
    return acc;
  }, {});
}

function taskTone(status: string): "ok" | "warn" | "risk" | "info" {
  if (["risk", "overdue", "failed", "stale"].includes(status)) return "risk";
  if (["waiting_confirm", "waiting_evidence", "snoozed"].includes(status)) return "warn";
  if (["auto_done", "user_done"].includes(status)) return "ok";
  return "info";
}
