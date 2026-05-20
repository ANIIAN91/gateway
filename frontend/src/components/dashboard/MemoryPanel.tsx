import { Bot, Globe2, Plus, Search } from "lucide-react";
import { useState } from "react";

import type { AgentDescriptor, CreateMemoryPayload, MemoryEntry, MemorySearchFilters, StatusPayload } from "../../api";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";
import { Textarea } from "../ui/textarea";
import { DashboardInlineStateText, DashboardTextField as Field } from "./DashboardPrimitives";

export function MemoryPanel({
  status,
  agents,
  memories,
  busy,
  onCreateMemory,
  onSearchMemories,
}: {
  status: StatusPayload | null;
  agents: AgentDescriptor[];
  memories: MemoryEntry[];
  busy: boolean;
  onCreateMemory: (memory: CreateMemoryPayload) => Promise<void>;
  onSearchMemories: (query: string, filters?: MemorySearchFilters) => Promise<void>;
}) {
  const [scope, setScope] = useState("global");
  const [kind, setKind] = useState("note");
  const [title, setTitle] = useState("");
  const [content, setContent] = useState("");
  const [tags, setTags] = useState("");
  const [query, setQuery] = useState("");
  const [searchScope, setSearchScope] = useState("");
  const [searchKind, setSearchKind] = useState("");
  const [state, setState] = useState<"idle" | "saved" | "searched" | "failed">("idle");
  const scopeOptions = memoryScopeOptions(agents);

  function selectScope(nextScope: string) {
    setScope(nextScope);
    setSearchScope(nextScope);
  }

  async function createMemory() {
    if (!content.trim()) return;
    setState("idle");
    try {
      await onCreateMemory({
        scope: scope.trim() || "global",
        kind: kind.trim() || "note",
        title: title.trim(),
        content: content.trim(),
        tags: splitTags(tags),
        source: "web-ui",
      });
      setTitle("");
      setContent("");
      setTags("");
      setState("saved");
    } catch {
      setState("failed");
    }
  }

  async function searchMemories() {
    setState("idle");
    try {
      await onSearchMemories(query, { scope: searchScope, kind: searchKind });
      setState("searched");
    } catch {
      setState("failed");
    }
  }

  return (
    <div className="grid gap-4">
      <Card>
        <CardHeader className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
          <CardTitle>Memory Core</CardTitle>
          <div className="flex flex-wrap items-center gap-2">
            <Badge tone={status?.memory.ready ? "ok" : "warn"}>{status?.memory.backend ?? "sqlite"}</Badge>
            <Badge tone="info">{status?.memory.search ?? "keyword"}</Badge>
            <Badge tone="info">{status?.memory.total ?? memories.length}</Badge>
          </div>
        </CardHeader>
        <CardContent className="grid gap-3">
          <div className="grid gap-2">
            <span className="text-sm font-medium text-neutral-700">Agent Scope</span>
            <div className="flex flex-wrap gap-2">
              {scopeOptions.map((option) => {
                const Icon = option.kind === "global" ? Globe2 : Bot;
                return (
                  <Button
                    key={option.value}
                    type="button"
                    variant={scope === option.value ? "default" : "secondary"}
                    className="max-w-full justify-start sm:max-w-64"
                    onClick={() => selectScope(option.value)}
                  >
                    <Icon className="h-4 w-4 shrink-0" aria-hidden="true" />
                    <span className="truncate">{option.label}</span>
                  </Button>
                );
              })}
            </div>
          </div>
          <div className="grid gap-3 lg:grid-cols-[150px_150px_1fr]">
            <Field label="Scope" value={scope} onChange={setScope} placeholder="global" />
            <Field label="Kind" value={kind} onChange={setKind} placeholder="note" />
            <Field label="Title" value={title} onChange={setTitle} placeholder="Deployment preference" />
          </div>
          <label className="grid gap-1 text-sm">
            <span className="font-medium text-neutral-700">Content</span>
            <Textarea value={content} onChange={(event) => setContent(event.target.value)} placeholder="Remember that..." rows={5} />
          </label>
          <div className="grid gap-3 lg:grid-cols-[1fr_auto] lg:items-end">
            <Field label="Tags" value={tags} onChange={setTags} placeholder="agent,operations" />
            <div className="flex items-center gap-2">
              <DashboardInlineStateText state={state} labels={{ saved: "Saved", failed: "Failed" }} />
              <Button type="button" onClick={() => void createMemory()} disabled={busy || !content.trim()}>
                <Plus className="h-4 w-4" aria-hidden="true" />
                Remember
              </Button>
            </div>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
          <CardTitle>Memory Search</CardTitle>
          <DashboardInlineStateText state={state} labels={{ searched: "Searched" }} />
        </CardHeader>
        <CardContent className="grid gap-3">
          <div className="grid gap-3 lg:grid-cols-[1fr_150px_150px_auto] lg:items-end">
            <Field label="Query" value={query} onChange={setQuery} placeholder="s3 backup agent" />
            <Field label="Scope Filter" value={searchScope} onChange={setSearchScope} placeholder="global" />
            <Field label="Kind Filter" value={searchKind} onChange={setSearchKind} placeholder="decision" />
            <Button type="button" variant="secondary" onClick={() => void searchMemories()} disabled={busy}>
              <Search className="h-4 w-4" aria-hidden="true" />
              Search
            </Button>
          </div>
          <div className="grid gap-2">
            {memories.length === 0 ? (
              <div className="rounded-md border border-neutral-200 px-3 py-3 text-sm text-neutral-500">No memories</div>
            ) : (
              memories.map((memory) => <MemoryRow key={memory.id} memory={memory} />)
            )}
          </div>
        </CardContent>
      </Card>
    </div>
  );
}

function MemoryRow({ memory }: { memory: MemoryEntry }) {
  return (
    <div className="grid gap-2 rounded-md border border-neutral-200 px-3 py-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="font-medium text-neutral-950">{memory.title}</div>
        <div className="flex flex-wrap gap-2">
          <Badge tone="info">{memory.scope}</Badge>
          <Badge tone="info">{memory.kind}</Badge>
        </div>
      </div>
      <div className="whitespace-pre-wrap text-sm text-neutral-700">{memory.content}</div>
      {memory.tags.length > 0 ? <div className="text-xs text-neutral-500">{memory.tags.join(", ")}</div> : null}
    </div>
  );
}

function splitTags(raw: string) {
  return raw.split(",").map((tag) => tag.trim()).filter(Boolean);
}

function memoryScopeOptions(agents: AgentDescriptor[]) {
  const seen = new Set(["global"]);
  return [
    { value: "global", label: "Global", kind: "global" as const },
    ...agents.flatMap((agent) => {
      const value = `agent:${agent.id}`;
      if (seen.has(value)) return [];
      seen.add(value);
      return [{ value, label: agent.name, kind: "agent" as const }];
    }),
  ];
}
