from __future__ import annotations

from dataclasses import dataclass


class Notifier:
    def send(self, message: str) -> None:
        raise NotImplementedError


@dataclass
class ConsoleNotifier(Notifier):
    prefix: str = "[ResearchOps]"

    def send(self, message: str) -> None:
        print(f"{self.prefix} {message}", flush=True)
