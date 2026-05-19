# ResearchOps Gateway Agent

一个极简常驻型个人助手后台：常驻 Gateway、任务状态机、主动提醒、低风险自动执行、高风险人工确认、证据链与审计日志。

这个版本不是完整 OpenClaw 复刻，而是一个可运行、可扩展的 MVP。核心目标是先把“能长期运行、能记住任务、能判断状态、能提醒你、能记录证据”做稳。

## 已实现能力

- SQLite 存储：`task_templates`、`task_instances`、`task_events`、`evidences`、`jobs`、`audit_logs`
- 任务类型：自动执行型、自动验证型、人工确认型、推进型
- 状态机：`scheduled`、`active`、`auto_running`、`auto_done`、`user_done`、`waiting_confirm`、`waiting_evidence`、`stale`、`risk`、`overdue`、`failed`、`snoozed`、`cancelled`
- 命令网关：添加任务、今日任务、完成任务、取消任务、延后提醒、查看风险、运行签到、检查备份、检查服务、项目复盘、早间计划、晚间复盘
- Policy Engine：低风险自动、中风险受控、高风险确认、极高风险拒绝
- Executor：每日签到模拟、备份检查、服务健康检查、项目停滞检查
- Scheduler：到期扫描、早间计划、晚间复盘、自动签到、备份检查、服务检查
- FastAPI：命令接口、任务接口、事件、证据、审计日志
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

访问：

- `GET /health`
- `GET /ready`
- `POST /commands`，请求体：`{"text":"今日任务"}`
- `GET /tasks`
- `GET /tasks/today`
- `GET /audit`
- `GET /evidences`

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

## 运行健康检查

`/health` 是轻量活性检查，只确认进程可响应；`/ready` 会检查 SQLite 是否可连接且核心表是否存在。

```bash
python -m researchops_gateway health
```

CLI 会输出 JSON readiness 报告；如果检查失败会以非 0 状态退出。

## Docker 运行

```bash
docker compose up --build
```

默认启动 API。数据目录挂载到 `./data`。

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
```

## 安全边界

默认不做自动付款、自动删文件、读取密钥、修改 SSH/防火墙、发送正式邮件等高风险动作。高风险任务只提醒和等待人工确认。
