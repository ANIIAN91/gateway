import { useEffect, useMemo, useState } from "react";

import { api, type AgentDescriptor, type AgentProfile, type AgentScanPreviewResponse, type AgentScanResponse, type AuditLog, type Capability, type CreateAgentPayload, type CreateMemoryPayload, type Job, type LLMConfigPayload, type LLMConfigResponse, type LLMConfigView, type MemoryEntry, type MemorySearchFilters, type S3ConfigPayload, type S3ConfigResponse, type S3ConfigView, type StatusPayload, type Task, type TelegramConfigPayload, type TelegramConfigResponse, type UpdateAgentPayload } from "../api";

export function useGatewayDashboard() {
  const [status, setStatus] = useState<StatusPayload | null>(null);
  const [tasks, setTasks] = useState<Task[]>([]);
  const [jobs, setJobs] = useState<Job[]>([]);
  const [audit, setAudit] = useState<AuditLog[]>([]);
  const [capabilities, setCapabilities] = useState<Capability[]>([]);
  const [agents, setAgents] = useState<AgentDescriptor[]>([]);
  const [archivedAgentProfiles, setArchivedAgentProfiles] = useState<AgentProfile[]>([]);
  const [agentScanPreview, setAgentScanPreview] = useState<AgentScanPreviewResponse | null>(null);
  const [memories, setMemories] = useState<MemoryEntry[]>([]);
  const [llmConfig, setLlmConfig] = useState<LLMConfigView | null>(null);
  const [s3Config, setS3Config] = useState<S3ConfigView | null>(null);
  const [taskTitle, setTaskTitle] = useState("");
  const [taskDue, setTaskDue] = useState("");
  const [jobType, setJobType] = useState("script");
  const [jobInput, setJobInput] = useState("{}");
  const [prompt, setPrompt] = useState("");
  const [llmReply, setLlmReply] = useState("");
  const [llmMemories, setLlmMemories] = useState<MemoryEntry[]>([]);
  const [includeMemory, setIncludeMemory] = useState(true);
  const [llmMemoryScope, setLlmMemoryScope] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const counts = useMemo(() => summarizeTasks(tasks), [tasks]);

  async function loadDashboardData() {
    const [statusData, taskData, jobData, auditData, llmConfigData, s3ConfigData] = await Promise.all([
      api.status(),
      api.tasks(),
      api.jobs(),
      api.audit(),
      api.llmConfig().catch(() => null),
      api.s3Config().catch(() => null),
    ]);
    const [capabilityData, agentData] = await Promise.all([
      api.capabilities().catch(() => ({ capabilities: [] as Capability[] })),
      api.agents().catch(() => ({ agents: [] as AgentDescriptor[] })),
    ]);
    const [archivedAgentData, scanPreviewData, memoryData] = await Promise.all([
      api.archivedAgentProfiles().catch(() => ({ agent_profiles: [] as AgentProfile[] })),
      api.agentScanPreview().catch(() => null),
      api.memories().catch(() => ({ memories: [] as MemoryEntry[] })),
    ]);
    setStatus(statusData);
    setTasks(taskData.tasks ?? []);
    setJobs(jobData.jobs ?? []);
    setAudit(auditData.audit_logs ?? []);
    setLlmConfig(llmConfigData?.config ?? null);
    setS3Config(s3ConfigData?.config ?? null);
    setCapabilities(capabilityData.capabilities ?? []);
    setAgents(agentData.agents ?? []);
    setArchivedAgentProfiles(archivedAgentData.agent_profiles ?? []);
    setAgentScanPreview(scanPreviewData);
    setMemories(memoryData.memories ?? []);
  }

  async function runDashboardAction<T>(fallbackMessage: string, action: () => Promise<T>): Promise<T> {
    setBusy(true);
    setError("");
    try {
      return await action();
    } catch (err) {
      setError(err instanceof Error ? err.message : fallbackMessage);
      throw err;
    } finally {
      setBusy(false);
    }
  }

  async function runQuietDashboardAction(fallbackMessage: string, action: () => Promise<void>) {
    try {
      await runDashboardAction(fallbackMessage, action);
    } catch {
      // The global error state already carries the visible failure.
    }
  }

  async function refresh() {
    await runQuietDashboardAction("Request failed", loadDashboardData);
  }

  useEffect(() => {
    void refresh();
  }, []);

  async function addTask() {
    if (!taskTitle.trim()) return;
    await runQuietDashboardAction("Create task failed", async () => {
      await api.createTask(taskTitle, taskDue);
      setTaskTitle("");
      setTaskDue("");
      await refresh();
    });
  }

  async function deleteTask(id: string) {
    await runQuietDashboardAction("Delete task failed", async () => {
      await api.deleteTask(id);
      await refresh();
    });
  }

  async function enqueueJob() {
    if (!jobType.trim()) return;
    await runQuietDashboardAction("Enqueue failed", async () => {
      await api.enqueueJob(jobType, jobInput);
      await refresh();
    });
  }

  async function saveS3Config(config: S3ConfigPayload): Promise<S3ConfigResponse> {
    return runDashboardAction("Save S3 config failed", async () => {
      const saved = await api.saveS3Config(config);
      setS3Config(saved.config);
      await refresh();
      return saved;
    });
  }

  async function saveLLMConfig(config: LLMConfigPayload): Promise<LLMConfigResponse> {
    return runDashboardAction("Save LLM config failed", async () => {
      const saved = await api.saveLLMConfig(config);
      setLlmConfig(saved.config);
      await refresh();
      return saved;
    });
  }

  async function saveTelegramConfig(config: TelegramConfigPayload): Promise<TelegramConfigResponse> {
    return runDashboardAction("Save Telegram config failed", async () => {
      const saved = await api.saveTelegramConfig(config);
      await refresh();
      return saved;
    });
  }

  async function createAgent(config: CreateAgentPayload) {
    await runDashboardAction("Create agent failed", async () => {
      await api.createAgent(config);
      await refresh();
    });
  }

  async function updateAgent(id: string, config: UpdateAgentPayload) {
    await runDashboardAction("Update agent failed", async () => {
      await api.updateAgent(id, config);
      await refresh();
    });
  }

  async function archiveAgent(id: string) {
    await runDashboardAction("Archive agent failed", async () => {
      await api.archiveAgent(id, "manual archive from console");
      await refresh();
    });
  }

  async function restoreAgent(id: string) {
    await runDashboardAction("Restore agent failed", async () => {
      await api.restoreAgent(id, "manual restore from console");
      await refresh();
    });
  }

  async function scanAgentProfiles(): Promise<AgentScanResponse> {
    return runDashboardAction("Scan agents failed", async () => {
      const scanned = await api.scanAgents();
      await refresh();
      return scanned;
    });
  }

  async function createMemory(config: CreateMemoryPayload) {
    await runDashboardAction("Create memory failed", async () => {
      await api.createMemory(config);
      await refresh();
    });
  }

  async function searchMemories(query: string, filters?: MemorySearchFilters) {
    await runDashboardAction("Search memories failed", async () => {
      const result = await api.searchMemories(query, filters);
      setMemories(result.memories ?? []);
    });
  }

  async function forgetMemory(id: string) {
    await runDashboardAction("Forget memory failed", async () => {
      await api.forgetMemory(id);
      await refresh();
    });
  }

  async function dispatchQueue() {
    await runQuietDashboardAction("Dispatch failed", async () => {
      await api.dispatchQueue();
      await refresh();
    });
  }

  async function cancelJob(id: string) {
    await runQuietDashboardAction("Cancel job failed", async () => {
      await api.cancelJob(id, "manual cancel from console");
      await refresh();
    });
  }

  async function drainQueue() {
    await runQuietDashboardAction("Drain failed", async () => {
      await api.drainQueue();
      await refresh();
    });
  }

  async function scanDue() {
    await runQuietDashboardAction("Scan failed", async () => {
      await api.scan();
      await refresh();
    });
  }

  async function sendPrompt() {
    if (!prompt.trim()) return;
    await runQuietDashboardAction("LLM request failed", async () => {
      setLlmReply("");
      setLlmMemories([]);
      const response = await api.chat(prompt, includeMemory, llmMemoryScope);
      setLlmReply(response.message);
      setLlmMemories(response.memories ?? []);
    });
  }

  return {
    status,
    tasks,
    jobs,
    audit,
    capabilities,
    agents,
    archivedAgentProfiles,
    agentScanPreview,
    memories,
    llmConfig,
    s3Config,
    taskTitle,
    setTaskTitle,
    taskDue,
    setTaskDue,
    jobType,
    setJobType,
    jobInput,
    setJobInput,
    prompt,
    setPrompt,
    llmReply,
    llmMemories,
    includeMemory,
    setIncludeMemory,
    llmMemoryScope,
    setLlmMemoryScope,
    busy,
    error,
    counts,
    refresh,
    addTask,
    deleteTask,
    enqueueJob,
    saveS3Config,
    saveLLMConfig,
    saveTelegramConfig,
    createAgent,
    updateAgent,
    archiveAgent,
    restoreAgent,
    scanAgentProfiles,
    createMemory,
    searchMemories,
    forgetMemory,
    dispatchQueue,
    cancelJob,
    drainQueue,
    scanDue,
    sendPrompt,
  };
}

function summarizeTasks(tasks: Task[]) {
  return tasks.reduce<Record<string, number>>((acc, task) => {
    acc[task.status] = (acc[task.status] ?? 0) + 1;
    return acc;
  }, {});
}
