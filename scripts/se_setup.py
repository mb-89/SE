#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""The hook setup of a repository, all of what scripts/setup.sh and setup.ps1 hand it.

`se_setup.py [<repository>] [--copilot]` installs se's git hooks (the public-safety check,
guidance/project/public-safety.md) into a repository: se itself by default, or the repository given, such as a project
that uses se as a module. In order:

- it names the checkout's own hooks that stop running once core.hooksPath names se's, by the se
  binary SE's checkout pins (`se stopped-hooks`, components/start), which `bootstrap.sh --binary`
  places in ~/.se/bin where it is missing;
- it sets core.hooksPath to se's `.githooks` (relative in se's own checkout) and the merge driver of
  generated files, merge.se-generated (scripts/generated.py "The merge");
- it ignores the public check's local list, `.public-check.local`, in the checkout's `info/exclude`
  where neither the repository's .gitignore nor that file names it yet, after a newline where the
  file lacks its last: all of it is the checkout's local configuration, never a file the project
  commits (docs/method.md "What CI still checks");
- it sets the repository's commit identity as `work_tickets.py sync` does, so its first commit
  already carries it;
- in se's own checkout it installs obs's adapter component obs-html where it is missing
  (`se render docs --install-html`, scripts/go_door.py), which the docs and decks build with;
- with `--copilot` (opt-in) it then installs SE for GitHub Copilot there (`copilot.py install`,
  docs/copilot.md "Another repository").

Its git goes through se's git door (scripts/git_door.py), the bootstrap's bash through the shell door
and the se binary through the process door, so its tests run it in-process. Exit code 0 done, 1 a
step failed, naming it.
"""

from __future__ import annotations

import argparse
import os
import subprocess
import sys
from pathlib import Path

import git_door
import process_door
import se_script
import shell_door

SE_ROOT = Path(__file__).resolve().parents[1]
LOCAL_LIST = ".public-check.local"


class SetupError(Exception):
    """A step that failed, with what it says."""


def toplevel(folder: Path) -> Path:
    found = git_door.run("rev-parse", "--show-toplevel", root=folder)
    if found.returncode != 0:
        raise SetupError(f"{folder} is no git repository: {found.stderr.strip()}")
    return Path(found.stdout.strip())


def config(repo: Path, key: str, value: str) -> None:
    done = git_door.run("config", key, value, root=repo)
    if done.returncode != 0:
        raise SetupError(f"git config {key} in {repo} failed: {done.stderr.strip()}")


def se_binary(se_root: Path) -> Path:
    """The se binary SE's checkout pins, in ~/.se/bin, placed by `bootstrap.sh --binary` where it is
    missing."""
    import se_modules
    binary = se_modules.app_binary(se_modules.app_root(se_root, se_root))
    placed = Path.home() / ".se" / "bin" / f"{binary.name}-{binary.version}{'.exe' if os.name == 'nt' else ''}"
    if not placed.is_file():
        done = shell_door.run(["bash", str(se_root / "scripts" / "bootstrap.sh"), "--binary"],
                              stdout=subprocess.PIPE, text=True, check=False)
        sys.stderr.write(done.stdout or "")
        if done.returncode != 0:
            raise SetupError(f"bootstrap.sh --binary exited {done.returncode}")
    return placed


def name_stopped_hooks(se_root: Path, repo: Path, hooks: str) -> None:
    """Print the checkout's own hooks that stop running once core.hooksPath names `hooks`."""
    done = process_door.run([str(se_binary(se_root)), "stopped-hooks", "--repo", str(repo), "--hooks", hooks],
                            capture_output=True, text=True, check=False)
    sys.stdout.write(done.stdout)
    sys.stderr.write(done.stderr)


def ignore_local_list(repo: Path) -> None:
    """Ignore the local list in the checkout's info/exclude where neither it nor the repository's
    .gitignore names it yet."""
    found = git_door.run("rev-parse", "--path-format=absolute", "--git-path", "info/exclude", root=repo)
    if found.returncode:
        raise SetupError(f"git rev-parse --git-path info/exclude in {repo.as_posix()} failed: {found.stderr.strip()}")
    exclude = Path(found.stdout.strip())
    for named in (repo / ".gitignore", exclude):
        lines = named.read_text(encoding="utf-8").splitlines() if named.is_file() else []
        if LOCAL_LIST in lines or f"/{LOCAL_LIST}" in lines:
            return
    text = exclude.read_text(encoding="utf-8") if exclude.is_file() else ""
    if text and not text.endswith("\n"):
        text += "\n"
    exclude.parent.mkdir(parents=True, exist_ok=True)
    exclude.write_text(f"{text}{LOCAL_LIST}\n", encoding="utf-8", newline="\n")
    print(f"{LOCAL_LIST} added to {exclude.as_posix()}")


def setup(target: Path | None, copilot: bool, se_root: Path = SE_ROOT) -> int:
    se_root = toplevel(se_root)
    repo = toplevel(target or se_root)
    hooks = ".githooks" if repo == se_root else f"{se_root.as_posix()}/.githooks"
    name_stopped_hooks(se_root, repo, hooks)
    config(repo, "core.hooksPath", hooks)
    print(f"core.hooksPath of {repo.as_posix()} set to {hooks}")
    import generated
    try:
        generated.install_driver(repo, replace=True)
    except generated.RegenerateError as error:
        raise SetupError(str(error)) from error
    print(f"merge driver se-generated of {repo.as_posix()} set")
    ignore_local_list(repo)
    import go_door  # the commit identity is the Go delivery component's (components/delivery)
    if go_door.route(["delivery", "identity", "--worktree", str(repo)], root=se_root) != 0:
        raise SetupError(f"se delivery identity did not set the commit identity of {repo.as_posix()}; "
                         "it said why above")
    if repo == se_root:
        import go_door
        done = go_door.render(["docs", "--install-html"], root=se_root)
        sys.stdout.write(done.stdout or "")
        sys.stderr.write(done.stderr or "")
        if done.returncode:
            return done.returncode
    if copilot:
        import copilot as copilot_install
        return copilot_install.install(repo)
    return 0


def main(argv: list[str] | None = None) -> int:
    parser = se_script.parser(prog="se_setup.py", description=__doc__.splitlines()[0])
    parser.add_argument("repository", nargs="?", type=Path,
                        help="the repository to set up (default: se's own checkout)")
    parser.add_argument("--copilot", action="store_true", help="then install SE for GitHub Copilot there")
    args = parser.parse_args(argv)
    try:
        return setup(args.repository, args.copilot)
    except SetupError as error:
        print(f"se_setup.py: {error}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
