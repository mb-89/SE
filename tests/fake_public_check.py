"""The public check door's fake for its text verbs (scripts/public_check_door.py): answers
`se public-check text` in-process as the public check, components/public-check, answers it.
tests/test_public_check_door.py, the door's contract, holds this fake to the Go component over every
request its cases send, answer for answer; the check itself is the Go one, and no script detects a
term. Its patterns are the Go component's own public list, components/public-check/terms.toml."""

from __future__ import annotations

import bisect
import json
import re
import tomllib
from dataclasses import dataclass, field
from pathlib import Path
from typing import Callable

TERMS = Path(__file__).resolve().parents[1] / "components" / "public-check" / "terms.toml"
LOCAL_FILE = ".public-check.local"
# components/public-check/rules.go: the commit gates' rules, in the syntax both engines read.
TRACKER_REFERENCE = (r"(?<![\w./#&-])(?:[A-Za-z0-9][\w.-]*/)?[A-Za-z0-9][\w.-]*[A-Za-z0-9_]#\d+\b"
                     r"|(?<![\w&#])#\d+\b"
                     r"|(?i:(?<![\w/-])GH-\d+\b)"
                     r"|(?i:\bhttps?://[^\s/]+/[^\s/]+/[^\s/]+/(?:issues|pulls?)/\d+)")
ATTRIBUTION_TRAILER = r"(?im)^[ \t]*(co-authored-by|claude-session)[ \t]*:"
MESSAGE_ADDRESS = r"(?i)(?<![\w.%+-])[a-z0-9._%+-]+@[a-z0-9-]+(?:\.[a-z0-9-]+)*\.[a-z]{2,}\b"
WEB_FLOW = "GitHub <" + "noreply" + "@github.com>"
GITHUB_ACCOUNT = re.compile(r"<(?:\d+\+)?([A-Za-z0-9-]+)@users\.noreply\.github\.com>$")


class Refused(Exception):
    """The component's refusal, worded as it words it."""


@dataclass(frozen=True)
class Pattern:
    label: str
    regex: re.Pattern[str]
    accept: Callable[[re.Match[str]], bool] = lambda match: True


def public_terms() -> list[Pattern]:
    data = tomllib.loads(TERMS.read_text(encoding="utf-8"))
    start = tuple(data["placeholder"]["start"])
    services = frozenset(data["service"]["emails"])
    patterns = []
    for term in data["term"]:
        accept: Callable[[re.Match[str]], bool] = lambda match: True
        if term["accept"] == "not-placeholder":
            generic, group = set(data["generic"][term["generic"]]), term.get("group", 1)
            accept = (lambda generic, group: lambda match: not match.group(group).startswith(start)
                      and match.group(group).lower() not in generic)(generic, group)
        elif term["accept"] == "personal-email":
            def accept(match: re.Match[str]) -> bool:
                local, domain = match.group(1).lower(), match.group(2).lower()
                if local == "git" or domain == "users.noreply.github.com" or f"{local}@{domain}" in services:
                    return False
                return re.fullmatch(r"(?:[\w-]+\.)*example\.[a-z]+", domain) is None
        patterns.append(Pattern(term["label"], re.compile(term["regex"]), accept))
    return patterns


PUBLIC = public_terms()


@dataclass
class Local:
    terms: list[Pattern] = field(default_factory=list)
    off: set[str] = field(default_factory=set)


def local_list(text: str | None) -> Local | None:
    """The local list's terms and the public labels it switches off, as the check reads them for a
    text verb (no destination remote: a `remote:` line's term applies to none)."""
    if text is None:
        return None
    labels = {pattern.label for pattern in PUBLIC}
    local = Local()
    for number, raw in enumerate(text.splitlines(), 1):
        line = raw.strip()
        if not line or line.startswith("#") or line.startswith("allow:"):
            continue
        off = re.match(r"off:(\S+)", line)
        if off:
            label, _, reason = line[off.end():].partition("#")
            if label.strip() or not reason.strip():
                raise Refused(f"{LOCAL_FILE}:{number}: write '<regex>', 'remote:<remote name> <regex>', "
                              "'off:<public label>  # reason' or 'allow:<path> local-term:<n>  # reason'")
            if off.group(1) not in labels:
                raise Refused(f"{LOCAL_FILE}:{number}: no public entry is labelled '{off.group(1)}'; the labels "
                              f"are {', '.join(sorted(labels))}")
            local.off.add(off.group(1))
            continue
        if re.match(r"remote:", line):
            continue
        local.terms.append(Pattern(f"local-term:{number}", re.compile(line, re.IGNORECASE)))
    return local


def patterns_of(local: Local | None) -> list[Pattern]:
    return [p for p in PUBLIC if local is None or p.label not in local.off] + (local.terms if local else [])


def matches(text: str, patterns: list[Pattern]) -> list[tuple[int, int, str, str]]:
    starts = [0] + [match.end() for match in re.finditer("\n", text)]
    found: dict[tuple[int, int, str], str] = {}
    for pattern in patterns:
        for match in pattern.regex.finditer(text):
            if pattern.accept(match):
                line = bisect.bisect_right(starts, match.start())
                found.setdefault((line, match.start() - starts[line - 1] + 1, pattern.label), match.group())
    return sorted((*place, text) for place, text in found.items())


def redact(text: str, patterns: list[Pattern]) -> str:
    spans = sorted((m.start(), m.end(), p.label) for p in patterns for m in p.regex.finditer(text)
                   if p.accept(m) and m.end() > m.start())
    parts, position = [], 0
    for start, end, label in spans:
        if start >= position:
            parts += [text[position:start], f"<{label}>"]
            position = end
        else:
            position = max(position, end)
    return "".join(parts) + text[position:]


def line_of(text: str, index: int) -> int:
    return text.count("\n", 0, index) + 1


def answer(request: dict) -> dict:
    ask = request.get("ask")
    local = local_list(request.get("local"))
    text = request.get("text", "")
    if ask == "patterns":
        email = next(p.regex.pattern for p in PUBLIC if p.label == "email-address")
        return {"tracker_reference": TRACKER_REFERENCE, "attribution_trailer": ATTRIBUTION_TRAILER,
                "message_address": MESSAGE_ADDRESS, "email_address": email}
    if ask == "message":
        emails = []
        for pattern in (p for p in PUBLIC if p.label == "email-address"):
            for match in pattern.regex.finditer(text):
                kind = ("personal" if pattern.accept(match) else
                        "github-noreply" if match.group(2).lower() == "users.noreply.github.com" else "other")
                emails.append({"line": line_of(text, match.start()), "kind": kind})
        return {"references": [{"line": line_of(text, m.start()), "text": m.group()}
                               for m in re.finditer(TRACKER_REFERENCE, text)],
                "trailers": [{"line": line_of(text, m.start()), "text": m.group(1)}
                             for m in re.finditer(ATTRIBUTION_TRAILER, text)],
                "addresses": [line_of(text, m.start()) for m in re.finditer(MESSAGE_ADDRESS, text)],
                "emails": emails}
    if ask == "github-owner":
        account = GITHUB_ACCOUNT.search(request.get("author", ""))
        owner = request.get("owner", "")
        return {"made": bool(request.get("committer") == WEB_FLOW and owner and account
                             and account.group(1).lower() == owner)}
    if ask == "local":
        return {"found": local is not None, "off": sorted(local.off) if local else []}
    if ask == "mask":
        for pattern in PUBLIC:
            if pattern.label == "user-profile-path":
                text = pattern.regex.sub("~", text)
        return {"text": redact(text, patterns_of(local))}
    if ask == "find":
        return {"found": [{"line": line, "column": column, "label": label}
                          for line, column, label, _ in matches(text, patterns_of(local))]}
    if ask == "findings":
        found, seen = [], set()
        spans = request.get("spans")
        for where, part in (("title", request.get("title", "")), ("body", request.get("body", ""))):
            for line, _, label, _ in matches(part, patterns_of(local)):
                place = where if where == "title" or not spans else next(
                    (s["field"] for s in spans if s["first"] <= line < s["first"] + s["lines"]), "body")
                if (place, label) in seen:
                    continue
                seen.add((place, label))
                named = (f"the local list ({LOCAL_FILE} line {label.split(':', 1)[1]})"
                         if label.startswith("local-term:") else f"the public list ({label})")
                found.append({"field": place, "rule": "private", "severity": "refuse",
                              "fix": f"holds a term of {named}: stop and ask the owner before anything is filed"})
        return {"findings": found}
    raise Refused(f'no ask "{ask}": the asks are patterns, message, github-owner, local, mask, find and findings')


def answer_text(stdin: str) -> tuple[int, str, str]:
    """The exit code, stdout and stderr of `se public-check text` for the request `stdin`."""
    try:
        return 0, json.dumps(answer(json.loads(stdin))) + "\n", ""
    except Refused as error:
        return 1, "", f"se public-check text: {error}\n"
