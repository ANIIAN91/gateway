import { useEffect, useMemo, useState } from "react";

import { api, type AgentDescriptor, type AgentProfile, type AgentScanPreviewResponse, type AgentScanResponse, type AuditLog, type Capability, type CreateAgentPayload, type Job, type LLMConfigPayload, type LLMConfigResponse, type LLMConfigView, type S3ConfigPayload, type S3ConfigResponse, type S3ConfigView, type StatusPayload, type Task, type TelegramConfigPayload, type TelegramConfigResponse, type UpdateAgentPayload } from "../api";

export function useGatewayDashboard() {
  const [status, setStatus] = useState<StatusPayload | null>(null);
  const [tasks, setTasks] = useState<Task[]>([]);
  const [jobs, setJobs] = useState<Job[]>([]);
  const [audit, setAudit] = useState<AuditLog[]>([]);
  const [capabilities, setCapabilities] = useState<Capability[]>([]);
  const [agents, setAgents] = useState<AgentDescriptor[]>([]);
  const [archivedAgentProfiles, setArchivedAgentProfiles] = useState<AgentProfile[]>([]);
  const [agentScanPreview, setAgentScanPreview] = useState<AgentScanPreviewResponse | null>(null);
  const [llmConfig, setLlmConfig] = useState<LLMConfigView | null>(null);
  const [s3Config, setS3Config] = useState<S3ConfigView | null>(null);
  const [taskTitle, setTaskTitle] = useState("");
  const [taskDue, setTaskDue] = useState("");
  const [jobType, setJobType] = useState("script");
  const [jobInput, setJobInput] = useState("{}");
  const [prompt, setPrompt] = useState("");
  const [llmReply, setLlmReply] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const counts = useMemo(() => summarizeTasks(tasks), [tasks]);

  async function refresh() {
    setBusy(true);
    setError("");
    try {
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
      const [archivedAgentData, scanPreviewData] = await Promise.all([
        api.archivedAgentProfiles().catch(() => ({ agent_profiles: [] as AgentProfile[] })),
        api.agentScanPreview().catch(() => null),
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
    } catch (err) {
      setError(err instanceof Error ? err.message : "Request failed");
    } finally {
      setBusy(false);
    }
  }

  useEffect(() => {
    void refresh();
  }, []);

  async function addTask() {
    if (!taskTitle.trim()) return;
    setBusy(true);
    setError("");
    try {
      await api.createTask(taskTitle, taskDue);
      setTaskTitle("");
      setTaskDue("");
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Create task failed");
    } finally {
      setBusy(false);
    }
  }

  async function enqueueJob() {
    if (!jobType.trim()) return;
    setBusy(true);
    setError("");
    try {
      await api.enqueueJob(jobType, jobInput);
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Enqueue failed");
    } finally {
      setBusy(false);
    }
  }

  async function saveS3Config(config: S3ConfigPayload): Promise<S3ConfigResponse> {
    setBusy(true);
    setError("");
    try {
      const saved = await api.saveS3Config(config);
      setS3Config(saved.config);
      await refresh();
      return saved;
    } catch (err) {
      setError(err instanceof Error ? err.message : "Save S3 config failed");
      throw err;
    } finally {
      setBusy(false);
    }
  }

  async function saveLLMConfig(config: LLMConfigPayload): Promise<LLMConfigResponse> {
    setBusy(true);
    setError("");
    try {
      const saved = await api.saveLLMConfig(config);
      setLlmConfig(saved.config);
      await refresh();
      return saved;
    } catch (err) {
      setError(err instanceof Error ? err.message : "Save LLM config failed");
      throw err;
    } finally {
      setBusy(false);
    }
  }

  async function saveTelegramConfig(config: TelegramConfigPayload): Promise<TelegramConfigResponse> {
    setBusy(true);
    setError("");
    try {
      const saved = await api.saveTelegramConfig(config);
      await refresh();
      return saved;
    } catch (err) {
      setError(err instanceof Error ? err.message : "Save Telegram config failed");
      throw err;
    } finally {
      setBusy(false);
    }
  }

  async function createAgent(config: CreateAgentPayload) {
    setBusy(true);
    setError("");
    try {
      await api.createAgent(config);
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Create agent failed");
      throw err;
    } finally {
      setBusy(false);
    }
  }

  async function updateAgent(id: string, config: UpdateAgentPayload) {
    setBusy(true);
    setError("");
    try {
      await api.updateAgent(id, config);
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Update agent failed");
      throw err;
    } finally {
      setBusy(false);
    }
  }

  async function archiveAgent(id: string) {
    setBusy(true);
    setError("");
    try {
      await api.archiveAgent(id, "manual archive from console");
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Archive agent failed");
      throw err;
    } finally {
      setBusy(false);
    }
  }

  async function restoreAgent(id: string) {
    setBusy(true);
    setError("");
    try {
      await api.restoreAgent(id, "manual restore from console");
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Restore agent failed");
      throw err;
    } finally {
      setBusy(false);
    }
  }

  async function scanAgentProfiles(): Promise<AgentScanResponse> {
    setBusy(true);
    setError("");
    try {
      const scanned = await api.scanAgents();
      await refresh();
      return scanned;
    } catch (err) {
      setError(err instanceof Error ? err.message : "Scan agents failed");
      throw err;
    } finally {
      setBusy(false);
    }
  }

  async function dispatchQueue() {
    setBusy(true);
    setError("");
    try {
      await api.dispatchQueue();
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Dispatch failed");
    } finally {
      setBusy(false);
    }
  }

  async function cancelJob(id: string) {
    setBusy(true);
    setError("");
    try {
      await api.cancelJob(id, "manual cancel from console");
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Cancel job failed");
    } finally {
      setBusy(false);
    }
  }

  async function drainQueue() {
    setBusy(true);
    setError("");
    try {
      await api.drainQueue();
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Drain failed");
    } finally {
      setBusy(false);
    }
  }

  async function scanDue() {
    setBusy(true);
    setError("");
    try {
      await api.scan();
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Scan failed");
    } finally {
      setBusy(false);
    }
  }

  async function sendPrompt() {
    if (!prompt.trim()) return;
    setBusy(true);
    setError("");
    setLlmReply("");
    try {
      const response = await api.chat(prompt);
      setLlmReply(response.message);
    } catch (err) {
      setError(err instanceof Error ? err.message : "LLM request failed");
    } finally {
      setBusy(false);
    }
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
    busy,
    error,
    counts,
    refresh,
    addTask,
    enqueueJob,
    saveS3Config,
    saveLLMConfig,
    saveTelegramConfig,
    createAgent,
    updateAgent,
    archiveAgent,
    restoreAgent,
    scanAgentProfiles,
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
