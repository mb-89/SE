#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Deprecated: the Timeline is built by the `se` binary's `se render timeline` (components/render/timeline).

It hands its options to the verb with `--se` this SE's root, says so in one line on stderr and answers
with the verb's output and exit code (scripts/go_door.py `deprecated`); docs/documentation.md
"Documentation" says where the page is published. The script goes in the next major release
(docs/upgrading.md "SE 25").
"""

from __future__ import annotations

import sys
from pathlib import Path

import se_script

_load = se_script.loader(__file__)


def main(argv: list[str] | None = None) -> int:
    argv = sys.argv[1:] if argv is None else argv
    parser = se_script.parser(prog="timeline.py", description=__doc__.splitlines()[0])
    parser.add_argument("--destination", type=Path, required=True, help="Deprecated: se render timeline --destination")
    parser.add_argument("--snapshot", type=Path, help="Deprecated: se render timeline --snapshot")
    parser.add_argument("--save-snapshot", type=Path, help="Deprecated: se render timeline --save-snapshot")
    parser.add_argument("--config", type=Path, help="Deprecated: se render timeline --config")
    parser.parse_args(argv)
    return _load("go_door").deprecated("timeline.py", ["timeline"], argv)


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
