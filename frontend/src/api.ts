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
};

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`${API_BASE}${path}`, {
    headers: { "Content-Type": "application/json", ...(init?.headers ?? {}) },
    ...init,
  });
  if (!response.ok) {
    const text = await response.text();
    throw new Error(text || response.statusText);
  }
  return response.json() as Promise<T>;
}

export const api = {
  status: () => request<StatusPayload>("/status"),
  tasks: () => request<{ tasks: Task[] }>("/tasks"),
  createTask: (title: string, dueAt: string) =>
    request<{ task: Task }>("/tasks", { method: "POST", body: JSON.stringify({ title, due_at: dueAt }) }),
  jobs: () => request<{ jobs: Job[] }>("/queue/jobs"),
  enqueueJob: (jobType: string, input: string) =>
    request<{ job: Job }>("/queue/jobs", {
      method: "POST",
      body: JSON.stringify({ job_type: jobType, executor: "python", input }),
    }),
  dispatchQueue: () => request<{ job: Job; result: Record<string, unknown> }>("/queue/dispatch", { method: "POST" }),
  drainQueue: () => request<{ attempted: number; dispatched: Array<{ job: Job }> }>("/queue/drain", { method: "POST" }),
  capabilities: () => request<{ executor: string; capabilities: Capability[] }>("/executor/capabilities"),
  audit: () => request<{ audit_logs: AuditLog[] }>("/audit"),
  scan: () => request<Record<string, unknown>>("/scheduler/scan", { method: "POST" }),
  chat: (prompt: string) => request<{ message: string }>("/llm/chat", { method: "POST", body: JSON.stringify({ prompt }) }),
};
