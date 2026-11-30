#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""SE's workflows in a project, copied once as the project's own plain files (docs/running.md
"Workflows").

A workflow names a reusable workflow or action by a line the host reads literally, so a call of SE's
own (`uses: <owner>/<repository>/.github/...@<ref>`) would name SE's home in the project's tracked
files and tie the project to SE's version. Instead SE copies the files a project calls into the
project's own `.github/` once, and the project calls them as `uses: ./.github/...`. From then on the
project owns each copy and edits it like any other file: no SE command regenerates or checks it, and
a later change to SE's file reaches the project only as a change it takes (docs/method.md "The
workflows").

- `SHIPPED`: the files SE ships for a project or application to copy: plain workflows that do a job
  on the project's own events, and the action two of them call; none calls SE at run time.
- `generate`: one copy, pure: SE's file with no header; a reusable workflow keeps only its
  `workflow_call` trigger, and a file held whole (`WHOLE`) keeps everything else.
- `copy`: the files to copy, each with the action it calls (`CALLS`), so a project that takes the
  battery or the kern release gets the action `kern-at-pin` beside it.

`se_workflows.py write [--root <project>] <path>...` copies the named files from the SE that runs
into the project, each one it does not hold yet; a file it holds stays as it is, the project's own.
Exit code 0, 2 a refusal naming its remedy.
"""

from __future__ import annotations

import re
import sys
from pathlib import Path

import se_script

SE_ROOT = Path(__file__).resolve().parents[1]

# The files a project calls, each by `uses: ./<path>` (an action by its folder), and the files a
# project holds as SE has them (WHOLE).
SHIPPED = (
    ".github/workflows/branch-cleanup.yml",
    ".github/workflows/kern-battery.yml",
    ".github/workflows/kern-release.yml",
    ".github/workflows/release.yml",
    ".github/workflows/ref-maintenance.yml",
    ".github/workflows/ci-probe.yml",
    ".github/actions/kern-at-pin/action.yml",
    "RUNME.sh",
    "RUNME.ps1",
)
# The shipped files a project holds whole, its own triggers and all: the installer that reads the
# project's se.toml [runme], the ref maintenance its owner triggers by hand, and the CI probe's job the
# session's probe dispatches (scripts/ci_trust.py).
WHOLE = (".github/workflows/ref-maintenance.yml", ".github/workflows/ci-probe.yml", "RUNME.sh",
         "RUNME.ps1")

# The action each workflow calls by `uses: ./.github/actions/<name>`, so a project that takes the
# workflow takes the action beside it.
CALLS = {
    ".github/workflows/kern-battery.yml": ".github/actions/kern-at-pin/action.yml",
    ".github/workflows/kern-release.yml": ".github/actions/kern-at-pin/action.yml",
}


class WorkflowError(Exception):
    """A refusal that names its remedy."""


def only_workflow_call(text: str, path: str) -> str:
    """A reusable workflow's text with only its `workflow_call` trigger: a project calls it and
    never runs it on SE's own events."""
    lines = text.splitlines(keepends=True)
    start = next((i for i, line in enumerate(lines) if line.rstrip() == "on:"), None)
    if start is None:
        raise WorkflowError(f"{path}: no `on:` block; SE ships only reusable workflows")
    end = next((i for i in range(start + 1, len(lines))
                if lines[i].strip() and not lines[i][0].isspace()), len(lines))
    kept, keep = [], False
    for line in lines[start + 1:end]:
        if re.match(r"^  [^\s#]", line):
            keep = line.startswith("  workflow_call:")
        if keep and not re.match(r"^  #", line):
            kept.append(line)
    if not kept:
        raise WorkflowError(f"{path}: no workflow_call trigger; SE ships only reusable workflows")
    while not kept[-1].strip():
        kept.pop()
    return "".join(lines[:start + 1] + kept + ["\n"] + lines[end:])


def generate(text: str, path: str) -> str:
    """The project's plain copy of SE's file `path`, whose text is `text`."""
    if path not in SHIPPED:
        raise WorkflowError(f"{path}: SE ships no such file; it ships {', '.join(SHIPPED)}")
    body = text.replace("\r\n", "\n").replace("\r", "\n")
    if path in WHOLE or not path.startswith(".github/workflows/"):
        return body
    return only_workflow_call(body, path)


def with_calls(paths: list[str] | tuple[str, ...]) -> tuple[str, ...]:
    """`paths` and each action one of them calls (`CALLS`), in order, each once."""
    return tuple(dict.fromkeys([*paths, *(CALLS[path] for path in paths if path in CALLS)]))


def copy(root: Path, paths: list[str] | tuple[str, ...], se_root: Path = SE_ROOT) -> list[str]:
    """Copy each of `paths`, with the actions they call, from SE at `se_root` into the project at
    `root`, where the project holds no such file yet; one line per file, copied or left."""
    if not paths:
        raise WorkflowError(f"name the files to copy into {root}; SE ships {', '.join(SHIPPED)}")
    unknown = [path for path in paths if path not in SHIPPED]
    if unknown:
        raise WorkflowError(f"SE ships no {', '.join(unknown)}; it ships {', '.join(SHIPPED)}")
    report = []
    for path in with_calls(paths):
        target = root / path
        if target.exists():
            report.append(f"{path}: the project's own, left as it is")
            continue
        text = generate((se_root / path).read_text(encoding="utf-8"), path)
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(text.encode("utf-8"))
        if path.endswith(".sh"):
            target.chmod(target.stat().st_mode | 0o111)
        report.append(f"{path}: copied from SE, now the project's own")
    return report


def main(argv: list[str] | None = None) -> int:
    parser = se_script.parser(prog="se_workflows.py", description=__doc__.splitlines()[0])
    parser.add_argument("--root", type=Path, default=Path.cwd(), help="the project (default: here)")
    # Deprecated in SE 24, removed in the next major (api_surface.py: deprecate before removing).
    unread = "a copy is made once from the SE that runs, so it is read by nothing"
    parser.add_argument("--ref", help=f"Deprecated: the pin; {unread}")
    parser.add_argument("--repository", help=f"Deprecated: how CI reached SE; {unread}")
    parser.add_argument("--source", help=f"Deprecated: the SE checkout holding the pin; {unread}")
    commands = parser.add_subparsers(dest="command", required=True)
    writing = commands.add_parser("write", help="copy the named files into the project once, each "
                                  "it does not hold yet")
    writing.add_argument("paths", nargs="+", help=f"files to copy; of {', '.join(SHIPPED)}")
    commands.add_parser("check", help="Deprecated: a project's copies are its own, so nothing checks "
                        "them; exits 0 and says so")
    args = parser.parse_args(argv)
    if args.command == "check":
        print("se_workflows: check is deprecated and checks nothing: a project's copies are its own "
              "(docs/running.md \"Workflows\")")
        return 0
    try:
        lines = copy(args.root.resolve(), args.paths)
    except WorkflowError as error:
        print(f"se_workflows: {error}", file=sys.stderr)
        return 2
    print("\n".join(lines))
    return 0


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
