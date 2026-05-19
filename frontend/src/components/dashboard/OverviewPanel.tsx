import { RefreshCw } from "lucide-react";

import type { AuditLog, Job } from "../../api";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";
import type { Tone } from "./task-tone";

export function OverviewPanel({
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
