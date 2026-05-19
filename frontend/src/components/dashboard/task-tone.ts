export type Tone = "ok" | "warn" | "risk" | "info";

export function taskTone(status: string): Tone {
  if (["risk", "overdue", "failed", "stale"].includes(status)) return "risk";
  if (["waiting_confirm", "waiting_evidence", "snoozed"].includes(status)) return "warn";
  if (["auto_done", "user_done"].includes(status)) return "ok";
  return "info";
}
