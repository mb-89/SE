#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Deprecated: the overhaul's commands are the se binary's and retro.py's (docs/upgrading.md "SE 24.1").

Each command says so in one line on stderr and answers as the command that took its job over, with
the same options: `facts`, `check` and `coverage` are the Go component's `se overhaul facts`,
`check` and `coverage` (components/overhaul), asked through scripts/go_door.py with `--se` this SE's
root; `new`, `read`, `deck` and `file` are `retro.py overhaul-new`, `overhaul-read`,
`overhaul-deck` and `overhaul-file`, the review's stages the retro shares. It goes in the next major
release.
"""

from __future__ import annotations

import argparse
import sys
from pathlib import Path

import se_script

SE_ROOT = Path(__file__).resolve().parents[1]
_load = se_script.loader(__file__)
#: The commands the Go component took over; the others are retro.py's `overhaul-<command>`.
GO_COMMANDS = ("facts", "check", "coverage")


def build_parser() -> argparse.ArgumentParser:
    parser = se_script.parser(prog="overhaul.py", description=__doc__.splitlines()[0])
    commands = parser.add_subparsers(dest="command", required=True)

    def github(command: argparse.ArgumentParser) -> None:
        command.add_argument("--worktree", help="Deprecated: retro.py's --worktree")
        command.add_argument("--repo", help="Deprecated: retro.py's --repo")

    github(commands.add_parser("new", help="Deprecated: retro.py overhaul-new, which files the overhaul issue"))
    read = commands.add_parser("read", help="Deprecated: retro.py overhaul-read, which writes an overhaul's draft")
    read.add_argument("overhaul")
    read.add_argument("--out", help="Deprecated: retro.py overhaul-read --out")
    read.add_argument("--json", action="store_true", help="Deprecated: retro.py overhaul-read --json")
    read.add_argument("--answers", help="Deprecated: retro.py overhaul-read --answers")
    github(read)
    deck = commands.add_parser("deck", help="Deprecated: retro.py overhaul-deck, which builds the overhaul's deck")
    deck.add_argument("overhaul")
    deck.add_argument("--draft", required=True, help="Deprecated: retro.py overhaul-deck --draft")
    _load("deck").report_arguments(deck)
    filed = commands.add_parser("file", help="Deprecated: retro.py overhaul-file, which posts the overhaul's report")
    filed.add_argument("overhaul")
    filed.add_argument("--draft", required=True, help="Deprecated: retro.py overhaul-file --draft")
    github(filed)
    facts = commands.add_parser("facts", help="Deprecated: se overhaul facts, the pruning facts of a checkout")
    facts.add_argument("--repo", help="Deprecated: se overhaul facts --repo")
    facts.add_argument("--json", action="store_true", help="Deprecated: se overhaul facts --json")
    check = commands.add_parser("check", help="Deprecated: se overhaul check, the code check")
    check.add_argument("--repo", help="Deprecated: se overhaul check --repo")
    coverage = commands.add_parser("coverage", help="Deprecated: se overhaul coverage, the suite's coverage per test")
    coverage.add_argument("--repo", help="Deprecated: se overhaul coverage --repo")
    coverage.add_argument("--source", help="Deprecated: se overhaul coverage --source")
    return parser


def main(argv: list[str] | None = None) -> int:
    arguments = list(sys.argv[1:] if argv is None else argv)
    args = build_parser().parse_args(arguments)
    rest = arguments[arguments.index(args.command) + 1:]
    if args.command in GO_COMMANDS:
        words = ["overhaul", args.command, *rest, "--se", str(SE_ROOT)]
        print(f"overhaul.py {args.command} is deprecated and goes in the next major release; run: se "
              f"{' '.join(words)}", file=sys.stderr)
        done = _load("go_door").completed(words)
        sys.stdout.write(done.stdout)
        sys.stderr.write(done.stderr)
        return done.returncode
    print(f"overhaul.py {args.command} is deprecated and goes in the next major release; run: retro.py "
          f"overhaul-{args.command}", file=sys.stderr)
    return _load("retro").main([f"overhaul-{args.command}", *rest])


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
