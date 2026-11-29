#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Deprecated: a story deck is checked by the `se` binary's `se render story-check` (components/render/story).

The manifest goes on to that verb (scripts/go_door.py `deprecated`); the next major release removes
this forward (docs/upgrading.md "SE 24").
"""

from __future__ import annotations

import sys
from pathlib import Path

import se_script

_load = se_script.loader(__file__)


def main(argv: list[str] | None = None) -> int:
    argv = sys.argv[1:] if argv is None else argv
    parser = se_script.parser(prog="story_check.py", description=__doc__.splitlines()[0])
    parser.add_argument("manifest", type=Path, metavar="MANIFEST", help="Deprecated: se render story-check MANIFEST")
    parser.parse_args(argv)
    return _load("go_door").deprecated("story_check.py", ["story-check"], argv)


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
