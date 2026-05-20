# DESIGN

## 定位

ResearchOps Gateway Agent 是一个极简常驻 Gateway。它不是完整多 Agent 协作平台，而是把任务、状态、证据、提醒、审计这条链路先做成稳定闭环，并用 Agent Registry 管理 S3 Backup Server、Bitwarden SSH Ops 和本地自定义 Agent Profile 等全局能力入口。

## 核心链路

```text
Telegram / Web / CLI
      ↓
GatewayService
      ↓
Command Parser
      ↓
TaskService
      ↓
State Machine / Policy Engine
      ↓
LocalExecutor / Scheduler
      ↓
SQLite Storage
      ↓
Notifier / Audit Log
```

## 模块职责

| 模块 | 职责 |
|---|---|
| GatewayService | 统一接收文本命令并路由 |
| TaskService | 创建任务、状态流转、提醒扫描、计划复盘 |
| SQLiteStorage | SQLite 表结构和基础 CRUD |
| PolicyEngine | 根据风险等级决定允许、确认或拒绝 |
| LocalExecutor | 执行白名单低风险任务和只读检查 |
| GatewayScheduler | 定时扫描、早间计划、晚间复盘、自动检查 |
| Notifier | 控制台/Telegram 通知 |
| FastAPI | Web/API 入口 |

## 第一版不做

- 多 Agent 自主协作
- 技能市场
- 自动付款
- 自动删除文件
- 读取密钥
- 复杂前端

## 扩展方向

1. 把 LocalExecutor 换成受控 Job Queue。
2. 给 Web 加简单控制台页面。
3. 接入 LLM 做任务拆解，但所有执行仍经过 PolicyEngine。
4. 增加备份迁移、服务器巡检、论文推进等专用技能。
