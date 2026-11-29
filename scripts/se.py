#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""The `se` command: `uv run --no-project python <se>/scripts/se.py <command>`. Each command's module owns what it
does; this file only names them (docs/applications.md "New application")."""

from __future__ import annotations

import argparse
import sys
from pathlib import Path
import se_script


_sibling = se_script.loader(__file__)
#: SE's checkout, whose code template the deprecated component add renders.
SE_ROOT = Path(__file__).resolve().parents[1]


#: se.py's commands as one kern component (docs/start.md "Commands as components"); each command's usage
#: and help come from make_parser.
COMPONENTS = (_sibling("se_components").Group(
    "scaffold", "Scaffold",
    "What SE scaffolds: a new application on kern, a new repository on GitHub, and an ad hoc component in a "
    "checkout (deprecated here: the se binary's se component add).",
    ("new app", "new repo", "component add")),)
#: The commands that go through kern where it runs (se_components.routed): none, as both write.
INTERACTIVE_COMMANDS: frozenset[str] = frozenset()


def make_parser() -> argparse.ArgumentParser:
    top = se_script.parser(prog="se.py", description="SE's commands.")
    commands = top.add_subparsers(dest="command", required=True)
    new = commands.add_parser("new", help="create something new").add_subparsers(dest="what", required=True)
    app = new.add_parser("app", help="create an application on kern from kern's template at SE's kern pin")
    app.add_argument("name", help="the application's name: lower-case letters, digits and dashes")
    app.add_argument("--path", required=True, type=Path, help="the new or empty folder it is created in")
    repo = new.add_parser("repo", help="fill an existing, empty GitHub repository from the software template and apply its settings")
    repo.add_argument("repository", help="the repository: <owner>/<name>")
    repo.add_argument("--kind", required=True, choices=list(_sibling("se_new").KINDS),
                      help="what it holds, which names the template beside software")
    repo.add_argument("--says", default="", help="the one line its README opens with (default: its kind's)")
    component = commands.add_parser("component", help="Deprecated: the se binary's se component add").add_subparsers(
        dest="what", required=True)
    add = component.add_parser("add", help="Deprecated: forwards to the se binary's se component add, and goes with "
                                           "the next major release (docs/upgrading.md \"SE 24\")")
    add.add_argument("name", help="the component's name: lower-case letters, digits and dashes")
    add.add_argument("--root", type=Path, help="Deprecated: the checkout it is added to (default: the one holding "
                                               "the working directory)")
    return top


def main(argv: list[str] | None = None) -> int:
    args = make_parser().parse_args(argv)
    words = [args.command, args.what]
    routed = se_script.route(__file__, words, argv, INTERACTIVE_COMMANDS)
    if routed is not None:
        return routed
    if args.command == "component":
        words = ["component", "add", args.name, "--se", str(SE_ROOT)]
        if args.root is not None:
            words += ["--root", str(args.root.resolve())]
        go_door = _sibling("go_door")
        try:
            said = go_door.call(words)[1]
        except go_door.GoDoorError as error:  # the verb's own reason, `se component add: ...`
            print(error, file=sys.stderr)
            return 1
        print(said, end="")
        return 0
    se_new = _sibling("se_new")
    if args.what == "repo":
        try:
            lines, code = se_new.repo(args.repository, args.kind, args.says)
        except (se_new.NewError, se_new.DoorRefused) as error:
            print(f"se new repo: {error}", file=sys.stderr)
            return 1
        print("\n".join(lines))
        return code
    try:
        lines = se_new.create(args.name, args.path.resolve())
    except (se_new.NewError, _sibling("se_modules").ModuleError) as error:
        print(f"se new app: {error}", file=sys.stderr)
        return 1
    print("\n".join(lines))
    return 0


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
