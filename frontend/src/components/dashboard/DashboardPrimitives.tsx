import type { Tone } from "./task-tone";
import { Badge } from "../ui/badge";
import { Input } from "../ui/input";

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
