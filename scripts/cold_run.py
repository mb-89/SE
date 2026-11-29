#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Deprecated: the cold run's reader left SE's tree, as nothing called it (its fate `ad hoc`,
docs/scripts-become-components.md); docs/copilot-cold-run.toml is read by hand. This stub stands
for SE 24 and goes with the next major (docs/upgrading.md "SE 24").
"""

from __future__ import annotations

import sys

import se_script


def main(argv: list[str] | None = None) -> int:
    parser = se_script.parser(prog="cold_run.py", description="Deprecated: the reader left SE.")
    commands = parser.add_subparsers(dest="command", required=True)
    report = commands.add_parser("report", help="Deprecated: read the record by hand")
    report.add_argument("record", nargs="?", help="Deprecated: the filled record")
    parser.parse_args(argv)
    print("cold_run.py: deprecated: the reader left SE's tree; read docs/copilot-cold-run.toml by "
          "hand", file=sys.stderr)
    return 2


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
