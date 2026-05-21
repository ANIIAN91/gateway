export type Tone = "ok" | "warn" | "risk" | "info";

export function taskTone(status: string): Tone {
  if (["risk", "overdue", "failed", "stale"].includes(status)) return "risk";
  if (["waiting_confirm", "waiting_evidence", "snoozed"].includes(status)) return "warn";
  if (["auto_done", "user_done"].includes(status)) return "ok";
  return "info";
}

export function taskStatusLabel(status: string): string {
  const labels: Record<string, string> = {
    scheduled: "Scheduled",
    active: "Active",
    auto_running: "Running automatically",
    auto_done: "Completed by automation",
    user_done: "Completed by user",
    waiting_confirm: "Waiting for confirmation",
    waiting_evidence: "Waiting for evidence",
    stale: "Needs refresh",
    risk: "Needs attention",
    overdue: "Overdue",
    failed: "Failed",
    snoozed: "Snoozed",
    cancelled: "Cancelled",
  };
  return labels[status] ?? status.replaceAll("_", " ");
}
