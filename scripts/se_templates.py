#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Deprecated: SE's template commands are the Go engine's, `se templates <command>`
(components/template's package doc), and this script forwards to it for one release before it
goes (docs/templating.md "Templates").

Each command runs its Go command with the same arguments, through the se binary scripts/go_door.py
chooses (`forward`): `draft` is `se templates draft --guidance`, `check` `se templates check
--filing`, `fill` `se templates fill --filing`; `list`, `gate`, `check-files` and `backstop` keep
their names. Every command and option says so in its help.
"""

from __future__ import annotations

import argparse
import sys

import go_door
import se_script

#: Each command's Go words, `se templates <words>`.
WORDS = {"list": ["list"], "draft": ["draft", "--guidance"], "check": ["check", "--filing"],
         "fill": ["fill", "--filing"], "gate": ["gate"], "check-files": ["check-files"],
         "backstop": ["backstop"]}


def make_parser() -> argparse.ArgumentParser:
    parser = se_script.parser(prog="se_templates.py", description=__doc__.split("\n\n")[0])
    shared = argparse.ArgumentParser(add_help=False)
    shared.add_argument("--action", help="Deprecated: use `se templates <command>` check --action")
    shared.add_argument("--backstop", help="Deprecated: use `se templates <command>` backstop --backstop")
    shared.add_argument("--base", help="Deprecated: use `se templates <command>` check --base")
    shared.add_argument("--body", help="Deprecated: use `se templates <command>` --body")
    shared.add_argument("--body-file", help="Deprecated: use `se templates <command>` --body-file")
    shared.add_argument("--changed", help="Deprecated: use `se templates <command>` check-files --changed")
    shared.add_argument("--event", help="Deprecated: use `se templates <command>` backstop --event")
    shared.add_argument("--event-name", help="Deprecated: use `se templates <command>` backstop --event-name")
    shared.add_argument("--fields", help="Deprecated: use `se templates <command>` --fields")
    shared.add_argument("--fields-json", help="Deprecated: use `se templates <command>` --fields-json")
    shared.add_argument("--gate", help="Deprecated: use `se templates <command>` gate --gate")
    shared.add_argument("--input", help="Deprecated: use `se templates <command>` fill --input")
    shared.add_argument("--input-text", help="Deprecated: use `se templates <command>` fill --input-text")
    shared.add_argument("--label", action="append", help="Deprecated: use `se templates <command>` fill --filing --label")
    shared.add_argument("--labels", help="Deprecated: use `se templates <command>` check --labels")
    shared.add_argument("--markdown", action="store_true", help="Deprecated: use `se templates <command>` draft --guidance --markdown")
    shared.add_argument("--number", help="Deprecated: use `se templates <command>` fill --filing --number")
    shared.add_argument("--page", help="Deprecated: use `se templates <command>` --page")
    shared.add_argument("--prompt", help="Deprecated: use `se templates <command>` fill --prompt")
    shared.add_argument("--render", action="store_true", help="Deprecated: use `se templates <command>` check --render")
    shared.add_argument("--repo", help="Deprecated: use `se templates <command>` --repo")
    shared.add_argument("--root", help="Deprecated: use `se templates <command>` --root")
    shared.add_argument("--runtime", help="Deprecated: use `se templates <command>` gate --runtime")
    shared.add_argument("--session", help="Deprecated: use `se templates <command>` --session")
    shared.add_argument("--templates", help="Deprecated: use `se templates <command>` --templates")
    shared.add_argument("--title", help="Deprecated: use `se templates <command>` --title")
    shared.add_argument("--tree", action="store_true", help="Deprecated: use `se templates <command>` --tree")
    shared.add_argument("--worktree", help="Deprecated: use `se templates <command>` --worktree")
    commands = parser.add_subparsers(dest="command", required=True)
    commands.add_parser("list", parents=[shared], help="Deprecated: use se templates list")
    commands.add_parser("draft", parents=[shared], help="Deprecated: use se templates draft --guidance")
    commands.add_parser("check", parents=[shared], help="Deprecated: use se templates check --filing")
    commands.add_parser("fill", parents=[shared], help="Deprecated: use se templates fill --filing")
    commands.add_parser("gate", parents=[shared], help="Deprecated: use se templates gate")
    commands.add_parser("check-files", parents=[shared], help="Deprecated: use se templates check-files")
    commands.add_parser("backstop", parents=[shared], help="Deprecated: use se templates backstop")
    return parser


def forwarded(command: str, words: list[str]) -> list[str]:
    """The Go engine's words for the deprecated `command` with `words`, which keep their order but
    for the command."""
    rest = list(words)
    rest.remove(command)
    return ["templates", *WORDS[command], *rest]


def main(argv: list[str] | None = None) -> int:
    words = list(sys.argv[1:] if argv is None else argv)
    options, _ = make_parser().parse_known_args(words)
    go = forwarded(options.command, words)
    print(f"se_templates.py: deprecated; it runs se {' '.join(go)}", file=sys.stderr)
    return go_door.forward(go)


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
