import { ListChecks, Plus, RefreshCw, XCircle } from "lucide-react";

import type { Capability, Job } from "../../api";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";
import { Input } from "../ui/input";

export function QueuePanel(props: {
  jobs: Job[];
  capabilities: Capability[];
  jobType: string;
  input: string;
  onJobType: (value: string) => void;
  onInput: (value: string) => void;
  onAdd: () => void;
  onCancel: (id: string) => void;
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
          <div className="table-grid grid-cols-[180px_120px_140px_220px_110px] border-b border-neutral-200 px-2 py-2 text-xs font-medium text-neutral-500">
            <span>Type</span>
            <span>Status</span>
            <span>Executor</span>
            <span>Created</span>
            <span>Action</span>
          </div>
          {props.jobs.map((job) => (
            <div key={job.id} className="table-grid grid-cols-[180px_120px_140px_220px_110px] border-b border-neutral-100 px-2 py-3 text-sm">
              <span className="truncate font-medium">{job.job_type}</span>
              <Badge tone={job.status === "pending" ? "warn" : job.status === "failed" ? "risk" : job.status === "canceled" ? "info" : "ok"}>{job.status}</Badge>
              <span>{job.executor}</span>
              <span className="text-neutral-500">{job.created_at}</span>
              {job.status === "pending" ? (
                <Button type="button" variant="secondary" size="icon" onClick={() => props.onCancel(job.id)} disabled={props.busy} aria-label={`Cancel ${job.job_type}`}>
                  <XCircle className="h-4 w-4" aria-hidden="true" />
                </Button>
              ) : (
                <span className="text-neutral-400">-</span>
              )}
            </div>
          ))}
        </div>
      </CardContent>
    </Card>
  );
}
