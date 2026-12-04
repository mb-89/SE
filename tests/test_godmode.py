# se:template se/python-test 1.0.0
"""The owner's godmode lease (scripts/godmode.py, docs/fleet.md "Godmode"): it holds for exactly its
tree until it expires, and CI's reuse decision takes a leased tree as bypassed."""

from __future__ import annotations

import json
from datetime import datetime, timedelta, timezone
from pathlib import Path

import ci_reuse  # scripts/ is on the path (tests/conftest.py)
import godmode

TREE, OTHER = "a" * 40, "b" * 40
EXPIRES = datetime(2026, 12, 2, 18, 0, tzinfo=timezone.utc)


def lease_commit(tree: str, leased: str) -> str:
    """A lease ref's commit as `git cat-file commit` prints it."""
    lease = godmode.Lease(leased, "0123", "push this now", EXPIRES)
    return f"tree {tree}\nparent 0123\nauthor mb <mb> 1 +0000\ncommitter mb <mb> 1 +0000\n\n{lease.message()}"


def test_a_lease_holds_for_exactly_its_tree_until_it_expires() -> None:
    before = EXPIRES - timedelta(minutes=1)
    found = godmode.valid(godmode.parse(lease_commit(TREE, TREE), TREE), before)
    assert found is not None
    assert found.line() == "godmode lease aaaaaaaaaaaa (push this now, expires 2026-12-02T18:00:00Z)"
    assert godmode.valid(godmode.parse(lease_commit(TREE, TREE), TREE), EXPIRES) is None
    assert godmode.parse(lease_commit(OTHER, TREE), TREE) is None
    assert godmode.parse(lease_commit(TREE, OTHER), TREE) is None


def test_a_lease_without_a_reason_is_none() -> None:
    raw = lease_commit(TREE, TREE).replace('"push this now"', '" "')
    assert json.loads(raw.partition("\n\n")[2].partition("\n\n")[2])["reason"] == " "
    assert godmode.parse(raw, TREE) is None


def test_ci_takes_a_leased_tree_as_bypassed(tmp_path: Path, monkeypatch, capsys) -> None:
    lease = godmode.Lease(TREE, "0123", "push this now", EXPIRES)
    monkeypatch.setattr(ci_reuse.ci_trust, "tree", lambda root: TREE)
    monkeypatch.setattr(godmode, "fetch", lambda root, tree: None)
    monkeypatch.setattr(godmode, "read", lambda root, tree, now: lease if tree == TREE else None)
    event = ci_reuse.Event("pull_request", "edited", "9000", 1, "c" * 40, "")
    result = ci_reuse.run_decide(tmp_path, event, None, {})
    assert (result.suite, result.why) == ("bypassed", lease.line())
    assert "se godmode lease" in capsys.readouterr().out


def test_a_regranted_lease_replaces_its_ref_on_origin(tmp_path: Path, monkeypatch) -> None:
    """A lease ref is one record: granting again writes a new commit, which must replace the
    old one on origin rather than be refused as a non-fast-forward."""
    import argparse
    import work_tickets

    pushed: list[list[str]] = []
    lease = godmode.Lease(TREE, "0123", "push this now", EXPIRES)
    monkeypatch.setattr(godmode, "grant", lambda *arguments: lease)
    monkeypatch.setattr(work_tickets, "git_push", lambda root, arguments: pushed.append(arguments))
    args = argparse.Namespace(rev="HEAD", reason="push this now", minutes=60)
    assert work_tickets.run_godmode(tmp_path, args) == 0
    assert pushed == [["origin", f"+{godmode.ref(TREE)}:{godmode.ref(TREE)}"]]
