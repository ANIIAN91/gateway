import * as React from "react";

import { cn } from "@/lib/utils";

const tones: Record<string, string> = {
  ok: "border-emerald-200 bg-emerald-50 text-emerald-800",
  warn: "border-amber-200 bg-amber-50 text-amber-800",
  risk: "border-rose-200 bg-rose-50 text-rose-800",
  info: "border-sky-200 bg-sky-50 text-sky-800",
};

export function Badge({
  className,
  tone = "info",
  ...props
}: React.HTMLAttributes<HTMLSpanElement> & { tone?: keyof typeof tones }) {
  return (
    <span
      className={cn("inline-flex h-6 items-center rounded-md border px-2 text-xs font-medium", tones[tone], className)}
      {...props}
    />
  );
}
