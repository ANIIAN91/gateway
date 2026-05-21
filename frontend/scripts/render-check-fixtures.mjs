const emptyS3Config = async () => ({});
const noop = async () => undefined;

export function agentPanelWithPreviewProps() {
  return {
    status: null,
    agents: [
      {
        id: "core-gateway",
        name: "Core Gateway Agent",
        kind: "core",
        capability: "tasks / queue / audit",
        status: "Active",
        tone: "ok",
        ready: true,
        configured: true,
        available: true,
        planned: false,
        memory_scope: "agent:memory-core",
      },
      {
        id: "custom-lab-server-ops",
        name: "Lab Server Ops",
        kind: "ops",
        capability: "ssh maintenance",
        status: "Profiled",
        tone: "info",
        ready: false,
        configured: true,
        available: false,
        planned: true,
        custom: true,
        memory_scope: "agent:custom-lab-server-ops",
      },
    ],
    archivedProfiles: [
      {
        id: "archived-lab-server-ops",
        name: "Old Lab Server Ops",
        kind: "ops",
        capability: "old ssh maintenance",
        status: "Archived",
        tone: "info",
        enabled: false,
        created_at: "2026-05-20T00:00:00Z",
        updated_at: "2026-05-20T00:00:00Z",
      },
    ],
    scanPreview: {
      directory: "../agents",
      files: 1,
      valid: 1,
      skipped: 0,
      errors: [],
      profiles: [
        {
          id: "file-preview-lab-server-ops",
          name: "Preview Lab Server Ops",
          kind: "ops",
          capability: "ssh maintenance",
          file: "../agents/lab-server-ops.agent.json",
          memory_scope: "agent:custom-file-preview-lab-server-ops",
        },
      ],
    },
    s3Config: null,
    busy: false,
    onSaveS3Config: emptyS3Config,
    onScanAgents: async () => ({ directory: "../agents", files: 1, valid: 1, imported: 0, updated: 0, skipped: 0, errors: [], agent_profiles: [] }),
    onCreateAgent: noop,
    onUpdateAgent: noop,
    onArchiveAgent: noop,
    onRestoreAgent: noop,
  };
}

export function agentPanelEmptyScanProps() {
  return {
    status: null,
    agents: [
      {
        id: "core-gateway",
        name: "Core Gateway Agent",
        kind: "core",
        capability: "tasks / queue / audit",
        status: "Active",
        tone: "ok",
        ready: true,
        configured: true,
        available: true,
        planned: false,
      },
    ],
    archivedProfiles: [],
    scanPreview: { directory: "../agents", files: 0, valid: 0, skipped: 0, errors: [], profiles: [] },
    s3Config: null,
    busy: false,
    onSaveS3Config: emptyS3Config,
    onScanAgents: async () => ({ directory: "../agents", files: 0, valid: 0, imported: 0, updated: 0, skipped: 0, errors: [], agent_profiles: [] }),
    onCreateAgent: noop,
    onUpdateAgent: noop,
    onArchiveAgent: noop,
    onRestoreAgent: noop,
  };
}

export function llmPanelRecalledMemoryProps() {
  return {
    prompt: "summarize s3 backup",
    reply: "ok",
    recalledMemories: [
      {
        id: "memory-1",
        scope: "agent:s3-backup-server",
        kind: "decision",
        title: "S3 Agent Ownership",
        content: "S3 backup server settings belong under the Agent page.",
        tags: ["s3"],
        source: "test",
        created_at: "2026-05-20T00:00:00Z",
        updated_at: "2026-05-20T00:00:00Z",
      },
    ],
    includeMemory: true,
    onIncludeMemory: () => undefined,
    onPrompt: () => undefined,
    onSend: () => undefined,
    status: null,
    llmConfig: null,
    onSaveConfig: async () => ({
      config: { provider: "openai-compatible", base_url: "", model: "", codex_command: "codex", codex_workdir: ".." },
      llm: {
        provider: "openai-compatible",
        base_url_configured: false,
        base_url_host: "",
        api_key_configured: false,
        model_configured: false,
        model: "",
        codex_available: false,
        ready: false,
      },
      env_file_configured: false,
      env_file_updated: false,
    }),
    busy: false,
  };
}

export function llmPanelLocalCodexProps() {
  return {
    ...llmPanelRecalledMemoryProps(),
    recalledMemories: [],
    status: {
      ok: true,
      config: {
        name: "ResearchOps Go Gateway",
        timezone: "Asia/Shanghai",
        llm_provider: "local-codex",
        llm_model: "gpt-5.5",
        python_executor_url: "http://127.0.0.1:8000",
      },
      tasks: { total: 0, by_status: {} },
      queue: { total: 0, by_status: {}, worker: { enabled: false, interval_seconds: 60, batch_size: 5 } },
      llm: {
        provider: "local-codex",
        base_url_configured: false,
        base_url_host: "missing",
        api_key_configured: false,
        model_configured: true,
        model: "gpt-5.5",
        codex_command: "codex",
        codex_available: true,
        ready: true,
      },
      memory: { total: 0, by_kind: {}, backend: "sqlite", ready: true, search: "keyword", work_route: "/memory" },
      telegram: { bot_token_configured: false, chat_id_configured: false },
      backup: {
        s3: {
          endpoint_configured: false,
          endpoint_host: "",
          bucket_configured: false,
          region_configured: false,
          prefix_configured: false,
          access_key_id_configured: false,
          secret_access_key_configured: false,
          ready: false,
        },
      },
      ops: {
        bitwarden: {
          ssh_auth_sock_configured: false,
          ssh_auth_sock_exists: false,
          ssh_auth_sock_is_socket: false,
          bw_session_configured: false,
          bw_cli_available: false,
          ready: false,
        },
      },
    },
    llmConfig: {
      provider: "local-codex",
      base_url: "https://remote.example/v1",
      model: "gpt-5.5",
      codex_command: "codex",
      codex_workdir: "..",
    },
  };
}

export function memoryPanelAgentScopesProps() {
  return {
    status: null,
    agents: [
      {
        id: "memory-core",
        name: "Memory Core Agent",
        kind: "memory",
        capability: "memory_search / memory_get",
        status: "Ready",
        tone: "ok",
        ready: true,
        configured: true,
        available: true,
        planned: false,
      },
      {
        id: "custom-lab-server-ops",
        name: "Lab Server Ops",
        kind: "ops",
        capability: "ssh maintenance",
        status: "Profiled",
        tone: "info",
        ready: false,
        configured: true,
        available: false,
        planned: true,
        custom: true,
      },
    ],
    memories: [],
    busy: false,
    onCreateMemory: noop,
    onSearchMemories: noop,
    onForgetMemory: noop,
  };
}

export function memoryPanelForgetProps() {
  return {
    status: null,
    agents: [],
    memories: [
      {
        id: "memory-1",
        scope: "agent:s3-backup-server",
        kind: "decision",
        title: "Stale S3 note",
        content: "Old endpoint preference.",
        tags: ["s3"],
        source: "test",
        created_at: "2026-05-20T00:00:00Z",
        updated_at: "2026-05-20T00:00:00Z",
      },
    ],
    busy: false,
    onCreateMemory: noop,
    onSearchMemories: noop,
    onForgetMemory: noop,
  };
}
