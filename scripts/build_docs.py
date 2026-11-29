#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Deprecated: SE's documentation is built by the `se` binary's `se render docs` (components/render/docs).

It hands its options to `se render docs` with `--se` this SE's root, says so in one line on stderr
and answers with the verb's output and exit code (scripts/go_door.py `deprecated`); docs/documentation.md
"Documentation" owns what the build makes. The script goes in the next major release (docs/upgrading.md
"SE 24").
"""

from __future__ import annotations

import sys
from pathlib import Path

import se_script

_load = se_script.loader(__file__)


def main(argv: list[str] | None = None) -> int:
    argv = sys.argv[1:] if argv is None else argv
    parser = se_script.parser(prog="build_docs.py", description=__doc__.splitlines()[0])
    parser.add_argument("--source", type=Path, help="Deprecated: se render docs --source, the manifest note")
    parser.add_argument("--destination", type=Path, help="Deprecated: se render docs --destination, the HTML file")
    parser.add_argument("--document", type=Path, help="Deprecated: se render docs --document, the obs Document")
    parser.add_argument("--install-html", action="store_true",
                        help="Deprecated: se render docs --install-html, obs's adapter component obs-html installed")
    parser.parse_args(argv)
    return _load("go_door").deprecated("build_docs.py", ["docs"], argv)


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
