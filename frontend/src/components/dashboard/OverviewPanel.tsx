import { Bot, RefreshCw } from "lucide-react";

import type { AgentDescriptor, Job, StatusPayload } from "../../api";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";
import type { Tone } from "./task-tone";

export function OverviewPanel({
  status,
  coreAgent,
  counts,
  jobs,
  onScan,
  busy,
}: {
  status: StatusPayload | null;
  coreAgent: AgentDescriptor | null;
  counts: Record<string, number>;
  jobs: Job[];
  onScan: () => void;
  busy: boolean;
}) {
  const fallbackJobCounts = jobs.reduce<Record<string, number>>((acc, job) => {
    acc[job.status] = (acc[job.status] ?? 0) + 1;
    return acc;
  }, {});
  const taskCounts = status?.tasks.by_status ?? counts;
  const taskTotal = status?.tasks.total ?? Object.values(counts).reduce((sum, value) => sum + value, 0);
  const jobCounts = status?.queue.by_status ?? fallbackJobCounts;

  return (
    <div className="grid gap-4">
      <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-5">
        <Metric label="Open Tasks" value={String(taskTotal)} tone="info" />
        <Metric label="Risk" value={String((taskCounts.risk ?? 0) + (taskCounts.overdue ?? 0) + (taskCounts.failed ?? 0))} tone="risk" />
        <Metric label="Pending Jobs" value={String(jobCounts.pending ?? 0)} tone="warn" />
        <Metric label="Running Jobs" value={String(jobCounts.running ?? 0)} tone="info" />
        <Metric label="Failed Jobs" value={String(jobCounts.failed ?? 0)} tone="risk" />
      </div>
      <CoreGatewayAgentCard agent={coreAgent} />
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

function CoreGatewayAgentCard({ agent }: { agent: AgentDescriptor | null }) {
  const current = agent ?? {
    id: "core-gateway",
    name: "Core Gateway Agent",
    kind: "core",
    capability: "tasks / queue / audit",
    status: "Active",
    tone: "ok" as Tone,
    ready: true,
    configured: true,
    available: true,
    planned: false,
  };

  return (
    <Card>
      <CardHeader className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex items-center gap-3">
          <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-neutral-100 text-neutral-700">
            <Bot className="h-4 w-4" aria-hidden="true" />
          </div>
          <CardTitle>Core Gateway Agent</CardTitle>
        </div>
        <Badge tone={current.tone}>{current.status}</Badge>
      </CardHeader>
      <CardContent className="grid gap-3 sm:grid-cols-3">
        <StatusCell label="Kind" value={current.kind} />
        <StatusCell label="Capability" value={current.capability} />
        <StatusCell label="Work Route" value={current.work_route || "/tasks / /queue / /audit"} />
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

function Metric({ label, value, tone }: { label: string; value: string; tone: Tone }) {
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
