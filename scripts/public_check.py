#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Deprecated: the public check is the `se` binary's, `se public-check` (components/public-check,
guidance/project/public-safety.md).

It hands its options to `se public-check`, the same options with `--se` this SE's root, through the
public check's door (scripts/public_check_door.py), says so in one line on stderr and answers with
the check's output and exit code. It holds no check of its own and goes in the next major release.
"""

from __future__ import annotations

import sys
from pathlib import Path

import se_script

_load = se_script.loader(__file__)
#: Each option as `se public-check` takes it: valued, then on or off.
VALUED = ("rev", "message_file", "built", "range", "history", "push", "remote", "branch", "default_branch")
FLAGS = ("staged", "no_history", "own_line", "digests")


def build_parser():
    parser = se_script.parser(prog="public_check.py", description=__doc__.splitlines()[0])
    parser.add_argument("--repo", default=".", help="Deprecated: se public-check --repo")
    parser.add_argument("--rev", help="Deprecated: se public-check --rev")
    parser.add_argument("--message-file", help="Deprecated: se public-check --message-file")
    parser.add_argument("--built", help="Deprecated: se public-check --built")
    parser.add_argument("--range", help="Deprecated: se public-check --range")
    parser.add_argument("--history", help="Deprecated: se public-check --history")
    parser.add_argument("--push", help="Deprecated: se public-check --push")
    parser.add_argument("--remote", help="Deprecated: se public-check --remote")
    parser.add_argument("--branch", help="Deprecated: se public-check --branch")
    parser.add_argument("--default-branch", help="Deprecated: se public-check --default-branch")
    parser.add_argument("--staged", action="store_true", help="Deprecated: se public-check --staged")
    parser.add_argument("--no-history", action="store_true", help="Deprecated: se public-check --no-history")
    parser.add_argument("--own-line", action="store_true", help="Deprecated: se public-check --own-line")
    parser.add_argument("--digests", action="store_true", help="Deprecated: se public-check --digests")
    return parser


def main(argv: list[str] | None = None) -> int:
    args = vars(build_parser().parse_args(argv))
    forwarded = [word for name in VALUED if args[name] is not None
                 for word in (f"--{name.replace('_', '-')}", args[name])]
    forwarded += [f"--{name.replace('_', '-')}" for name in FLAGS if args[name]]
    print(f"public_check.py is deprecated and goes in the next major release; run: se public-check --repo "
          f"{args['repo']} {' '.join(forwarded)}", file=sys.stderr)
    code, output = _load("public_check_door").check(Path(args["repo"]), forwarded)
    sys.stdout.write(output)
    return code


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
