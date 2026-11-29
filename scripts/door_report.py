#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Deprecated: the door check is `se doors` (components/checks/doors.go). This forward stands for
SE 24 and goes with the next major (docs/upgrading.md "SE 24"): it runs `se doors` through
scripts/go_door.py and keeps no check of its own.
"""

from __future__ import annotations

from pathlib import Path

import go_door
import se_script


def main(argv: list[str] | None = None) -> int:
    parser = se_script.parser(prog="door_report.py", description="Deprecated: runs `se doors`.")
    parser.add_argument("--root", type=Path, default=Path.cwd(), help="Deprecated: `se doors --root`")
    parser.add_argument("--doors", type=Path, help="Deprecated: `se doors --doors`")
    parser.add_argument("--list", action="store_true", help="Deprecated: `se doors --list`")
    args = parser.parse_args(argv)
    words = ["doors", "--root", str(args.root)]
    words += ["--doors", str(args.doors)] if args.doors else []
    words += ["--list"] if args.list else []
    return go_door.main(words)


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
