from __future__ import annotations

from researchops_gateway.executor import LocalExecutor
from researchops_gateway.tasks import TaskService, parse_command
from researchops_gateway.time_utils import human_dt


HELP_TEXT = """可用命令：
- 添加任务：5月25日信用卡还款，没确认就一直提醒
- 今日任务
- 完成任务：信用卡还款
- 取消任务：信用卡还款
- 延后提醒：信用卡还款，明天上午9点
- 查看风险
- 运行签到
- 检查备份
- 检查服务
- 项目复盘
- 早间计划
- 晚间复盘
"""


class GatewayService:
    def __init__(self, task_service: TaskService, executor: LocalExecutor, timezone: str = "Asia/Shanghai"):
        self.task_service = task_service
        self.executor = executor
        self.timezone = timezone

    def handle_text(self, text: str, actor: str = "user") -> str:
        cmd = parse_command(text, self.timezone)
        if cmd.kind == "empty":
            return "收到空消息。输入“帮助”查看命令。"
        if cmd.kind == "help":
            return HELP_TEXT
        if cmd.kind == "unknown":
            return "我还不能理解这条命令。输入“帮助”查看可用命令。"
        if cmd.kind == "add":
            task = self.task_service.create_task_from_text(text, actor=actor)
            return f"已添加任务：{task['title']}\n状态：{task['status']}\n截止：{human_dt(task.get('due_at'), self.timezone)}"
        if cmd.kind == "today":
            return "今日任务：\n" + self.task_service.format_tasks(self.task_service.list_today())
        if cmd.kind == "risk":
            return "风险/停滞任务：\n" + self.task_service.format_tasks(self.task_service.list_risks())
        if cmd.kind == "done":
            task = self.task_service.mark_user_done(cmd.title, actor=actor)
            return f"已确认完成：{task['title']}"
        if cmd.kind == "cancel":
            task = self.task_service.cancel_task(cmd.title, actor=actor)
            return f"已取消任务：{task['title']}"
        if cmd.kind == "snooze":
            task = self.task_service.snooze_task(cmd.title, cmd.args.get("snoozed_until"), actor=actor)
            return f"已延后提醒：{task['title']}\n延后到：{human_dt(task.get('snoozed_until'), self.timezone)}"
        if cmd.kind == "run_checkin":
            result = self.executor.run_daily_checkin()
            return result.message
        if cmd.kind == "check_backup":
            result = self.executor.run_backup_check()
            return result.message
        if cmd.kind == "check_service":
            result = self.executor.run_service_health_check()
            return result.message
        if cmd.kind == "project_review":
            result = self.executor.run_project_review()
            return result.message
        if cmd.kind == "morning_plan":
            return self.task_service.morning_plan()
        if cmd.kind == "evening_review":
            return self.task_service.evening_review()
        return "命令已收到，但还没有对应处理器。"
