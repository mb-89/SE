# se:template se/python-module 1.0.0
"""The sessions the fleet check reports from the session tools' answers: worker sessions that
stopped on a usage limit without delivering, and SE sessions waiting for input.

`work_tickets.py fleet-check --sessions <file>` takes the session tools' answers (claude-code-remote):
a JSON list of the sessions `list_sessions` lists, each with the `list_events` answer of its
`result` and `rate_limit_event` events as `"events"`. A session stopped on a usage limit where it is
not working and its newest signal is a limit: a rate-limit event whose status is `rejected`, or a
result whose text names a usage limit; a result after it that names none ends it.

The fleet check always reports such a session for an in-progress issue whose branch the session
names (its title, tags or summary) and that has no delivered pull request; reporting is read-only.
se.toml `[fleet] restart_after_limit` says what the finding's remedy is: off, the built-in, the
report is all that happens; on, the integrator resumes the session once the limit lifts and
comments RESTARTED on the issue, at most once per issue (docs/fleet.md "Fleet check").

An SE session (titled `SE/...`, SE's own aside) waits for input where its status bucket is
`blocked` and it did not stop on a usage limit. Its request is the newest of what it waits on: a
permission prompt (`control_request` `can_use_tool`) no `control_response` answered, else the
`needs_action` of its `post_turn_summary`, else its newest result's refused tool calls
(`permission_denials`) and the last paragraph of its text (`waiting`).

Everything here is pure: `findings` takes the sessions, the issues, the delivered branches, each
issue's comments, the time and the setting, and answers the findings' facts; `work_tickets.py
fleet_answer` hands them to the Go fleet check, which lists them in their place.
"""

from __future__ import annotations

import json
import re
import sys
from collections.abc import Callable, Mapping
from dataclasses import dataclass
from datetime import datetime, timezone
from pathlib import Path

import se_script

#: The finding's kind, listed after the fleet check's own kinds.
KIND = "stopped on a limit"
#: The start of the comment the integrator writes on the issue when it resumes the session, one per
#: issue (templates/limit-restart.md, `restarted_comment`).
RESTARTED = "Restarted after a usage limit:"
#: The failure mark of a stop on a usage limit, as SE's review trigger counts it
#: (components/review-due LimitStop); `work_tickets.py mark` writes it.
MARK = "limit-stop"
#: The interface template of that comment.
TEMPLATE = "limit-restart"
SETTING = "[fleet] restart_after_limit"
#: What a result's text says when the session stopped on a usage limit.
LIMIT_TEXT = re.compile(r"\b(?:usage|rate|session|weekly)\s+limit\b|\blimit\s+(?:reached|hit)\b|"
                        r"\bout of (?:extra )?usage\b", re.IGNORECASE)
#: The session states of a session that is still at work, as `list_sessions` names them.
WORKING = frozenset({"working", "running"})
#: The kind of the finding of an SE session waiting for input (work_tickets.py WAITING_KIND).
WAITING = "waiting for input"
#: The status bucket of a session that waits on someone, as `list_sessions` names it.
BLOCKED = "blocked"
#: The prefixes the session tools put before a state (`SESSION_STATUS_BUCKET_BLOCKED`).
STATE_PREFIXES = ("session_status_bucket_", "session_status_")
#: The wrapper the session tools put around an event's own fields (`list_events`).
CATCHALL = "internal_anthropic_catchall"
#: The most characters a waiting session's request is cut to.
REQUEST_CHARS = 300


class SettingError(ValueError):
    """The `[fleet]` table holds a restart value that cannot be read."""


@dataclass(frozen=True)
class Stop:
    """A session stopped on a usage limit: its id, when it last changed and when the limit lifts
    (None where its events do not say)."""

    session: str
    at: datetime | None
    lifts: datetime | None


@dataclass(frozen=True)
class Found:
    """One finding's facts: the issue, its branch, what is wrong and the remedy."""

    issue: int
    branch: str
    what: str
    remedy: str


def restart(table: Mapping[str, object]) -> bool:
    """`restart_after_limit` of se.toml's `[fleet]` table: false, built in, or true."""
    value = table.get("restart_after_limit", False)
    if not isinstance(value, bool):
        raise SettingError(f"fleet.restart_after_limit must be true or false (built in false); "
                           f"got {value!r}")
    return value


def when(value: object) -> datetime | None:
    """A time as the session tools write it: an ISO text, or seconds (or milliseconds) since the
    epoch; None where it is neither."""
    if isinstance(value, bool):
        return None
    if isinstance(value, (int, float)):
        seconds = value / 1000 if value > 1e11 else value
        return datetime.fromtimestamp(seconds, timezone.utc)
    if isinstance(value, str) and value:
        try:
            found = datetime.fromisoformat(value.replace("Z", "+00:00"))
        except ValueError:
            return None
        return found if found.tzinfo else found.replace(tzinfo=timezone.utc)
    return None


def unwrapped(node: dict) -> dict:
    """`node` with the fields of the session tools' wrapper (CATCHALL) as its own."""
    inner = node.get(CATCHALL)
    if not isinstance(inner, dict):
        return node
    return {**{key: value for key, value in node.items() if key != CATCHALL}, **inner}


def signals(node: object) -> list[tuple[str, datetime | None]]:
    """The signals in one event, in order: `("limit", lifts)` for a rejected rate limit or a result
    naming a usage limit, `("result", None)` for any other result."""
    found: list[tuple[str, datetime | None]] = []
    if isinstance(node, list):
        for item in node:
            found += signals(item)
        return found
    if not isinstance(node, dict):
        return found
    node = unwrapped(node)
    info = node.get("rate_limit_info")
    if isinstance(info, dict) and str(info.get("status") or "").lower() == "rejected":
        found.append(("limit", when(info.get("resetsAt") or info.get("resets_at"))))
    if node.get("type") == "result" and isinstance(node.get("result"), str):
        found.append(("limit" if LIMIT_TEXT.search(node["result"]) else "result", None))
    for key, value in node.items():
        if key == "rate_limit_info":
            continue
        if key == "result" and isinstance(value, dict):
            value = unwrapped(value)
            text = str(value.get("result") or value.get("text") or "")
            found.append(("limit" if LIMIT_TEXT.search(text) else "result", None))
            found += signals({k: v for k, v in value.items() if k != "result"})
        elif isinstance(value, (dict, list)):
            found += signals(value)
    return found


def events_of(session: Mapping[str, object]) -> list[object]:
    """A session's events: its `"events"` list, or the `data` list of a list_events answer."""
    events = session.get("events")
    if isinstance(events, dict):
        events = events.get("data")
    return events if isinstance(events, list) else []


def state(session: Mapping[str, object], key: str = "status_bucket") -> str:
    """A session's state under `key` as one lowercase word, in either spelling of the session
    tools: `blocked` and `SESSION_STATUS_BUCKET_BLOCKED` both read `blocked`."""
    text = str(session.get(key) or "").strip().lower()
    for prefix in STATE_PREFIXES:
        if text.startswith(prefix):
            return text[len(prefix):]
    return text


def stopped(session: Mapping[str, object]) -> Stop | None:
    """Where `session` stopped on a usage limit, when and until when; None otherwise."""
    if {state(session, key) for key in ("status_bucket", "status", "session_status")} & WORKING:
        return None
    limited, lifts = False, None
    for event in events_of(session):
        for kind, until in signals(event):
            limited, lifts = kind == "limit", (until or lifts if kind == "limit" else None)
    if not limited:
        return None
    return Stop(str(session.get("id") or session.get("session_id") or "?"),
                when(session.get("updated_at")), lifts)


def text_of(session: Mapping[str, object]) -> str:
    """What a session says of itself, its events left out: where its branch is named."""
    return json.dumps({key: value for key, value in session.items() if key != "events"},
                      ensure_ascii=False)


def restarted_comment(session: str) -> str:
    """The comment that says session `session` was resumed, written through its interface template
    (scripts/interfaces.py)."""
    return se_script.loader(__file__)("interfaces").write(TEMPLATE, {"session": session})


def restarted(comments: list[object] | None) -> bool:
    """Whether an issue's comments hold the integrator's RESTARTED comment."""
    return any(isinstance(comment, dict) and
               str(comment.get("body") or "").lstrip().startswith(RESTARTED)
               for comment in comments or [])


def marked(comments: list[object] | None) -> bool:
    """Whether an issue's comments hold `work_tickets.py mark`'s comment of the MARK failure."""
    return any(isinstance(comment, dict) and
               str(comment.get("body") or "").lstrip().startswith(f"Marked {MARK}:")
               for comment in comments or [])


def stamp(moment: datetime) -> str:
    return moment.astimezone(timezone.utc).strftime("%Y-%m-%dT%H:%MZ")


def findings(sessions: list[object], in_progress: Mapping[int, str], delivered: set[str],
             comments_of: Callable[[int], list[object] | None], now: datetime, on: bool
             ) -> list[Found]:
    """One finding per in-progress issue (its number to its branch) without a delivered pull
    request whose branch a session stopped on a usage limit names, the newest such session."""
    newest: dict[int, Stop] = {}
    for session in sessions:
        if not isinstance(session, dict) or (stop := stopped(session)) is None:
            continue
        text = text_of(session)
        for number, branch in in_progress.items():
            if branch and branch in text and branch not in delivered:
                earlier = newest.get(number)
                floor = datetime.min.replace(tzinfo=timezone.utc)
                if earlier is None or (stop.at or floor) >= (earlier.at or floor):
                    newest[number] = stop
    found = []
    for number, stop in sorted(newest.items()):
        mark = "" if marked(comments_of(number)) else (
            f"mark it a failure (`work_tickets.py mark --issue {number} --failure {MARK} --why "
            f"\"session {stop.session} stopped on a usage limit\"`); then ")
        branch = in_progress[number]
        lifts = (f"; the limit lifts at {stamp(stop.lifts)}" if stop.lifts else
                 "; its events do not say when the limit lifts")
        at = f" at {stamp(stop.at)}" if stop.at else ""
        what = (f"worker session {stop.session} stopped on a usage limit{at} without delivering "
                f"{branch}{lifts}")
        resume = (f"resume session {stop.session} with one message to continue #{number} and "
                  f"deliver, then comment `{restarted_comment(stop.session)}` on #{number}; once "
                  "per issue")
        if not on:
            remedy = (f"none: reported only, as se.toml {SETTING} is off; SE decides whether "
                      "to restart it")
        elif restarted(comments_of(number)):
            remedy = (f"none: #{number} was restarted after a usage limit once already (its "
                      f"`{RESTARTED}` comment); SE decides what follows")
        elif stop.lifts is not None and stop.lifts > now:
            remedy = f"once the limit lifts at {stamp(stop.lifts)}, {resume}"
        elif stop.lifts is not None:
            remedy = f"the limit has lifted: {resume}"
        else:
            remedy = f"once the limit lifts, {resume}"
        found.append(Found(number, branch, what, mark + remedy))
    return found


@dataclass(frozen=True)
class Waiting:
    """An SE session waiting for input: its id, its title, when it last changed and the newest
    request it waits on."""

    session: str
    title: str
    at: datetime | None
    request: str


def nodes(node: object):
    """Every mapping in `node`, depth first, in order."""
    if isinstance(node, dict):
        yield node
        for value in node.values():
            yield from nodes(value)
    elif isinstance(node, list):
        for item in node:
            yield from nodes(item)


def one_line(text: str) -> str:
    """`text` on one line, cut to REQUEST_CHARS."""
    line = " ".join(text.split())
    return line if len(line) <= REQUEST_CHARS else line[:REQUEST_CHARS - 3].rstrip() + "..."


def prompt_text(request: Mapping[str, object]) -> str:
    """A permission prompt as one line: its tool, what it is for and its command."""
    tool = str(request.get("tool_name") or "a tool")
    asked = request.get("input") if isinstance(request.get("input"), dict) else {}
    what = str(asked.get("description") or "").strip()
    command = str(asked.get("command") or asked.get("file_path") or "").strip()
    detail = (f"{what} ({command})" if what and command else what or command)
    return f"permission for {tool}" + (f": {detail}" if detail else "")


def request_of(session: Mapping[str, object]) -> str:
    """The newest request `session` waits on, as the module's docstring orders them."""
    prompts: dict[str, str] = {}
    results: list[Mapping[str, object]] = []
    for node in nodes(events_of(session)):
        request = node.get("request")
        if isinstance(request, dict) and request.get("subtype") == "can_use_tool":
            prompts.pop(str(node.get("request_id")), None)
            prompts[str(node.get("request_id"))] = prompt_text(request)
        response = node.get("response")
        if isinstance(response, dict) and "request_id" in response:
            prompts.pop(str(response["request_id"]), None)
        if isinstance(node.get("result"), str) or "permission_denials" in node:
            results.append(node)
    if prompts:
        return one_line(list(prompts.values())[-1])
    summary = session.get("post_turn_summary")
    if isinstance(summary, dict) and str(summary.get("needs_action") or "").strip():
        return one_line(str(summary["needs_action"]))
    if results:
        newest = results[-1]
        denied = [item for item in newest.get("permission_denials") or [] if isinstance(item, dict)]
        parts = []
        if denied:
            parts.append("the permission check refused " + ", ".join(
                f"{item.get('tool_name') or 'a tool'}"
                + (f" ({what})" if (what := str((item.get("tool_input") or {}).get("description")
                                                or "").strip()) else "")
                for item in denied))
        paragraphs = [part for part in str(newest.get("result") or "").split("\n\n") if part.strip()]
        if paragraphs:
            parts.append(f"it ends: {paragraphs[-1].strip()}")
        if parts:
            return one_line("; ".join(parts))
    return "its events name no request: read its transcript"


def waiting(sessions: list[object]) -> list[Waiting]:
    """The SE sessions (titled `SE/...`) in `sessions` whose status bucket is blocked and that did
    not stop on a usage limit, each with the newest request it waits on, in their order."""
    found = []
    for session in sessions:
        if not isinstance(session, dict):
            continue
        title = str(session.get("title") or "")
        if not title.startswith("SE/") or state(session) != BLOCKED or stopped(session):
            continue
        found.append(Waiting(str(session.get("id") or session.get("session_id") or "?"), title,
                             when(session.get("updated_at")), request_of(session)))
    return found
