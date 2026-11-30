#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Deprecated: a deck of decisions is the `se` binary's `se render deck` (components/render/deck).

Each command hands its arguments to `se render deck build` or `se render deck answers` with `--se`
this SE's root, says so in one line on stderr and answers with the verb's output and exit code
(scripts/go_door.py `deprecated`). The script goes in the next major release (docs/upgrading.md
"SE 25").
"""

from __future__ import annotations

import sys
from pathlib import Path

import se_script

_load = se_script.loader(__file__)
#: The pugh block template's checker, `deck:pugh_problems` (templates/pugh.md), which the Python
#: template engine resolves here while it stands; the check is the engine's own (templates.py).
pugh_problems = _load("templates").pugh_problems


def make_parser():
    parser = se_script.parser(prog="deck.py", description=__doc__.splitlines()[0])
    commands = parser.add_subparsers(dest="command", required=True)
    built = commands.add_parser("build", help="Deprecated: se render deck build, a folder of decision notes as one deck")
    built.add_argument("folder", type=Path)
    built.add_argument("--destination", type=Path, required=True, help="Deprecated: se render deck build --destination")
    built.add_argument("--host", help="Deprecated: se render deck build --host")
    built.add_argument("--state", help="Deprecated: se render deck build --state")
    built.add_argument("--answers", type=Path, metavar="ANSWERS", help="Deprecated: se render deck build --answers")
    read = commands.add_parser("answers", help="Deprecated: se render deck answers, what the answers ask the agent to act on")
    read.add_argument("answers", type=Path)
    read.add_argument("--record", type=Path, metavar="FOLDER", help="Deprecated: se render deck answers --record")
    read.add_argument("--destination", type=Path, help="Deprecated: se render deck answers --destination")
    read.add_argument("--state", help="Deprecated: se render deck answers --state")
    return parser


def main(argv: list[str] | None = None) -> int:
    argv = sys.argv[1:] if argv is None else argv
    arguments = make_parser().parse_args(argv)
    return _load("go_door").deprecated("deck.py", ["deck", arguments.command], argv[1:])


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
