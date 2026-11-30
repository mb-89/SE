#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Deprecated: CI's issue rule and its release-kind gate are the `se` binary's, `se delivery
pr-issues` (components/delivery, the work model's "Integration branch" and "Release kind").

It hands its options to `se delivery pr-issues` through SE's door to its Go components
(scripts/go_door.py `forward`), says so in one line on stderr and answers with the command's output
and exit code. It holds no rule of its own and goes in the next major release.
"""

from __future__ import annotations

from pathlib import Path

import se_script

_load = se_script.loader(__file__)


def build_parser():
    parser = se_script.parser(prog="pr_issues.py", description=__doc__.splitlines()[0])
    parser.add_argument("--repo", help="Deprecated: se delivery pr-issues --repo")
    parser.add_argument("--work-issue", metavar="FILE", help="Deprecated: se delivery pr-issues --work-issue")
    parser.add_argument("--repository", metavar="OWNER/REPO", help="Deprecated: se delivery pr-issues --repository")
    parser.add_argument("--release-kind", action="store_true", help="Deprecated: se delivery pr-issues --release-kind")
    return parser


def main(argv: list[str] | None = None) -> int:
    args = build_parser().parse_args(argv)
    # The paths made absolute, as a binary built with `go run` runs in SE's components/.
    forwarded = ["--repo", str(Path(args.repo or ".").resolve())]
    forwarded += ["--work-issue", str(Path(args.work_issue).resolve())] if args.work_issue is not None else []
    forwarded += ["--repository", args.repository] if args.repository is not None else []
    forwarded += ["--release-kind"] if args.release_kind else []
    return _load("go_door").forward("pr_issues.py", ["delivery", "pr-issues", *forwarded])


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
