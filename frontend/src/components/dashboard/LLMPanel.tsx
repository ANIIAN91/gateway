import { Eye, EyeOff, Save, Send } from "lucide-react";
import { useEffect, useState } from "react";

import type { LLMConfigPayload, LLMConfigResponse, LLMConfigView, MemoryEntry, StatusPayload } from "../../api";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";
import { Input } from "../ui/input";
import { Textarea } from "../ui/textarea";

export function LLMPanel(props: {
  prompt: string;
  reply: string;
  recalledMemories: MemoryEntry[];
  includeMemory: boolean;
  onPrompt: (value: string) => void;
  onIncludeMemory: (value: boolean) => void;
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
    ? "Ready"
    : !status
      ? "Loading"
      : status.llm?.base_url_configured && status.llm?.model_configured && !status.llm?.api_key_configured
        ? "Needs key"
        : "Needs config";
  const runtimeReadyTone = runtimeReady ? "ok" : status ? "warn" : "info";
  const [baseURL, setBaseURL] = useState("");
  const [model, setModel] = useState("");
  const [apiKey, setAPIKey] = useState("");
  const [showKey, setShowKey] = useState(false);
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
    <Card>
      <CardHeader className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <CardTitle>LLM Settings</CardTitle>
        <Badge tone={status?.config?.llm_model ? "ok" : "warn"}>{status?.config?.llm_model ? "Configured" : "Needs config"}</Badge>
      </CardHeader>
      <CardContent className="grid gap-4">
        <div className="grid gap-3 md:grid-cols-3">
          <StatusRow label="Runtime Ready" value={runtimeReadyValue} tone={runtimeReadyTone} />
          <StatusRow label="Runtime Model" value={modelValue} tone={modelTone} />
          <StatusRow label="Base URL Host" value={runtimeHost} tone={runtimeHostTone} />
        </div>

        <div className="grid gap-3 rounded-md border border-neutral-200 p-3">
          <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
            <span className="text-sm font-medium text-neutral-700">LLM Runtime Config</span>
            <div className="flex items-center gap-2">
              {saveState === "saved" ? <span className="text-xs text-emerald-700">Saved</span> : null}
              {saveState === "failed" ? <span className="text-xs text-rose-700">Save failed</span> : null}
              <Button type="button" onClick={saveRuntimeConfig} disabled={busy || !baseURL.trim() || !model.trim()}>
                <Save className="h-4 w-4" aria-hidden="true" />
                Save Config
              </Button>
            </div>
          </div>
          <div className="grid gap-3 lg:grid-cols-2">
            <Field label="Base URL" value={baseURL} onChange={setBaseURL} placeholder="https://code.aniian.com" />
            <Field label="Model" value={model} onChange={setModel} placeholder="gpt-5.5" />
            <label className="grid gap-1 text-sm lg:col-span-2">
              <span className="font-medium text-neutral-700">API Key</span>
              <div className="flex gap-2">
                <Input
                  type={showKey ? "text" : "password"}
                  value={apiKey}
                  onChange={(event) => setAPIKey(event.target.value)}
                  placeholder="Keep current if blank"
                  autoComplete="off"
                />
                <Button type="button" variant="secondary" size="icon" onClick={() => setShowKey((value) => !value)} aria-label={showKey ? "Hide API key" : "Show API key"}>
                  {showKey ? <EyeOff className="h-4 w-4" aria-hidden="true" /> : <Eye className="h-4 w-4" aria-hidden="true" />}
                </Button>
              </div>
            </label>
          </div>
        </div>

      </CardContent>
    </Card>
  );
}

function StatusRow({ label, value, tone }: { label: string; value: string; tone: "ok" | "warn" | "info" }) {
  return (
    <div className="flex min-h-16 items-center justify-between gap-3 rounded-md border border-neutral-200 px-3 py-2">
      <span className="text-sm text-neutral-500">{label}</span>
      <Badge tone={tone}>{value}</Badge>
    </div>
  );
}

function Field({ label, value, onChange, placeholder }: { label: string; value: string; onChange: (value: string) => void; placeholder: string }) {
  return (
    <label className="grid gap-1 text-sm">
      <span className="font-medium text-neutral-700">{label}</span>
      <Input value={value} onChange={(event) => onChange(event.target.value)} placeholder={placeholder} autoComplete="off" />
    </label>
  );
}
