#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Deprecated: the history rewrite is the `se` binary's, `se public-check rewrite --repo <clone>`
(components/public-check rewrite.go, guidance/project/public-safety.md).

It hands its options to `se public-check rewrite`, says so in one line on stderr and answers with
the rewrite's output and exit code. It holds no rewrite of its own and goes in the next major
release.
"""

from __future__ import annotations

import sys
from pathlib import Path

import se_script

_load = se_script.loader(__file__)


def main(argv: list[str] | None = None) -> int:
    parser = se_script.parser(prog="rewrite_history.py", description=__doc__.splitlines()[0])
    parser.add_argument("--repo", type=Path, required=True, help="Deprecated: se public-check rewrite --repo")
    parser.add_argument("--identity", help="Deprecated: se public-check rewrite --identity")
    args = parser.parse_args(argv)
    command = [_load("go_door").binary(), "public-check", "rewrite", "--repo", str(args.repo.resolve()),
               *(["--identity", args.identity] if args.identity else [])]
    print(f"rewrite_history.py is deprecated and goes in the next major release; run: se {' '.join(command[1:])}",
          file=sys.stderr)
    done = _load("process_door").run(command, capture_output=True, text=True, encoding="utf-8", errors="replace")
    sys.stdout.write(done.stdout)
    sys.stderr.write(done.stderr)
    return done.returncode


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
