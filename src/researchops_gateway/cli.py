from __future__ import annotations

import argparse
import json
import os
import sys
import time
from pathlib import Path
from typing import Any

from researchops_gateway.config import ensure_runtime_dirs, load_config
from researchops_gateway.executor import LocalExecutor
from researchops_gateway.gateway import GatewayService
from researchops_gateway.health import build_readiness_report
from researchops_gateway.notifier import ConsoleNotifier, Notifier
from researchops_gateway.policy import PolicyEngine
from researchops_gateway.scheduler import GatewayScheduler
from researchops_gateway.storage import SQLiteStorage
from researchops_gateway.tasks import TaskService


def build_services(config_path: str | None = None, notifier: Notifier | None = None) -> dict[str, Any]:
    cfg = load_config(config_path)
    ensure_runtime_dirs(cfg)
    storage = SQLiteStorage(cfg.db_path)
    storage.init()
    task_service = TaskService(storage, cfg.timezone)
    policy = PolicyEngine()
    executor = LocalExecutor(task_service, policy, cfg)
    gateway = GatewayService(task_service, executor, cfg.timezone)
    notifier = notifier or ConsoleNotifier()
    scheduler = GatewayScheduler(task_service, executor, notifier, cfg)
    return {
        "config": cfg,
        "storage": storage,
        "task_service": task_service,
        "policy": policy,
        "executor": executor,
        "gateway": gateway,
        "notifier": notifier,
        "scheduler": scheduler,
    }


def main(argv: list[str] | None = None) -> None:
    parser = argparse.ArgumentParser(prog="researchops-gateway")
    parser.add_argument("--config", default=os.getenv("RESEARCHOPS_CONFIG", "config/app.yaml"))
    sub = parser.add_subparsers(dest="command")

    sub.add_parser("init", help="initialize database and runtime dirs")

    p_cmd = sub.add_parser("command", help="run one gateway command")
    p_cmd.add_argument("text")

    p_console = sub.add_parser("console", help="interactive console")
    p_console.add_argument("--prompt", default="rg> ")

    p_serve = sub.add_parser("serve", help="start FastAPI server")
    p_serve.add_argument("--host", default="127.0.0.1")
    p_serve.add_argument("--port", type=int, default=8000)

    sub.add_parser("daemon", help="start scheduler and optional Telegram bot")
    sub.add_parser("scan", help="run one due-task scan")
    sub.add_parser("health", help="print readiness report and exit nonzero if unhealthy")
    sub.add_parser("seed-demo", help="create demo tasks")

    args = parser.parse_args(argv)
    if not args.command:
        parser.print_help()
        return

    if args.command == "serve":
        import uvicorn
        from researchops_gateway.api import create_app

        app = create_app(args.config)
        uvicorn.run(app, host=args.host, port=args.port)
        return

    services = build_services(args.config)
    gateway: GatewayService = services["gateway"]
    task_service: TaskService = services["task_service"]
    scheduler: GatewayScheduler = services["scheduler"]
    cfg = services["config"]

    if args.command == "init":
        print(f"initialized: {cfg.db_path}")
        return
    if args.command == "command":
        print(gateway.handle_text(args.text))
        return
    if args.command == "console":
        print("ResearchOps Gateway Console. 输入“帮助”查看命令，输入 exit 退出。")
        while True:
            try:
                text = input(args.prompt).strip()
            except EOFError:
                break
            if text.lower() in {"exit", "quit"}:
                break
            print(gateway.handle_text(text))
        return
    if args.command == "scan":
        reminders = task_service.scan_due_tasks()
        if reminders:
            print("\n".join(reminders))
        else:
            print("no reminders")
        return
    if args.command == "health":
        report = build_readiness_report(services)
        print(json.dumps(report, ensure_ascii=False, indent=2))
        if not report["ok"]:
            raise SystemExit(1)
        return
    if args.command == "seed-demo":
        seed_demo(gateway)
        print("demo tasks created")
        return
    if args.command == "daemon":
        scheduler.start()
        print("ResearchOps Gateway daemon started.")
        if cfg.telegram.enabled and cfg.telegram.token:
            from researchops_gateway.telegram_bot import run_telegram_bot
            run_telegram_bot(gateway, cfg)
        else:
            print("Telegram not configured. Scheduler reminders will print to console.")
            try:
                while True:
                    time.sleep(3600)
            except KeyboardInterrupt:
                scheduler.stop()
        return


def seed_demo(gateway: GatewayService) -> None:
    examples = [
        "添加任务：5月25日信用卡还款，没确认就一直提醒",
        "添加任务：明天上午9点提醒我交材料",
        "添加任务：推进 BoxInst 论文创新点",
    ]
    Path("data/backups").mkdir(parents=True, exist_ok=True)
    for text in examples:
        gateway.handle_text(text)


if __name__ == "__main__":
    main(sys.argv[1:])
