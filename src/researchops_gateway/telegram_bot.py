from __future__ import annotations

from dataclasses import dataclass

from researchops_gateway.config import AppConfig
from researchops_gateway.gateway import GatewayService
from researchops_gateway.notifier import Notifier


@dataclass
class TelegramNotifier(Notifier):
    token: str
    chat_id: str

    def send(self, message: str) -> None:
        try:
            import asyncio
            import telegram
        except Exception as exc:  # pragma: no cover
            raise RuntimeError("python-telegram-bot is required for Telegram notifications") from exc
        bot = telegram.Bot(self.token)
        asyncio.run(bot.send_message(chat_id=self.chat_id, text=message))


def run_telegram_bot(gateway: GatewayService, config: AppConfig) -> None:  # pragma: no cover
    try:
        from telegram import Update
        from telegram.ext import Application, CommandHandler, ContextTypes, MessageHandler, filters
    except Exception as exc:
        raise RuntimeError("python-telegram-bot is required for Telegram bot mode") from exc

    if not config.telegram.token:
        raise RuntimeError("Telegram token is empty")

    async def start(update: Update, context: ContextTypes.DEFAULT_TYPE) -> None:
        if update.message:
            await update.message.reply_text("ResearchOps Gateway 已启动。输入“帮助”查看命令。")

    async def on_text(update: Update, context: ContextTypes.DEFAULT_TYPE) -> None:
        if not update.message or not update.message.text:
            return
        reply = gateway.handle_text(update.message.text, actor="telegram")
        await update.message.reply_text(reply)

    app = Application.builder().token(config.telegram.token).build()
    app.add_handler(CommandHandler("start", start))
    app.add_handler(CommandHandler("help", start))
    app.add_handler(MessageHandler(filters.TEXT & ~filters.COMMAND, on_text))
    app.run_polling()
