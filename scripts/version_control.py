# se:template se/python-module 1.0.0
"""The version-control door's block list: the raw writes every door declares refused, and the PreToolUse command layer that refuses them.

Every version-control write (commits, branches, pull requests, issues, mirrors, releases) goes
through SE's commands, which apply the repository's policy inside: the project identity, no
attribution trailers, the public check, the gates a pull request's checks run. A raw write an
agent types bypasses them, so it is refused before it runs, naming the command that replaces it.

The block list (`entries`): each door's declaration (`scripts/doors/<door>.toml`, read by
scripts/door_report.py, whose docstring owns its other keys) may hold `[[refused]]` tables, one per
raw write the door owns. One mechanism collects them from every declaration; `parse` reads one
door's. Each table holds `use`, the command that replaces the write (required), and exactly one of:

- `shell`: a shell command's first words, `*` standing for any one word; the program is matched by
  its file name without `.exe`, and git's options before its subcommand (`-C <path>`, `-c <key>`,
  `--no-pager`, ...) are skipped. With `options`, the entry matches only where one of them stands
  among the words after `shell` (`--no-verify`, `--no-verify=...`; a single-letter option such as
  `-n` also inside a bundle, `-nm`).
- `api` with `methods`: a `gh api` call whose endpoint, without `repos/<owner>/<repo>/`, a leading
  `/`, the REST host and the query, the regex matches whole, and whose method is one of `methods`.
  The method is `-X`/`--method`'s, else POST where a field or `--input` is given, else GET.
- `graphql`: a `gh api graphql` call whose fields hold one of these mutation names as a word.
- `tool`: a GitHub tool's call of that name (`mcp__<server>__<tool>`, `<server>/<tool>` or
  `<server>-<tool>`, its server part, or the payload's `mcp_server.name`, holding `github`).

The command layer (`refusal`): SE's PreToolUse hook (components/hook, its triggers.toml) hands it every shell call
whose command names `git` with one of the words of its `git_writes`, or `gh`, as a word, and every
GitHub tool call of its `vc_tools`; `se_templates.py gate` asks it first, so the template layer
judges only a write the command layer lets pass (docs/templating.md "Templates"). A shell command
is split by the shell reader (below), each part's prefixes dropped, and `sh -c`/`bash -c` read one level deep; the first refused part is the
answer, naming the write, the command that replaces it and the declaration. A command it cannot
split passes, as the template gate's does. SE's own scripts run git and gh as child processes,
which no hook sees; the doors' `commands`, `calls` and `literals` hold them in code
(door_report.py).

The shell reader (SHELL_KEYS to `tool_parts`): a shell call's command is split with shlex at `&&`,
`||`, `;`, `|`, `&` and line breaks (`shell_parts`), each part with its stdin where it reads one
(a heredoc, a here-string, `< <file>` or a pipe), a value the shell computes ($ or a backtick
outside single quotes) standing as COMPUTED; `unprefixed` drops a part's assignments and its
prefixes `env`, `command`, `timeout` and `nohup`. In a `powershell` tool's command a backslash
escapes nothing, so a Windows path is read whole. A command it cannot split raises Shell. Both
layers read shell calls with it: this command layer, and the template gate (se_templates.py),
which reads each part's gh write; `Call` reads a payload's tool and input for both.

It reads files only: no git, no network, no subprocess.
"""

from __future__ import annotations

import importlib
import json
import re
import shlex
import sys
from collections.abc import Sequence
from dataclasses import dataclass
from pathlib import Path, PurePosixPath, PureWindowsPath

HERE = Path(__file__).resolve().parent
DOORS = HERE / "doors"
KINDS = ("shell", "api", "graphql", "tool")
KEYS = ("use", "options", "methods", *KINDS)
METHODS = ("GET", "POST", "PUT", "PATCH", "DELETE")
SHELLS = frozenset({"sh", "bash", "zsh", "dash"})
#: git's options before its subcommand that take the next word as their value.
GIT_VALUED = {"-C", "-c", "--git-dir", "--work-tree", "--namespace", "--config-env", "--exec-path"}
#: `gh api`'s options that send a body, so its method is POST without `-X`.
API_FIELDS = {"-f", "--raw-field", "-F", "--field", "--input"}
REPOS = re.compile(r"repos/[^/]+/[^/]+/?")
REST_HOST = re.compile(r"https?://[^/]+/(?:api/v3/)?")


@dataclass(frozen=True)
class Refused:
    """One raw write a door refuses, and the command that replaces it."""

    door: str
    use: str
    shell: tuple[str, ...] = ()
    options: tuple[str, ...] = ()
    api: str = ""
    methods: tuple[str, ...] = ()
    graphql: tuple[str, ...] = ()
    tool: str = ""


def parse(door: str, tables: object) -> tuple[Refused, ...]:
    """The `[[refused]]` tables of the declaration of `door`; ValueError names what is wrong."""
    if not isinstance(tables, list) or not all(isinstance(table, dict) for table in tables):
        raise ValueError("key 'refused' must be a list of tables ([[refused]])")
    found = []
    for number, table in enumerate(tables, 1):
        where = f"refused #{number}"
        if unknown := sorted(set(table) - set(KEYS)):
            raise ValueError(f"{where}: unknown key {unknown[0]!r}, not one of {', '.join(KEYS)}")
        kinds = [kind for kind in KINDS if kind in table]
        if len(kinds) != 1:
            raise ValueError(f"{where}: needs exactly one of {', '.join(KINDS)}")
        use = table.get("use")
        if not isinstance(use, str) or not use.strip():
            raise ValueError(f"{where}: key 'use' must name the command that replaces the write")
        values = {}
        for key in ("shell", "options", "methods", "graphql"):
            value = table.get(key, [])
            if not isinstance(value, list) or not all(isinstance(item, str) and item for item in value):
                raise ValueError(f"{where}: key {key!r} must be a list of non-empty strings")
            values[key] = tuple(value)
        for key in ("api", "tool"):
            value = table.get(key, "")
            if not isinstance(value, str) or (key in table and not value):
                raise ValueError(f"{where}: key {key!r} must be a non-empty string")
            values[key] = value
        if "shell" in table and not values["shell"]:
            raise ValueError(f"{where}: key 'shell' must name the command's words")
        if values["options"] and not values["shell"]:
            raise ValueError(f"{where}: key 'options' belongs to a 'shell' entry")
        if values["api"]:
            try:
                re.compile(values["api"])
            except re.error as error:
                raise ValueError(f"{where}: key 'api' is no regex ({error})") from error
            if not values["methods"] or set(values["methods"]) - set(METHODS):
                raise ValueError(f"{where}: an 'api' entry needs 'methods' from {', '.join(METHODS)}")
        elif values["methods"]:
            raise ValueError(f"{where}: key 'methods' belongs to an 'api' entry")
        found.append(Refused(door=door, use=use.strip(), **values))
    return tuple(found)


def entries(folder: Path = DOORS) -> list[Refused]:
    """The block list: every `[[refused]]` entry of every declaration in `folder`, by file name."""
    return [entry for door in sibling("door_report").load_all(folder) for entry in door.refused]


# The command layer


def program(word: str) -> str:
    """A command's program by its file name, without `.exe`, case-folded."""
    name = PureWindowsPath(word).name if "\\" in word else PurePosixPath(word).name
    name = name.casefold()
    return name[:-4] if name.endswith(".exe") else name


def command_words(words: Sequence[str]) -> list[str]:
    """The words matched against `shell`: the program, then (for git) its words after the options
    before its subcommand."""
    if not words:
        return []
    name, rest = program(words[0]), list(words[1:])
    if name == "git":
        while rest and rest[0].startswith("-") and rest[0] != "-":
            option = rest.pop(0)
            if option in GIT_VALUED and rest:
                rest.pop(0)
    return [name, *rest]


def has_option(words: Sequence[str], options: Sequence[str]) -> bool:
    """Whether one of `options` stands among `words`: whole, with `=<value>`, or a single letter
    inside a bundle of short options."""
    for word in words:
        for option in options:
            if word == option or word.startswith(f"{option}="):
                return True
            if len(option) == 2 and option[0] == "-" and option[1] != "-" and re.fullmatch(r"-[A-Za-z]+", word) \
                    and option[1] in word[1:]:
                return True
    return False


def shell_match(entry: Refused, words: Sequence[str]) -> bool:
    """Whether the command `words` (command_words) is the entry's `shell` write."""
    shape = entry.shell
    if len(words) < len(shape) or any(want != "*" and want != got for want, got in zip(shape, words)):
        return False
    return not entry.options or has_option(words[len(shape):], entry.options)


def api_call(words: Sequence[str]) -> tuple[str, str, list[str]] | None:
    """A `gh api` call's (endpoint, method, field values); None for any other command."""
    if len(words) < 2 or words[0] != "gh" or words[1] != "api":
        return None
    valued = GH_API_VALUES
    method, endpoint, fields, body = "", "", [], False
    index = 2
    while index < len(words):
        word = words[index]
        index += 1
        name, joined, value = word.partition("=") if word.startswith("--") else (word, "", "")
        if word.startswith("-X") and len(word) > 2:
            method = word[2:]
            continue
        if name in valued or word in valued:
            if not joined:
                value = words[index] if index < len(words) else ""
                index += 1
            option = name if joined else word
            if option in ("-X", "--method"):
                method = value
            if option in API_FIELDS:
                body = True
                fields.append(value)
            continue
        if word.startswith("-"):
            continue
        endpoint = endpoint or word
    return endpoint, (method or ("POST" if body else "GET")).upper(), fields


def endpoint_path(endpoint: str) -> str:
    """The endpoint as an `api` regex reads it: without the REST host, a leading `/`, the query and
    `repos/<owner>/<repo>/`."""
    path = REST_HOST.sub("", endpoint, count=1).split("?", 1)[0].lstrip("/")
    return REPOS.sub("", path, count=1) if REPOS.match(path) else path


Found = tuple[Refused, str]


def part_refusal(entries_: Sequence[Refused], words: Sequence[str], depth: int = 0) -> Found | None:
    """The entry that refuses one part of a shell command and the write as typed, None where it
    passes."""
    words = command_words(unprefixed(list(words)))
    if not words:
        return None
    if words[0] in SHELLS and "-c" in words[1:-1] and depth == 0:
        return command_refusal(entries_, words[words.index("-c", 1) + 1], depth=1)
    call = api_call(words)
    for entry in entries_:
        if entry.shell and shell_match(entry, words):
            typed = [got for want, got in zip(entry.shell, words)]
            if entry.options:
                typed.append(next(word for word in words[len(entry.shell):] if has_option([word], entry.options)))
            return entry, " ".join(typed)
        if call is None:
            continue
        endpoint, method, fields = call
        if entry.api and endpoint != "graphql" and method in entry.methods \
                and re.fullmatch(entry.api, endpoint_path(endpoint)):
            return entry, f"gh api -X {method} {endpoint}"
        named = [name for name in entry.graphql
                 if any(re.search(rf"\b{re.escape(name)}\b", field) for field in fields)]
        if named and endpoint == "graphql":
            return entry, f"gh api graphql ({named[0]})"
    return None


def command_refusal(entries_: Sequence[Refused], command: str, powershell: bool = False,
                    depth: int = 0) -> Found | None:
    """The entry that refuses the first refused part of the shell `command` and the write as
    typed, None where all pass or it cannot be split."""
    try:
        parts = shell_parts(command, powershell=powershell)
    except Shell:
        return None
    for words, _ in parts:
        if (found := part_refusal(entries_, words, depth)) is not None:
            return found
    return None


def reason(entry: Refused, typed: str) -> str:
    """The refusal's text: the write as typed, the command that replaces it, and the declaration."""
    return (f"`{typed}` is a raw version-control write, refused before it runs. Use instead: {entry.use}; "
            f"it applies the repository's policy. The block list: scripts/doors/{entry.door}.toml "
            f"[[refused]], read by scripts/version_control.py.")


def refusal(write, entries_: Sequence[Refused] | None = None) -> str:
    """The command layer's answer for a tool call, a PreToolUse payload or the template gate's
    `se_templates.Write` of one (anything with a Call's `name`, `tool`, `server` and `input`): the
    refusal's text, or "" where it passes."""
    listed = entries(DOORS) if entries_ is None else entries_
    if isinstance(write, dict):
        write = Call(write)
    if write.tool and GATE_SERVER in write.server.casefold():
        for entry in listed:
            if entry.tool and entry.tool == write.tool:
                return reason(entry, write.name)
    command = next((write.input[key] for key in SHELL_KEYS if isinstance(write.input.get(key), str)), None)
    if command is None:
        return ""
    found = command_refusal(listed, command, powershell=write.name.casefold() == "powershell")
    return reason(*found) if found is not None else ""


#: The shell reader (the module docstring: The shell reader). The input keys of a shell tool.
SHELL_KEYS = ("command", "input", "script")
#: The prefixes a command may stand behind, and their options that take a value.
SHELL_PREFIXES = {"env": {"-u", "--unset", "-C", "--chdir", "-S", "--split-string"},
                  "command": set(), "timeout": {"-s", "--signal", "-k", "--kill-after"},
                  "nohup": set()}
#: gh api's options that take a value.
GH_API_VALUES = {"-X", "--method", "-f", "--raw-field", "-F", "--field", "-H", "--header",
                 "--input", "-q", "--jq", "-t", "--template", "--hostname", "--cache", "-p",
                 "--preview"}
#: In a prepared command, a value the shell computes ($ or a backtick outside single quotes), and
#: a heredoc by its index.
COMPUTED, HEREDOC = "", ""
HEREDOC_OPEN = re.compile(r"<<(-?)[ \t]*(\\|'|\")?([A-Za-z0-9_.-]+)(?(2)['\"]?)")
COMPUTED_WHY = "the shell computes it: $(...), backticks or a variable"


#: The server part of a GitHub tool's name, as the payload or the tool's name gives it.
GATE_SERVER = "github"


class Shell(Exception):
    """A command the reader cannot split: the call passes, and the log says why."""


def prepared(text: str, powershell: bool = False) -> tuple[str, list[tuple[bool, str]]]:
    """The command with COMPUTED for each $ and backtick the shell expands, each heredoc's
    operator replaced by HEREDOC and its index, line breaks as `;`, comments and line
    continuations dropped; and the heredocs, each (quoted, body). In PowerShell (`powershell`)
    a backslash is a character as any other, as in a Windows path."""
    out: list[str] = []
    docs: list[tuple[bool, str]] = []
    pending: list[tuple[str, bool, bool]] = []
    quote = None
    i, n = 0, len(text)
    while i < n:
        c = text[i]
        if quote == "'":
            quote = None if c == "'" else quote
            out.append(c)
            i += 1
            continue
        if c == "\\" and i + 1 < n and not powershell:
            following = text[i + 1]
            if following == "\n":
                i += 2
                continue
            out.append(following if quote == '"' and following in "$`" else c + following)
            i += 2
            continue
        if c in "$`":
            out.append(COMPUTED)
            i += 1
            continue
        if quote == '"':
            quote = None if c == '"' else quote
            out.append(c)
            i += 1
            continue
        start = i == 0 or text[i - 1] in " \t\n;&|()"
        if c in "'\"":
            quote = c
        elif c == "#" and start:
            while i < n and text[i] != "\n":
                i += 1
            continue
        elif c.isdigit() and start:
            digits = re.match(r"\d+(?=[<>])", text[i:])
            if digits:
                i += digits.end()
                continue
        elif text.startswith("<<", i) and not text.startswith("<<<", i):
            opened = HEREDOC_OPEN.match(text, i)
            if opened:
                out.append(f" {HEREDOC}{len(docs) + len(pending)} ")
                pending.append((opened.group(3), bool(opened.group(2)), opened.group(1) == "-"))
                i = opened.end()
                continue
        elif c == "\n":
            out.append(" ; ")
            i += 1
            for delimiter, quoted, tabs in pending:
                lines = []
                while i < n:
                    end = text.find("\n", i)
                    end = n if end < 0 else end
                    line = text[i:end]
                    i = end + 1
                    if (line.lstrip("\t") if tabs else line) == delimiter:
                        break
                    lines.append(line.lstrip("\t") if tabs else line)
                docs.append((quoted, "".join(line + "\n" for line in lines)))
            pending = []
            continue
        out.append(c)
        i += 1
    if quote is not None:
        raise Shell(f"an unclosed {quote} quote")
    return "".join(out), docs


def shell_parts(text: str, powershell: bool = False) -> list[tuple[list[str], tuple[str, str] | None]]:
    """The command split at `&&`, `||`, `;`, `|` and `&` with shlex: each part's words and its
    stdin, ("text", <text>), ("file", <path>), ("pipe", ""), ("unread", <why>) or None. In
    PowerShell (`powershell`) a backslash escapes nothing."""
    line, docs = prepared(text, powershell)
    lexer = shlex.shlex(line, posix=True, punctuation_chars=True)
    lexer.whitespace_split, lexer.commenters = True, ""
    if powershell:
        lexer.escape = ""
    try:
        tokens = list(lexer)
    except ValueError as error:
        raise Shell(str(error)) from error
    parts: list[tuple[list[str], tuple[str, str] | None]] = []
    words: list[str] = []
    stdin: tuple[str, str] | None = None
    index = 0
    while index < len(tokens):
        token = tokens[index]
        index += 1
        if token.startswith(HEREDOC) and token[1:].isdigit():
            quoted, body = docs[int(token[1:])] if int(token[1:]) < len(docs) else (True, "")
            stdin = ("text", body) if quoted or not re.search(r"[$`]", body) else (
                "unread", "an unquoted heredoc holding $ or a backtick")
            continue
        if not token or any(c not in "();<>|&" for c in token):
            words.append(token)
            continue
        if "<" in token or ">" in token:
            target = tokens[index] if index < len(tokens) else ""
            index += 1
            if token == "<<<":
                stdin = ("unread", COMPUTED_WHY) if COMPUTED in target else ("text", target + "\n")
            elif token.endswith("<"):
                stdin = ("unread", COMPUTED_WHY) if COMPUTED in target else ("file", target)
            continue
        if words:
            parts.append((words, stdin))
        words, stdin = [], ("pipe", "") if token.endswith("|") or token == "|&" else None
    if words:
        parts.append((words, stdin))
    return parts


def unprefixed(words: list[str]) -> list[str]:
    """The words of one part without its assignments and the prefixes SHELL_PREFIXES names."""
    words = list(words)
    while words:
        if re.match(r"[A-Za-z_][A-Za-z0-9_]*=", words[0]):
            words.pop(0)
            continue
        prefix = words[0]
        if prefix not in SHELL_PREFIXES:
            break
        words.pop(0)
        while words and words[0].startswith("-") and words[0] != "-":
            option = words.pop(0)
            if option in SHELL_PREFIXES[prefix] and words:
                words.pop(0)
        if prefix == "timeout" and words:
            words.pop(0)
    return words


def tool_parts(name: str) -> tuple[str, str]:
    """A tool's name as (tool, server part): `mcp__<server>__<tool>`, `<server>/<tool>` or
    `<server>-<tool>`; ("", "") for any other name."""
    if name.startswith("mcp__") and "__" in name[5:]:
        server, tool = name[5:].rsplit("__", 1)
        return tool, server
    for separator in ("/", "-"):
        if separator in name:
            server, tool = name.rsplit(separator, 1)
            return tool, server
    return "", ""


class Call:
    """A tool call as a PreToolUse payload gives it: the tool's name, its tool and server parts
    (`tool_parts`, the payload's `mcp_server.name` winning) and its input (`tool_input`, or the
    JSON object Copilot's `toolArgs` holds)."""

    def __init__(self, payload: dict) -> None:
        name = self.name = str(payload.get("tool_name") or payload.get("toolName") or "")
        server = payload.get("mcp_server")
        self.tool, part = tool_parts(name)
        if isinstance(server, dict) and server.get("name"):
            part = str(server["name"])
        self.server = part
        given = payload.get("tool_input")
        if given is None and "toolArgs" in payload:
            given = payload["toolArgs"]
            given = json.loads(given) if isinstance(given, str) else given
        self.input = given if isinstance(given, dict) else {}


def sibling(name: str):
    """The script `<name>.py` beside this one, imported when a function needs it."""
    here = str(HERE)
    if here not in sys.path:
        sys.path.append(here)
    return importlib.import_module(name)

