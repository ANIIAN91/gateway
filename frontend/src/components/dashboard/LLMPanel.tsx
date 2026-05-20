import { Clipboard, Eye, EyeOff, Save, Send } from "lucide-react";
import { useEffect, useMemo, useState } from "react";

import type { LLMConfigPayload, LLMConfigResponse, LLMConfigView, StatusPayload } from "../../api";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";
import { Input } from "../ui/input";
import { Textarea } from "../ui/textarea";

export function LLMPanel(props: {
  prompt: string;
  reply: string;
  onPrompt: (value: string) => void;
  onSend: () => void;
  status: StatusPayload | null;
  busy: boolean;
}) {
  return (
    <div className="grid gap-4">
      <Card>
        <CardHeader>
          <CardTitle>LLM Chat</CardTitle>
        </CardHeader>
        <CardContent className="grid gap-3">
          <Textarea value={props.prompt} onChange={(event) => props.onPrompt(event.target.value)} placeholder="Prompt" />
          <div>
            <Button onClick={props.onSend} disabled={props.busy}>
              <Send className="h-4 w-4" aria-hidden="true" />
              Send
            </Button>
          </div>
          {props.reply ? <pre className="whitespace-pre-wrap rounded-md bg-neutral-950 p-3 text-sm text-neutral-50">{props.reply}</pre> : null}
        </CardContent>
      </Card>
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
  const [baseURL, setBaseURL] = useState("");
  const [model, setModel] = useState("");
  const [apiKey, setAPIKey] = useState("");
  const [showKey, setShowKey] = useState(false);
  const [loadedConfigKey, setLoadedConfigKey] = useState("");
  const [saveState, setSaveState] = useState<"idle" | "saved" | "failed">("idle");
  const command = useMemo(() => buildRuntimeCommand(baseURL, model, apiKey), [baseURL, model, apiKey]);
  const [copyState, setCopyState] = useState<"idle" | "copied" | "failed">("idle");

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

  async function copyRuntimeCommand() {
    setCopyState("idle");
    try {
      await navigator.clipboard.writeText(command);
      setCopyState("copied");
    } catch {
      setCopyState("failed");
    }
  }

  return (
    <Card>
      <CardHeader className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <CardTitle>LLM Settings</CardTitle>
        <Badge tone={status?.config?.llm_model ? "ok" : "warn"}>{status?.config?.llm_model ? "Configured" : "Needs config"}</Badge>
      </CardHeader>
      <CardContent className="grid gap-4">
        <StatusRow label="Runtime Model" value={modelValue} tone={modelTone} />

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

        <div className="grid gap-1">
          <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
            <span className="text-sm font-medium text-neutral-700">Local Check Command</span>
            <div className="flex items-center gap-2">
              {copyState === "copied" ? <span className="text-xs text-emerald-700">Copied</span> : null}
              {copyState === "failed" ? <span className="text-xs text-rose-700">Copy failed</span> : null}
              <Button type="button" variant="secondary" onClick={copyRuntimeCommand}>
                <Clipboard className="h-4 w-4" aria-hidden="true" />
                Copy
              </Button>
            </div>
          </div>
          <pre className="overflow-auto rounded-md bg-neutral-950 p-3 text-xs text-neutral-50">{command}</pre>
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

function buildRuntimeCommand(baseURL: string, model: string, apiKey: string) {
  const lines = [
    `export RESEARCHOPS_LLM_BASE_URL=${shellQuote(baseURL.trim() || "https://code.aniian.com")}`,
    `export RESEARCHOPS_LLM_MODEL=${shellQuote(model.trim() || "gpt-5.5")}`,
  ];
  if (apiKey.trim()) {
    lines.push(`export RESEARCHOPS_LLM_API_KEY=${shellQuote(apiKey.trim())}`);
  }
  lines.push("make llm-check");
  lines.push("make local-stop");
  lines.push("make acceptance-live CHECK_LLM=1 PYTHON=.venv/bin/python");
  return lines.join("\n");
}

function shellQuote(value: string) {
  return `'${value.replace(/'/g, "'\\''")}'`;
}
