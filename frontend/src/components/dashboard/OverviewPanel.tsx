import { MessageCircle, RefreshCw, Settings } from "lucide-react";

import type { Job, StatusPayload } from "../../api";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";
import type { Tone } from "./task-tone";

export function OverviewPanel({
  status,
  counts,
  jobs,
  onScan,
  onOpenTelegram,
  busy,
}: {
  status: StatusPayload | null;
  counts: Record<string, number>;
  jobs: Job[];
  onScan: () => void;
  onOpenTelegram: () => void;
  busy: boolean;
}) {
  const fallbackJobCounts = jobs.reduce<Record<string, number>>((acc, job) => {
    acc[job.status] = (acc[job.status] ?? 0) + 1;
    return acc;
  }, {});
  const taskCounts = status?.tasks.by_status ?? counts;
  const taskTotal = status?.tasks.total ?? Object.values(counts).reduce((sum, value) => sum + value, 0);
  const jobCounts = status?.queue.by_status ?? fallbackJobCounts;
  const telegram = status?.telegram;
  const tokenConfigured = telegram?.bot_token_configured === true;
  const chatConfigured = telegram?.chat_id_configured === true;
  const tokenStatus = telegram ? (tokenConfigured ? "Configured" : "Missing") : "Loading";
  const tokenTone: Tone = telegram ? (tokenConfigured ? "ok" : "warn") : "info";
  const chatStatus = telegram ? (chatConfigured ? "Configured" : "Not set") : "Loading";
  const chatTone: Tone = telegram ? (chatConfigured ? "ok" : "warn") : "info";

  return (
    <div className="grid gap-4">
      <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-5">
        <Metric label="Open Tasks" value={String(taskTotal)} tone="info" />
        <Metric label="Risk" value={String((taskCounts.risk ?? 0) + (taskCounts.overdue ?? 0) + (taskCounts.failed ?? 0))} tone="risk" />
        <Metric label="Pending Jobs" value={String(jobCounts.pending ?? 0)} tone="warn" />
        <Metric label="Running Jobs" value={String(jobCounts.running ?? 0)} tone="info" />
        <Metric label="Failed Jobs" value={String(jobCounts.failed ?? 0)} tone="risk" />
      </div>
      <Card>
        <CardHeader className="flex flex-row items-center justify-between gap-3">
          <div className="flex items-center gap-2">
            <MessageCircle className="h-4 w-4 text-neutral-500" aria-hidden="true" />
            <CardTitle>Telegram Bot</CardTitle>
          </div>
          <Button variant="secondary" onClick={onOpenTelegram}>
            <Settings className="h-4 w-4" aria-hidden="true" />
            Settings
          </Button>
        </CardHeader>
        <CardContent className="grid gap-3 sm:grid-cols-2">
          <StatusItem label="Bot Token" value={tokenStatus} tone={tokenTone} />
          <StatusItem label="Chat Filter" value={chatStatus} tone={chatTone} />
        </CardContent>
      </Card>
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

function StatusItem({ label, value, tone }: { label: string; value: string; tone: Tone }) {
  return (
    <div className="flex min-h-16 items-center justify-between gap-3 rounded-md border border-neutral-200 px-3 py-2">
      <span className="text-sm text-neutral-500">{label}</span>
      <Badge tone={tone}>{value}</Badge>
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
