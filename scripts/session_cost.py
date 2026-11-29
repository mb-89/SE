#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Deprecated: the session-cost report left SE's tree, as nothing called it (its fate `ad hoc`,
docs/scripts-become-components.md). This stub stands for SE 24 and goes with the next major
(docs/upgrading.md "SE 24"); it reports nothing and names where the report went.
"""

from __future__ import annotations

import sys

import se_script


def main(argv: list[str] | None = None) -> int:
    parser = se_script.parser(prog="session_cost.py", description="Deprecated: the report left SE.")
    parser.add_argument("paths", nargs="*", help="Deprecated: transcript files or directories")
    parser.add_argument("--json", action="store_true", help="Deprecated: the report left SE")
    parser.add_argument("--prices", help="Deprecated: the report left SE")
    parser.parse_args(argv)
    print("session_cost.py: deprecated: the report left SE's tree; keep an ad hoc copy from "
          "SE 23 (git show v23.0.2:scripts/session_cost.py)", file=sys.stderr)
    return 2


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
