from __future__ import annotations

import re
from datetime import datetime, timedelta, time, timezone
from zoneinfo import ZoneInfo


def get_tz(tz_name: str | None) -> ZoneInfo:
    return ZoneInfo(tz_name or "Asia/Shanghai")


def now_utc() -> datetime:
    return datetime.now(timezone.utc)


def utc_iso(dt: datetime | None = None) -> str:
    dt = dt or now_utc()
    if dt.tzinfo is None:
        dt = dt.replace(tzinfo=timezone.utc)
    return dt.astimezone(timezone.utc).isoformat(timespec="seconds")


def parse_iso(value: str | None) -> datetime | None:
    if not value:
        return None
    value = value.replace("Z", "+00:00")
    dt = datetime.fromisoformat(value)
    if dt.tzinfo is None:
        dt = dt.replace(tzinfo=timezone.utc)
    return dt.astimezone(timezone.utc)


def to_local(dt: datetime | str | None, tz_name: str) -> datetime | None:
    if dt is None:
        return None
    if isinstance(dt, str):
        dt = parse_iso(dt)
    if dt is None:
        return None
    return dt.astimezone(get_tz(tz_name))


def start_end_of_local_day(day: datetime, tz_name: str) -> tuple[datetime, datetime]:
    tz = get_tz(tz_name)
    local = day.astimezone(tz)
    start = datetime.combine(local.date(), time.min, tzinfo=tz)
    end = datetime.combine(local.date(), time.max, tzinfo=tz)
    return start.astimezone(timezone.utc), end.astimezone(timezone.utc)


def _extract_time(text: str, default_hour: int = 23, default_minute: int = 59) -> tuple[int, int]:
    hour = default_hour
    minute = default_minute
    m = re.search(r"(上午|早上|下午|晚上|中午)?\s*(\d{1,2})\s*[点:]\s*(\d{1,2})?", text)
    if not m:
        return hour, minute
    prefix, h, mi = m.groups()
    hour = int(h)
    minute = int(mi or 0)
    if prefix in {"下午", "晚上"} and hour < 12:
        hour += 12
    if prefix == "中午" and hour < 11:
        hour += 12
    return min(hour, 23), min(minute, 59)


def parse_cn_datetime(text: str, tz_name: str = "Asia/Shanghai", default_hour: int = 23, default_minute: int = 59) -> str | None:
    """Parse simple Chinese/ISO dates used by task commands.

    Supported examples:
    - 2026-05-25
    - 2026-05-25 09:00
    - 5月25日
    - 明天上午9点
    - 后天
    - 今天晚上8点
    """
    tz = get_tz(tz_name)
    now = datetime.now(tz)
    text = text.strip()
    hour, minute = _extract_time(text, default_hour, default_minute)

    iso = re.search(r"(\d{4})[-/](\d{1,2})[-/](\d{1,2})(?:[ T](\d{1,2})(?::(\d{1,2}))?)?", text)
    if iso:
        y, mo, d, h, mi = iso.groups()
        hour = int(h) if h is not None else hour
        minute = int(mi) if mi is not None else minute
        dt = datetime(int(y), int(mo), int(d), hour, minute, tzinfo=tz)
        return utc_iso(dt)

    md = re.search(r"(\d{1,2})\s*月\s*(\d{1,2})\s*[日号]", text)
    if md:
        mo, d = map(int, md.groups())
        year = now.year
        dt = datetime(year, mo, d, hour, minute, tzinfo=tz)
        if dt < now - timedelta(days=1):
            dt = dt.replace(year=year + 1)
        return utc_iso(dt)

    offset = None
    if "今天" in text:
        offset = 0
    elif "明天" in text:
        offset = 1
    elif "后天" in text:
        offset = 2

    if offset is not None:
        day = now + timedelta(days=offset)
        dt = datetime(day.year, day.month, day.day, hour, minute, tzinfo=tz)
        return utc_iso(dt)

    return None


def human_dt(value: str | None, tz_name: str = "Asia/Shanghai") -> str:
    dt = to_local(value, tz_name)
    if not dt:
        return "未设置"
    return dt.strftime("%Y-%m-%d %H:%M")
