"""The checkout's lock (scripts/checkout_lock.py, rule book tst-006): where it lives, and that a
holder passes it on to what it runs while any other waits."""
from __future__ import annotations

import os
from pathlib import Path

import pytest

import checkout_lock


def test_the_lock_lives_in_the_checkouts_git_directory_never_in_its_tree(tmp_path: Path):
    main = tmp_path / "main"
    (main / ".git" / "worktrees" / "topic").mkdir(parents=True)
    linked = tmp_path / "topic"
    linked.mkdir()
    (linked / ".git").write_text(f"gitdir: {(main / '.git' / 'worktrees' / 'topic').as_posix()}\n",
                                 encoding="utf-8")
    plain = tmp_path / "plain"
    plain.mkdir()

    assert checkout_lock.lock_path(main) == (main / ".git" / checkout_lock.LOCK).resolve()
    assert checkout_lock.lock_path(linked) == (main / ".git" / "worktrees" / "topic" / checkout_lock.LOCK).resolve()
    assert checkout_lock.lock_path(plain) == (plain / ".se" / checkout_lock.LOCK).resolve()


def test_a_holder_passes_the_lock_on_and_another_waits_for_it(tmp_path: Path, monkeypatch):
    """Inside `held` the body's own callers (a landing's suite, the suite's pytest) run at once, as
    the variable names the lock; a holder that does not hold it waits and is refused past the wait."""
    monkeypatch.delenv(checkout_lock.VARIABLE, raising=False)
    (tmp_path / ".git").mkdir()
    lock = checkout_lock.lock_path(tmp_path)
    with checkout_lock.held(tmp_path):
        assert os.environ[checkout_lock.VARIABLE] == str(lock)
        with checkout_lock.held(tmp_path, 0.01):  # passed on: no wait for itself
            pass
        other = tmp_path / "other"
        (other / ".git").mkdir(parents=True)
        with checkout_lock.held(other):  # a suite a test runs in its own folder keeps the outer lock
            assert os.environ[checkout_lock.VARIABLE].split(os.pathsep) == [
                str(lock), str(checkout_lock.lock_path(other))]
            with checkout_lock.held(tmp_path, 0.01):
                pass
        assert os.environ[checkout_lock.VARIABLE] == str(lock)
    assert checkout_lock.VARIABLE not in os.environ

    with checkout_lock.exclusive(lock, 1.0), pytest.raises(checkout_lock.Locked, match="still locked"):
        with checkout_lock.held(tmp_path, 0.05):
            pytest.fail("ran while another held the lock")
