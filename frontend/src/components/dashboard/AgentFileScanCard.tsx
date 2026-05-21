import { Terminal } from "lucide-react";

import type { AgentScanPreviewResponse } from "../../api";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";
import { DashboardCopyValue } from "./DashboardPrimitives";

export function AgentFileScanCard({
  preview,
  onOpenCommands,
}: {
  preview: AgentScanPreviewResponse | null;
  onOpenCommands?: () => void;
}) {
  const hasErrors = (preview?.errors.length ?? 0) > 0;
  const profiles = preview?.profiles ?? [];
  const emptyPreview = preview !== null && profiles.length === 0 && !hasErrors;
  const badgeLabel = preview === null ? "Preview pending" : hasErrors ? "Needs review" : profiles.length > 0 ? "Ready" : "No profiles";
  const badgeTone = hasErrors ? "warn" : profiles.length > 0 ? "ok" : "info";
  return (
    <Card>
      <CardHeader className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <CardTitle>Agent File Scan</CardTitle>
        <Badge tone={badgeTone}>{badgeLabel}</Badge>
      </CardHeader>
      <CardContent className="grid gap-3">
        <div className="grid gap-3 sm:grid-cols-4">
          <StatusCell label="Directory" value={preview?.directory || "Unknown"} />
          <StatusCell label="Files" value={String(preview?.files ?? 0)} />
          <StatusCell label="Valid Files" value={String(preview?.valid ?? 0)} />
          <StatusCell label="Scan Errors" value={String(preview?.skipped ?? 0)} />
        </div>
        {profiles.length > 0 ? (
          <div className="grid gap-2">
            <div className="flex items-center justify-between gap-2">
              <div className="text-sm font-medium text-neutral-700">Detected Profiles</div>
              <Badge tone="info">{profiles.length}</Badge>
            </div>
            {profiles.slice(0, 6).map((profile) => (
              <div key={`${profile.id}-${profile.file}`} className="grid gap-2 rounded-md border border-neutral-200 px-3 py-2 sm:grid-cols-[1fr_auto] sm:items-center">
                <div className="min-w-0">
                  <div className="font-medium text-neutral-950">{profile.name}</div>
                  <div className="truncate text-sm text-neutral-500">{profile.kind} / {profile.capability}</div>
                  <DashboardCopyValue label="Memory Scope" value={profile.memory_scope} copyLabel={`Copy preview memory scope ${profile.name}`} />
                </div>
                <div className="break-all text-xs text-neutral-500">{profile.file}</div>
              </div>
            ))}
          </div>
        ) : null}
        {emptyPreview ? (
          <div className="flex flex-col gap-3 rounded-md border border-dashed border-neutral-300 px-3 py-3 sm:flex-row sm:items-center sm:justify-between">
            <div className="text-sm font-medium text-neutral-700">No profiles detected</div>
            {onOpenCommands ? (
              <Button type="button" variant="secondary" onClick={onOpenCommands}>
                <Terminal className="h-4 w-4" aria-hidden="true" />
                Open Commands
              </Button>
            ) : null}
          </div>
        ) : null}
        {hasErrors ? (
          <div className="grid gap-2">
            {preview?.errors.slice(0, 4).map((item) => (
              <div key={`${item.file ?? "directory"}-${item.error}`} className="rounded-md border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-900">
                <div className="font-medium">{item.file || "Directory"}</div>
                <div>{item.error}</div>
              </div>
            ))}
          </div>
        ) : null}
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
