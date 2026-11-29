#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Transcript signals: counts of what sessions actually did, read from their transcripts, for a
retro to rate on request. It draws no conclusions and files nothing; `retro.py collect` calls it.

The core is pure, data in and data out:

- An adapter turns one transcript line into plain `Event`s (who, kind, tool, text, time).
  `claude_code_events` reads Claude Code's JSONL; another host's format needs only another adapter
  in `ADAPTERS`.
- Each signal is one small function, events in and `Hit`s out; `SIGNALS` lists them, so one is
  added or dropped there alone.
- `tally` counts the hits per signal, per session and in total, with up to `LOCATIONS` locations
  (file and line) each; `render_text` and `render_json` print it.

More signals, only with `--more`: `MORE_SIGNALS` is a second table beside `SIGNALS`, read by
`tally`, the text output and `--json` only on request, so without it the output is as before.

- `repeated_failures`: failed results grouped by tool, command shape and clause (`failure_clause`:
  a class of `LACKED`, else `exit <n>`, else `other`); a group of two or more is reported.
- `misuse`: the agent's misuse of a tool (`MISUSE`), counted by tool and in no group.
- `voids`: a gap over `VOID_SECONDS` before an agent's event while no tool call is open.
- `lacked`: what the environment lacked (`LACKED`): a missing command, a refused permission, a
  blocked host.
- `greeting`: whether each session's first agent message carries SE's start greeting (`GREETING`)
  with the counts of the latest one handed before it, in a hook's context or a tool result.
- Under `--more`, a file that yields no event is listed as `nothing read` and counted in no session.

The script runs, `script_runs`, which `retro.py collect` counts over the window's transcripts:
each script a shell call ran (`SCRIPT_RUN`: after its interpreter or at a command's start, never
one a command only names), by its name and subcommand, with its runs and sessions. It never enters
`tally`.

The research list, `research`, lists the searches and fetches a session made (`RESEARCH_TOOLS`). It
never enters `tally`; only `--research` writes it, as JSON lines, to
`<repo>/.se/research/YYYYMMDDTHHMMSSZ.jsonl` (ignored by git), and prints only its count and path.

Privacy: the output names signals, counts, file labels (relative to the directory read, or the
file's name), line numbers and tool names. Its one quotation is a command's shape (`command_shape`),
which keeps the program, its leading subcommand words, option names and paths inside the
repository, and masks every other argument as `<arg>`. Message text, names, outside paths, tokens
and addresses never reach it. The more signals add only classes: a failure's clause, the lacked
class (with a missing program's name only where the command shape already shows it), who wrote the
event before a void, and the greeting's class; no error text, handed context, query or address
reaches stdout. The research list holds queries and addresses, so it goes only to its file.

The thin wiring, `main`, reads the files and passes their lines through the core.
"""

from __future__ import annotations

import argparse
import difflib
import json
import re
import shlex
import sys
from collections.abc import Callable, Iterable, Iterator
from dataclasses import dataclass, field, replace
from datetime import datetime, timezone
from pathlib import Path, PurePosixPath
import se_script

LOCATIONS = 5  # the locations shown per signal
WAIT_SECONDS = 120.0  # a gap over it between a tool call and its result is a long wait
SHAPE_REPEATS = 3  # a command shape used this often stands in for a missing command
CORRECTION_WORDS = 12  # a person's turn of at most this many words can be a correction
SCRIPT_SIMILARITY = 0.9  # two scripts at least this similar are the same script
SCRIPT_LINES = 5  # a script shorter than this is too small to compare
SCRIPT_SUFFIXES = (".py", ".sh", ".ps1", ".js", ".ts", ".go", ".rb", ".pl")
SHELL_TOOLS = ("Bash", "PowerShell", "execute", "run_in_terminal")
WRITE_TOOLS = ("Write", "create_file", "edit")

# A short turn that undoes or redirects: English and German markers, a word list to tune later.
CORRECTION = re.compile(
    r"(?i)^\s*(no|nope|nein|stop|stopp|wait|halt|don'?t|do not|nicht|undo|revert|rückgängig|"
    r"wrong|falsch|not (that|this|like)|instead|actually|eigentlich|rather|lieber)\b"
    r"|\b(instead|revert|undo|rückgängig|wrong|falsch|not what i)\b"
    r"|^\[request interrupted by user")
DENIAL = re.compile(
    r"(?i)doesn'?t want to proceed|tool use was rejected|permission to use .* (has been )?denied"
    r"|denied by|blocked by (a |the )?(hook|policy|rule)|not allowed")
DENIED_DECISIONS = ("deny", "denied", "reject", "rejected", "block", "blocked")

VOID_SECONDS = 300.0  # a gap over it before an agent's event, with no tool call open, is a void
# The agent's misuse of a tool: the host's own wrappers for a call it could not run as given.
MISUSE = re.compile(r"<tool_use_error>|InputValidationError")
# What the environment lacked, by class, in order: the first class a failure's text matches.
LACKED: dict[str, re.Pattern] = {
    "command-not-found": re.compile(r"command not found|is not recognized as"),
    "permission-refused": re.compile(r"Permission denied|Operation not permitted"),
    "host-blocked": re.compile(
        r"request blocked: no rule allows host|CONNECT tunnel failed, response 40[37]"
        r"|HTTP code 40[37] from proxy after CONNECT|Could not resolve host"),
}
# The program a not-found message names: `bash: x: command not found`, zsh's
# `command not found: x`, Windows' `'x' is not recognized as`.
_NOT_FOUND = re.compile(r"([^\s:'\"]+): command not found|command not found: ([^\s'\"]+)"
                        r"|'([^'\s]+)' is not recognized as")
EXIT_CODE = re.compile(r"\s*Exit code (-?\d+)")
# SE's start greeting, singular forms included, any version (`none` among them).
#: SE's start report as templates/boot-report.md shapes it: its version line, then its three counts.
GREETING = re.compile(
    r"SE \S+ started\n\[(\d+) skills?\]\([^)\n]*\)\n\[(\d+) rules?\]\([^)\n]*\)\n\[(\d+) sub-agents?\]")
# Per adapter, the tools that search or fetch, by exact name, and the argument each reads.
RESEARCH_TOOLS: dict[str, dict[str, str]] = {
    "claude-code": {"WebSearch": "query", "WebFetch": "url"},
}


@dataclass(frozen=True)
class Event:
    """One thing that happened in a session, as an adapter read it from one transcript line."""

    file: str  # the transcript's label: relative to the directory read, or its name
    line: int  # 1-based line in that file
    who: str  # person, agent, tool or system
    kind: str  # message, tool_call, tool_result or context (a hook's handed context)
    tool: str = ""  # the tool called, or whose result this is
    text: str = ""  # a message's text, a tool call's main argument, a result's text
    time: datetime | None = None
    call: str = ""  # the id tying a tool call to its result
    arguments: dict = field(default_factory=dict, compare=False, hash=False)
    error: bool = False  # the result is an error
    denied: bool = False  # the call was refused or denied
    sidechain: bool = False  # a sub-agent's event (Claude Code's `isSidechain`)


@dataclass(frozen=True)
class Hit:
    """One occurrence of a signal: where, and an optional key it is counted by (a tool, a shape)."""

    file: str
    line: int
    key: str = ""


# The adapter: Claude Code's transcript JSONL.


def _time(value: object) -> datetime | None:
    if not isinstance(value, str):
        return None
    try:
        return datetime.fromisoformat(value.replace("Z", "+00:00"))
    except ValueError:
        return None


def _text_of(content: object) -> str:
    if isinstance(content, str):
        return content
    if isinstance(content, list):
        return "\n".join(_text_of(part.get("text", part.get("content", "")))
                         for part in content if isinstance(part, dict))
    return ""


def _main_argument(tool: str, arguments: dict) -> str:
    for key in ("command", "file_path", "path", "pattern", "query", "url"):
        if isinstance(arguments.get(key), str):
            return arguments[key]
    return ""


def _is_system_turn(record: dict, text: str) -> bool:
    origin = record.get("origin")
    kind = origin.get("kind") if isinstance(origin, dict) else None
    return bool(record.get("isMeta") or record.get("promptSource") == "system"
                or (kind not in (None, "human", "user")) or text.lstrip().startswith("<"))


def _hook_context(record: dict, file: str, line: int) -> list[Event]:
    """A SessionStart hook's added context, as one `system` event of kind `context`; its content
    is a list of plain strings, which `_text_of` skips, so they are joined here."""
    attachment = record.get("attachment")
    if not isinstance(attachment, dict) or attachment.get("type") != "hook_additional_context" \
            or attachment.get("hookEvent", "SessionStart") != "SessionStart":
        return []
    content = attachment.get("content")
    parts = [content] if isinstance(content, str) else content if isinstance(content, list) else []
    text = "\n".join(part for part in parts if isinstance(part, str))
    return [Event(file, line, "system", "context", text=text, time=_time(record.get("timestamp")),
                  sidechain=record.get("isSidechain") is True)]


def claude_code_events(raw: str, file: str, line: int) -> list[Event]:
    """The events of one line of a Claude Code transcript; a line that is no event gives none."""
    try:
        record = json.loads(raw)
    except ValueError:
        return []
    if isinstance(record, dict) and record.get("type") == "attachment":
        return _hook_context(record, file, line)
    if not isinstance(record, dict) or record.get("type") not in ("user", "assistant"):
        return []
    message = record.get("message")
    if not isinstance(message, dict):
        return []
    time = _time(record.get("timestamp"))
    content = message.get("content")
    decision = record.get("permissionDecision")
    decision = decision.get("decision", "") if isinstance(decision, dict) else decision or ""
    refused = str(decision).lower() in DENIED_DECISIONS
    sidechain = record.get("isSidechain") is True
    if isinstance(content, str):
        content = [{"type": "text", "text": content}]
    if not isinstance(content, list):
        return []
    events = []
    for part in content:
        if not isinstance(part, dict):
            continue
        kind = part.get("type")
        if kind == "tool_use":
            arguments = part.get("input") if isinstance(part.get("input"), dict) else {}
            tool = str(part.get("name", ""))
            events.append(Event(file, line, "agent", "tool_call", tool,
                                _main_argument(tool, arguments), time, str(part.get("id", "")),
                                arguments, sidechain=sidechain))
        elif kind == "tool_result":
            text = _text_of(part.get("content"))
            error = bool(part.get("is_error"))
            denied = refused or (error and bool(DENIAL.search(text)))
            events.append(Event(file, line, "tool", "tool_result", "", text, time,
                                str(part.get("tool_use_id", "")), error=error, denied=denied,
                                sidechain=sidechain))
        elif kind == "text" and message.get("role") == "assistant":
            events.append(Event(file, line, "agent", "message", text=str(part.get("text", "")),
                                time=time, sidechain=sidechain))
        elif kind == "text":
            text = str(part.get("text", ""))
            who = "system" if _is_system_turn(record, text) else "person"
            events.append(Event(file, line, who, "message", text=text, time=time,
                                sidechain=sidechain))
    return events


ADAPTERS: dict[str, Callable[[str, str, int], list[Event]]] = {"claude-code": claude_code_events}


def read_events(lines: Iterable[str], file: str, adapter: str = "claude-code",
                more: bool = False) -> list[Event]:
    """Every event of one transcript, its lines given in order; tool results get their tool. A
    hook's handed context (kind `context`) is kept only with `more`."""
    read = ADAPTERS[adapter]
    events = [event for number, raw in enumerate(lines, 1) for event in read(raw, file, number)
              if more or event.kind != "context"]
    tools = {event.call: event.tool for event in events if event.kind == "tool_call"}
    return [replace(e, tool=tools.get(e.call, e.tool)) if e.kind == "tool_result" else e
            for e in events]


# The command shape: what a shell command may show of itself.


_WORD = re.compile(r"^[a-z][a-z-]{0,23}$")  # a subcommand word: no digits, no underscores
_PROGRAM = re.compile(r"^[A-Za-z][A-Za-z0-9_.+-]{0,31}$")
_ENV = re.compile(r"^([A-Z_][A-Z0-9_]{0,31})=")
_OPTION = re.compile(r"^(--?[A-Za-z][A-Za-z0-9-]{0,31})(=.*)?$")


def _operator(token: str) -> bool:
    """A shell operator: a pipe, a list separator or a redirection (`2>`, `2>&1` among them)."""
    return token in ("2>", "2>&1") or set(token) <= set("|&;<>")


def _segments(command: str) -> list[list[str]]:
    first = command.strip().splitlines()[0] if command.strip() else ""
    try:
        lexer = shlex.shlex(first, posix=True, punctuation_chars="|&;<>")
        lexer.whitespace_split = True
        tokens = list(lexer)
    except ValueError:
        tokens = first.split()
    segments, current = [], []
    for token in tokens:
        if _operator(token):
            segments.append(current)
            segments.append([token])
            current = []
        else:
            current.append(token)
    segments.append(current)
    return [segment for segment in segments if segment]


def _shape_segment(tokens: list[str], keep_path: Callable[[str], bool]) -> list[str]:
    shaped, leading = [], True
    for index, token in enumerate(tokens):
        env = _ENV.match(token)
        if env and not shaped:
            shaped.append(f"{env.group(1)}=<arg>")
            continue
        if not shaped or (shaped and all(s.endswith("=<arg>") for s in shaped)):
            name = PurePosixPath(token.replace("\\", "/")).name
            shaped.append(name if _PROGRAM.match(name) else "<arg>")
            continue
        option = _OPTION.match(token)
        if option:
            shaped.append(option.group(1) + ("=<arg>" if option.group(2) else ""))
            leading = False
        elif keep_path(token):
            shaped.append(token)
        elif leading and _WORD.match(token):
            shaped.append(token)
        else:
            shaped.append("<arg>")
            leading = False
    collapsed: list[str] = []
    for token in shaped:
        if not (token == "<arg>" and collapsed and collapsed[-1] == "<arg>"):
            collapsed.append(token)
    return collapsed


def command_shape(command: str, keep_path: Callable[[str], bool] = lambda token: False) -> str:
    """A shell command with its arguments masked: the program's name, its leading subcommand words,
    option names and the paths `keep_path` accepts (the repository's own) stay, all else is
    `<arg>`. A leading `cd <dir> &&` is dropped; only the first line counts."""
    segments = _segments(command)
    while len(segments) >= 2 and segments[0][0] == "cd" and segments[1] in (["&&"], [";"]):
        segments = segments[2:]
    parts: list[str] = []
    for segment in segments:
        if len(segment) == 1 and _operator(segment[0]):
            parts.append(segment[0])
        elif parts and parts[-1].lstrip("2") and set(parts[-1].lstrip("2")) <= set("<>"):
            parts.append("<arg>")  # a redirection's file, never a program
        else:
            parts.append(" ".join(_shape_segment(segment, keep_path)))
    return " ".join(parts)


# The signals: events in, hits out. Each takes every event of every session read.


def _by_file(events: Iterable[Event]) -> dict[str, list[Event]]:
    sessions: dict[str, list[Event]] = {}
    for event in events:
        sessions.setdefault(event.file, []).append(event)
    return sessions


def corrections(events: list[Event], words: int = CORRECTION_WORDS) -> list[Hit]:
    """The person corrects the agent: a short turn right after an agent action that undoes or
    redirects it."""
    hits = []
    for session in _by_file(events).values():
        acted = False
        for event in session:
            if event.who == "system":
                continue
            if event.who == "person":
                if acted and len(event.text.split()) <= words and CORRECTION.search(event.text):
                    hits.append(Hit(event.file, event.line))
                acted = False
            elif event.kind in ("tool_call", "tool_result"):
                acted = True
    return hits


def _same_call(call: Event) -> str:
    return call.tool + json.dumps(call.arguments, sort_keys=True, default=str)


def retries(events: list[Event]) -> list[Hit]:
    """The same tool call repeated after it failed (a refusal is no failure: see `denials`)."""
    hits = []
    for session in _by_file(events).values():
        calls = {event.call: event for event in session if event.kind == "tool_call"}
        failed: set[str] = set()
        for event in session:
            if event.kind == "tool_result" and event.error and not event.denied:
                if event.call in calls:
                    failed.add(_same_call(calls[event.call]))
            elif event.kind == "tool_call" and _same_call(event) in failed:
                hits.append(Hit(event.file, event.line, event.tool))
                failed.discard(_same_call(event))
    return hits


def repeated_commands(events: list[Event], repeats: int = SHAPE_REPEATS,
                      keep_path: Callable[[str], bool] = lambda token: False) -> list[Hit]:
    """A shell command standing in for a missing command: one command shape used `repeats` or more
    times across the sessions read. Each use is a hit, keyed by the shape."""
    uses: dict[str, list[Event]] = {}
    for event in events:
        if event.kind == "tool_call" and event.tool in SHELL_TOOLS and event.text.strip():
            uses.setdefault(command_shape(event.text, keep_path), []).append(event)
    return [Hit(event.file, event.line, shape)
            for shape, shaped in uses.items() if len(shaped) >= repeats for event in shaped]


def _script(event: Event) -> str | None:
    path = str(event.arguments.get("file_path", event.arguments.get("path", "")))
    content = event.arguments.get("content")
    if not isinstance(content, str) or not path.lower().endswith(SCRIPT_SUFFIXES):
        return None
    lines = [line.strip() for line in content.splitlines() if line.strip()]
    return "\n".join(lines) if len(lines) >= SCRIPT_LINES else None


def scripts_written_twice(events: list[Event],
                          similarity: float = SCRIPT_SIMILARITY) -> list[Hit]:
    """A script written twice: a file write near-identical to one an earlier session wrote."""
    written: list[tuple[str, str]] = []
    hits = []
    for event in events:
        if event.kind != "tool_call" or event.tool not in WRITE_TOOLS:
            continue
        script = _script(event)
        if script is None:
            continue
        if any(file != event.file
               and difflib.SequenceMatcher(None, earlier, script, autojunk=False).ratio()
               >= similarity for file, earlier in written):
            hits.append(Hit(event.file, event.line))
        written.append((event.file, script))
    return hits


#: A script a shell command runs: after its interpreter (with its options) or at the start of a
#: command, by its name under a `scripts/` folder, and the subcommand word after it; a script a
#: command only names (`sed`, `git add`) is no run.
SCRIPT_RUN = re.compile(r"(?:(?:\bpython3?|\bbash|\bsh|\bpwsh|\bpowershell)(?:\s+-\S+)*\s+"
                        r"|(?:^|[;&|]\s*))[\"']?[^\s\"';&|]*?\bscripts/([\w.-]+\.(?:py|sh|ps1))"
                        r"(?:[\"']?\s+([a-z][a-z-]{0,23})\b)?", re.MULTILINE)


def script_runs(events: list[Event]) -> list[dict]:
    """The scripts the shell tool calls of `events` ran, each `<script> <subcommand>` (or the
    script alone) with its runs and the sessions (transcript files) it ran in, the most run first;
    a command that runs two counts both."""
    found: dict[str, dict] = {}
    for event in events:
        if event.kind != "tool_call" or event.tool not in SHELL_TOOLS:
            continue
        for script, word in SCRIPT_RUN.findall(event.text):
            name = f"{script} {word}" if word else script
            entry = found.setdefault(name, {"script": name, "runs": 0, "sessions": set()})
            entry["runs"] += 1
            entry["sessions"].add(event.file)
    return sorted(({**entry, "sessions": len(entry["sessions"])} for entry in found.values()),
                  key=lambda entry: (-entry["runs"], entry["script"]))


def denials(events: list[Event]) -> list[Hit]:
    """Refused or denied tool calls, keyed by tool."""
    return [Hit(event.file, event.line, event.tool or "?")
            for event in events if event.kind == "tool_result" and event.denied]


def long_waits(events: list[Event], seconds: float = WAIT_SECONDS) -> list[Hit]:
    """A gap over `seconds` between a tool call and its result, at the call, keyed by tool."""
    calls = {(event.file, event.call): event for event in events
             if event.kind == "tool_call" and event.call and event.time}
    hits = []
    for event in events:
        call = calls.get((event.file, event.call)) if event.kind == "tool_result" else None
        if call and event.time and (event.time - call.time).total_seconds() > seconds:
            hits.append(Hit(call.file, call.line, call.tool))
    return hits


SIGNALS: dict[str, Callable[..., list[Hit]]] = {
    "corrections": corrections,
    "retries": retries,
    "repeated-commands": repeated_commands,
    "scripts-written-twice": scripts_written_twice,
    "denials": denials,
    "long-waits": long_waits,
}


# The more signals, read only with `--more`: failures, voids, what was lacked, the greeting.


def lacked_class(text: str) -> str | None:
    """The first class of `LACKED` the text matches, or None."""
    return next((name for name, pattern in LACKED.items() if pattern.search(text)), None)


def failure_clause(text: str) -> str:
    """A failure's clause: its lacked class, else `exit <n>` where it opens with `Exit code <n>`,
    else `other`."""
    lacked = lacked_class(text)
    if lacked:
        return lacked
    code = EXIT_CODE.match(text)
    return f"exit {code.group(1)}" if code else "other"


def _failures(events: list[Event]) -> Iterator[tuple[Event, Event | None]]:
    """Each failed result that is no refusal, with its call where the session has it."""
    for session in _by_file(events).values():
        calls = {event.call: event for event in session if event.kind == "tool_call" and event.call}
        for event in session:
            if event.kind == "tool_result" and event.error and not event.denied:
                yield event, calls.get(event.call)


def _shape(result: Event, call: Event | None, keep_path: Callable[[str], bool]) -> str:
    if result.tool in SHELL_TOOLS and call is not None and call.text.strip():
        return command_shape(call.text, keep_path)
    return ""


def repeated_failures(events: list[Event],
                      keep_path: Callable[[str], bool] = lambda token: False) -> list[Hit]:
    """Failures that repeat: failed results (no refusal, no misuse) grouped by tool, command shape
    and clause; each failure of a group of two or more across the sessions read is a hit, keyed
    `<tool> <shape>: <clause>` (`<tool>: <clause>` without a shape)."""
    groups: dict[str, list[Event]] = {}
    for result, call in _failures(events):
        if MISUSE.search(result.text):
            continue
        tool = result.tool or "?"
        shape = _shape(result, call, keep_path)
        key = f"{tool} {shape}: " if shape else f"{tool}: "
        groups.setdefault(key + failure_clause(result.text), []).append(result)
    return [Hit(event.file, event.line, key)
            for key, failed in groups.items() if len(failed) >= 2 for event in failed]


def misuse(events: list[Event]) -> list[Hit]:
    """The agent's misuse of a tool (`MISUSE`), keyed by tool; it joins no failure group."""
    return [Hit(result.file, result.line, result.tool or "?")
            for result, call in _failures(events) if MISUSE.search(result.text)]


def voids(events: list[Event], seconds: float = VOID_SECONDS) -> list[Hit]:
    """A gap over `seconds` between two events in a row of one session that ends at an agent's
    event while no tool call is open; a hit at the later event, keyed by who wrote the earlier."""
    hits = []
    for session in _by_file(events).values():
        open_calls: set[str] = set()
        earlier: Event | None = None
        for event in session:
            if event.time is not None:
                if (earlier is not None and event.who == "agent" and not open_calls
                        and (event.time - earlier.time).total_seconds() > seconds):
                    hits.append(Hit(event.file, event.line, earlier.who))
                earlier = event
            if event.kind == "tool_call" and event.call:
                open_calls.add(event.call)
            elif event.kind == "tool_result":
                open_calls.discard(event.call)
    return hits


def _not_found_name(text: str, shape: str) -> str:
    """The missing program's name where the text names one the command shape already shows."""
    shown = set(shape.split())
    for match in _NOT_FOUND.finditer(text):
        named = next(group for group in match.groups() if group)
        name = PurePosixPath(named.replace("\\", "/")).name
        if name in shown and name != "<arg>":
            return name
    return "<arg>"


def lacked(events: list[Event],
           keep_path: Callable[[str], bool] = lambda token: False) -> list[Hit]:
    """What the environment lacked: a failed result (no refusal, no misuse) matching a class of
    `LACKED`, keyed by the class; a not-found key adds the program's name where the command shape
    shows it, else `<arg>`."""
    hits = []
    for result, call in _failures(events):
        found = None if MISUSE.search(result.text) else lacked_class(result.text)
        if found == "command-not-found":
            found += " " + _not_found_name(result.text, _shape(result, call, keep_path))
        if found:
            hits.append(Hit(result.file, result.line, found))
    return hits


def _greeting_counts(text: str) -> tuple[str, ...] | None:
    found = GREETING.findall(text)
    return tuple(found[-1]) if found else None


def greeting_class(session: list[Event]) -> tuple[str, Event | None]:
    """The class of one session's first agent message against the latest greeting before it, in
    a hook's context or a tool result: `same`, `other`, `unchecked` or `none`; with that message."""
    latest = None
    for event in session:
        if event.who == "agent" and event.kind == "message":
            carried = _greeting_counts(event.text)
            if carried is None:
                return "none", event
            if latest is None:
                return "unchecked", event
            return ("same" if carried == latest else "other"), event
        if event.kind in ("context", "tool_result"):
            latest = _greeting_counts(event.text) or latest
    return "none", None


def greeting(events: list[Event]) -> list[Hit]:
    """Each session's greeting class (`greeting_class`), one hit keyed by it. Sub-agents' events
    (sidechain) are skipped; a transcript of only those is no session."""
    hits = []
    for file, session in _by_file(event for event in events if not event.sidechain).items():
        found, message = greeting_class(session)
        hits.append(Hit(file, (message or session[0]).line, found))
    return hits


MORE_SIGNALS: dict[str, Callable[..., list[Hit]]] = {
    "repeated-failures": repeated_failures,
    "misuse": misuse,
    "voids": voids,
    "lacked": lacked,
    "greeting": greeting,
}


# The research list: never in `tally`, written only on request.


def research(events: list[Event], adapter: str = "claude-code") -> list[dict]:
    """Each search or fetch, in order: its tool, the argument `RESEARCH_TOOLS` names and its time.
    Only exact tool names count."""
    tools = RESEARCH_TOOLS.get(adapter, {})
    return [{"tool": event.tool, tools[event.tool]: event.arguments.get(tools[event.tool], ""),
             "time": event.time.isoformat() if event.time else None}
            for event in events if event.kind == "tool_call" and event.tool in tools]


def research_name(now: datetime, taken: Iterable[str]) -> str:
    """The research file's name for a run at `now` (UTC), with `-2`, `-3` ... where taken."""
    stem = now.astimezone(timezone.utc).strftime("%Y%m%dT%H%M%SZ")
    taken = set(taken)
    name, number = f"{stem}.jsonl", 1
    while name in taken:
        number += 1
        name = f"{stem}-{number}.jsonl"
    return name


# The tally and its renderings.


def tally(events: list[Event], files: list[str], options: dict | None = None,
          more: bool = False) -> dict:
    """Counts per signal, per session (file) and in total, with up to `LOCATIONS` locations and,
    where a signal keys its hits, the count per key. `options` maps a signal to its keyword
    arguments. With `more`, `MORE_SIGNALS` count too, and a file without events is `unread`: in
    no signal's sessions, and with no file read no signal is counted."""
    options = options or {}
    result = {"files": len(files), "events": len(events), "signals": {}}
    table = SIGNALS
    sessions_of = files
    if more:
        read = {event.file for event in events}
        sessions_of = [file for file in files if file in read]
        result["unread"] = [file for file in files if file not in read]
        table = {**SIGNALS, **MORE_SIGNALS} if sessions_of else {}
    for name, signal in table.items():
        hits = sorted(signal(events, **options.get(name, {})),
                      key=lambda hit: (hit.file, hit.line))
        sessions = {file: 0 for file in sessions_of}
        by: dict[str, int] = {}
        for hit in hits:
            sessions[hit.file] = sessions.get(hit.file, 0) + 1
            if hit.key:
                by[hit.key] = by.get(hit.key, 0) + 1
        result["signals"][name] = {
            "total": len(hits),
            "sessions": sessions,
            "locations": [{"file": hit.file, "line": hit.line} for hit in hits[:LOCATIONS]],
            "by": dict(sorted(by.items(), key=lambda item: (-item[1], item[0]))),
        }
    return result


def render_json(result: dict) -> str:
    return json.dumps(result, indent=2, ensure_ascii=False)


def render_text(result: dict) -> str:
    lines = [f"transcript signals: {result['files']} transcript(s), {result['events']} events"]
    if result.get("unread"):
        lines.append(f"nothing read: {', '.join(result['unread'])}")
    for name, signal in result["signals"].items():
        lines.append(f"{name}: {signal['total']}")
        for file, count in signal["sessions"].items():
            if count:
                lines.append(f"  {file}: {count}")
        if signal["locations"]:
            shown = ", ".join(f"{loc['file']}:{loc['line']}" for loc in signal["locations"])
            lines.append(f"  at {shown}")
        for key, count in signal["by"].items():
            lines.append(f"  {count}x {key}")
    return "\n".join(lines)


# The wiring: files in, the rendering out.


def transcripts(paths: list[Path]) -> Iterator[tuple[Path, str]]:
    """Each transcript file to read with its label: relative to a directory given, else its name."""
    for path in paths:
        if path.is_dir():
            for file in sorted(path.rglob("*.jsonl")):
                yield file, file.relative_to(path).as_posix()
        else:
            yield path, path.name


def repository_paths(repo: Path) -> Callable[[str], bool]:
    """Accepts a command argument that is a relative path to a file inside `repo`."""
    root = repo.resolve()

    def keep(token: str) -> bool:
        posix = PurePosixPath(token.replace("\\", "/"))
        if posix.is_absolute() or ":" in token or ".." in posix.parts or token.startswith("~"):
            return False
        try:
            candidate = (root / Path(*posix.parts)).resolve()
            return candidate.is_relative_to(root) and candidate.is_file()
        except (OSError, ValueError):
            return False

    return keep


def make_parser() -> argparse.ArgumentParser:
    parser = se_script.parser(
        prog="transcript_signals.py",
        description="Count signals in session transcripts (JSONL files, or directories of them): "
                    "corrections, retries, repeated commands, scripts written twice, denials and "
                    "long waits, per session and in total. Prints counts and locations only.")
    parser.add_argument("paths", nargs="+", type=Path, help="transcript files or directories")
    parser.add_argument("--json", action="store_true", help="print the counts as JSON")
    parser.add_argument("--adapter", choices=sorted(ADAPTERS), default="claude-code",
                        help="the transcript format (default: claude-code)")
    parser.add_argument("--repo", type=Path, default=Path.cwd(),
                        help="the repository whose relative paths a command shape may show, and "
                             "where --research writes (default: the working directory)")
    parser.add_argument("--wait-seconds", type=float, default=WAIT_SECONDS,
                        help=f"a long wait is longer than this (default: {WAIT_SECONDS:g})")
    parser.add_argument("--more", action="store_true",
                        help="also count repeated failures, misuse, voids, what the environment "
                             "lacked and the start greeting, and list files with nothing read")
    parser.add_argument("--research", action="store_true",
                        help="write the searches and fetches as JSON lines to "
                             "<repo>/.se/research/<UTC time>.jsonl and print only their count and "
                             "that path")
    return parser


def write_research(entries: list[dict], repo: Path, now: datetime) -> Path | None:
    """Writes the research list under `repo`/.se/research/, never over an existing file; none for
    an empty list. Returns the file written."""
    if not entries:
        return None
    folder = repo / ".se" / "research"
    folder.mkdir(parents=True, exist_ok=True)
    while True:
        path = folder / research_name(now, (p.name for p in folder.iterdir()))
        try:
            with path.open("x", encoding="utf-8", newline="\n") as handle:
                handle.writelines(json.dumps(entry, ensure_ascii=False) + "\n" for entry in entries)
            return path
        except FileExistsError:
            continue


def main(argv: list[str] | None = None) -> int:
    args = make_parser().parse_args(argv)
    events: list[Event] = []
    files: list[str] = []
    for path, label in transcripts(args.paths):
        if not path.is_file():
            print(f"error: no transcript at the path given as {label}", file=sys.stderr)
            return 2
        files.append(label)
        with path.open(encoding="utf-8", errors="replace") as handle:
            events.extend(read_events(handle, label, args.adapter, more=args.more))
    if args.research:
        entries = research(events, args.adapter)
        written = write_research(entries, args.repo, datetime.now(timezone.utc))
        where = f" in {written.relative_to(args.repo).as_posix()}" if written else ", no file written"
        print(f"research: {len(entries)}{where}")
        return 0
    keep_path = repository_paths(args.repo)
    options = {"long-waits": {"seconds": args.wait_seconds},
               "repeated-commands": {"keep_path": keep_path},
               "repeated-failures": {"keep_path": keep_path}, "lacked": {"keep_path": keep_path}}
    result = tally(events, files, options, more=args.more)
    print(render_json(result) if args.json else render_text(result))
    return 0


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
