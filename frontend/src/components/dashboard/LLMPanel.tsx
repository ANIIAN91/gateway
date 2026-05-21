import { Send } from "lucide-react";
import { useEffect, useState } from "react";

import type { LLMConfigPayload, LLMConfigResponse, LLMConfigView, MemoryEntry, StatusPayload } from "../../api";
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

export type LLMProvider = "openai-compatible" | "openai-responses" | "local-codex";

export function buildLLMConfigPayload(
  provider: LLMProvider,
  fields: {
    baseURL: string;
    model: string;
    codexCommand: string;
    codexWorkdir: string;
    apiKey: string;
  },
): LLMConfigPayload {
  if (provider === "local-codex") {
    return {
      provider,
      model: fields.model.trim(),
      codex_command: fields.codexCommand.trim(),
      codex_workdir: fields.codexWorkdir.trim(),
    };
  }
  const payload: LLMConfigPayload = {
    provider,
    base_url: fields.baseURL.trim(),
    model: fields.model.trim(),
  };
  if (fields.apiKey.trim()) {
    payload.api_key = fields.apiKey.trim();
  }
  return payload;
}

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
  const runtimeProvider = status?.llm?.provider ?? "openai-compatible";
  const providerValue =
    runtimeProvider === "local-codex"
      ? "Local Codex"
      : runtimeProvider === "openai-responses"
        ? "OpenAI Responses"
        : "OpenAI Chat";
  const runtimeModel = status?.config?.llm_model ?? "";
  const modelValue = runtimeModel || (runtimeProvider === "local-codex" ? "Codex default" : status ? "Missing" : "Loading");
  const modelTone = runtimeModel || runtimeProvider === "local-codex" ? "ok" : status ? "warn" : "info";
  const runtimeReady = status?.llm?.ready === true;
  const runtimeHost = status?.llm?.base_url_host || (status ? "Missing" : "Loading");
  const runtimeHostTone = !status ? "info" : runtimeHost && runtimeHost !== "Missing" && runtimeHost !== "invalid" ? "ok" : "warn";
  const codexValue = status?.llm?.codex_available ? "Available" : status ? "Missing" : "Loading";
  const codexTone = status?.llm?.codex_available ? "ok" : status ? "warn" : "info";
  const runtimeReadyValue = runtimeReady
    ? "Configured locally"
    : !status
      ? "Loading"
      : runtimeProvider === "local-codex" && !status.llm?.codex_available
        ? "Needs Codex"
        : status.llm?.base_url_configured && status.llm?.model_configured && !status.llm?.api_key_configured
        ? "Needs key"
        : "Needs config";
  const runtimeReadyTone = runtimeReady ? "ok" : status ? "warn" : "info";
  const initialProvider = normalizeProviderForForm(llmConfig?.provider ?? runtimeProvider);
  const [provider, setProvider] = useState<LLMProvider>(initialProvider);
  const [baseURL, setBaseURL] = useState(llmConfig?.base_url ?? "");
  const [model, setModel] = useState(llmConfig?.model ?? runtimeModel);
  const [codexCommand, setCodexCommand] = useState(llmConfig?.codex_command || status?.llm?.codex_command || "codex");
  const [codexWorkdir, setCodexWorkdir] = useState(llmConfig?.codex_workdir || "..");
  const [apiKey, setAPIKey] = useState("");
  const [loadedConfigKey, setLoadedConfigKey] = useState(llmConfig ? JSON.stringify(llmConfig) : "");
  const [saveState, setSaveState] = useState<"idle" | "saved" | "failed">("idle");

  useEffect(() => {
    if (!llmConfig) return;
    const configKey = JSON.stringify(llmConfig);
    if (configKey === loadedConfigKey) return;
    setProvider(normalizeProviderForForm(llmConfig.provider));
    setBaseURL(llmConfig.base_url);
    setModel(llmConfig.model);
    setCodexCommand(llmConfig.codex_command || "codex");
    setCodexWorkdir(llmConfig.codex_workdir || "..");
    setLoadedConfigKey(configKey);
  }, [llmConfig, loadedConfigKey]);

  async function saveRuntimeConfig() {
    setSaveState("idle");
    try {
      const payload = buildLLMConfigPayload(provider, { baseURL, model, codexCommand, codexWorkdir, apiKey });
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
      badgeTone={runtimeReady ? "ok" : "warn"}
      badgeLabel={runtimeReady ? "Configured" : "Needs config"}
    >
        <DashboardStatusGrid columns="three">
          <StatusRow label="Local Config Status" value={runtimeReadyValue} tone={runtimeReadyTone} />
          <StatusRow label="Provider" value={providerValue} tone={runtimeReady ? "ok" : "info"} />
          <StatusRow label="Runtime Model" value={modelValue} tone={modelTone} />
          {runtimeProvider === "local-codex" ? (
            <StatusRow label="Codex CLI" value={codexValue} tone={codexTone} />
          ) : (
            <StatusRow label="Base URL Host" value={runtimeHost} tone={runtimeHostTone} />
          )}
        </DashboardStatusGrid>

        <DashboardConfigSection
          title="LLM Runtime Config"
          state={saveState}
          labels={{ saved: "Saved", failed: "Save failed" }}
          onSave={saveRuntimeConfig}
          disabled={busy || (provider === "local-codex" ? !codexCommand.trim() : !baseURL.trim() || !model.trim())}
        >
          <div className="flex flex-wrap gap-2">
            <Button type="button" variant={provider === "openai-compatible" ? "default" : "secondary"} onClick={() => setProvider("openai-compatible")}>
              OpenAI (/v1/chat/completions)
            </Button>
            <Button type="button" variant={provider === "openai-responses" ? "default" : "secondary"} onClick={() => setProvider("openai-responses")}>
              OpenAI Responses (/v1/responses)
            </Button>
            <Button type="button" variant={provider === "local-codex" ? "default" : "secondary"} onClick={() => setProvider("local-codex")}>
              Local Codex
            </Button>
          </div>
          {provider === "local-codex" ? (
            <div className="grid gap-3 lg:grid-cols-2">
              <Field label="Codex Command" value={codexCommand} onChange={setCodexCommand} placeholder="codex" />
              <Field label="Codex Workdir" value={codexWorkdir} onChange={setCodexWorkdir} placeholder=".." />
              <Field label="Model" value={model} onChange={setModel} placeholder="Keep blank to use Codex default" />
            </div>
          ) : (
            <div className="grid gap-3 lg:grid-cols-2">
              <Field label="Base URL" value={baseURL} onChange={setBaseURL} placeholder="https://code.aniian.com" />
              <Field label="Model" value={model} onChange={setModel} placeholder="gpt-5.5" />
              <div className="lg:col-span-2">
                <DashboardSecretField label="API Key" value={apiKey} onChange={setAPIKey} placeholder="Keep current if blank" secretName="API key" />
              </div>
            </div>
          )}
        </DashboardConfigSection>

    </DashboardSettingsCard>
  );
}

function normalizeProviderForForm(provider: string): LLMProvider {
  if (provider === "local-codex") return "local-codex";
  if (provider === "openai-responses") return "openai-responses";
  return "openai-compatible";
}
