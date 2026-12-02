# se:template se/python-module 1.0.0
"""Godmode: the owner's exact-tree, time-limited lease past SE's landing gates (docs/fleet.md "Godmode").

When the owner says "push this now", `work_tickets.py godmode --rev <commit> --reason <text>`
grants a lease on exactly that commit's tree. Until it expires, the suite, the acceptance (deliver,
push, the pre-push hook, integrate's push guard), integrate's field-report guard, its project checks
and its review gate, and CI's reuse decision accept that tree and say so in one line; the public
check never takes a lease. Any other tree, or an expired lease, gets the normal gates, and a landing
consumes its lease.

A lease is the ref `refs/godmode/<tree>`, a commit whose tree is the leased tree, whose parent is
the leased commit, and whose message holds the lease as JSON. The ref is shared by every worktree of
the repository and pushed to origin, where CI fetches it; pushing it runs the pre-push hook's public
check on the leased tree."""

from __future__ import annotations

import json
from dataclasses import dataclass
from datetime import datetime, timedelta, timezone
from pathlib import Path

import git_door


REF_PREFIX = "refs/godmode/"
TITLE = "godmode lease"
GRANTED_BY = "owner"
DEFAULT_MINUTES = 60


class LeaseError(ValueError):
    """A lease that cannot be granted or read."""


@dataclass(frozen=True)
class Lease:
    tree: str
    commit: str
    reason: str
    expires: datetime
    granted_by: str = GRANTED_BY

    def line(self) -> str:
        """The line every gate that takes the lease logs and records."""
        return (f"godmode lease {self.tree[:12]} ({self.reason}, expires "
                f"{self.expires.strftime('%Y-%m-%dT%H:%M:%SZ')})")

    def message(self) -> str:
        data = {"tree": self.tree, "commit": self.commit, "granted_by": self.granted_by,
                "reason": self.reason, "expires": self.expires.strftime("%Y-%m-%dT%H:%M:%SZ")}
        return f"{TITLE}\n\n{json.dumps(data, sort_keys=True)}\n"


def ref(tree: str) -> str:
    return f"{REF_PREFIX}{tree}"


def parse(raw: str, tree: str) -> Lease | None:
    """The lease a `git cat-file commit` of a lease ref reads, or None where it is not one for
    exactly `tree`: its commit's own tree and its message must both name it."""
    header, _, message = raw.partition("\n\n")
    if f"tree {tree}" not in header.splitlines():
        return None
    title, _, body = message.partition("\n\n")
    if title.strip() != TITLE:
        return None
    try:
        data = json.loads(body)
        expires = datetime.fromisoformat(str(data["expires"]).replace("Z", "+00:00"))
    except (ValueError, KeyError, TypeError):
        return None
    if data.get("tree") != tree or not str(data.get("reason") or "").strip():
        return None
    return Lease(tree, str(data.get("commit") or ""), str(data["reason"]), expires,
                 str(data.get("granted_by") or GRANTED_BY))


def valid(lease: Lease | None, now: datetime) -> Lease | None:
    """`lease` while it holds at `now`, else None (an expired lease gets the normal gates)."""
    return lease if lease is not None and now < lease.expires else None


def git(root: Path, *arguments: str, stdin: bytes | None = None) -> str:
    return git_door.output(*arguments, root=root, stdin=stdin, error=LeaseError, binary=False).strip()


def tree_of(root: Path, commit: str) -> str:
    return git(root, "rev-parse", "--verify", "--quiet", f"{commit}^{{tree}}")


def read(root: Path, tree: str, now: datetime) -> Lease | None:
    """The valid lease on `tree` in `root`'s repository, None where it holds none or it expired."""
    found = git_door.run("cat-file", "commit", ref(tree), root=root)
    if found.returncode != 0:
        return None
    return valid(parse(found.stdout, tree), now)


def fetch(root: Path, tree: str) -> None:
    """Fetch origin's lease on `tree`, as CI does before reading it; none is no error."""
    git_door.run("fetch", "--quiet", "--no-tags", "origin", f"+{ref(tree)}:{ref(tree)}",
                 root=root, no_prompt=True)


def fetch_all(root: Path) -> None:
    """Fetch every lease origin holds, as integrate does before reading its head's; none is no error."""
    git_door.run("fetch", "--quiet", "--no-tags", "origin",
                 f"+{REF_PREFIX}*:{REF_PREFIX}*", root=root, no_prompt=True)


def write(root: Path, lease: Lease) -> None:
    """Write `lease` as its ref, the commit that names it."""
    parents = ["-p", lease.commit] if lease.commit else []
    object_id = git(root, "commit-tree", lease.tree, *parents, "-F", "-", stdin=lease.message().encode())
    git(root, "update-ref", ref(lease.tree), object_id)


def grant(root: Path, commit: str, reason: str, minutes: int, now: datetime) -> Lease:
    """Grant the owner's lease on exactly `commit`'s tree for `minutes`; refused without a reason."""
    if not reason.strip():
        raise LeaseError("godmode: a lease names its reason (--reason), the owner's words")
    if minutes <= 0:
        raise LeaseError(f"godmode: --minutes {minutes} must be positive")
    sha = git(root, "rev-parse", "--verify", "--quiet", f"{commit}^{{commit}}")
    lease = Lease(tree_of(root, sha), sha, reason.strip(), now + timedelta(minutes=minutes))
    write(root, lease)
    return lease


def carry(root: Path, lease: Lease, commit: str) -> Lease:
    """The same lease, its reason and expiry, on `commit`'s tree: integrate's merge of a leased
    head makes a new tree, which lands under the lease its head was granted."""
    tree = tree_of(root, commit)
    if tree == lease.tree:
        return lease
    carried = Lease(tree, git(root, "rev-parse", commit), lease.reason, lease.expires, lease.granted_by)
    write(root, carried)
    return carried


def consume(root: Path, trees: list[str]) -> list[str]:
    """Delete the leases on `trees`, here and on origin; the refs deleted."""
    refs = [ref(tree) for tree in dict.fromkeys(trees)]
    for name in refs:
        git_door.run("update-ref", "-d", name, root=root)
    if refs:
        git_door.push(root, ["--quiet", "origin", *(f":{name}" for name in refs)])
    return refs


def now_utc() -> datetime:
    return datetime.now(timezone.utc)
