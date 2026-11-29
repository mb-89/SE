#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Deprecated: the hygiene of a checkout is `se hygiene` (components/checks). This forward stands
for SE 24 and goes with the next major (docs/upgrading.md "SE 24"): it runs
`se hygiene --repo <repo>` through scripts/go_door.py and keeps no check of its own.
"""

from __future__ import annotations

from pathlib import Path

import go_door
import se_script


def main(argv: list[str] | None = None) -> int:
    parser = se_script.parser(prog="hygiene.py", description="Deprecated: runs `se hygiene`.")
    parser.add_argument("--repo", type=Path, default=Path.cwd(),
                        help="Deprecated: the checkout `se hygiene --repo` checks (default: here)")
    args = parser.parse_args(argv)
    return go_door.main(["hygiene", "--repo", str(args.repo)])


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
