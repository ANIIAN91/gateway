# ACCEPTANCE

## 基础能力

- [x] 程序可以常驻运行：`python -m researchops_gateway daemon`
- [x] CLI 可以输出 readiness：`python -m researchops_gateway health`
- [x] Telegram 可以接收用户消息：配置 token 后可用
- [x] Telegram 可以主动发送提醒：通过 `TelegramNotifier`
- [x] SQLite 可以保存任务
- [x] 可以添加任务
- [x] 可以查看今日任务
- [x] 可以手动完成任务
- [x] 可以取消任务
- [x] 可以延后提醒

## 状态机能力

- [x] 支持 scheduled / active / auto_running / auto_done / user_done
- [x] 支持 waiting_confirm / waiting_evidence / risk / overdue / failed
- [x] 所有状态变化都有事件记录

## 自动任务能力

- [x] 自动签到成功后自动完成
- [x] 自动任务失败后提醒用户
- [x] 自动完成保存 evidence
- [x] 自动任务不需要用户手动打勾

## 人工确认能力

- [x] 信用卡还款任务必须用户确认
- [x] 用户未确认时不标记完成
- [x] 到期前持续提醒
- [x] 到期后升级为 overdue
- [x] 用户可以延后提醒

## 主动通知能力

- [x] 早间计划
- [x] 晚间复盘
- [x] 高风险任务优先提醒
- [x] 自动失败任务提醒
- [x] 停滞项目提醒

## 安全能力

- [x] 高风险动作需要确认
- [x] 极高风险默认禁止
- [x] 所有执行写入审计日志
- [x] 可以查看任务完成原因
- [x] 可以查看自动完成证据

## 运行可观测性

- [x] `/health` 提供轻量活性检查
- [x] `/ready` 检查 SQLite 连接和核心表
- [x] README 引用的 `.env.example` 已提供

## Go 常驻核心演进

- [x] 已初始化 Git 并创建功能分支
- [x] Go core 可以编译并通过测试：`go test ./...`
- [x] Go core 提供 `/health`、`/ready`、`/status`
- [x] Go core 提供 SQLite 任务创建/列表
- [x] Go core 提供队列 jobs 与 audit logs
- [x] Go core 可以安全取消仍处于 `pending` 的队列 job，非 pending job 不会被取消
- [x] Go core 可以将 pending Python job 派发到 Python FastAPI executor
- [x] Go core 可以批量 drain pending Python jobs
- [x] Go core `/status` 和 CLI `status` 用数据库聚合展示任务/队列状态分布与 queue worker 配置
- [x] Go core `/status` 暴露当前配置的 Python executor URL，便于验收时确认代理目标
- [x] Go core 可以代理 Python executor capabilities
- [x] Go core 提供集中状态机
- [x] Go core 提供 scheduler due scan
- [x] Go core 提供 Telegram Bot 入口
- [x] Go core 提供 OpenAI-compatible LLM client，支持 `/v1/chat/completions`、`/v1/responses`，并可选择 `local-codex` provider 接入本地 Codex CLI
- [x] Telegram `/llm` 可以查看并切换 OpenAI Chat、OpenAI Responses、Local Codex 聊天后端，且不会回显 API key
- [x] Go core `/status` 提供 LLM runtime 脱敏 readiness：base URL host、model、API key configured flag、ready
- [x] Go core 提供 `/agents` 脱敏 Agent Registry，返回 core、LLM、Telegram、S3 Backup Server、Bitwarden SSH Ops 等 Agent 描述
- [x] Go core 提供 `/agent/config/llm` 和 `/agent/config/telegram` 本地 Agent 配置保存端点，写入忽略提交的 `.env`，响应不返回 API key 或 Bot token
- [x] Go tests 证明保存后的 S3、Telegram Bot、LLM 配置进入可用状态：S3 本地 readiness、Telegram preflight/status、LLM fake provider chat
- [x] Go core 支持本地自定义 Agent Profile：`POST /agents` 写入 SQLite，`GET /agents` 合并返回，且不包含 secret 字段
- [x] Go core 支持扫描本地 Agent Profile 文件：`GET /agents/scan` / CLI `agents preview` 只读预览，`POST /agents/scan` / CLI `agents scan` 从 `RESEARCHOPS_AGENT_PROFILE_DIR` 导入只含 `id/name/kind/capability` 的 JSON
- [x] Makefile 提供 `make agents-preview` / `make agents-scan` 作为仓库根目录下的 Agent 文件预览/导入快捷入口
- [x] Go core 支持编辑本地自定义 Agent Profile：`POST /agents/{id}` / CLI `agents update` 只更新 name/kind/capability，不影响内置 Agent
- [x] Go core 支持归档本地自定义 Agent Profile：`POST /agents/{id}/archive` / CLI `agents archive` 仅禁用 custom profile，不删除记录、不影响内置 Agent
- [x] Go core 支持查看和恢复已归档自定义 Agent Profile：`GET /agents/archived`、`POST /agents/{id}/restore` / CLI `agents archived`、`agents restore`
- [x] `make review-status` 输出 `agent_archived_profiles`，便于验收时发现待恢复或误归档的 Agent Profile
- [x] Go core `/status` 提供 S3/OSS 备份配置脱敏状态：`backup.s3`
- [x] Go core `/status` 提供 Bitwarden SSH Ops Agent 本地脱敏预检状态：`ops.bitwarden`
- [x] Go core 提供本地 `/agent/config/s3` Agent 配置保存端点，并兼容 `/config/s3`；可写入忽略提交的 `.env`、更新运行时状态并同步 Python executor，响应不返回 S3 key
- [x] Python FastAPI 提供 executor backend：`/executor/capabilities`、`/executor/run`
- [x] Python executor 提供 `s3-backup-check` 只读 S3/OSS 备份证据检查，不上传、不删除、不输出 secret
- [x] React + TypeScript + Vite 前端已添加到 `frontend/`
- [x] 前端 overview 使用 `/status` 聚合任务/队列指标
- [x] 前端 `/#telegram` 提供 Telegram Bot Settings 和 Bot Token / Chat ID 保存按钮，不在状态响应中暴露 bot token
- [x] 前端 `/#llm` 提供 LLM Settings、OpenAI Chat / OpenAI Responses / Local Codex provider 选择、base URL、API key、model、本地 Codex 命令保存按钮和 LLM Chat
- [x] 前端 overview 显示 Core Gateway Agent，不重复显示 LLM / Telegram / S3 设置表单
- [x] 前端 `/#commands` 集中展示 LLM、Telegram、S3、Bitwarden 等所有本地 Local Check Command
- [x] 前端渲染检查会实际渲染 `/`、`/#agents`、`/#llm`、`/#telegram`、`/#commands`，并确认旧 `#backup` 不再渲染 S3 Backup 页面
- [x] 前端 `/#agents` 消费 Go `/agents`，提供 Agent Registry，并把 S3 Backup Server Agent、Bitwarden SSH Ops Agent 作为 Agent 全局设置面管理
- [x] 前端 `/#agents` 可以创建本地自定义 Agent Profile，新增条目进入 Agent Registry 但不会直接执行远程操作
- [x] 前端 `/#agents` 可以点击 `Scan Agents` 调用 `POST /agents/scan`，再刷新 `GET /agents` 和 `GET /agents/archived`
- [x] 前端 `/#agents` 显示 Agent File Scan 诊断，包含扫描目录、文件数、有效文件数、错误数和已检测 Profile 清单
- [x] 前端 `/#agents` 对 custom Agent Profile 提供编辑操作，内置 Agent 不显示编辑按钮
- [x] 前端 `/#agents` 对 custom Agent Profile 提供归档操作，内置 Agent 不显示归档按钮
- [x] 前端 `/#agents` 显示 Archived Agent Profiles 面板并可恢复已归档 custom profile
- [x] 前端 render check 直接渲染含 custom、archived 与内置条目的 Agent Registry，验证编辑/归档/恢复按钮只出现在 custom Agent Profile 行
- [x] 前端 S3 Backup Server Agent 可以通过 `Save Config` 保存 S3/OSS 配置到本地后端，不把 key 暴露到状态响应或队列输入
- [x] 前端已删除独立 S3 Backup 页面；S3 配置留在 `/#agents` 的 S3 Backup Server Agent 下，证据检查通过 CLI 或 Queue enqueue
- [x] Go core 提供 `telegram check` 脱敏预检，不联网即可确认 Telegram 配置状态
- [x] Go core 提供 `telegram commands` / `make telegram-menu-check` 脱敏联网检查，可定位 Telegram 服务端命令菜单是否被覆盖、删除或缓存为旧版本；`make telegram-menu-sync` 可重新注册后再检查
- [x] Telegram 本地预检要求 token 格式可识别，并在 `make review-status` 给出下一步提示
- [x] Makefile 提供 `.env` 感知的 `make telegram-check`、`make telegram-menu-check`、`make telegram-menu-sync`、`make telegram-bot`、`make telegram-start` 和 `make telegram-stop`
- [x] 前端 Command 页提供 `make telegram-check` / `make telegram-menu-check` / `make telegram-menu-sync` / `make telegram-start` / `make telegram-stop` / `make telegram-bot`
- [x] `make local-start` / `make local-stop` / `make local-restart` 覆盖托管 Telegram bot；Telegram `/restart` 会在回复后后台重启 Telegram、Go core、Python executor 和 Web frontend
- [x] `make review-status` 展示 Go runtime Telegram 状态和本地 Telegram 预检状态
- [x] Makefile 提供 `make s3-check` S3/OSS 备份配置脱敏预检
- [x] `make review-status` 展示 Go runtime S3 状态和本地 S3 预检状态
- [x] Makefile 提供 `make bitwarden-check` Bitwarden SSH Ops Agent 本地脱敏预检
- [x] `make review-status` 展示 Go runtime Bitwarden SSH 状态和本地 Bitwarden SSH 预检状态
- [x] Go core 和 Makefile 提供 `llm check` / `make llm-check` 脱敏预检，显示 provider 和本地 Codex CLI 可用性
- [x] `make review-status` 展示本地 LLM 预检状态，不输出 API key
- [x] Go core、`.env.example` 和文档默认 LLM provider 对齐到 `https://code.aniian.com` / `gpt-5.5`，密钥仍只从本地环境注入
- [x] 前端 LLM 页展示 runtime model；本地 `make llm-check` 命令集中在 Command 页
- [x] 前端构建通过：`npm run build`
- [x] 前端渲染检查通过：`npm run render-check`
- [x] Makefile 提供混合架构验证入口：`make test-all PYTHON=.venv/bin/python`
- [x] Makefile 提供离线预检 + 测试构建入口：`make verify PYTHON=.venv/bin/python`
- [x] Makefile 提供统一密钥扫描入口：`make secret-scan`
- [x] Makefile 提供结构化 JSON 断言的 live smoke 入口：`make smoke CHECK_LLM=1`
- [x] live smoke 会校验 Go core 实际 Python executor URL 与验收期望一致
- [x] Makefile 提供一条验收入口：`make acceptance CHECK_LLM=0 PYTHON=.venv/bin/python`
- [x] Makefile 提供自动启动本地验收栈的入口：`make acceptance-live CHECK_LLM=0 PYTHON=.venv/bin/python`
- [x] Makefile 提供最终交付检查入口：`make handoff-check CHECK_LLM=0 PYTHON=.venv/bin/python`
- [x] Makefile 提供本地栈启动/状态/停止入口：`make local-start`、`make local-status`、`make local-stop`
- [x] 本地栈 host/port 覆盖会同步推导 readiness URL 与服务监听地址
- [x] `make local-status` / `make review-status` 会显示 Go core、Python executor、frontend、Telegram bot 是否由本地栈 pid 文件管理
- [x] `make local-status` / `make review-status` 会显示 Telegram bot 日志路径和最近轮询/菜单错误，便于诊断“没有回复”
- [x] 本地栈启动 frontend 时会把 `VITE_GATEWAY_API_URL` 指向当前 Go URL，smoke 会验证前端 API base
- [x] Makefile 提供快速验收状态入口：`make review-status PYTHON=.venv/bin/python`
- [x] `make review-status` 直接输出最终验收审计文件路径和用户验收 pending 状态
- [x] `make local-status` / `make review-status` 展示 Go core 实际配置的 Python executor URL 及其是否匹配验收期望
- [x] Makefile 提供本地环境 doctor 入口：`make doctor PYTHON=.venv/bin/python`
- [x] Makefile 提供工作流完整性入口：`make workflow-doctor`
- [x] `make doctor` 会检查工作流 Part 连续性、交接文件完整性和文件规模约束
- [x] 最终验收审计矩阵已记录在 `workflow/2026-05-19-go-core-personal-assistant/final/acceptance_audit.md`
- [x] `docs/REVIEW_PACKET.md` 提供用户验收交接步骤
- [x] `docs/RUNBOOK.md` 提供本地启动、验收检查、队列操作、worker 与 LLM 配置说明
- [x] README / RUNBOOK 已澄清当前 Docker Compose 仅启动 Python 兼容 API / executor
- [x] 当前本地 Go core、Python executor、frontend、queue drain、LLM endpoint 已完成 live smoke
