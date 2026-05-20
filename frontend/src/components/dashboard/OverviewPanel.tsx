import { RefreshCw } from "lucide-react";

import type { Job, S3ConfigPayload, S3ConfigResponse, S3ConfigView, StatusPayload } from "../../api";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";
import { S3BackupSettingsCard } from "./BackupPanel";
import { TelegramSettingsCard } from "./TelegramPanel";
import type { Tone } from "./task-tone";

export function OverviewPanel({
  status,
  counts,
  jobs,
  onScan,
  busy,
  s3Config,
  onSaveS3Config,
  onQueueS3BackupCheck,
}: {
  status: StatusPayload | null;
  counts: Record<string, number>;
  jobs: Job[];
  onScan: () => void;
  busy: boolean;
  s3Config: S3ConfigView | null;
  onSaveS3Config: (config: S3ConfigPayload) => Promise<S3ConfigResponse>;
  onQueueS3BackupCheck: (input: string) => Promise<void>;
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
      <TelegramSettingsCard status={status} />
      <S3BackupSettingsCard
        status={status}
        s3Config={s3Config}
        busy={busy}
        onSaveConfig={onSaveS3Config}
        onQueueEvidenceCheck={onQueueS3BackupCheck}
      />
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
