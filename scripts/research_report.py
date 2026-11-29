#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Deprecated: a researcher's report is built by the `se` binary's `se render research-report build`
(components/render/report). Until the next major release removes it (docs/upgrading.md "SE 25"), `build`
forwards its fields file, destination and host to that verb (scripts/go_door.py `deprecated`).
"""

from __future__ import annotations

import sys
from pathlib import Path

import se_script

_load = se_script.loader(__file__)


def main(argv: list[str] | None = None) -> int:
    argv = sys.argv[1:] if argv is None else argv
    parser = se_script.parser(prog="research_report.py", description=__doc__.split("\n\n")[0])
    commands = parser.add_subparsers(dest="command", required=True)
    building = commands.add_parser("build", help="Deprecated: se render research-report build")
    building.add_argument("--fields", type=Path, required=True, help="Deprecated: se render research-report build --fields")
    building.add_argument("--destination", type=Path, required=True,
                          help="Deprecated: se render research-report build --destination")
    building.add_argument("--host", help="Deprecated: se render research-report build --host")
    parser.parse_args(argv)
    return _load("go_door").deprecated("research_report.py", ["research-report", "build"], argv[1:])


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
