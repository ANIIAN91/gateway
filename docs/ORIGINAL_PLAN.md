# ResearchOps Gateway Agent：极简常驻型个人助手规划实现文档

> 版本：v0.1  
> 定位：不复刻完整 OpenClaw，而是实现一个“常驻 Gateway + 主动任务管家 + 可控执行器”的最小可运行系统。  
> 核心目标：让系统长期运行，自动维护任务状态，能自动完成低风险任务，对高风险任务持续提醒，并通过 Telegram / Web 主动通知用户。

---

## 1. 项目一句话定位

ResearchOps Gateway Agent 是一个面向个人科研、项目开发和服务器运维的常驻型个人助手后台。

它不是普通 Todo List，也不是复杂多 Agent 平台，而是一个长期运行的 Gateway：

- 接收用户消息。
- 维护任务、提醒、状态和证据。
- 根据任务类型判断是否可以自动完成。
- 对需要人工确认的任务持续提醒。
- 对低风险任务自动执行。
- 对高风险任务请求确认。
- 所有判断、执行、提醒都留下审计日志。

核心原则：

> 未确认不等于未完成；自动完成必须有证据；高风险任务必须人工确认；到期任务不能自动消失。

---

## 2. 解决的问题

普通任务系统的问题：

1. 用户没点完成，系统只能认为“未完成”。
2. 系统自动做完了任务，却不能自动更新状态。
3. 到期任务容易被静默跳过。
4. 不区分“自动执行任务”和“人工责任任务”。
5. 不能根据风险等级决定是否需要确认。
6. 缺少证据链，无法知道任务为什么被标记完成。

本项目要解决的是：

- 每日签到这类任务：程序执行成功后自动标记今日完成。
- 信用卡还款这类任务：用户没确认就不标记完成，并持续提醒。
- 论文、项目推进这类任务：不简单判定失败，而是标记为待推进、停滞或需要关注。
- 备份、服务检查这类任务：根据日志、状态、文件等证据自动判断是否完成或异常。

---

## 3. MVP 边界

### 3.1 必须做

第一版必须包含：

| 模块 | 作用 |
|---|---|
| Gateway | 常驻进程，接收消息和事件 |
| Telegram Bot | 第一阶段的主要交互入口 |
| Scheduler | 定时触发任务、检查任务状态 |
| Task Manager | 管理任务模板和任务实例 |
| State Machine | 维护任务状态流转 |
| Policy Engine | 判断是否允许自动执行 |
| Executor | 执行低风险白名单任务 |
| Notifier | 主动通知用户 |
| SQLite Storage | 保存任务、事件、日志和配置 |
| Audit Log | 记录每次判断和执行 |

### 3.2 暂时不做

第一版不做：

| 功能 | 原因 |
|---|---|
| 多 Agent 协作 | 复杂度高，先用一个 Gateway Agent |
| 技能市场 | 安全风险高，先做本地白名单技能 |
| 语音交互 | 不是核心闭环 |
| Canvas | 第一版用 Telegram / Web 即可 |
| 多用户系统 | 先做个人助手 |
| 自动付款 | 高风险，不进入 MVP |
| 自动删除文件 | 高风险，不进入 MVP |
| 完整移动端 App | 可以后期再做 |

---

## 4. 核心架构

整体结构：

```text
Telegram / Web
      ↓
Gateway
      ↓
Event Router
      ↓
Task Manager
      ↓
Planner / Judge
      ↓
Policy Engine
      ↓
Job Queue
      ↓
Executor
      ↓
Audit Log / SQLite
      ↓
Notifier
```

简化理解：

| 组件 | 类比 | 职责 |
|---|---|---|
| Gateway | 门口 | 接收消息、事件和指令 |
| Scheduler | 闹钟 | 到点触发任务 |
| Task Manager | 任务本 | 维护任务模板和实例 |
| Policy Engine | 门卫 | 判断是否允许自动执行 |
| Executor | 干活的人 | 执行白名单任务 |
| Notifier | 嘴 | 主动通知用户 |
| Audit Log | 账本 | 记录所有判断和动作 |
| SQLite | 记事本 | 保存状态和历史 |

---

## 5. 任务系统设计

### 5.1 任务分层

任务分为两层：

```text
Task Template：任务模板
Task Instance：任务实例
```

例如：

任务模板：

```text
每日签到
每天 08:00 自动执行
执行成功后自动标记完成
失败后提醒用户
```

每天生成一个实例：

```text
2026-05-18 每日签到
2026-05-19 每日签到
2026-05-20 每日签到
```

每个实例有自己的状态、证据、提醒记录和完成记录。

---

## 6. 任务类型

### 6.1 自动执行型任务

适合：

- 每日签到。
- 自动备份。
- 服务健康检查。
- RSS 检查。
- Git 状态检查。
- 定时资料检索。
- 自动生成日报草稿。

特点：

- 系统可以自动执行。
- 成功后可以自动标记完成。
- 失败后提醒用户。
- 必须保存执行证据。

示例：

```text
任务：每日签到
类型：自动执行型
触发：每天 08:00
成功条件：签到接口返回 success
完成方式：自动完成
失败动作：提醒用户
```

---

### 6.2 自动验证型任务

适合：

- 检查备份是否存在。
- 检查服务是否在线。
- 检查账单是否已出。
- 检查论文文件是否更新。
- 检查某个目录是否生成新结果。

特点：

- 系统不一定负责执行。
- 但系统可以通过证据判断状态。
- 检测到证据后可自动更新状态。
- 没检测到证据时不等于失败，只是等待证据。

示例：

```text
任务：检查备份
类型：自动验证型
触发：每天 23:00
证据：S3 中存在今日备份文件
成功：自动标记完成
失败：标记为风险并提醒
```

---

### 6.3 人工确认型任务

适合：

- 信用卡还款。
- 交材料。
- 缴费。
- 预约。
- 面试。
- 联系导师。
- 提交申请。
- 重要邮件回复。

特点：

- 必须用户确认。
- 没有确认就不标记完成。
- 到期前持续提醒。
- 到期后升级为风险。
- 不允许系统擅自完成。

示例：

```text
任务：信用卡还款
类型：人工确认型
触发：还款日前 7 天
完成方式：用户确认
未确认动作：持续提醒
到期后动作：升级为逾期风险
```

---

### 6.4 推进型任务

适合：

- 写论文。
- 改简历。
- 开发项目。
- 阅读文献。
- 整理实验结果。
- 完成某个阶段报告。

特点：

- 不适合每天强行判定完成或失败。
- 更适合判断是否停滞。
- 如果长时间没推进，则提醒用户。
- 可以拆成更小的下一步动作。

示例：

```text
任务：推进 BoxInst 论文创新点
类型：推进型任务
判断方式：检查最近是否有文件更新、笔记更新、对话推进或用户确认
未推进：标记为停滞
动作：提醒用户拆成更小任务
```

---

## 7. 任务状态机

### 7.1 推荐状态

任务实例状态：

| 状态 | 含义 |
|---|---|
| scheduled | 已计划，等待触发 |
| active | 当前需要关注 |
| auto_running | 自动执行中 |
| auto_done | 系统自动完成 |
| user_done | 用户确认完成 |
| waiting_confirm | 等待用户确认 |
| waiting_evidence | 等待证据 |
| stale | 长时间未推进 |
| risk | 有风险，需要关注 |
| overdue | 已过期 |
| failed | 自动执行失败 |
| snoozed | 已延后提醒 |
| cancelled | 已取消 |

### 7.2 关键原则

```text
waiting_confirm ≠ failed
waiting_evidence ≠ failed
stale ≠ failed
overdue ≠ cancelled
auto_done 必须有 evidence
user_done 必须有用户确认记录
```

也就是说：

- 等待确认不是失败。
- 等待证据不是失败。
- 长时间没推进不是失败。
- 到期未确认不是自动取消。
- 系统自动完成必须有证据。
- 用户完成必须有确认记录。

---

## 8. 完成规则

每个任务模板都必须配置完成规则。

推荐字段：

| 字段 | 含义 |
|---|---|
| completion_mode | 完成模式 |
| auto_complete_on_success | 自动执行成功后是否自动完成 |
| requires_user_confirmation | 是否必须用户确认 |
| mark_incomplete_without_signal | 没有信号时是否标记未完成 |
| remind_until_done | 是否持续提醒直到完成 |
| evidence_required | 是否必须有证据 |
| risk_level | 风险等级 |

### 8.1 每日签到规则

```text
completion_mode: auto
auto_complete_on_success: true
requires_user_confirmation: false
mark_incomplete_without_signal: false
remind_until_done: false
evidence_required: true
risk_level: low
```

含义：

- 程序签到成功后自动完成。
- 不需要用户确认。
- 没有执行记录时不直接标记未完成，而是标记异常。
- 失败时提醒。

---

### 8.2 信用卡还款规则

```text
completion_mode: user_confirm
auto_complete_on_success: false
requires_user_confirmation: true
mark_incomplete_without_signal: false
remind_until_done: true
evidence_required: false
risk_level: high
```

含义：

- 必须用户确认。
- 没确认就不完成。
- 到期前持续提醒。
- 到期后升级风险。
- 不允许系统擅自标记完成。

---

### 8.3 备份检查规则

```text
completion_mode: evidence
auto_complete_on_success: true
requires_user_confirmation: false
mark_incomplete_without_signal: false
remind_until_done: true
evidence_required: true
risk_level: medium
```

含义：

- 发现备份证据后自动完成。
- 没有备份证据时标记风险。
- 需要持续提醒直到恢复正常。

---

### 8.4 论文推进规则

```text
completion_mode: progress
auto_complete_on_success: false
requires_user_confirmation: false
mark_incomplete_without_signal: false
remind_until_done: false
evidence_required: false
risk_level: medium
```

含义：

- 不强行判断完成。
- 根据最近是否推进判断状态。
- 停滞后提醒用户拆分任务。
- 适合做项目和科研推进。

---

## 9. 风险等级设计

| 等级 | 类型 | 是否可自动执行 |
|---|---|---|
| L0 | 只读、总结、提醒 | 可以自动 |
| L1 | 写入草稿、生成计划、整理 Markdown | 可以自动，但记录日志 |
| L2 | 修改项目文件、运行白名单脚本、调用外部 API | 需要条件确认 |
| L3 | 发邮件、改服务器配置、财务相关操作 | 必须人工确认 |
| L4 | 删除数据、读取密钥、付款、敏感目录操作 | 默认禁止 |

原则：

```text
低风险自动做。
中风险先确认或只做草稿。
高风险必须确认。
极高风险默认禁止。
```

---

## 10. 主动提醒机制

### 10.1 提醒类型

第一版支持 5 类提醒：

| 类型 | 示例 |
|---|---|
| 每日计划 | 今天最该做什么 |
| 晚间复盘 | 今天哪些任务未推进 |
| 截止日期提醒 | 信用卡还款、交材料 |
| 停滞提醒 | 某项目 3 天未推进 |
| 异常提醒 | 签到失败、备份失败、服务掉线 |

---

### 10.2 提醒策略

每个任务可以配置提醒策略。

示例：

```text
信用卡还款：
- 到期前 7 天开始提醒
- 到期前 3 天每天提醒
- 到期前 1 天加强提醒
- 到期当天高优先级提醒
- 到期后每天提醒，直到用户确认完成、延期或取消
```

```text
每日签到：
- 自动执行成功：不提醒或仅汇总
- 自动执行失败：立即提醒
- 连续失败 2 次：升级提醒
```

```text
论文推进：
- 3 天没有推进：轻提醒
- 7 天没有推进：建议拆成小任务
- 14 天没有推进：提示是否暂停或重设目标
```

---

## 11. 数据库设计

第一版使用 SQLite。

### 11.1 task_templates

任务模板表。

| 字段 | 说明 |
|---|---|
| id | 模板 ID |
| title | 任务标题 |
| description | 任务描述 |
| task_type | 任务类型 |
| completion_mode | 完成模式 |
| risk_level | 风险等级 |
| repeat_rule | 重复规则 |
| due_rule | 到期规则 |
| remind_policy | 提醒策略 |
| auto_complete_on_success | 是否自动完成 |
| requires_user_confirmation | 是否需要确认 |
| evidence_required | 是否需要证据 |
| enabled | 是否启用 |
| created_at | 创建时间 |
| updated_at | 更新时间 |

---

### 11.2 task_instances

任务实例表。

| 字段 | 说明 |
|---|---|
| id | 实例 ID |
| template_id | 来源模板 |
| title | 实例标题 |
| status | 当前状态 |
| scheduled_at | 计划时间 |
| due_at | 到期时间 |
| completed_at | 完成时间 |
| completion_source | 完成来源：auto / user / evidence |
| evidence_id | 证据 ID |
| last_reminded_at | 上次提醒时间 |
| reminder_count | 提醒次数 |
| created_at | 创建时间 |
| updated_at | 更新时间 |

---

### 11.3 task_events

任务事件表。

| 字段 | 说明 |
|---|---|
| id | 事件 ID |
| task_instance_id | 所属任务实例 |
| event_type | 事件类型 |
| message | 事件说明 |
| evidence_id | 关联证据 |
| created_at | 创建时间 |

事件类型示例：

| 事件 | 含义 |
|---|---|
| created | 任务创建 |
| scheduled | 任务已计划 |
| triggered | 任务被触发 |
| auto_run_started | 自动执行开始 |
| auto_run_success | 自动执行成功 |
| auto_run_failed | 自动执行失败 |
| evidence_detected | 检测到证据 |
| user_mark_done | 用户标记完成 |
| reminder_sent | 已发送提醒 |
| snoozed | 用户延后 |
| deadline_passed | 截止日期已过 |
| escalated | 风险升级 |
| cancelled | 用户取消 |

---

### 11.4 evidences

证据表。

| 字段 | 说明 |
|---|---|
| id | 证据 ID |
| evidence_type | 证据类型 |
| source | 来源 |
| content | 证据内容 |
| confidence | 置信度 |
| created_at | 创建时间 |

证据示例：

| 任务 | 证据 |
|---|---|
| 每日签到 | API 返回 success |
| 备份检查 | S3 中存在今日备份文件 |
| 服务检查 | HTTP 200 / systemd active |
| Git 推进 | 今日有 commit |
| 文件推进 | 指定文件今日被修改 |

---

### 11.5 jobs

执行任务表。

| 字段 | 说明 |
|---|---|
| id | Job ID |
| task_instance_id | 所属任务实例 |
| job_type | Job 类型 |
| status | pending / running / success / failed |
| executor | 执行器 |
| input | 输入 |
| output | 输出 |
| error | 错误信息 |
| started_at | 开始时间 |
| finished_at | 结束时间 |

---

### 11.6 audit_logs

审计日志表。

| 字段 | 说明 |
|---|---|
| id | 日志 ID |
| actor | 谁触发：user / system / scheduler / executor |
| action | 做了什么 |
| target_type | 目标类型 |
| target_id | 目标 ID |
| decision | 允许 / 拒绝 / 需要确认 |
| reason | 原因 |
| created_at | 创建时间 |

---

## 12. 本地技能设计

第一版不做技能市场，只做本地白名单技能。

目录结构：

```text
skills/
├─ daily-checkin.md
├─ backup-check.md
├─ server-health-check.md
├─ project-review.md
├─ paper-progress-check.md
├─ daily-plan.md
└─ evening-review.md
```

每个技能是一个契约，不是随意脚本。

技能文件建议包含：

| 字段 | 说明 |
|---|---|
| name | 技能名称 |
| description | 技能说明 |
| risk_level | 风险等级 |
| trigger | 触发方式 |
| allowed_read | 允许读取的范围 |
| allowed_write | 允许写入的范围 |
| requires_confirmation | 是否需要确认 |
| expected_output | 期望输出 |
| rollback | 回滚方式 |
| failure_policy | 失败处理方式 |

示例：每日签到技能。

```text
name: daily-checkin
risk_level: low
trigger: 每天 08:00
allowed_read: 配置文件中的签到目标
allowed_write: 任务状态和日志
requires_confirmation: false
success_condition: 返回 success 或检测到签到完成状态
failure_policy: 失败后提醒用户
```

示例：信用卡还款提醒技能。

```text
name: credit-card-repayment-reminder
risk_level: high
trigger: 到期前 7 天开始
allowed_read: 用户配置的还款日期和提醒策略
allowed_write: 任务状态和提醒日志
requires_confirmation: true
success_condition: 用户确认已完成
failure_policy: 未确认则持续提醒
```

---

## 13. 交互设计

### 13.1 用户输入

用户可以通过 Telegram 输入：

```text
添加任务：5月25日提醒我信用卡还款，没确认就一直提醒
```

系统解析为：

```text
任务：信用卡还款
类型：人工确认型
到期日：5月25日
提醒策略：提前 7 天开始，未确认持续提醒
完成方式：用户确认
风险等级：高
```

---

### 13.2 系统主动提醒

到期前提醒：

```text
信用卡还款提醒

还款日：5月25日
当前状态：等待确认
距离到期：3天

请确认：
1. 已还款
2. 延后提醒
3. 修改还款日
4. 取消任务
```

自动任务完成提醒：

```text
每日签到已自动完成

时间：08:01
证据：签到接口返回 success
状态：今日完成
```

自动任务失败提醒：

```text
每日签到失败

时间：08:01
原因：接口返回异常
状态：需要关注

是否重试？
1. 立即重试
2. 稍后提醒
3. 今天忽略
```

项目停滞提醒：

```text
ResearchOps Gateway 已 3 天没有推进

最近一次记录：5月15日
建议下一步：完成任务状态机设计
是否拆成 3 个小任务？
```

---

## 14. 每日流程

### 14.1 早间计划

每天早上：

1. 读取今日到期任务。
2. 读取今日自动任务。
3. 读取停滞项目。
4. 读取高风险未确认任务。
5. 生成今日建议。
6. 主动发送给用户。

输出示例：

```text
今日建议优先处理：

1. 信用卡还款确认
   原因：距离还款日还有 2 天，尚未确认完成。

2. ResearchOps Gateway 状态机文档
   原因：这是当前项目的核心模块，已停滞 3 天。

3. 服务器备份检查
   原因：昨晚备份未检测到成功证据。
```

---

### 14.2 白天执行

白天系统做：

1. 执行自动任务。
2. 检查任务证据。
3. 对异常任务提醒。
4. 对用户回复进行状态更新。
5. 对需要确认的任务持续等待。

---

### 14.3 晚间复盘

晚上系统做：

1. 汇总自动完成任务。
2. 汇总用户确认任务。
3. 汇总未确认高风险任务。
4. 汇总停滞项目。
5. 建议明日安排。

输出示例：

```text
今日复盘：

已自动完成：
- 每日签到
- 服务健康检查

已确认完成：
- 修改简历项目描述

仍需关注：
- 信用卡还款：等待确认
- 论文创新点整理：已停滞 3 天

建议明天优先：
1. 确认信用卡还款
2. 完成 BoxInst 邻接实例约束小节
3. 补 ResearchOps Gateway README
```

---

## 15. API / 命令设计

第一版只需要少量命令。

### 15.1 任务管理命令

| 命令 | 作用 |
|---|---|
| 添加任务 | 新建任务 |
| 今日任务 | 查看今日任务 |
| 完成任务 | 用户确认完成 |
| 延后提醒 | 暂时不提醒 |
| 取消任务 | 取消任务 |
| 修改时间 | 修改到期时间 |
| 查看风险 | 查看高风险任务 |

示例：

```text
添加任务：5月25日信用卡还款，没确认就一直提醒
完成任务：信用卡还款
延后提醒：信用卡还款，明天上午9点再提醒
今日任务
查看风险
```

---

### 15.2 自动任务命令

| 命令 | 作用 |
|---|---|
| 运行签到 | 手动触发签到 |
| 检查备份 | 手动检查备份状态 |
| 检查服务 | 手动检查服务状态 |
| 项目复盘 | 检查项目推进状态 |
| 晚间复盘 | 手动生成复盘 |

---

## 16. 实现阶段

### 阶段 1：常驻 Gateway + Telegram

目标：

- 程序可长期运行。
- Telegram 可收发消息。
- SQLite 可保存任务。
- 可以添加任务、查看今日任务、手动完成任务。

验收标准：

```text
用户发送“添加任务：明天还信用卡”
系统能创建任务。
用户发送“今日任务”
系统能返回任务列表。
用户发送“完成信用卡还款”
系统能标记 user_done。
```

---

### 阶段 2：任务状态机

目标：

- 支持任务模板和任务实例。
- 支持不同 completion_mode。
- 支持状态流转。
- 支持 task_events。

验收标准：

```text
自动任务成功后状态变为 auto_done。
人工确认任务不因时间过去自动完成。
过期未确认任务变为 overdue 或 risk。
每次状态变化都有 task_event。
```

---

### 阶段 3：Scheduler + 主动提醒

目标：

- 支持每日定时检查。
- 支持到期提醒。
- 支持未确认持续提醒。
- 支持早间计划和晚间复盘。

验收标准：

```text
每天早上自动发送今日计划。
每天晚上自动发送复盘。
信用卡还款未确认会持续提醒。
每日签到成功不会重复打扰用户。
```

---

### 阶段 4：Executor + 自动任务

目标：

- 支持白名单自动任务。
- 支持每日签到。
- 支持备份检查。
- 支持服务健康检查。
- 支持执行证据保存。

验收标准：

```text
每日签到成功后自动标记 auto_done。
备份文件存在时自动标记完成。
服务异常时主动提醒。
所有自动完成都有 evidence。
```

---

### 阶段 5：项目推进助手

目标：

- 支持项目目录检查。
- 支持文件更新时间检查。
- 支持 Git 状态检查。
- 支持停滞判断。
- 支持生成下一步建议。

验收标准：

```text
指定项目 3 天没有推进时提醒。
可以生成“下一步 3 个小任务”。
可以每天汇总项目状态。
```

---

### 阶段 6：Web 控制台

目标：

- 查看任务。
- 查看事件。
- 查看审计日志。
- 修改任务配置。
- 管理技能启用状态。

验收标准：

```text
用户可以在网页上查看所有任务。
用户可以查看某任务为什么被标记完成。
用户可以修改提醒策略。
用户可以禁用某个自动技能。
```

---

## 17. 推荐技术栈

### 17.1 简化版

适合最快做出来：

| 部分 | 技术 |
|---|---|
| 主程序 | Python |
| Web API | FastAPI |
| 数据库 | SQLite |
| 定时任务 | APScheduler |
| Telegram | python-telegram-bot |
| LLM 调用 | OpenAI-compatible API |
| 前端 | 后期再做，先不用 |

优点：

- 快速实现。
- 适合 MVP。
- 方便接 LLM。
- 方便写脚本。

缺点：

- 长期 daemon 稳定性要额外注意。
- 权限和执行隔离需要认真设计。

---

### 17.2 稳定版

适合后期长期运行：

| 部分 | 技术 |
|---|---|
| Gateway Core | Go |
| Web API | FastAPI 或 Go HTTP |
| Executor Scripts | Python |
| 数据库 | SQLite |
| 前端 | 简单 Web 控制台 |
| 部署 | Docker Compose |

优点：

- 常驻服务更稳。
- Core 和 Executor 分离。
- 适合长期运行。
- 权限边界更清晰。

缺点：

- 初期开发成本略高。
- 需要设计 Go 与 Python 的调用边界。

---

## 18. 推荐第一版目录结构

```text
researchops-gateway/
├─ README.md
├─ config/
│  ├─ app.yaml
│  ├─ tasks.yaml
│  └─ skills.yaml
├─ app/
│  ├─ gateway/
│  ├─ scheduler/
│  ├─ tasks/
│  ├─ policy/
│  ├─ jobs/
│  ├─ executor/
│  ├─ notifier/
│  ├─ storage/
│  └─ audit/
├─ skills/
│  ├─ daily-checkin.md
│  ├─ backup-check.md
│  ├─ server-health-check.md
│  ├─ project-review.md
│  ├─ daily-plan.md
│  └─ evening-review.md
├─ data/
│  └─ gateway.sqlite
├─ logs/
├─ docs/
│  ├─ DESIGN.md
│  ├─ STATE_MACHINE.md
│  ├─ TASK_MODEL.md
│  └─ SECURITY_POLICY.md
└─ docker-compose.yml
```

---

## 19. 安全边界

### 19.1 默认禁止

以下行为默认禁止：

- 删除文件。
- 读取浏览器密码。
- 读取密钥文件。
- 自动付款。
- 自动转账。
- 自动发送正式邮件。
- 修改服务器防火墙。
- 修改 SSH 配置。
- 对外暴露新端口。
- 执行未知脚本。
- 安装未知依赖。

### 19.2 需要确认

以下行为必须确认：

- 修改项目文件。
- 运行维护脚本。
- 发送邮件。
- 改服务器配置。
- 修改任务规则。
- 修改自动执行策略。
- 访问外部 API。
- 写入重要目录。

### 19.3 可以自动

以下行为可以自动：

- 只读检查。
- 生成计划。
- 生成草稿。
- 发送提醒。
- 写入自身日志。
- 更新任务状态。
- 执行低风险签到。
- 检查服务状态。
- 检查备份是否存在。

---

## 20. 审计与回滚

每次动作必须记录：

```text
谁触发
什么时候触发
要做什么
系统如何判断
是否允许执行
执行结果如何
证据是什么
是否通知用户
```

自动完成任务时必须能回答：

```text
为什么这个任务被标记完成？
完成证据是什么？
是谁完成的？
什么时候完成的？
是否经过用户确认？
```

高风险任务必须能回答：

```text
为什么一直提醒我？
为什么不能自动完成？
我是否确认过？
是否已经到期？
```

---

## 21. 典型任务样例

### 21.1 每日签到

```text
任务名称：每日签到
任务类型：自动执行型
触发规则：每天 08:00
完成方式：自动完成
风险等级：低
成功证据：签到接口返回 success
失败动作：提醒用户
是否持续提醒：否
```

状态流转：

```text
scheduled
↓
auto_running
↓
auto_done
```

失败时：

```text
scheduled
↓
auto_running
↓
failed
↓
reminder_sent
```

---

### 21.2 信用卡还款

```text
任务名称：信用卡还款
任务类型：人工确认型
触发规则：还款日前 7 天开始
完成方式：用户确认
风险等级：高
成功证据：用户确认
失败动作：持续提醒
是否持续提醒：是
```

状态流转：

```text
scheduled
↓
active
↓
waiting_confirm
↓
user_done
```

到期未确认：

```text
waiting_confirm
↓
risk
↓
overdue
↓
reminder_sent
```

---

### 21.3 备份检查

```text
任务名称：服务器备份检查
任务类型：自动验证型
触发规则：每天 23:30
完成方式：证据完成
风险等级：中
成功证据：S3 中存在今日备份文件
失败动作：提醒用户
是否持续提醒：是
```

状态流转：

```text
scheduled
↓
waiting_evidence
↓
auto_done
```

失败时：

```text
waiting_evidence
↓
risk
↓
reminder_sent
```

---

### 21.4 论文推进

```text
任务名称：BoxInst 论文推进
任务类型：推进型任务
触发规则：每天晚间检查
完成方式：用户确认或检测推进证据
风险等级：中
成功证据：文档更新、笔记更新、实验记录更新、用户确认
失败动作：标记停滞并建议拆分
是否持续提醒：否，按停滞天数提醒
```

状态流转：

```text
active
↓
waiting_evidence
↓
stale
↓
reminder_sent
```

---

## 22. 第一版开发顺序

推荐顺序：

```text
1. SQLite 表结构
2. Task Template / Task Instance
3. Telegram 收发消息
4. 添加任务 / 查看任务 / 完成任务
5. 状态机
6. Scheduler
7. 主动提醒
8. 每日计划
9. 晚间复盘
10. 自动签到技能
11. 备份检查技能
12. 服务健康检查技能
13. 项目推进检查
14. 审计日志页面
15. Web 控制台
```

不要先做：

```text
多 Agent
复杂前端
技能市场
语音
移动端
复杂工作流编排
```

---

## 23. MVP 验收清单

### 23.1 基础能力

- [ ] 程序可以常驻运行。
- [ ] Telegram 可以接收用户消息。
- [ ] Telegram 可以主动发送提醒。
- [ ] SQLite 可以保存任务。
- [ ] 可以添加任务。
- [ ] 可以查看今日任务。
- [ ] 可以手动完成任务。
- [ ] 可以取消任务。
- [ ] 可以延后提醒。

### 23.2 状态机能力

- [ ] 支持 scheduled。
- [ ] 支持 active。
- [ ] 支持 auto_running。
- [ ] 支持 auto_done。
- [ ] 支持 user_done。
- [ ] 支持 waiting_confirm。
- [ ] 支持 waiting_evidence。
- [ ] 支持 risk。
- [ ] 支持 overdue。
- [ ] 支持 failed。
- [ ] 所有状态变化都有事件记录。

### 23.3 自动任务能力

- [ ] 自动签到成功后自动完成。
- [ ] 自动任务失败后提醒用户。
- [ ] 自动完成必须保存证据。
- [ ] 自动任务不需要用户手动打勾。

### 23.4 人工确认能力

- [ ] 信用卡还款任务必须用户确认。
- [ ] 用户未确认时不标记完成。
- [ ] 到期前持续提醒。
- [ ] 到期后升级为风险。
- [ ] 用户可以延后提醒。
- [ ] 用户可以修改到期日。

### 23.5 主动通知能力

- [ ] 早上发送今日计划。
- [ ] 晚上发送复盘。
- [ ] 高风险任务优先提醒。
- [ ] 自动失败任务及时提醒。
- [ ] 停滞项目定期提醒。

### 23.6 安全能力

- [ ] 高风险动作需要确认。
- [ ] 默认禁止危险动作。
- [ ] 所有执行写入审计日志。
- [ ] 可以查看任务完成原因。
- [ ] 可以查看自动完成证据。

---

## 24. 适合作为简历项目的表达

项目名称：

```text
ResearchOps Gateway Agent
```

项目描述：

```text
设计并实现一个常驻型个人 Gateway Agent，用于管理科研、开发和运维任务。系统支持 Telegram 交互、任务状态机、定时调度、主动提醒、自动任务执行、人工确认机制、证据链记录和审计日志。通过区分自动执行型、自动验证型、人工确认型和推进型任务，解决普通 Todo 系统无法自动判定完成、无法持续提醒高风险任务、缺少执行证据的问题。
```

技术亮点：

```text
1. 设计任务状态机，区分 auto_done、user_done、waiting_confirm、waiting_evidence、risk、overdue 等状态。
2. 设计完成规则系统，使低风险任务可自动完成，高风险任务必须用户确认。
3. 设计证据链机制，所有自动完成任务都保存执行证据。
4. 设计主动提醒机制，支持每日计划、晚间复盘、到期提醒、停滞提醒和异常提醒。
5. 设计 Policy Engine，对不同风险等级的任务采取自动执行、请求确认或默认禁止策略。
6. 使用 SQLite 保存任务、事件、证据和审计日志，保证系统可追踪、可恢复。
```

---

## 25. 最终目标

最终这个系统应该像一个轻量但靠谱的个人管家：

- 它不会替你乱做高风险决定。
- 它知道哪些任务可以自动完成。
- 它知道哪些任务必须等你确认。
- 它不会因为你没回复就乱判定失败。
- 它会持续提醒真正重要的事情。
- 它会记录为什么一个任务被完成、延期、取消或升级风险。
- 它能从“提醒你”逐渐扩展到“帮你执行低风险任务”。

最终形态：

> 一个长期运行的、主动的、可审计的、以任务状态机为核心的个人 Gateway Agent。
