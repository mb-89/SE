"""The review door's fake (scripts/review_door.py): answers `se review-due` in-process as SE's one
review trigger, components/review-due, answers it. tests/test_review_door.py, the door's contract,
holds this fake to the real trigger over every request its cases send, answer for answer; the
trigger itself is the Go one, and no script computes when a review is due."""

from __future__ import annotations

import json
import math
import re
from datetime import datetime, timedelta

DEFAULTS = {"retro": {"due_after": 20, "failure_weight": 5, "days": 7, "budget": 7},
            "overhaul": {"due_after": 3, "failure_weight": 0, "days": 30, "budget": 3}}
KEYS = {"retro": ("due_after", "failure_weight", "days", "budget"),
        "overhaul": ("due_after", "days", "budget")}
TOTAL = 10
START_GAP, MIN_GAP = timedelta(hours=48), timedelta(hours=24)
OVERHAUL = re.compile(r"^(?:docs/)?overhaul-\d{8}$")
REFERENCE = re.compile(r"(?i)\b(?:fixes|refs|closes)\s+(?:#(\d+)|https://[^/\s]+/([^/\s]+/[^/\s]+)/issues/(\d+))\b")
#: components/review-due FailureMarks: each label one failure of a work issue, landed or not.
FAILURE_MARKS = ("red-main", "limit-stop")


class Refused(Exception):
    """The trigger's refusal, worded as it words it."""


def when(value: str | None) -> datetime | None:
    if not value:
        return None
    try:
        return datetime.fromisoformat(value.replace("Z", "+00:00"))
    except ValueError:
        return None


def is_retro(issue: dict) -> bool:
    return issue.get("title", "").startswith("docs/retro-") or "retro" in (issue.get("labels") or [])


def is_overhaul(issue: dict) -> bool:
    return OVERHAUL.match(issue.get("title", "").strip()) is not None


def of(kind: str):
    return is_overhaul if kind == "overhaul" else is_retro


def duplicate(issue: dict) -> bool:
    return issue.get("state_reason") == "duplicate" or "duplicate" in (issue.get("labels") or [])


def counted_run(issue: dict) -> bool:
    return not duplicate(issue) and issue.get("state_reason") != "not_planned"


def start(issue: dict) -> tuple[datetime | None, str]:
    moment = when(issue.get("created_at"))
    if moment:
        return moment, issue["created_at"]
    return when(issue.get("closed_at")), issue.get("closed_at") or ""


def runs(issues: list[dict], kind: str) -> list[tuple[dict, datetime, str]]:
    found = [(issue, *start(issue)) for issue in issues if of(kind)(issue) and counted_run(issue)]
    # Oldest first; of runs started together, the lowest number counts as the newest.
    return sorted([item for item in found if item[1]], key=lambda item: (item[1], -item[0]["number"]))


def settings_of(given: dict) -> dict[str, dict]:
    found = {}
    for kind, keys in KEYS.items():
        values = dict(DEFAULTS[kind])
        table = given.get(kind) or {}
        for key in keys:
            if key in table:
                value = table[key]
                if isinstance(value, bool) or not isinstance(value, (int, float)) or value != int(value):
                    raise Refused(f"{kind}.{key} is {value}; it must be a whole number")
                values[key] = int(value)
        values.setdefault("failure_weight", 0)
        found[kind] = values
    total = 0
    for kind in ("retro", "overhaul"):
        for key in ("due_after", "failure_weight", "days", "budget"):
            least = 1 if (kind, key) == ("retro", "due_after") else 0
            value = found[kind].get(key, 0)
            if value < least:
                raise Refused(f"{kind}.{key} is {value}; it must be a whole number of at least {least} "
                              f"(the built-in is {DEFAULTS[kind].get(key, 0)})")
        total += found[kind]["budget"]
    if total > TOTAL:
        raise Refused(f"retro.budget and overhaul.budget take {total}% together; reviews may take at most "
                      f"{TOTAL}% of the time")
    return found


def rounded(value: float) -> float:
    return math.floor(value * 10000 + 0.5) / 10000


def gap(found: list, budget: int) -> tuple[timedelta, list[dict]]:
    if budget <= 0:
        return timedelta(0), []
    current, shares = START_GAP, []
    for index in range(1, len(found)):
        issue, moment, _ = found[index]
        closed = when(issue.get("closed_at"))
        window = moment - found[index - 1][1]
        if issue.get("state") != "closed" or not closed or window <= timedelta(0):
            continue
        share = (closed - moment) / window
        current = max(MIN_GAP, current * share * 100 / budget)
        shares.append({"run": issue["number"], "share": rounded(share),
                       "gap_days": rounded(current / timedelta(days=1))})
    return current, shares


def reason(kind: str, count: int, what: str, due_after: int, days: int, elapsed: int) -> str:
    if due_after > 0 and count >= due_after:
        return f"{count} {what} since the last {kind} (due at {due_after})"
    if days > 0 and count > 0 and elapsed >= days:
        return f"{elapsed} days since the last {kind} with {count} {what} (due after {days} days)"
    return ""


def countdown(kind: str, issues: list[dict], values: dict, count: int, what: str, moments: list,
              now: datetime) -> dict:
    found = runs(issues, kind)
    answer = {"kind": kind, "since": "", "since_run": 0, "landed": 0, "failed": 0, "count": count,
              "settings": values, "elapsed_days": 0, "due": False, "reason": "", "held": False,
              "held_reason": "", "min_gap_days": 0.0, "shares": [], "open": [], "counted": []}
    begin = found[-1][1] if found else None
    if found:
        answer["since"], answer["since_run"] = found[-1][2], found[-1][0]["number"]
    for moment in moments:
        if begin is None or moment < begin:
            begin = moment
    if begin is not None:
        answer["elapsed_days"] = math.floor((now - begin) / timedelta(days=1))
    answer["reason"] = reason(kind, count, what, values["due_after"], values["days"], answer["elapsed_days"])
    current, answer["shares"] = gap(found, values["budget"])
    answer["min_gap_days"] = rounded(current / timedelta(days=1))
    if answer["reason"] and answer["since_run"] and now - found[-1][1] < current:
        answer["held"] = True
        answer["held_reason"] = (f"{(now - found[-1][1]) / timedelta(days=1):.1f} days since {kind} "
                                 f"#{answer['since_run']} started, under its min gap of "
                                 f"{current / timedelta(days=1):.1f} days")
    answer["due"] = bool(answer["reason"]) and not answer["held"]
    answer["open"] = sorted(issue["number"] for issue in issues if issue.get("state") == "open" and of(kind)(issue))
    return answer


def reference(body: str, tracker: str) -> int | None:
    match = REFERENCE.search(body or "")
    if match is None:
        return None
    if match[1]:
        return int(match[1])
    parts = tracker.split("/")[-2:]
    return int(match[3]) if match[2].lower() == "/".join(parts).lower() else None


def retro_count(issues: list[dict], pulls: list[dict], tracker: str, base: str, values: dict,
                now: datetime) -> dict:
    found = runs(issues, "retro")
    since = found[-1][1] if found else None

    def after(value: str | None) -> datetime | None:
        moment = when(value)
        return moment if moment and (since is None or moment > since) and moment <= now else None

    naming: dict[int, list[dict]] = {}
    for pull in pulls:
        number = reference(pull.get("body", ""), tracker)
        if number is not None:
            naming.setdefault(number, []).append(pull)

    def landing(issue: dict) -> dict | None:
        return next((pull for pull in sorted(naming.get(issue["number"], []), key=lambda p: -p["number"])
                     if pull.get("merged_at") and pull.get("base") == base), None)

    moments, numbers, counted = [], [], set()
    landed = failed = 0
    for issue in issues:
        moment = after(issue.get("closed_at"))
        if issue.get("state") != "closed" or "work" not in (issue.get("labels") or []) or is_retro(issue) or not moment:
            continue
        if landing(issue) and not duplicate(issue) and issue.get("state_reason") != "not_planned":
            landed += 1
            counted.add(issue["number"])
            numbers.append(issue["number"])
            moments.append(moment)
    for issue in issues:
        labels = issue.get("labels") or []
        if "work" not in labels or is_retro(issue):
            continue
        marks = sum(mark in labels for mark in FAILURE_MARKS)
        moment = after(issue.get("updated_at"))
        if marks and moment:
            failed += marks
            numbers.append(issue["number"])
            moments.append(moment)
        if "escalated" not in labels:
            continue
        partial = landing(issue)
        if partial is not None:
            moment = after(partial.get("merged_at"))
            if moment and issue["number"] not in counted:
                landed += 1
                counted.add(issue["number"])
                numbers.append(issue["number"])
                moments.append(moment)
            continue
        moment = after(issue.get("updated_at"))
        if moment:
            failed += 1
            numbers.append(issue["number"])
            moments.append(moment)
    answer = countdown("retro", issues, values, landed + failed * values["failure_weight"], "came back",
                       moments, now)
    answer["landed"], answer["failed"], answer["counted"] = landed, failed, sorted(set(numbers))
    return answer


def overhaul_count(issues: list[dict], values: dict, now: datetime) -> dict:
    found = runs(issues, "overhaul")
    since = found[-1][1] if found else None
    moments, numbers = [], []
    for issue in issues:
        closed = when(issue.get("closed_at"))
        if (issue.get("state") == "closed" and is_retro(issue) and closed and (since is None or closed > since)
                and closed <= now and counted_run(issue)):
            moments.append(closed)
            numbers.append(issue["number"])
    answer = countdown("overhaul", issues, values, len(moments), "retros closed", moments, now)
    answer["counted"] = sorted(numbers)
    return answer


def due(request: dict) -> dict:
    """The trigger's answer to `request`, Refused where it refuses."""
    values = settings_of(request.get("settings") or {})
    now = when(request.get("now")) or datetime.fromisoformat("0001-01-01T00:00:00+00:00")
    issues = list(request.get("issues") or [])
    run = request.get("run") or 0
    if run:
        target = next((issue for issue in issues if issue["number"] == run), None)
        if target is None:
            raise Refused(f"run #{run} is not among the issues read")
        moment, _ = start(target)
        if moment is None:
            raise Refused(f"run #{run} names no start")
        now = moment
        issues = [issue for issue in issues if issue["number"] != run
                  and (not (is_retro(issue) or is_overhaul(issue)) or (start(issue)[0] and start(issue)[0] < moment))]
    return {"retro": retro_count(issues, list(request.get("pulls") or []), request.get("tracker", ""),
                                 request.get("base", ""), values["retro"], now),
            "overhaul": overhaul_count(issues, values["overhaul"], now),
            "failure_marks": list(FAILURE_MARKS)}


def answer_text(stdin: str) -> tuple[int, str, str]:
    """The verb's exit code, stdout and stderr for the request `stdin`."""
    try:
        return 0, json.dumps(due(json.loads(stdin))) + "\n", ""
    except Refused as error:
        return 1, "", f"se review-due: {error}\n"
