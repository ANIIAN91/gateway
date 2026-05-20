import { Bot, Globe2, Layers } from "lucide-react";

import type { AgentDescriptor } from "../../api";
import { Button } from "../ui/button";

type MemoryScopeKind = "all" | "global" | "agent";

export type AgentMemoryScopeOption = {
  value: string;
  label: string;
  kind: MemoryScopeKind;
};

export function AgentMemoryScopeButtons({
  agents,
  value,
  onChange,
  label = "Agent Scope",
  includeAll = false,
}: {
  agents: AgentDescriptor[];
  value: string;
  onChange: (value: string) => void;
  label?: string;
  includeAll?: boolean;
}) {
  return (
    <div className="grid gap-2">
      <span className="text-sm font-medium text-neutral-700">{label}</span>
      <div className="flex flex-wrap gap-2">
        {agentMemoryScopeOptions(agents, { includeAll }).map((option) => {
          const Icon = option.kind === "all" ? Layers : option.kind === "global" ? Globe2 : Bot;
          return (
            <Button
              key={option.value || "all"}
              type="button"
              variant={value === option.value ? "default" : "secondary"}
              className="max-w-full justify-start sm:max-w-64"
              onClick={() => onChange(option.value)}
            >
              <Icon className="h-4 w-4 shrink-0" aria-hidden="true" />
              <span className="truncate">{option.label}</span>
            </Button>
          );
        })}
      </div>
    </div>
  );
}

export function agentMemoryScopeOptions(agents: AgentDescriptor[], { includeAll = false }: { includeAll?: boolean } = {}) {
  const seen = new Set(["global"]);
  const options: AgentMemoryScopeOption[] = includeAll ? [{ value: "", label: "All Memory", kind: "all" }] : [];
  options.push({ value: "global", label: "Global", kind: "global" });
  for (const agent of agents) {
    const value = agent.memory_scope?.trim() || `agent:${agent.id}`;
    if (seen.has(value)) continue;
    seen.add(value);
    options.push({ value, label: agent.name, kind: "agent" });
  }
  return options;
}
