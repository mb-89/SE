#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Deprecated: a built page is looked at by the `se` binary's `se render look` (components/render/look),
which drives Chromium through chromedp; this forward goes in the next major release (docs/upgrading.md
"SE 24") and hands PAGE and its options on through scripts/go_door.py `deprecated`.
"""

from __future__ import annotations

import sys
from pathlib import Path

import se_script

_load = se_script.loader(__file__)


def main(argv: list[str] | None = None) -> int:
    argv = sys.argv[1:] if argv is None else argv
    parser = se_script.parser(prog="deck_look.py", description=__doc__.split("\n\n")[0])
    commands = parser.add_subparsers(dest="command", required=True)
    looked = commands.add_parser("look", help="Deprecated: se render look, a built page as its reader sees it")
    looked.add_argument("page", type=Path)
    looked.add_argument("--capabilities", help="Deprecated: se render look --capabilities")
    looked.add_argument("--shots", type=Path, help="Deprecated: se render look --shots")
    parser.parse_args(argv)
    return _load("go_door").deprecated("deck_look.py", ["look"], argv[1:])


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
