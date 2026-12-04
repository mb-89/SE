#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""A project's own commit checks: the commands its `se.toml` `[commit_checks]` names, run by se's
commit hook (`.githooks/pre-commit`) on the staged tree, so a commit that breaks one is refused
before it exists (docs/settings.md "Commit checks").

```toml
[commit_checks]
forbids = ["go", "run", "./cmd/kern", "forbids"]
```

Each entry is a check's name and its command, an argument array run without a shell. `<se>` in an
argument stands for the SE that runs, so a project's check names SE's scripts with no SE clone
and no pin (`["uv", "run", "--no-project", "python", "<se>/scripts/readme.py", "check"]`), and SE's
`scripts/` leads `PYTHONPATH` for every check. The hook runs
the checks side by side on the tree the commit records, with the repository's git variables
removed, so neither an unstaged edit nor the working tree's untracked files decide: in the checkout
itself where it holds exactly the index (`matches_index`), else in a copy of the index. The
table is read from the staged `se.toml`, the settings the commit itself carries.

Exit code 0 where every check passed or none is named, 1 where one failed (each failure names its
check, its exit code and its output), 2 on a setup error: a malformed table, or a command that
cannot start. The hook refuses the commit on anything but 0.

Before the project's own checks, every repository's index is held to one rule of its own: it holds
no dependency lock file (`LOCK_FILES`, at any depth), as each lives only as an ignored local cache
that every suite run resolves again (docs/modules.md "The lock"); such a commit is exit code 1,
naming each file and `git rm --cached`.
"""

from __future__ import annotations

import argparse
import os
import subprocess
import sys
import tempfile
import tomllib
from pathlib import Path
import se_script

sys.path.insert(0, str(Path(__file__).resolve().parent))
import git_door  # noqa: E402
import process_door  # noqa: E402

TABLE = "commit_checks"
#: The dependency lock files no repository commits: ignored local caches (docs/modules.md "The lock").
LOCK_FILES = frozenset({"se.lock", "uv.lock"})
SETTINGS = "se.toml"
# What would point a check's git at the committing repository instead of its copy: git sets the
# index (and, in a worktree or with --git-dir, the git dir) for its hooks.
GIT_LOCATION = ("GIT_DIR", "GIT_INDEX_FILE", "GIT_WORK_TREE", "GIT_PREFIX", "GIT_COMMON_DIR",
                "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES")


class SetupError(Exception):
    """A table the checks cannot run from, or git failing to read the index."""


def checks(settings: str, source: str = SETTINGS) -> dict[str, list[str]]:
    """The commit checks `settings` (an `se.toml`'s text) names, in its order: name -> command.
    No table, no checks; a table that maps a name to anything but a non-empty list of strings is
    refused, naming `source` and the entry."""
    try:
        data = tomllib.loads(settings)
    except tomllib.TOMLDecodeError as error:
        raise SetupError(f"{source}: {error}") from error
    table = data.get(TABLE, {})
    if not isinstance(table, dict):
        raise SetupError(f"{source}: [{TABLE}] must be a table of check names and commands")
    found = {}
    for name, command in table.items():
        if not (isinstance(command, list) and command
                and all(isinstance(word, str) and word for word in command)):
            raise SetupError(f"{source}: [{TABLE}] {name} must be a command, a non-empty array of "
                             "strings such as [\"go\", \"run\", \"./cmd/kern\", \"forbids\"]")
        found[name] = command
    return found


def lock_files(paths) -> list[str]:
    """The paths among `paths` that are a dependency lock file (`LOCK_FILES`) at any depth."""
    return sorted(path for path in paths if path.rsplit("/", 1)[-1] in LOCK_FILES)


def lock_refusal(locks: list[str]) -> str:
    """Why a tree that holds the lock files `locks` is refused, and the remedy."""
    return (f"{', '.join(locks)}: a dependency lock file is an ignored local cache that every suite "
            "run resolves again, never committed (docs/modules.md \"The lock\"); run "
            + " and ".join(f"`git rm --cached {path}`" for path in locks)
            + ", and ignore it in .gitignore. Every commit is refused while the tree tracks one, a repair of a base that tracks it included: untrack it on that same branch")


def git(root: Path, *args: str, stdin: bytes | None = None) -> bytes:
    return git_door.output(*args, root=root, stdin=stdin, error=SetupError)


def staged(root: Path) -> list[tuple[str, str, str]]:
    """The index's entries as (mode, blob, path), submodules left out, as their own repository
    checks them."""
    entries = []
    for line in git(root, "ls-files", "-s", "-z").split(b"\0"):
        if not line:
            continue
        meta, path = line.split(b"\t", 1)
        mode, blob, _stage = meta.decode().split()
        if mode != "160000":
            entries.append((mode, blob, path.decode("utf-8", "surrogateescape")))
    return entries


def settings_of(entries: list[tuple[str, str, str]], contents: list[bytes]) -> str:
    """The staged `se.toml`'s text, empty where the index holds none."""
    for (_, _, path), data in zip(entries, contents):
        if path == SETTINGS:
            return data.decode("utf-8")
    return ""


def write_tree(entries: list[tuple[str, str, str]], contents: list[bytes], folder: Path) -> None:
    """The index's files under `folder`, executable and symbolic links as git records them."""
    for (mode, _, path), data in zip(entries, contents):
        target = folder / Path(*path.split("/"))
        target.parent.mkdir(parents=True, exist_ok=True)
        if mode == "120000" and os.name != "nt":
            target.symlink_to(data.decode("utf-8", "surrogateescape"))
            continue
        target.write_bytes(data)
        if mode == "100755":
            target.chmod(0o755)


#: The modules SE's sync fetched into the checkout (scripts/se_modules.py), which git never carries:
#: `components/go.mod` replaces kern from there, so a check's Go component built from the staged
#: `components/` (scripts/go_door.py's `go run`) needs them.
MODULES = Path(".se") / "modules"


def link_modules(root: Path, folder: Path) -> Path | None:
    """Link the checkout's fetched modules into the staged copy `folder`: a symbolic link, on
    Windows a junction, which needs no privilege; the link made, None where `root` holds none."""
    source, link = root / MODULES, folder / MODULES
    if not source.is_dir() or link.exists():
        return None
    link.parent.mkdir(parents=True, exist_ok=True)
    if os.name == "nt":
        import _winapi

        _winapi.CreateJunction(str(source), str(link))
    else:
        link.symlink_to(source, target_is_directory=True)
    return link


def unlink_modules(link: Path | None) -> None:
    """Remove the link `link_modules` made, before its copy goes, so no removal reaches the modules."""
    if link is None:
        return
    if os.name == "nt":
        os.rmdir(link)  # a junction is removed as an empty folder, its target untouched
    else:
        link.unlink()


SE_ROOT = Path(__file__).resolve().parents[1]
SE_PLACEHOLDER = "<se>"  # in a check's argument: the SE that runs (docs/settings.md "Commit checks")


def environment() -> dict[str, str]:
    """The environment of a check: the hook's without git's location of the committing
    repository, with SE's scripts first on `PYTHONPATH`."""
    found = {name: value for name, value in os.environ.items() if name not in GIT_LOCATION}
    scripts = str(SE_ROOT / "scripts")
    paths = [part for part in found.get("PYTHONPATH", "").split(os.pathsep) if part and part != scripts]
    found["PYTHONPATH"] = os.pathsep.join([scripts, *paths])
    return found


def resolved(command: list[str]) -> list[str]:
    """`command` with each `<se>` standing for the SE that runs, by its POSIX path."""
    return [part.replace(SE_PLACEHOLDER, SE_ROOT.as_posix()) for part in command]


def matches_index(root: Path) -> bool:
    """Whether the working tree of `root` holds exactly the staged tree: no unstaged change and no
    untracked file, so the checks may run in it rather than in a written copy, which costs a fresh
    read of every file (on Windows tens of seconds)."""
    try:
        return not git(root, "diff", "--name-only", "-z", "--ignore-submodules=all") and not git(
            root, "ls-files", "-z", "--others", "--exclude-standard")
    except SetupError:
        return False


def run(root: Path, out=None, err=None) -> int:
    """Every commit check of the staged tree of `root`; the exit code the module docstring names."""
    out, err = out or sys.stdout, err or sys.stderr
    try:
        entries = staged(root)
        contents = git_door.blobs(root, [blob for _, blob, _ in entries], SetupError)
        named = checks(settings_of(entries, contents), f"{SETTINGS} (staged)")
    except (SetupError, UnicodeDecodeError) as error:
        print(f"commit checks: error: {error}; refusing the commit", file=err)
        return 2
    if locks := lock_files(path for _, _, path in entries):
        print(f"commit check lock-files: {lock_refusal(locks)}; refusing the commit", file=err)
        return 1
    if not named:
        return 0
    if matches_index(root):
        return run_checks(named, root, out, err)
    with tempfile.TemporaryDirectory(prefix="se-commit-checks-") as copy:
        folder = Path(copy)
        write_tree(entries, contents, folder)
        linked = link_modules(root, folder)
        try:
            failed = run_checks(named, folder, out, err)
        finally:
            unlink_modules(linked)
    return failed


def run_checks(named: dict[str, list[str]], folder: Path, out, err) -> int:
    """Run the checks of `named` side by side in the staged copy `folder`, reporting each in the
    table's order; the exit code the module docstring names."""
    from concurrent.futures import ThreadPoolExecutor

    def one(command: list[str]) -> subprocess.CompletedProcess | OSError:
        try:
            return process_door.run(resolved(command), cwd=folder, env=environment(), stdin=subprocess.DEVNULL,
                                    capture_output=True, text=True, errors="replace", check=False)
        except OSError as error:
            return error

    with ThreadPoolExecutor(max_workers=max(1, len(named))) as pool:
        results = list(pool.map(one, named.values()))
    failed = 0
    for (name, command), result in zip(named.items(), results):
        shown = " ".join(command)
        if isinstance(result, OSError):
            print(f"commit check {name}: error: `{shown}` cannot start: {result}; refusing the "
                  f"commit (se.toml [{TABLE}] {name})", file=err)
            failed = max(failed, 2)
            continue
        if result.returncode == 0:
            print(f"commit check {name}: passed", file=out)
            continue
        print(f"commit check {name}: failed with exit code {result.returncode} (`{shown}`, "
              f"se.toml [{TABLE}] {name}); refusing the commit", file=err)
        output = (result.stdout + result.stderr).rstrip()
        if output:
            print(output, file=err)
        failed = max(failed, 1)
    return failed


def main(argv: list[str] | None = None) -> int:
    parser = se_script.parser(description=__doc__.split("\n\n")[0],
                                     formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--repo", type=Path, default=Path.cwd(),
                        help="the repository whose index is checked (default: the working directory)")
    args = parser.parse_args(argv)
    return run(args.repo.resolve())


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
