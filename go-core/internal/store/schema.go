package store

var requiredTables = []string{"task_templates", "task_instances", "task_events", "evidences", "jobs", "audit_logs", "agent_profiles", "memories"}

const schema = `
CREATE TABLE IF NOT EXISTS task_templates (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT DEFAULT '',
    task_type TEXT NOT NULL,
    completion_mode TEXT NOT NULL,
    risk_level TEXT NOT NULL,
    repeat_rule TEXT,
    due_rule TEXT,
    remind_policy TEXT,
    auto_complete_on_success INTEGER NOT NULL DEFAULT 0,
    requires_user_confirmation INTEGER NOT NULL DEFAULT 0,
    evidence_required INTEGER NOT NULL DEFAULT 0,
    enabled INTEGER NOT NULL DEFAULT 1,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS task_instances (
    id TEXT PRIMARY KEY,
    template_id TEXT,
    title TEXT NOT NULL,
    status TEXT NOT NULL,
    scheduled_at TEXT,
    due_at TEXT,
    completed_at TEXT,
    completion_source TEXT,
    evidence_id TEXT,
    last_reminded_at TEXT,
    reminder_count INTEGER NOT NULL DEFAULT 0,
    snoozed_until TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    FOREIGN KEY(template_id) REFERENCES task_templates(id) ON DELETE SET NULL
);
CREATE INDEX IF NOT EXISTS idx_task_instances_status ON task_instances(status);
CREATE INDEX IF NOT EXISTS idx_task_instances_due_at ON task_instances(due_at);
CREATE INDEX IF NOT EXISTS idx_task_instances_title ON task_instances(title);
CREATE TABLE IF NOT EXISTS task_events (
    id TEXT PRIMARY KEY,
    task_instance_id TEXT NOT NULL,
    event_type TEXT NOT NULL,
    message TEXT DEFAULT '',
    evidence_id TEXT,
    created_at TEXT NOT NULL,
    FOREIGN KEY(task_instance_id) REFERENCES task_instances(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_task_events_instance ON task_events(task_instance_id);
CREATE TABLE IF NOT EXISTS evidences (
    id TEXT PRIMARY KEY,
    evidence_type TEXT NOT NULL,
    source TEXT NOT NULL,
    content TEXT,
    confidence REAL NOT NULL DEFAULT 1.0,
    created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS jobs (
    id TEXT PRIMARY KEY,
    task_instance_id TEXT,
    job_type TEXT NOT NULL,
    status TEXT NOT NULL,
    executor TEXT NOT NULL,
    input TEXT,
    output TEXT,
    error TEXT,
    created_at TEXT NOT NULL,
    started_at TEXT,
    finished_at TEXT,
    FOREIGN KEY(task_instance_id) REFERENCES task_instances(id) ON DELETE SET NULL
);
CREATE TABLE IF NOT EXISTS audit_logs (
    id TEXT PRIMARY KEY,
    actor TEXT NOT NULL,
    action TEXT NOT NULL,
    target_type TEXT NOT NULL,
    target_id TEXT,
    decision TEXT NOT NULL,
    reason TEXT DEFAULT '',
    created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS agent_profiles (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    kind TEXT NOT NULL,
    capability TEXT NOT NULL,
    status TEXT NOT NULL,
    tone TEXT NOT NULL,
    enabled INTEGER NOT NULL DEFAULT 1,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS memories (
    id TEXT PRIMARY KEY,
    scope TEXT NOT NULL DEFAULT 'global',
    kind TEXT NOT NULL DEFAULT 'note',
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    tags TEXT NOT NULL DEFAULT '[]',
    source TEXT NOT NULL DEFAULT 'manual',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    last_recalled_at TEXT
);
CREATE INDEX IF NOT EXISTS idx_memories_scope ON memories(scope);
CREATE INDEX IF NOT EXISTS idx_memories_kind ON memories(kind);
CREATE INDEX IF NOT EXISTS idx_memories_updated_at ON memories(updated_at);
CREATE INDEX IF NOT EXISTS idx_memories_title ON memories(title);`
