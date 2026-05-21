import { Send } from "lucide-react";
import { useEffect, useState } from "react";

import type { AgentDescriptor, LLMConfigPayload, LLMConfigResponse, LLMConfigView, MemoryEntry, StatusPayload } from "../../api";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";
import { Textarea } from "../ui/textarea";
import {
  DashboardConfigSection,
  DashboardSecretField,
  DashboardSettingsCard,
  DashboardStatusGrid,
  DashboardStatusRow as StatusRow,
  DashboardTextField as Field,
} from "./DashboardPrimitives";
import { AgentMemoryScopeButtons } from "./MemoryScopeControls";

export function LLMPanel(props: {
  agents: AgentDescriptor[];
  prompt: string;
  reply: string;
  recalledMemories: MemoryEntry[];
  includeMemory: boolean;
  memoryScope: string;
  onPrompt: (value: string) => void;
  onIncludeMemory: (value: boolean) => void;
  onMemoryScope: (value: string) => void;
  onSend: () => void;
  status: StatusPayload | null;
  llmConfig: LLMConfigView | null;
  onSaveConfig: (config: LLMConfigPayload) => Promise<LLMConfigResponse>;
  busy: boolean;
}) {
  return (
    <div className="grid gap-4">
      <LLMSettingsCard status={props.status} llmConfig={props.llmConfig} busy={props.busy} onSaveConfig={props.onSaveConfig} />
      <Card>
        <CardHeader>
          <CardTitle>LLM Chat</CardTitle>
        </CardHeader>
        <CardContent className="grid gap-3">
          <Textarea value={props.prompt} onChange={(event) => props.onPrompt(event.target.value)} placeholder="Prompt" />
          <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <label className="flex items-center gap-2 text-sm text-neutral-700">
              <input
                type="checkbox"
                className="h-4 w-4 rounded border-neutral-300 text-neutral-950"
                checked={props.includeMemory}
                onChange={(event) => props.onIncludeMemory(event.target.checked)}
              />
              Use Memory
            </label>
            <Button onClick={props.onSend} disabled={props.busy}>
              <Send className="h-4 w-4" aria-hidden="true" />
              Send
            </Button>
          </div>
          {props.includeMemory ? (
            <AgentMemoryScopeButtons
              agents={props.agents}
              value={props.memoryScope}
              onChange={props.onMemoryScope}
              label="Memory Scope"
              includeAll
            />
          ) : null}
          {props.reply ? <pre className="whitespace-pre-wrap rounded-md bg-neutral-950 p-3 text-sm text-neutral-50">{props.reply}</pre> : null}
          {props.recalledMemories.length > 0 ? <RecalledMemoryList memories={props.recalledMemories} /> : null}
        </CardContent>
      </Card>
    </div>
  );
}

function RecalledMemoryList({ memories }: { memories: MemoryEntry[] }) {
  return (
    <div className="grid gap-2 rounded-md border border-neutral-200 px-3 py-3">
      <div className="flex items-center justify-between gap-3">
        <span className="text-sm font-medium text-neutral-700">Recalled Memory</span>
        <Badge tone="info">{memories.length}</Badge>
      </div>
      <div className="grid gap-2">
        {memories.map((memory) => (
          <div key={memory.id} className="grid gap-1 rounded-md bg-neutral-50 px-3 py-2">
            <div className="flex flex-wrap items-center gap-2">
              <span className="text-sm font-medium text-neutral-950">{memory.title}</span>
              <Badge tone="info">{memory.scope}</Badge>
              <Badge tone="info">{memory.kind}</Badge>
            </div>
            <div className="max-h-10 overflow-hidden text-xs text-neutral-600">{memory.content}</div>
          </div>
        ))}
      </div>
    </div>
  );
}

export function LLMSettingsCard({
  status,
  llmConfig,
  busy = false,
  onSaveConfig,
}: {
  status: StatusPayload | null;
  llmConfig?: LLMConfigView | null;
  busy?: boolean;
  onSaveConfig: (config: LLMConfigPayload) => Promise<LLMConfigResponse>;
}) {
  const runtimeModel = status?.config?.llm_model ?? "";
  const modelValue = runtimeModel || (status ? "Missing" : "Loading");
  const modelTone = runtimeModel ? "ok" : status ? "warn" : "info";
  const runtimeReady = status?.llm?.ready === true;
  const runtimeHost = status?.llm?.base_url_host || (status ? "Missing" : "Loading");
  const runtimeHostTone = !status ? "info" : runtimeHost && runtimeHost !== "Missing" && runtimeHost !== "invalid" ? "ok" : "warn";
  const runtimeReadyValue = runtimeReady
    ? "Configured locally"
    : !status
      ? "Loading"
      : status.llm?.base_url_configured && status.llm?.model_configured && !status.llm?.api_key_configured
        ? "Needs key"
        : "Needs config";
  const runtimeReadyTone = runtimeReady ? "ok" : status ? "warn" : "info";
  const [baseURL, setBaseURL] = useState("");
  const [model, setModel] = useState("");
  const [apiKey, setAPIKey] = useState("");
  const [loadedConfigKey, setLoadedConfigKey] = useState("");
  const [saveState, setSaveState] = useState<"idle" | "saved" | "failed">("idle");

  useEffect(() => {
    if (!llmConfig) return;
    const configKey = JSON.stringify(llmConfig);
    if (configKey === loadedConfigKey) return;
    setBaseURL(llmConfig.base_url);
    setModel(llmConfig.model);
    setLoadedConfigKey(configKey);
  }, [llmConfig, loadedConfigKey]);

  async function saveRuntimeConfig() {
    setSaveState("idle");
    try {
      const payload: LLMConfigPayload = {
        base_url: baseURL.trim(),
        model: model.trim(),
      };
      if (apiKey.trim()) {
        payload.api_key = apiKey.trim();
      }
      await onSaveConfig(payload);
      setAPIKey("");
      setSaveState("saved");
    } catch {
      setSaveState("failed");
    }
  }

  return (
    <DashboardSettingsCard
      title="LLM Settings"
      badgeTone={status?.config?.llm_model ? "ok" : "warn"}
      badgeLabel={status?.config?.llm_model ? "Configured" : "Needs config"}
    >
        <DashboardStatusGrid columns="three">
          <StatusRow label="Local Config Status" value={runtimeReadyValue} tone={runtimeReadyTone} />
          <StatusRow label="Runtime Model" value={modelValue} tone={modelTone} />
          <StatusRow label="Base URL Host" value={runtimeHost} tone={runtimeHostTone} />
        </DashboardStatusGrid>

        <DashboardConfigSection
          title="LLM Runtime Config"
          state={saveState}
          labels={{ saved: "Saved", failed: "Save failed" }}
          onSave={saveRuntimeConfig}
          disabled={busy || !baseURL.trim() || !model.trim()}
        >
          <div className="grid gap-3 lg:grid-cols-2">
            <Field label="Base URL" value={baseURL} onChange={setBaseURL} placeholder="https://code.aniian.com" />
            <Field label="Model" value={model} onChange={setModel} placeholder="gpt-5.5" />
            <div className="lg:col-span-2">
              <DashboardSecretField label="API Key" value={apiKey} onChange={setAPIKey} placeholder="Keep current if blank" secretName="API key" />
            </div>
          </div>
        </DashboardConfigSection>

    </DashboardSettingsCard>
  );
}
