# ResearchOps Gateway Agent

一个极简常驻型个人助手后台：常驻 Gateway、任务状态机、主动提醒、低风险自动执行、高风险人工确认、证据链与审计日志。

这个版本不是完整 OpenClaw 复刻，而是一个可运行、可扩展的 MVP。核心目标是先把“能长期运行、能记住任务、能判断状态、能提醒你、能记录证据”做稳。

## 已实现能力

- Git 工作流：仓库已初始化，新增功能在 `feature/go-core-personal-assistant` 分支推进
- Go 常驻核心：API、CLI、SQLite、状态机、队列、审计日志、调度扫描、Telegram Bot、OpenAI-compatible LLM client
- SQLite 存储：`task_templates`、`task_instances`、`task_events`、`evidences`、`jobs`、`audit_logs`
- 任务类型：自动执行型、自动验证型、人工确认型、推进型
- 状态机：`scheduled`、`active`、`auto_running`、`auto_done`、`user_done`、`waiting_confirm`、`waiting_evidence`、`stale`、`risk`、`overdue`、`failed`、`snoozed`、`cancelled`
- 命令网关：添加任务、今日任务、完成任务、取消任务、延后提醒、查看风险、运行签到、检查备份、检查服务、项目复盘、早间计划、晚间复盘
- Policy Engine：低风险自动、中风险受控、高风险确认、极高风险拒绝
- Executor：每日签到模拟、备份检查、服务健康检查、项目停滞检查
- Scheduler：到期扫描、早间计划、晚间复盘、自动签到、备份检查、服务检查
- FastAPI：命令接口、任务接口、事件、证据、审计日志
- FastAPI executor backend：`/executor/capabilities`、`/executor/run`
- React 控制台：`frontend/`，React + TypeScript + Vite + Tailwind + shadcn/ui-style components；Overview 显示 Core Gateway Agent，`/#llm` 和 `/#telegram` 保存各自设置，`/#agents` 管理 Agent Registry / S3 Backup Server / Bitwarden SSH Ops，`/#commands` 集中本地检查命令
- Telegram Bot：可选入口，没有配置 token 时不影响本地运行
- 文档与测试：包含设计文档、状态机文档、安全策略、验收清单和 pytest 测试

## 快速开始

```bash
cd researchops_gateway_agent
python -m venv .venv
source .venv/bin/activate
pip install -e ".[dev]"
python -m researchops_gateway init
python -m researchops_gateway command "添加任务：5月25日信用卡还款，没确认就一直提醒"
python -m researchops_gateway command "今日任务"
python -m researchops_gateway command "完成任务：信用卡还款"
```

Windows PowerShell：

```powershell
cd researchops_gateway_agent
python -m venv .venv
.\.venv\Scripts\Activate.ps1
pip install -e ".[dev]"
python -m researchops_gateway init
python -m researchops_gateway command "添加任务：5月25日信用卡还款，没确认就一直提醒"
python -m researchops_gateway command "今日任务"
```

## 启动 API

```bash
python -m researchops_gateway serve --host 0.0.0.0 --port 8000
```

Python FastAPI 当前作为兼容 API 和执行器/AI 工具后端保留。新的常驻网关核心在 Go 中：

```bash
cd go-core
go run ./cmd/researchops-gateway --db ../data/gateway.sqlite serve
```

本地验收时也可以后台启动 Go core：

```bash
make go-start
```

停止后台 Go core：

```bash
make go-stop
```

访问：

- `GET /health`
- `GET /ready`
- `POST /commands`，请求体：`{"text":"今日任务"}`
- `GET /tasks`
- `GET /tasks/today`
- `GET /audit`
- `GET /evidences`
- Python executor：`GET /executor/capabilities`、`POST /executor/run`
- Go core：`GET /status`、`GET /agents`、`GET /memory`、`GET /queue/jobs`、`POST /queue/jobs`、`POST /scheduler/scan`、`POST /llm/chat`
- Go status observability：`GET /status` 和 CLI `status` 返回任务计数、队列状态分布和 queue worker 配置
- Go dispatch bridge：`POST /queue/dispatch` 会把 pending Python job 派发到 Python FastAPI executor
- Go queue drain：`POST /queue/drain` 会按批量派发 pending Python jobs；未传 `limit` 时使用 worker batch size，单次最多 100 个
- Go executor capabilities：`GET /executor/capabilities` 会代理 Python FastAPI executor 能力清单

## 启动常驻 Daemon

```bash
python -m researchops_gateway daemon
```

Daemon 会启动 Scheduler。没有 Telegram 配置时，提醒会输出到控制台。

## Telegram 配置

复制环境文件：

```bash
cp .env.example .env
```

填写：

```bash
RESEARCHOPS_TELEGRAM_TOKEN=你的bot token
RESEARCHOPS_TELEGRAM_CHAT_ID=你的chat id
```

或者直接改 `config/app.yaml`。然后：

```bash
python -m researchops_gateway daemon
```

Go core 可以先做脱敏预检：

```bash
make telegram-check
make telegram-bot
```

## 运行健康检查

`/health` 是轻量活性检查，只确认进程可响应；`/ready` 会检查 SQLite 是否可连接且核心表是否存在。

```bash
python -m researchops_gateway health
```

CLI 会输出 JSON readiness 报告；如果检查失败会以非 0 状态退出。

Go core 状态：

```bash
cd go-core
go run ./cmd/researchops-gateway --db ../data/gateway.sqlite status
```

状态输出包含数据库聚合的 `tasks.by_status`、`queue.by_status.pending/running/success/failed` 和 `queue.worker.enabled/interval_seconds/batch_size`。

派发一个 Python executor job：

```bash
cd go-core
go run ./cmd/researchops-gateway --db ../data/gateway.sqlite queue add backup-check '{}'
go run ./cmd/researchops-gateway --db ../data/gateway.sqlite --python-executor-url http://127.0.0.1:8000 queue dispatch
go run ./cmd/researchops-gateway --db ../data/gateway.sqlite --python-executor-url http://127.0.0.1:8000 queue drain 5
go run ./cmd/researchops-gateway --python-executor-url http://127.0.0.1:8000 executor capabilities
```

自动队列 worker 默认关闭，避免 Python executor 未启动时误处理 pending job。需要常驻自动消费时：

```bash
export RESEARCHOPS_QUEUE_WORKER_ENABLED=true
export RESEARCHOPS_QUEUE_WORKER_INTERVAL_SECONDS=60
export RESEARCHOPS_QUEUE_WORKER_BATCH_SIZE=5
```

## LLM 配置

Go core 使用 OpenAI-compatible Chat Completions：

```bash
export RESEARCHOPS_LLM_BASE_URL=https://code.aniian.com
export RESEARCHOPS_LLM_API_KEY=你的key
export RESEARCHOPS_LLM_MODEL=gpt-5.5
```

本地脱敏预检：

```bash
make llm-check
```

如果使用 `make go-start` 后台启动，可以把这些变量写入未跟踪的 `.env`：

```bash
cp .env.example .env
# 填写 RESEARCHOPS_LLM_BASE_URL / RESEARCHOPS_LLM_API_KEY / RESEARCHOPS_LLM_MODEL
# go-start 会把 RESEARCHOPS_DB_PATH 按仓库根目录相对路径解释
make go-stop
make go-start
```

`RESEARCHOPS_LLM_API_KEY` 也可以由兼容环境变量 `OPENAI_API_KEY` 提供。不要把真实 key 提交到仓库。

## Agent 与设置页面

前端 `/#llm` 保存 LLM base URL / API key / model，并提供 LLM Chat；`/#telegram` 保存 Telegram Bot Token / Chat ID；`/#agents` 管理 Agent Registry、自定义 Agent Profile、S3 Backup Server Agent 和 Bitwarden SSH Ops Agent；Overview 显示 Core Gateway Agent；`/#commands` 集中放置所有本地检查命令。

```bash
make s3-check
make bitwarden-check
```

前端 `/#agents` 可以扫描现有 Agent、创建、编辑、归档和恢复本地自定义 Agent Profile。Profile 只保存 `id`、`name`、`kind`、`capability` 这类非密钥描述字段；创建后刷新 `GET /agents` 或点击 `Scan Agents` 即可被扫描到，归档是软停用，不删除记录，也不会自动执行远程操作。

```bash
cat > agents/lab-server-ops.local.json <<'JSON'
{"id":"lab-server-ops","name":"Lab Server Ops","kind":"ops","capability":"ssh maintenance"}
JSON
make agents-preview
make agents-scan
curl -sS http://127.0.0.1:18789/agents/scan
curl -sS -X POST http://127.0.0.1:18789/agents/scan
cd go-core
go run ./cmd/researchops-gateway --db ../data/gateway.sqlite agents preview ../agents
go run ./cmd/researchops-gateway --db ../data/gateway.sqlite agents scan ../agents
cd ..
curl -sS -X POST http://127.0.0.1:18789/agents \
  -H 'Content-Type: application/json' \
  -d '{"name":"Lab Server Ops","kind":"ops","capability":"ssh maintenance"}'
curl -sS http://127.0.0.1:18789/agents
```

本地扫描目录默认是仓库根目录 `agents/`（Go 进程从 `go-core/` 启动时配置值是 `../agents`），也可以通过 `RESEARCHOPS_AGENT_PROFILE_DIR` 覆盖；`GET /agents/scan` 和 CLI `agents preview` 都是只读预览，`POST /agents/scan` 和 CLI `agents scan` 才会导入；`*.local.json` 已被 Git 忽略，适合放私有但仍不含密钥的本机 Agent 描述。

## 启动前端控制台

```bash
cd frontend
npm install
npm run dev
```

默认连接 Go core：`http://127.0.0.1:18789`。需要覆盖时设置：

```bash
VITE_GATEWAY_API_URL=http://127.0.0.1:18789 npm run dev
```

## Docker 运行

```bash
docker compose up --build
```

当前 Docker Compose 启动的是 Python 兼容 API / executor 容器，数据目录挂载到 `./data`。Go core 与前端仍按上面的本地命令运行；将它们纳入容器编排是后续部署项。

## 常用命令

```text
添加任务：5月25日信用卡还款，没确认就一直提醒
添加任务：明天上午9点提醒我交材料
添加任务：每天8点每日签到
今日任务
查看风险
完成任务：信用卡还款
取消任务：信用卡还款
延后提醒：信用卡还款，明天上午9点
运行签到
检查备份
检查服务
项目复盘
早间计划
晚间复盘
帮助
```

## 项目结构

```text
researchops_gateway_agent/
├─ config/
├─ docs/
├─ go-core/
│  ├─ cmd/researchops-gateway/
│  └─ internal/
├─ frontend/
│  └─ src/
├─ skills/
├─ src/researchops_gateway/
│  ├─ gateway/
│  ├─ tasks/
│  ├─ policy/
│  ├─ executor/
│  ├─ scheduler/
│  ├─ notifier/
│  └─ storage/
├─ tests/
├─ Dockerfile
├─ docker-compose.yml
└─ pyproject.toml
```

## 测试

```bash
python -m pytest -q
cd go-core && go test ./...
cd frontend && npm run build
```

也可以用 Makefile 统一执行：

```bash
make test-all PYTHON=.venv/bin/python
make verify PYTHON=.venv/bin/python
make go-status
make go-serve
make frontend-dev
make doctor PYTHON=.venv/bin/python
make smoke CHECK_LLM=1
make acceptance CHECK_LLM=0 PYTHON=.venv/bin/python
make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python
make review-status PYTHON=.venv/bin/python
```

本地启动、验收检查和队列操作可以按 [RUNBOOK](docs/RUNBOOK.md) 执行。

验收时可以直接按 [REVIEW_PACKET](docs/REVIEW_PACKET.md) 执行。

## 安全边界

默认不做自动付款、自动删文件、读取密钥、修改 SSH/防火墙、发送正式邮件等高风险动作。高风险任务只提醒和等待人工确认。
