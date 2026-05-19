from __future__ import annotations

from dataclasses import dataclass

from researchops_gateway.models import RiskLevel


@dataclass(frozen=True)
class PolicyDecision:
    decision: str
    reason: str

    @property
    def allowed(self) -> bool:
        return self.decision == "allow"

    @property
    def needs_confirmation(self) -> bool:
        return self.decision == "require_confirmation"


class PolicyEngine:
    dangerous_keywords = ["delete", "rm -rf", "付款", "转账", "读取密钥", "ssh配置", "防火墙", "开放端口"]

    def assess(self, risk_level: str, action: str, read_only: bool = False, whitelist: bool = False) -> PolicyDecision:
        action_lower = action.lower()
        if any(keyword.lower() in action_lower for keyword in self.dangerous_keywords):
            return PolicyDecision("deny", "dangerous action keyword matched")
        if risk_level == RiskLevel.CRITICAL.value:
            return PolicyDecision("deny", "critical risk is denied by default")
        if risk_level == RiskLevel.HIGH.value:
            return PolicyDecision("require_confirmation", "high risk requires user confirmation")
        if risk_level == RiskLevel.MEDIUM.value:
            if read_only or whitelist:
                return PolicyDecision("allow", "medium risk allowed because it is read-only or whitelisted")
            return PolicyDecision("require_confirmation", "medium risk write action requires confirmation")
        return PolicyDecision("allow", "low risk action allowed")
