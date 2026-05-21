import { Clipboard, Eye, EyeOff, Save } from "lucide-react";
import { useState, type ReactNode } from "react";

import type { Tone } from "./task-tone";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";
import { Input } from "../ui/input";

export type DashboardInlineState = "idle" | "saved" | "created" | "searched" | "scanned" | "copied" | "sync-failed" | "failed";
type DashboardInlineStateLabels = Partial<Record<Exclude<DashboardInlineState, "idle">, string>>;
type DashboardStatusGridColumns = "two" | "three" | "four";

const inlineStateClasses: Record<Exclude<DashboardInlineState, "idle">, string> = {
  saved: "text-emerald-700",
  created: "text-emerald-700",
  searched: "text-emerald-700",
  scanned: "text-emerald-700",
  copied: "text-emerald-700",
  "sync-failed": "text-amber-700",
  failed: "text-rose-700",
};

const statusGridClasses: Record<DashboardStatusGridColumns, string> = {
  two: "grid gap-3 sm:grid-cols-2",
  three: "grid gap-3 md:grid-cols-3",
  four: "grid gap-3 sm:grid-cols-2 xl:grid-cols-4",
};

export function DashboardTextField({
  label,
  value,
  onChange,
  placeholder,
}: {
  label: string;
  value: string;
  onChange: (value: string) => void;
  placeholder: string;
}) {
  return (
    <label className="grid gap-1 text-sm">
      <span className="font-medium text-neutral-700">{label}</span>
      <Input value={value} onChange={(event) => onChange(event.target.value)} placeholder={placeholder} autoComplete="off" />
    </label>
  );
}

export function DashboardStatusRow({
  label,
  value,
  tone,
  tall = false,
}: {
  label: string;
  value: string;
  tone: Tone;
  tall?: boolean;
}) {
  return (
    <div className={`flex ${tall ? "min-h-20" : "min-h-16"} items-center justify-between gap-3 rounded-md border border-neutral-200 px-3 py-2`}>
      <span className="text-sm text-neutral-500">{label}</span>
      <Badge tone={tone}>{value}</Badge>
    </div>
  );
}

export function DashboardStatusGrid({
  columns,
  children,
}: {
  columns: DashboardStatusGridColumns;
  children: ReactNode;
}) {
  return <div className={statusGridClasses[columns]}>{children}</div>;
}

export function DashboardSecretField({
  label,
  value,
  onChange,
  placeholder,
  secretName,
}: {
  label: string;
  value: string;
  onChange: (value: string) => void;
  placeholder: string;
  secretName: string;
}) {
  const [visible, setVisible] = useState(false);
  const action = visible ? "Hide" : "Show";

  return (
    <label className="grid gap-1 text-sm">
      <span className="font-medium text-neutral-700">{label}</span>
      <div className="flex gap-2">
        <Input
          type={visible ? "text" : "password"}
          value={value}
          onChange={(event) => onChange(event.target.value)}
          placeholder={placeholder}
          autoComplete="off"
        />
        <Button type="button" variant="secondary" size="icon" onClick={() => setVisible((value) => !value)} aria-label={`${action} ${secretName}`}>
          {visible ? <EyeOff className="h-4 w-4" aria-hidden="true" /> : <Eye className="h-4 w-4" aria-hidden="true" />}
        </Button>
      </div>
    </label>
  );
}

export function DashboardInlineStateText({
  state,
  labels,
}: {
  state: DashboardInlineState;
  labels: DashboardInlineStateLabels;
}) {
  if (state === "idle") return null;
  const label = labels[state];
  if (!label) return null;
  return <span className={`text-xs ${inlineStateClasses[state]}`}>{label}</span>;
}

export function DashboardCopyValue({
  label,
  value,
  copyLabel,
}: {
  label: string;
  value: string;
  copyLabel: string;
}) {
  const [copyState, setCopyState] = useState<"idle" | "copied" | "failed">("idle");

  async function copyValue() {
    setCopyState("idle");
    try {
      await navigator.clipboard.writeText(value);
      setCopyState("copied");
    } catch {
      setCopyState("failed");
    }
  }

  return (
    <div className="flex flex-wrap items-center gap-2 text-xs text-neutral-500">
      <span>{label}</span>
      <code className="max-w-full overflow-auto rounded bg-neutral-100 px-1.5 py-1 text-neutral-700">{value}</code>
      <DashboardInlineStateText state={copyState} labels={{ copied: "Copied", failed: "Copy failed" }} />
      <Button type="button" variant="secondary" size="icon" aria-label={copyLabel} onClick={() => void copyValue()}>
        <Clipboard className="h-4 w-4" aria-hidden="true" />
      </Button>
    </div>
  );
}

export function DashboardConfigSection({
  title,
  state,
  labels,
  onSave,
  disabled = false,
  children,
}: {
  title: string;
  state: DashboardInlineState;
  labels: DashboardInlineStateLabels;
  onSave: () => void;
  disabled?: boolean;
  children: ReactNode;
}) {
  return (
    <div className="grid gap-3 rounded-md border border-neutral-200 p-3">
      <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <span className="text-sm font-medium text-neutral-700">{title}</span>
        <div className="flex items-center gap-2">
          <DashboardInlineStateText state={state} labels={labels} />
          <Button type="button" onClick={onSave} disabled={disabled}>
            <Save className="h-4 w-4" aria-hidden="true" />
            Save Config
          </Button>
        </div>
      </div>
      {children}
    </div>
  );
}

export function DashboardSettingsCard({
  title,
  badgeTone,
  badgeLabel,
  children,
}: {
  title: string;
  badgeTone: Tone;
  badgeLabel: string;
  children: ReactNode;
}) {
  return (
    <Card>
      <CardHeader className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <CardTitle>{title}</CardTitle>
        <Badge tone={badgeTone}>{badgeLabel}</Badge>
      </CardHeader>
      <CardContent className="grid gap-4">{children}</CardContent>
    </Card>
  );
}
