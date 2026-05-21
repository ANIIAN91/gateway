const API_BASE = import.meta.env.VITE_GATEWAY_API_URL ?? "http://127.0.0.1:18789";

export type Task = {
  id: string;
  title: string;
  status: string;
  due_at?: string;
  created_at: string;
};

export type Job = {
  id: string;
  job_type: string;
  status: string;
  executor: string;
  created_at: string;
};

export type AuditLog = {
  id: string;
  actor: string;
  action: string;
  target_type: string;
  decision: string;
  reason: string;
  created_at: string;
};

export type Capability = {
  job_type: string;
  description: string;
};

export type AgentDescriptor = {
  id: string;
  name: string;
  kind: string;
  capability: string;
  status: string;
  tone: "ok" | "warn" | "risk" | "info";
  ready: boolean;
  configured: boolean;
  available: boolean;
  planned: boolean;
  custom?: boolean;
  config_route?: string;
  work_route?: string;
  job_type?: string;
  memory_scope?: string;
};

export type AgentProfile = {
  id: string;
  name: string;
  kind: string;
  capability: string;
  status: string;
  tone: "ok" | "warn" | "risk" | "info";
  enabled: boolean;
  created_at: string;
  updated_at: string;
};

export type MemoryEntry = {
  id: string;
  scope: string;
  kind: string;
  title: string;
  content: string;
  tags: string[];
  source: string;
  created_at: string;
  updated_at: string;
  last_recalled_at?: string;
};

export type CreateMemoryPayload = {
  scope?: string;
  kind: string;
  title: string;
  content: string;
  tags: string[];
  source?: string;
};

export type MemorySearchFilters = {
  scope?: string;
  kind?: string;
};

export type ChatResponse = {
  message: string;
  memories: MemoryEntry[];
};

export type AgentScanResponse = {
  directory: string;
  files: number;
  valid: number;
  imported: number;
  updated: number;
  skipped: number;
  errors: Array<{ file?: string; error: string }>;
  agent_profiles: AgentProfile[];
};

export type AgentScanPreviewResponse = {
  directory: string;
  files: number;
  valid: number;
  skipped: number;
  errors: Array<{ file?: string; error: string }>;
  profiles: Array<{
    id: string;
    name: string;
    kind: string;
    capability: string;
    file: string;
    memory_scope: string;
  }>;
};

export type AgentsResponse = {
  agents: AgentDescriptor[];
  executor?: string;
  executor_error?: string;
  registry_error?: string;
};

export type CreateAgentPayload = {
  name: string;
  kind: string;
  capability: string;
};

export type UpdateAgentPayload = CreateAgentPayload;

export type StatusCounts = {
  total: number;
  by_status: Record<string, number>;
};

export type StatusPayload = {
  ok: boolean;
  health?: {
    ok: boolean;
    missing_tables: string[];
    error?: string;
  };
  config?: {
    name: string;
    timezone: string;
    llm_provider: string;
    llm_model: string;
    python_executor_url: string;
  };
  tasks: StatusCounts;
  queue: StatusCounts & {
    worker: {
      enabled: boolean;
      interval_seconds: number;
      batch_size: number;
    };
  };
  llm: {
    provider: string;
    base_url_configured: boolean;
    base_url_host: string;
    api_key_configured: boolean;
    model_configured: boolean;
    model: string;
    codex_command?: string;
    codex_available: boolean;
    ready: boolean;
  };
  memory: {
    total: number;
    by_kind: Record<string, number>;
    backend: string;
    ready: boolean;
    search: string;
    work_route: string;
  };
  telegram: {
    bot_token_configured: boolean;
    chat_id_configured: boolean;
  };
  backup: {
    s3: {
      endpoint_configured: boolean;
      endpoint_host: string;
      bucket_configured: boolean;
      bucket?: string;
      region_configured: boolean;
      region?: string;
      prefix_configured: boolean;
      prefix?: string;
      access_key_id_configured: boolean;
      secret_access_key_configured: boolean;
      ready: boolean;
    };
  };
  ops: {
    bitwarden: {
      ssh_auth_sock_configured: boolean;
      ssh_auth_sock_path?: string;
      ssh_auth_sock_exists: boolean;
      ssh_auth_sock_is_socket: boolean;
      bw_session_configured: boolean;
      bw_cli_available: boolean;
      ready: boolean;
    };
  };
};

export type S3ConfigView = {
  endpoint: string;
  bucket: string;
  region: string;
  prefix: string;
};

export type LLMConfigView = {
  provider: string;
  base_url: string;
  model: string;
  codex_command: string;
  codex_workdir: string;
};

export type LLMConfigPayload = {
  provider: string;
  base_url?: string;
  model: string;
  codex_command?: string;
  codex_workdir?: string;
  api_key?: string;
};

export type LLMConfigResponse = {
  config: LLMConfigView;
  llm: {
    provider: string;
    base_url_configured: boolean;
    base_url_host: string;
    api_key_configured: boolean;
    model_configured: boolean;
    model: string;
    codex_command?: string;
    codex_available: boolean;
    ready: boolean;
  };
  env_file_configured: boolean;
  env_file_updated: boolean;
};

export type TelegramConfigPayload = {
  bot_token?: string;
  chat_id?: string;
};

export type TelegramConfigResponse = {
  telegram: {
    bot_token_configured: boolean;
    bot_token_format: string;
    chat_id_configured: boolean;
    chat_filter_enabled: boolean;
    ready: boolean;
  };
  env_file_configured: boolean;
  env_file_updated: boolean;
};

export type S3ConfigPayload = {
  endpoint: string;
  bucket: string;
  region: string;
  prefix: string;
  access_key_id?: string;
  secret_access_key?: string;
};

export type S3ConfigResponse = {
  config: S3ConfigView;
  s3: StatusPayload["backup"]["s3"];
  env_file_configured: boolean;
  env_file_updated: boolean;
  python_executor_synced: boolean;
  python_executor_sync_error?: string;
};

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let response: Response;
  try {
    response = await fetch(`${API_BASE}${path}`, {
      headers: { "Content-Type": "application/json", ...(init?.headers ?? {}) },
      ...init,
    });
  } catch (err) {
    throw new Error(gatewayNetworkErrorMessage(path, err));
  }
  if (!response.ok) {
    throw new Error(await readableHTTPError(response));
  }
  return response.json() as Promise<T>;
}

export function gatewayNetworkErrorMessage(path: string, err: unknown): string {
  const detail = err instanceof Error && err.message.trim() ? ` Browser detail: ${err.message.trim()}` : "";
  return `Gateway request failed before the API responded. Check that the local stack is running and that the browser can reach ${API_BASE}${path}.${detail}`;
}

async function readableHTTPError(response: Response): Promise<string> {
  const text = await response.text();
  let message = text.trim() || response.statusText;
  if (text.trim().startsWith("{")) {
    try {
      const decoded = JSON.parse(text) as { error?: string };
      message = decoded.error?.trim() || message;
    } catch {
      // Keep the plain response text when the server did not return JSON.
    }
  }
  if (/local codex request failed/i.test(message) && /(401|unauthorized)/i.test(message)) {
    return "Local Codex rejected its configured credentials. Run codex login or fix the Codex provider config, then try again.";
  }
  if (/^llm request failed:\s*401 Unauthorized\s*$/i.test(message)) {
    return "LLM provider rejected the API key. Save a valid API key in LLM Settings, then try again.";
  }
  if (/^llm request failed:\s*403\b[^:]*$/i.test(message)) {
    return "LLM provider refused this request. Check the API key permissions and selected model.";
  }
  if (/^llm request failed:\s*404\b[^:]*$/i.test(message)) {
    return "LLM provider did not find the selected model or endpoint. Check Base URL and Model.";
  }
  return message || `Request failed with HTTP ${response.status}`;
}

export const api = {
  status: () => request<StatusPayload>("/status"),
  tasks: () => request<{ tasks: Task[] }>("/tasks"),
  createTask: (title: string, dueAt: string) =>
    request<{ task: Task }>("/tasks", { method: "POST", body: JSON.stringify({ title, due_at: dueAt }) }),
  deleteTask: (id: string) =>
    request<{ task: Task }>(`/tasks/${encodeURIComponent(id)}`, { method: "DELETE" }),
  jobs: () => request<{ jobs: Job[] }>("/queue/jobs"),
  enqueueJob: (jobType: string, input: string) =>
    request<{ job: Job }>("/queue/jobs", {
      method: "POST",
      body: JSON.stringify({ job_type: jobType, executor: "python", input }),
    }),
  cancelJob: (id: string, reason: string) =>
    request<{ job: Job }>(`/queue/jobs/${encodeURIComponent(id)}/cancel`, {
      method: "POST",
      body: JSON.stringify({ reason }),
    }),
  dispatchQueue: () => request<{ job: Job; result: Record<string, unknown> }>("/queue/dispatch", { method: "POST" }),
  drainQueue: () => request<{ attempted: number; dispatched: Array<{ job: Job }> }>("/queue/drain", { method: "POST" }),
  capabilities: () => request<{ executor: string; capabilities: Capability[] }>("/executor/capabilities"),
  agents: () => request<AgentsResponse>("/agents"),
  agentScanPreview: () => request<AgentScanPreviewResponse>("/agents/scan"),
  scanAgents: () => request<AgentScanResponse>("/agents/scan", { method: "POST" }),
  archivedAgentProfiles: () => request<{ agent_profiles: AgentProfile[] }>("/agents/archived"),
  createAgent: (agent: CreateAgentPayload) =>
    request<{ agent: AgentDescriptor }>("/agents", { method: "POST", body: JSON.stringify(agent) }),
  updateAgent: (id: string, agent: UpdateAgentPayload) =>
    request<{ agent: AgentDescriptor }>(`/agents/${encodeURIComponent(id)}`, {
      method: "POST",
      body: JSON.stringify(agent),
    }),
  archiveAgent: (id: string, reason: string) =>
    request<{ agent_profile: unknown }>(`/agents/${encodeURIComponent(id)}/archive`, {
      method: "POST",
      body: JSON.stringify({ reason }),
    }),
  restoreAgent: (id: string, reason: string) =>
    request<{ agent: AgentDescriptor }>(`/agents/${encodeURIComponent(id)}/restore`, {
      method: "POST",
      body: JSON.stringify({ reason }),
    }),
  memories: () => request<{ memories: MemoryEntry[] }>("/memory"),
  createMemory: (memory: CreateMemoryPayload) =>
    request<{ memory: MemoryEntry }>("/memory", { method: "POST", body: JSON.stringify(memory) }),
  forgetMemory: (id: string) =>
    request<{ memory: MemoryEntry }>(`/memory/${encodeURIComponent(id)}`, { method: "DELETE" }),
  searchMemories: (query: string, filters: MemorySearchFilters = {}) => {
    const params = new URLSearchParams();
    params.set("q", query);
    if (filters.scope?.trim()) params.set("scope", filters.scope.trim());
    if (filters.kind?.trim()) params.set("kind", filters.kind.trim());
    return request<{ memories: MemoryEntry[] }>(`/memory/search?${params.toString()}`);
  },
  llmConfig: () => request<LLMConfigResponse>("/agent/config/llm"),
  saveLLMConfig: (config: LLMConfigPayload) =>
    request<LLMConfigResponse>("/agent/config/llm", { method: "POST", body: JSON.stringify(config) }),
  telegramConfig: () => request<TelegramConfigResponse>("/agent/config/telegram"),
  saveTelegramConfig: (config: TelegramConfigPayload) =>
    request<TelegramConfigResponse>("/agent/config/telegram", { method: "POST", body: JSON.stringify(config) }),
  s3Config: () => request<S3ConfigResponse>("/agent/config/s3"),
  saveS3Config: (config: S3ConfigPayload) =>
    request<S3ConfigResponse>("/agent/config/s3", { method: "POST", body: JSON.stringify(config) }),
  audit: () => request<{ audit_logs: AuditLog[] }>("/audit"),
  scan: () => request<Record<string, unknown>>("/scheduler/scan", { method: "POST" }),
  chat: (prompt: string, includeMemory = true, memoryScope = "") => {
    const body: { prompt: string; include_memory: boolean; memory_scope?: string } = { prompt, include_memory: includeMemory };
    if (memoryScope.trim()) body.memory_scope = memoryScope.trim();
    return request<ChatResponse>("/llm/chat", { method: "POST", body: JSON.stringify(body) });
  },
};
