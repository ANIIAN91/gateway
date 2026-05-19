# STATE MACHINE

## 状态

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

## 关键原则

```text
waiting_confirm ≠ failed
waiting_evidence ≠ failed
stale ≠ failed
overdue ≠ cancelled
auto_done 必须有 evidence
user_done 必须有用户确认记录
```

## 典型流转

### 每日签到

```text
scheduled -> auto_running -> auto_done
scheduled -> auto_running -> failed -> risk
```

### 信用卡还款

```text
waiting_confirm -> user_done
waiting_confirm -> overdue -> user_done
waiting_confirm -> snoozed -> waiting_confirm
```

### 备份检查

```text
waiting_evidence -> auto_done
waiting_evidence -> risk
```

### 项目推进

```text
active -> stale
stale -> active
stale -> user_done
```
