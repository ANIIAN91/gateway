import { CloudUpload, Eye, EyeOff, Save } from "lucide-react";
import { useEffect, useState } from "react";

import type { S3ConfigPayload, S3ConfigResponse, S3ConfigView, StatusPayload } from "../../api";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "../ui/card";
import { Input } from "../ui/input";

export function S3BackupAgentSettingsCard({
  status,
  s3Config,
  busy = false,
  onSaveConfig,
}: {
  status: StatusPayload | null;
  s3Config?: S3ConfigView | null;
  busy?: boolean;
  onSaveConfig: (config: S3ConfigPayload) => Promise<S3ConfigResponse>;
}) {
  const s3 = status?.backup?.s3;
  const ready = s3?.ready === true;
  const [endpoint, setEndpoint] = useState("");
  const [bucket, setBucket] = useState("");
  const [region, setRegion] = useState("");
  const [prefix, setPrefix] = useState("");
  const [accessKeyID, setAccessKeyID] = useState("");
  const [secretAccessKey, setSecretAccessKey] = useState("");
  const [showSecret, setShowSecret] = useState(false);
  const [saveState, setSaveState] = useState<"idle" | "saved" | "sync-failed" | "failed">("idle");
  const [loadedConfigKey, setLoadedConfigKey] = useState("");

  useEffect(() => {
    if (!s3Config) return;
    const configKey = JSON.stringify(s3Config);
    if (configKey === loadedConfigKey) return;
    setEndpoint(s3Config.endpoint);
    setBucket(s3Config.bucket);
    setRegion(s3Config.region);
    setPrefix(s3Config.prefix);
    setLoadedConfigKey(configKey);
  }, [s3Config, loadedConfigKey]);

  async function saveRuntimeConfig() {
    setSaveState("idle");
    try {
      const response = await onSaveConfig(buildSavePayload(endpoint, bucket, region, prefix, accessKeyID, secretAccessKey));
      setAccessKeyID("");
      setSecretAccessKey("");
      setSaveState(response.python_executor_sync_error ? "sync-failed" : "saved");
    } catch {
      setSaveState("failed");
    }
  }

  return (
    <Card>
      <CardHeader className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <CardTitle>S3 Backup Server Agent</CardTitle>
        <Badge tone={ready ? "ok" : "warn"}>{ready ? "Ready" : "Needs config"}</Badge>
      </CardHeader>
      <CardContent className="grid gap-4">
        <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
          <StatusRow label="Endpoint" value={s3?.endpoint_host || "Missing"} tone={s3?.endpoint_configured ? "ok" : "warn"} />
          <StatusRow label="Bucket" value={s3?.bucket_configured ? "Configured" : "Missing"} tone={s3?.bucket_configured ? "ok" : "warn"} />
          <StatusRow label="Access Key" value={s3?.access_key_id_configured ? "Configured" : "Missing"} tone={s3?.access_key_id_configured ? "ok" : "warn"} />
          <StatusRow label="Secret Key" value={s3?.secret_access_key_configured ? "Configured" : "Missing"} tone={s3?.secret_access_key_configured ? "ok" : "warn"} />
        </div>

        <div className="grid gap-3 rounded-md border border-neutral-200 p-3">
          <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
            <span className="text-sm font-medium text-neutral-700">S3 Runtime Config</span>
            <div className="flex items-center gap-2">
              {saveState === "saved" ? <span className="text-xs text-emerald-700">Saved</span> : null}
              {saveState === "sync-failed" ? <span className="text-xs text-amber-700">Saved, executor sync failed</span> : null}
              {saveState === "failed" ? <span className="text-xs text-rose-700">Save failed</span> : null}
              <Button type="button" onClick={saveRuntimeConfig} disabled={busy}>
                <Save className="h-4 w-4" aria-hidden="true" />
                Save Config
              </Button>
            </div>
          </div>

          <div className="grid gap-3 lg:grid-cols-2">
            <Field label="Endpoint URL" value={endpoint} onChange={setEndpoint} placeholder="https://s3.example.com" />
            <Field label="Bucket" value={bucket} onChange={setBucket} placeholder="researchops-backups" />
            <Field label="Region" value={region} onChange={setRegion} placeholder="Optional" />
            <Field label="Prefix" value={prefix} onChange={setPrefix} placeholder="Optional, e.g. daily/" />
            <Field label="Access Key ID" value={accessKeyID} onChange={setAccessKeyID} placeholder={s3?.access_key_id_configured ? "Keep current if blank" : "Access key id"} />
            <label className="grid gap-1 text-sm">
              <span className="font-medium text-neutral-700">Secret Access Key</span>
              <div className="flex gap-2">
                <Input
                  type={showSecret ? "text" : "password"}
                  value={secretAccessKey}
                  onChange={(event) => setSecretAccessKey(event.target.value)}
                  placeholder={s3?.secret_access_key_configured ? "Keep current if blank" : "Secret access key"}
                  autoComplete="off"
                />
                <Button type="button" variant="secondary" size="icon" onClick={() => setShowSecret((value) => !value)} aria-label={showSecret ? "Hide secret access key" : "Show secret access key"}>
                  {showSecret ? <EyeOff className="h-4 w-4" aria-hidden="true" /> : <Eye className="h-4 w-4" aria-hidden="true" />}
                </Button>
              </div>
            </label>
          </div>
        </div>

        <div className="flex items-start gap-2 rounded-md border border-sky-200 bg-sky-50 p-3 text-sm text-sky-900">
          <CloudUpload className="mt-0.5 h-4 w-4 shrink-0" aria-hidden="true" />
          <span>Saved credentials stay in the ignored .env file. Status responses return only readiness flags and non-secret target fields.</span>
        </div>
      </CardContent>
    </Card>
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

function StatusRow({ label, value, tone }: { label: string; value: string; tone: "ok" | "warn" }) {
  return (
    <div className="flex min-h-16 items-center justify-between gap-3 rounded-md border border-neutral-200 px-3 py-2">
      <span className="text-sm text-neutral-500">{label}</span>
      <Badge tone={tone}>{value}</Badge>
    </div>
  );
}

function buildSavePayload(endpoint: string, bucket: string, region: string, prefix: string, accessKeyID: string, secretAccessKey: string): S3ConfigPayload {
  const payload: S3ConfigPayload = {
    endpoint: endpoint.trim(),
    bucket: bucket.trim(),
    region: region.trim(),
    prefix: prefix.trim(),
  };
  if (accessKeyID.trim()) {
    payload.access_key_id = accessKeyID.trim();
  }
  if (secretAccessKey.trim()) {
    payload.secret_access_key = secretAccessKey.trim();
  }
  return payload;
}
