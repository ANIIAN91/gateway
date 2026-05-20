import { Clipboard, Send } from "lucide-react";
import { useMemo, useState } from "react";

import type { StatusPayload } from "../../api";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";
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
      <LLMSettingsCard status={props.status} />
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

export function LLMSettingsCard({ status }: { status: StatusPayload | null }) {
  const runtimeModel = status?.config?.llm_model ?? "";
  const modelValue = runtimeModel || (status ? "Missing" : "Loading");
  const modelTone = runtimeModel ? "ok" : status ? "warn" : "info";
  const command = useMemo(() => buildRuntimeCommand(), []);
  const [copyState, setCopyState] = useState<"idle" | "copied" | "failed">("idle");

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
      <CardHeader>
        <CardTitle>LLM Settings</CardTitle>
      </CardHeader>
      <CardContent className="grid gap-3">
        <StatusRow label="Runtime Model" value={modelValue} tone={modelTone} />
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

function buildRuntimeCommand() {
  return [
    "make llm-check",
    "make local-stop",
    "make acceptance-live CHECK_LLM=1 PYTHON=.venv/bin/python",
  ].join("\n");
}
