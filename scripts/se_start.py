#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Deprecated: SE's start is the `se` binary's (docs/start.md "Start and refresh").

Each command hands its options to the se binary's verb of the same job, says so in one line on
stderr and answers with the verb's output and exit code: `check` is `se start-check`, `refresh`,
`boot` and `update` are `se refresh`, `se boot` and `se update`, each with `--se` this SE's root.
The commands go in the next major release (docs/upgrading.md "SE 23").
"""

from __future__ import annotations

import argparse
import sys
from pathlib import Path

import se_script

SE_ROOT = Path(__file__).resolve().parents[1]
_load = se_script.loader(__file__)
process_door = _load("process_door")
go_door = _load("go_door")
VERBS = {"check": "start-check", "refresh": "refresh", "boot": "boot", "update": "update"}


def verb_argv(args: argparse.Namespace, binary: str) -> list[str]:
    """The command's options as the se binary's verb takes them."""
    argv = [binary, VERBS[args.command], "--se", str(SE_ROOT)]
    for flag, value in (("--root", args.root), ("--local", args.local), ("--cache", args.cache)):
        if value:
            argv += [flag, str(value)]
    if getattr(args, "upgrade", False):
        argv.append("--upgrade")
    return argv


def build_parser() -> argparse.ArgumentParser:
    parser = se_script.parser(prog="se_start.py", description=__doc__.splitlines()[0])
    parser.add_argument("--root", type=Path, help="Deprecated: the se binary's --root; the project")
    parser.add_argument("--local", type=Path, help="Deprecated: the se binary's --local; machine-local configuration")
    parser.add_argument("--cache", type=Path, help="Deprecated: the se binary's --cache; the update check's cache")
    commands = parser.add_subparsers(dest="command", required=True)
    commands.add_parser("check", help="Deprecated: se start-check, the update check")
    commands.add_parser("refresh", help="Deprecated: se refresh, every due module and SE moved within its range")
    boot = commands.add_parser("boot", help="Deprecated: se boot, the checkout current and every pin listed")
    boot.add_argument("--upgrade", action="store_true", help="Deprecated: se boot --upgrade")
    commands.add_parser("update", help="Deprecated: se update, the update the start report names (/se:update)")
    return parser


def main(argv: list[str] | None = None) -> int:
    args = build_parser().parse_args(argv)
    command = verb_argv(args, go_door.binary(SE_ROOT))
    print(f"se_start.py {args.command} is deprecated and goes in the next major release; run: "
          f"se {' '.join(command[1:])}", file=sys.stderr)
    result = process_door.run(command, capture_output=True, text=True)
    sys.stdout.write(result.stdout)
    sys.stderr.write(result.stderr)
    return result.returncode


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
