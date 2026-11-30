#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Deprecated: the Python template engine is gone; SE's templates are the Go engine's,
`se templates <command>` (components/template's package doc), and this script forwards to it for
one release before it goes (docs/upgrading.md "SE 25").

Each command runs `se templates <command>` with the same arguments, through the se binary
scripts/go_door.py chooses (`forward`); `scaffold` runs `se template scaffold`
(scripts/template_door.py `scaffold`), and `interfaces` runs `interfaces.py write` (`--check`:
`interfaces.py check`). Every command and option says so in its help.
"""

from __future__ import annotations

import argparse
import sys
from pathlib import Path

import go_door
import se_script

ROOT = Path(__file__).resolve().parents[1]
FORWARDED = ("check", "documents", "draft", "fill", "list", "renew", "schema", "stale")


def make_parser() -> argparse.ArgumentParser:
    parser = se_script.parser(prog="templates.py", description=__doc__.split("\n\n")[0])
    shared = argparse.ArgumentParser(add_help=False)
    shared.add_argument("--root", help="Deprecated: use `se templates <command>` --root")
    shared.add_argument("--path", help="Deprecated: use `se templates <command>` --path")
    shared.add_argument("--tree", action="store_true", help="Deprecated: use `se templates <command>` --tree")
    shared.add_argument("--templates", help="Deprecated: use `se templates <command>` --templates")
    shared.add_argument("--body-file", help="Deprecated: use `se templates <command>` --body-file")
    shared.add_argument("--fields", help="Deprecated: use `se templates <command>` --fields")
    shared.add_argument("--body", help="Deprecated: use `se templates <command>` --body")
    shared.add_argument("--fields-json", help="Deprecated: use `se templates <command>` --fields-json")
    shared.add_argument("--title", help="Deprecated: use `se templates <command>` --title")
    shared.add_argument("--render", action="store_true", help="Deprecated: use `se templates <command>` check --render")
    shared.add_argument("--action", help="Deprecated: use `se templates <command>` check --action")
    shared.add_argument("--repo", help="Deprecated: use `se templates <command>` fill --filing --repo")
    shared.add_argument("--labels", help="Deprecated: use `se templates <command>` check --labels")
    shared.add_argument("--base", help="Deprecated: use `se templates <command>` check --base")
    shared.add_argument("--json", action="store_true", help="Deprecated: use `se templates <command>` draft --json")
    shared.add_argument("--owned", action="store_true", help="Deprecated: use `se templates <command>` list --owned")
    shared.add_argument("--input", help="Deprecated: use `se templates <command>` --input")
    shared.add_argument("--input-text", help="Deprecated: use `se templates <command>` fill --input-text")
    shared.add_argument("--prompt", help="Deprecated: use `se templates <command>` fill --prompt")
    shared.add_argument("--prompt-file", help="Deprecated: use `se templates <command>` fill --prompt-file")
    shared.add_argument("--out", help="Deprecated: use `se templates <command>` fill --out")
    shared.add_argument("--number", help="Deprecated: use `se templates <command>` fill --filing --number")
    shared.add_argument("--label", action="append", help="Deprecated: use `se templates <command>` fill --filing --label")
    shared.add_argument("--says", help="Deprecated: use `se template scaffold` (its says)")
    shared.add_argument("--name", help="Deprecated: use `se template scaffold` (its name)")
    shared.add_argument("--check", action="store_true", help="Deprecated: use `interfaces.py check`")
    commands = parser.add_subparsers(dest="command", required=True)
    commands.add_parser("check", parents=[shared], help="Deprecated: use se templates check")
    commands.add_parser("documents", parents=[shared], help="Deprecated: use se templates documents")
    commands.add_parser("draft", parents=[shared], help="Deprecated: use se templates draft")
    commands.add_parser("fill", parents=[shared], help="Deprecated: use se templates fill")
    commands.add_parser("list", parents=[shared], help="Deprecated: use se templates list")
    commands.add_parser("renew", parents=[shared], help="Deprecated: use se templates renew")
    commands.add_parser("schema", parents=[shared], help="Deprecated: use se templates schema")
    commands.add_parser("stale", parents=[shared], help="Deprecated: use se templates stale")
    scaffolding = commands.add_parser("scaffold", parents=[shared], help="Deprecated: use `se template scaffold`")
    scaffolding.add_argument("template", help="the code template, such as python-script")
    commands.add_parser("interfaces", parents=[shared], help="Deprecated: use `interfaces.py write`")
    return parser


def main(argv: list[str] | None = None) -> int:
    words = list(sys.argv[1:] if argv is None else argv)
    options, _ = make_parser().parse_known_args(words)
    kind, rest = forwarded(options.command, words)
    if kind == "interfaces":
        print(go_door.deprecation("templates.py", f"interfaces.py {rest[0]}"), file=sys.stderr)
        import interfaces
        return interfaces.main(rest)
    if kind == "scaffold":
        print(go_door.deprecation("templates.py", "se template scaffold"), file=sys.stderr)
        return _scaffold(options)
    return go_door.forward("templates.py", rest)


def forwarded(command: str, words: list[str]) -> tuple[str, list[str]]:
    """What the deprecated `command` runs: the Go engine's words (`se templates ...`), or the
    interfaces writer's or the scaffold's own; `words` keep their order but for the command."""
    rest = list(words)
    rest.remove(command)
    if command == "interfaces":
        return "interfaces", ["check" if "--check" in rest else "write"]
    if command == "scaffold":
        return "scaffold", rest
    if command == "fill" and "--repo" in rest and "--filing" not in rest:
        rest.append("--filing")
    return "templates", ["templates", command, *rest]


def _scaffold(options: argparse.Namespace) -> int:
    """`se template scaffold` writes the files (scripts/template_door.py `scaffold`), each named as
    it wrote it; a refusal is exit code 2."""
    import template_door
    if not (options.path and options.says):
        print("templates.py scaffold: --path and --says are required", file=sys.stderr)
        return 2
    path = Path(options.path).resolve()
    root = Path(options.root).resolve() if options.root else next(
        (folder for folder in (path, *path.parents) if (folder / ".git").exists()), Path.cwd())
    try:
        relative = path.relative_to(root).as_posix()
    except ValueError:
        print(f"templates.py scaffold: {options.path} is outside the project {root}", file=sys.stderr)
        return 2
    try:
        written = template_door.scaffold(options.template, relative, options.says, into=root,
                                         name=options.name, root=root, tree=True)
    except template_door.TemplateDoorError as error:
        print(error, file=sys.stderr)
        return 2
    for file in written:
        print(f"wrote {file}")
    return 0


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
