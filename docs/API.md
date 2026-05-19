# API

## Health

```http
GET /health
```

轻量活性检查，只表示 API 进程可响应。

```http
GET /ready
```

Readiness 检查会验证 SQLite 连接和核心表是否可用。健康时返回 200；不健康时返回 503，响应体包含失败的检查项。

## Command

```http
POST /commands
Content-Type: application/json

{"text":"今日任务"}
```

## Tasks

```http
POST /tasks
{"text":"添加任务：5月25日信用卡还款，没确认就一直提醒"}
```

```http
GET /tasks
GET /tasks/today
POST /tasks/done
{"query":"信用卡还款"}
```

## Evidence / Audit

```http
GET /evidences
GET /audit
GET /tasks/{task_id}/events
```

## Plan / Review

```http
GET /plan/morning
GET /review/evening
```
