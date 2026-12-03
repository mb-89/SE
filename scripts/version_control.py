# se:template se/python-module 1.0.0
"""The version-control door's block list: the raw writes every door declares refused, which SE's PreToolUse command layer refuses.

Every version-control write (commits, branches, pull requests, issues, mirrors, releases) goes
through SE's commands, which apply the repository's policy inside: the project identity, no
attribution trailers, the public check, the gates a pull request's checks run. A raw write an
agent types bypasses them, so it is refused before it runs, naming the command that replaces it.

The block list (`entries`): each door's declaration (`scripts/doors/<door>.toml`, read by
the door check, `se doors` in components/checks/doors.go, whose documentation owns its other
keys) may hold `[[refused]]` tables, one per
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

The command layer that refuses them is SE's PreToolUse hook's, in Go (components/template
commandlayer.go, its rules in that package's doc, "The gate"), the shell door's enforcement of every
door's forbid list: the session hook (components/hook) runs it first for every tool call, before
anything else, and its refusal is the whole answer. It reads launchers through (`uv run`, `uvx`,
`python -m`), a shell the shell door declares started with a command (`pwsh -Command`, `cmd /c`,
`bash -c`) as a shell call of its own, and refuses inline Python (`python -c`, a heredoc) that uses
a call, a name or an import an `error` door owns, naming that door. SE's own scripts run git, gh and
the test runners as child processes, which no hook sees; the doors' `commands`, `calls` and
`literals` hold them in code (`se doors`).

It reads files only: no git, no network, no subprocess.
"""

from __future__ import annotations

import importlib
import re
import sys
import tomllib
from dataclasses import dataclass
from pathlib import Path

HERE = Path(__file__).resolve().parent
DOORS = HERE / "doors"
KINDS = ("shell", "api", "graphql", "tool")
KEYS = ("use", "options", "methods", *KINDS)
METHODS = ("GET", "POST", "PUT", "PATCH", "DELETE")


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
    """The block list: every `[[refused]]` entry of every declaration in `folder`, by file name;
    ValueError naming the file where one cannot be read (the door check, `se doors`, owns the
    declarations' other keys)."""
    found: list[Refused] = []
    for path in sorted(folder.glob("*.toml")):
        try:
            data = tomllib.loads(path.read_text(encoding="utf-8"))
        except (OSError, UnicodeDecodeError, tomllib.TOMLDecodeError) as error:
            raise ValueError(f"{path.as_posix()}: not read ({error})") from error
        try:
            found += parse(str(data.get("door", path.stem)), data.get("refused", []))
        except ValueError as error:
            raise ValueError(f"{path.as_posix()}: {error}") from error
    return found


def sibling(name: str):
    """The script `<name>.py` beside this one, imported when a function needs it."""
    here = str(HERE)
    if here not in sys.path:
        sys.path.append(here)
    return importlib.import_module(name)

