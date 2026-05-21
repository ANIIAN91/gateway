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
    agents: [
      {
        id: "s3-backup-server",
        name: "S3 Backup Server Agent",
        kind: "backup",
        capability: "s3-backup-check",
        status: "Needs config",
        tone: "warn",
        ready: false,
        configured: false,
        available: true,
        planned: false,
      },
    ],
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
    memoryScope: "agent:s3-backup-server",
    onIncludeMemory: () => undefined,
    onMemoryScope: () => undefined,
    onPrompt: () => undefined,
    onSend: () => undefined,
    status: null,
    llmConfig: null,
    onSaveConfig: async () => ({
      config: { base_url: "", model: "" },
      llm: {
        base_url_configured: false,
        base_url_host: "",
        api_key_configured: false,
        model_configured: false,
        model: "",
        ready: false,
      },
      env_file_configured: false,
      env_file_updated: false,
    }),
    busy: false,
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
