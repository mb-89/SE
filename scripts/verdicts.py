# se:template se/python-module 1.0.0
"""The verdicts of se's checks on a tree, recorded in the checkout's git directory.

`work_tickets.py suite` and `se public-check --rev` (components/public-check) record theirs; `work_tickets.py` `acceptance`, the
one decision whether a tree is acceptable on the integration branch, reads them before any branch is
pushed: nothing is pushed without a passing verdict of each check on exactly the tree pushed. A release commit carries its parent's suite
verdict. A verdict is keyed by tree hash, so every worktree of a repository shares it; the suite's
also by the versions it resolved (`resolved_versions`, the local caches se.lock and uv.lock that its
run refreshed), so a dependency that moved on the same tree finds no verdict, and its verdict
records them, so a failure names each dependency that moved since the integration branch's last
passing run (`moved`; docs/modules.md "The lock")."""

from __future__ import annotations

import hashlib
import json
import tomllib
from pathlib import Path

import git_door


STORE = "se-verdicts"


def git(root: Path, *arguments: str) -> str:
    return git_door.output(*arguments, root=root, error=ValueError, binary=False).strip()


def tree(root: Path, commit: str) -> str:
    return git(root, "rev-parse", "--verify", "--quiet", f"{commit}^{{tree}}")


#: The local caches of resolved versions (docs/modules.md "The lock"): se.lock's components, uv.lock's
#: Python packages.
COMPONENT_CACHE, PYTHON_CACHE = "se.lock", "uv.lock"


def resolved_versions(root: Path) -> dict[str, str]:
    """The versions the checkout's caches resolved: `component <name>` from se.lock and `python
    <name>` from uv.lock, each its version; empty where neither exists. An unreadable cache is
    refused with ValueError, naming it."""
    found: dict[str, str] = {}
    for cache, kind in ((COMPONENT_CACHE, "component"), (PYTHON_CACHE, "python")):
        file = root / cache
        if not file.is_file():
            continue
        try:
            data = tomllib.loads(file.read_text(encoding="utf-8"))
        except (OSError, tomllib.TOMLDecodeError) as error:
            raise ValueError(f"{file}: unreadable ({error}); remove it and run the suite again") from error
        if kind == "component":
            entries = [(name, entry.get("version")) for name, entry in data.get("components", {}).items()
                       if isinstance(entry, dict)]
        else:
            entries = [(entry.get("name"), entry.get("version")) for entry in data.get("package", [])
                       if isinstance(entry, dict)]
        found.update({f"{kind} {name}": str(version) for name, version in entries if name and version})
    return dict(sorted(found.items()))


def key(tree_hash: str, resolved: dict[str, str] | None) -> str:
    """A verdict's key: the tree hash, and the digest of the resolved versions where there are any."""
    if not resolved:
        return tree_hash
    digest = hashlib.sha256(json.dumps(resolved, sort_keys=True).encode()).hexdigest()
    return f"{tree_hash}-{digest[:16]}"


def store(root: Path, check: str) -> Path:
    common = Path(git(root, "rev-parse", "--git-common-dir"))
    return (common if common.is_absolute() else root / common) / STORE / check


def path(root: Path, check: str, tree_hash: str, resolved: dict[str, str] | None = None) -> Path:
    return store(root, check) / f"{key(tree_hash, resolved)}.json"


def record(root: Path, check: str, commit: str, passed: bool, seconds: float | None = None,
           carried_from: str | None = None, resolved: dict[str, str] | None = None,
           bypassed: str | None = None, godmode: str | None = None,
           selection: dict | None = None) -> str:
    """Record `check`'s verdict on `commit`'s tree, with the versions it `resolved`; the tree hash.
    `bypassed` marks a verdict a temporary bypass stands in for, where nothing ran; `godmode`, the
    owner's lease line (godmode.py) that stands in for it; `selection`, the tests a selected run
    ran and the base it selected against (impact_selection.py), absent where everything ran."""
    tree_hash = tree(root, commit)
    target = path(root, check, tree_hash, resolved)
    target.parent.mkdir(parents=True, exist_ok=True)
    verdict = {"check": check, "passed": passed, "commit": git(root, "rev-parse", commit),
               "seconds": None if seconds is None else round(seconds, 1)}
    if bypassed:
        verdict["bypassed"] = bypassed
    if godmode:
        verdict["godmode"] = godmode
    if selection:
        verdict["selection"] = selection
    if carried_from:
        verdict["carried_from"] = carried_from
    if resolved:
        verdict["resolved"] = resolved
    target.write_text(json.dumps(verdict, indent=2) + "\n", encoding="utf-8", newline="\n")
    return tree_hash


def verdict(root: Path, check: str, tree_hash: str, resolved: dict[str, str] | None = None) -> dict | None:
    try:
        return json.loads(path(root, check, tree_hash, resolved).read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return None


def carry(root: Path, check: str, parent: str, commit: str, resolved: dict[str, str] | None = None) -> None:
    """`commit` (a release commit, which changes only version files) carries `parent`'s verdict."""
    parent_tree = tree(root, parent)
    found = verdict(root, check, parent_tree, resolved)
    if found is not None:
        record(root, check, commit, bool(found.get("passed")), found.get("seconds"), parent_tree, resolved)


def last_pass(root: Path, check: str, branch: str) -> dict | None:
    """The newest passing verdict of `check`, by when it was recorded, on a commit `branch` holds;
    None where there is none or `branch` cannot be read."""
    try:
        held = set(git(root, "rev-list", branch).split())
    except ValueError:
        return None
    files = sorted(store(root, check).glob("*.json"), key=lambda file: file.stat().st_mtime, reverse=True)
    for file in files:
        try:
            found = json.loads(file.read_text(encoding="utf-8"))
        except (OSError, ValueError):
            continue
        if found.get("passed") is True and found.get("commit") in held:
            return found
    return None


def moved(before: dict[str, str], after: dict[str, str]) -> list[str]:
    """One line per dependency whose resolved version differs, `<dependency>: <before> -> <after>`,
    a new or gone one counting from or to none."""
    return [f"{name}: {before.get(name, 'none')} -> {after.get(name, 'none')}"
            for name in sorted(before.keys() | after.keys()) if before.get(name) != after.get(name)]


def moved_since_pass(root: Path, check: str, branch: str, resolved: dict[str, str]) -> list[str]:
    """What a failed run says of its dependencies: each one that moved since `branch`'s last passing
    run (`last_pass`, `moved`) under one line naming that run, or one line where it knows none."""
    found = last_pass(root, check, branch)
    if found is None:
        return [f"Dependencies: no passing {check} on {branch} is recorded here to compare the resolved versions with"]
    lines = moved(found.get("resolved") or {}, resolved)
    since = f"since the last passing {check} on {branch} (commit {str(found.get('commit'))[:12]})"
    if not lines:
        return [f"Dependencies: none moved {since}"]
    return [f"Dependencies moved {since}:", *(f"  {line}" for line in lines)]


def refusal(root: Path, check: str, commit: str, remedy: str,
            resolved: dict[str, str] | None = None) -> str | None:
    """Why `commit` may not be pushed for `check`, or None where a passing verdict is on its tree
    with exactly the versions `resolved`."""
    tree_hash = tree(root, commit)
    found = verdict(root, check, tree_hash, resolved)
    if found is not None and found.get("passed") is True:
        return None
    state = "no verdict is recorded" if found is None else "its recorded verdict is a failure"
    versions = " with the versions the local caches resolve now" if resolved else ""
    return (f"{check}: {state} for commit {commit[:12]} (tree {tree_hash[:12]}){versions}; "
            f"nothing is pushed without a passing {check} on exactly that tree. Remedy: {remedy}")
