#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Deprecated: SE's start is the `se` binary's (docs/start.md "Start and refresh").

Each command hands its options to the se binary's verb of the same job, says so in one line on
stderr and answers with the verb's output and exit code: `check` is `se start-check`, `refresh`,
`boot` and `update` are `se refresh`, `se boot` and `se update`, and `status` is `se start-status`,
each with `--se` this SE's root. The binary is this release's own (scripts/go_door.py
`start_binary`), never whichever `se` the machine has installed.

`status` stays while a released SE trial-starts a new release through it: SE 20 to 23 run that
release's `se_start.py --cache <file> [--root <project>] status --offline` and take it only on exit
code 0 with `SE <version> started` (docs/upgrading.md "SE 24"). The other commands go in the next
major release.
"""

from __future__ import annotations

import argparse
import sys
from pathlib import Path

import se_script

SE_ROOT = Path(__file__).resolve().parents[1]
_load = se_script.loader(__file__)
process_door = _load("process_door")
VERBS = {"check": "start-check", "refresh": "refresh", "boot": "boot", "update": "update", "status": "start-status"}
# status's options as the se binary's start-status takes them: valued, then on or off.
STATUS_VALUES = (("--kern-bin", "kern_bin"), ("--kern-failed", "kern_failed"), ("--kern-off", "kern_off"))
STATUS_FLAGS = (("--greeting", "greeting"), ("--hook", "hook"), ("--offline", "offline"))


def verb_argv(args: argparse.Namespace, binary: str) -> list[str]:
    """The command's options as the se binary's verb takes them."""
    argv = [binary, VERBS[args.command], "--se", str(SE_ROOT)]
    for flag, value in (("--root", args.root), ("--local", args.local), ("--cache", args.cache)):
        if value:
            argv += [flag, str(value)]
    if getattr(args, "upgrade", False):
        argv.append("--upgrade")
    if args.command == "status":
        for flag, name in STATUS_VALUES:
            if getattr(args, name):
                argv += [flag, getattr(args, name)]
        argv += [flag for flag, name in STATUS_FLAGS if getattr(args, name)]
        if args.host != "claude":
            argv += ["--host", args.host]
        for note in args.note:
            argv += ["--note", note]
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
    status = commands.add_parser("status", help="Deprecated: se start-status, the greeting; kept while released "
                                 "SEs trial-start a new release through it")
    status.add_argument("--greeting", action="store_true", help="Deprecated: se start-status --greeting")
    status.add_argument("--hook", action="store_true", help="Deprecated: se start-status --hook")
    status.add_argument("--offline", action="store_true", help="Deprecated: se start-status --offline")
    status.add_argument("--host", choices=("claude", "copilot"), default="claude",
                        help="Deprecated: se start-status --host")
    status.add_argument("--note", action="append", default=[], help="Deprecated: se start-status --note")
    status.add_argument("--kern-bin", help="Deprecated: se start-status --kern-bin")
    status.add_argument("--kern-failed", help="Deprecated: se start-status --kern-failed")
    status.add_argument("--kern-off", help="Deprecated: se start-status --kern-off")
    return parser


def main(argv: list[str] | None = None) -> int:
    args = build_parser().parse_args(argv)
    command = verb_argv(args, _load("go_door").start_binary(SE_ROOT))
    goes = ("stays only while released SEs trial-start through it" if args.command == "status"
            else "goes in the next major release")
    print(f"se_start.py {args.command} is deprecated and {goes}; run: se {' '.join(command[1:])}", file=sys.stderr)
    result = process_door.run(command, capture_output=True, text=True)
    sys.stdout.write(result.stdout)
    sys.stderr.write(result.stderr)
    return result.returncode


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
