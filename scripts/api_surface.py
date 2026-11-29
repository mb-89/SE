#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""SE's own surface and its release proof: what sessions and tools call at the se that runs, diffed.

Sessions and tools run SE's scripts as `uv run --no-project python <se>/scripts/<name>.py <command> [--option]`
on every project at the se that runs (docs/modules.md "Modules"), so each script's subcommands and
options are SE's public surface.

- **The surface** (`surface`): each `add_parser("<command>")` and `add_argument("--<option>")`
  with a literal name in `scripts/*.py`, read from the code without running it, as
  `<script> <command>` and `<script> --<option>`. An entry whose literal `help` starts with
  "Deprecated" is marked so.
- **The file** (`SURFACE`, `docs/api-surface.toml`): the surface, written by `write` and
  declared in `generated.yaml`; `check` without `--base` refuses a file that differs from the code.
- **The proof** (`refusals`): `check --base <rev> [--report <file>]` diffs the surface against
  the file at `<rev>`, the integration branch a pull request lands on. A removed entry is refused
  unless the base marked it deprecated (deprecate before removing), and, with `--report`, unless
  the field report names it on a `**Breaking:**` line, which makes the release major (the work
  model's Release kind). `proof` runs it: CI's field-report step on every pull request, and
  `work_tickets.py deliver` and `integrate` before their suites (docs/modules.md "SE's own surface").

Exit code 0 passed, 1 refused, 2 the base or the report cannot be read.
"""

from __future__ import annotations

import ast
import sys
import tomllib
from pathlib import Path

import generated
import git_door
import se_script

ROOT = Path(__file__).resolve().parents[1]
SURFACE = "docs/api-surface.toml"
GENERATOR, SOURCE = "api_surface.py write", "scripts/*.py"
DEPRECATED = " (deprecated)"


def _literal(node: ast.expr | None) -> str | None:
    return node.value if isinstance(node, ast.Constant) and isinstance(node.value, str) else None


def _help_deprecated(call: ast.Call) -> bool:
    for keyword in call.keywords:
        if keyword.arg == "help":
            parts = [node.value for node in ast.walk(keyword.value)
                     if isinstance(node, ast.Constant) and isinstance(node.value, str)]
            return "".join(parts).lstrip().lower().startswith("deprecated")
    return False


def script_surface(text: str) -> dict[str, bool]:
    """The entries of one script's code, `<command>` and `--<option>`, each with whether its help
    starts with "Deprecated"."""
    found: dict[str, bool] = {}
    for node in ast.walk(ast.parse(text)):
        if not (isinstance(node, ast.Call) and isinstance(node.func, ast.Attribute) and node.args):
            continue
        name = _literal(node.args[0])
        if name is None:
            continue
        if node.func.attr == "add_parser" or (node.func.attr == "add_argument" and name.startswith("--")):
            found[name] = found.get(name, False) or _help_deprecated(node)
    return found


def surface(root: Path = ROOT) -> dict[str, dict[str, bool]]:
    """Every script's entries, by script file name."""
    scripts = {}
    for path in sorted((root / "scripts").glob("*.py")):
        entries = script_surface(path.read_text(encoding="utf-8"))
        if entries:
            scripts[path.name] = entries
    return scripts


def text(scripts: dict[str, dict[str, bool]]) -> str:
    """The surface file's text, marked as generated."""
    lines = ["# The commands and options sessions and tools call at the se that runs (scripts/api_surface.py);",
             "# an entry marked deprecated may go in a later major release.", ""]
    for script, entries in scripts.items():
        lines.append(f'"{script}" = [')
        lines += [f'    "{entry}{DEPRECATED if deprecated else ""}",' for entry, deprecated in sorted(entries.items())]
        lines.append("]")
    return generated.mark("\n".join(lines) + "\n", GENERATOR, SOURCE, "hash")


def parse(file_text: str) -> dict[str, dict[str, bool]]:
    """A surface file's scripts and entries, each with whether it is marked deprecated."""
    data = tomllib.loads(file_text)
    return {script: {entry.removesuffix(DEPRECATED): entry.endswith(DEPRECATED) for entry in entries}
            for script, entries in data.items()}


def breaking_lines(report: str) -> list[str]:
    return [line for line in report.splitlines() if "**Breaking:**" in line]


def refusals(base: dict[str, dict[str, bool]], current: dict[str, dict[str, bool]],
             report: str | None) -> list[str]:
    """One line per removed entry the proof refuses: not deprecated at the base, or, with a
    report, not named on one of its `**Breaking:**` lines."""
    breaking = breaking_lines(report or "")
    found = []
    for script, entries in base.items():
        for entry, deprecated in sorted(entries.items()):
            if entry in current.get(script, {}):
                continue
            name = f"{script} {entry}"
            if not deprecated:
                found.append(f"{name}: removed without being marked deprecated first; keep it, its help "
                             "starting with \"Deprecated\", for one release before it goes")
            elif report is not None and not any(name in line for line in breaking):
                found.append(f"{name}: removed, and the field report names no `**Breaking:** {name}` line, "
                             "which makes the release major")
    return found


class ProofError(Exception):
    """The base's surface file cannot be read."""


def proof(root: Path, base: str, report: str | None) -> list[str] | None:
    """The proof's refusals of the surface at `root` against `base`, the integration branch
    (`refusals`); None where the checkout or `base` holds no surface file, as a project's does
    not (SE's own tree check refuses a checkout without it). The one proof CI's field-report step,
    `work_tickets.py deliver` and `integrate` run alike."""
    if not (root / SURFACE).is_file():
        return None
    shown = git_door.run("show", f"{base}:{SURFACE}", root=root)
    if shown.returncode:
        if "does not exist" in shown.stderr or "exists on disk, but not in" in shown.stderr:
            return None
        raise ProofError(f"cannot read {SURFACE} at {base}: {shown.stderr.strip()}")
    return refusals(parse(shown.stdout), parse(text(surface(root))), report)


def main(argv: list[str] | None = None) -> int:
    parser = se_script.parser(prog="api_surface.py", description=__doc__.splitlines()[0])
    parser.add_argument("--root", type=Path, default=ROOT, help="the checkout; default: this one")
    commands = parser.add_subparsers(dest="command", required=True)
    commands.add_parser("write", help=f"write {SURFACE} from the scripts' code")
    check = commands.add_parser("check", help=f"refuse a {SURFACE} that differs from the code; with "
                                "--base, a removal the base did not mark deprecated")
    check.add_argument("--base", help="the revision to diff against, the integration branch")
    check.add_argument("--report", type=Path, help="the field report whose **Breaking:** lines name each removal")
    args = parser.parse_args(argv)
    root = args.root
    path = root / SURFACE
    fresh = text(surface(root))
    if args.command == "write":
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(fresh, encoding="utf-8")
        print(f"api_surface: wrote {SURFACE}")
        return 0
    if not path.is_file() or path.read_text(encoding="utf-8") != fresh:
        print(f"api_surface: {SURFACE} differs from the scripts' code: run uv run python scripts/api_surface.py write",
              file=sys.stderr)
        return 1
    if args.base is None:
        print(f"api_surface: {SURFACE} matches the scripts' code")
        return 0
    try:
        report = args.report.read_text(encoding="utf-8") if args.report else None
        refused = proof(root, args.base, report)
    except OSError as error:
        print(f"api_surface: cannot read the report: {error}", file=sys.stderr)
        return 2
    except ProofError as error:
        print(f"api_surface: {error}", file=sys.stderr)
        return 2
    if refused is None:
        print(f"api_surface: {args.base} holds no {SURFACE}; nothing to diff")
        return 0
    for line in refused:
        print(f"api_surface: {line}", file=sys.stderr)
    if refused:
        return 1
    print(f"api_surface: no removal from SE's surface is refused against {args.base}")
    return 0


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
