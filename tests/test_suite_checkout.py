"""A suite never mutates its checkout (rule book tst-006): `work_tickets.py suite` refuses a run
that changed it, naming each file, and holds the checkout's lock (scripts/checkout_lock.py) that
`integrate` holds too. On test_push_guard.py's checkout, whose suite the process door's fake
answers."""
import pytest
import fake_processes as fake_processes_module

from test_push_guard import INTERPRETER, checkout, commit, git, verdicts, work_tickets  # noqa: F401  (checkout: the fixture)


@pytest.mark.parametrize("written", ["leftover.txt", "work.txt"], ids=["untracked", "tracked"])
def test_a_suite_whose_test_writes_into_the_checkout_is_refused_naming_the_file(
        checkout, capsys, fake_processes, written):
    """Rule book tst-006: a suite never mutates its checkout. A test that leaves a file there, new
    or changed, fails the run, naming the file, and records no passing verdict; the record of the
    last run and the checkout's lock live in git's directory and are no change."""
    head = commit(checkout)

    def writing_suite(call: fake_processes_module.Invocation) -> fake_processes_module.Answer:
        (call.cwd / written).write_text("written by a test", encoding="utf-8")
        return fake_processes_module.Answer(0)

    fake_processes.on(INTERPRETER.name, writing_suite)

    assert work_tickets.main(["suite", "--worktree", str(checkout)]) == 1

    error = capsys.readouterr().err
    assert "The suite changed the checkout it tested (rule book tst-006" in error
    assert error.rstrip().endswith(f"Changed: {written}")
    assert verdicts.verdict(checkout, "suite", git(checkout, "rev-parse", f"{head}^{{tree}}")) is None


def test_a_suite_that_leaves_a_dirty_checkout_as_it_found_it_passes(checkout, capsys):
    """A run on uncommitted work changes nothing of it: only a change during the run refuses."""
    commit(checkout)
    (checkout / "draft.txt").write_text("my work", encoding="utf-8")

    assert work_tickets.main(["suite", "--worktree", str(checkout)]) == 0
    assert "Suite verdict not recorded" in capsys.readouterr().out


def test_a_suite_waits_for_a_landing_that_holds_the_checkout_and_names_the_lock(
        checkout, capsys, monkeypatch):
    """The suite and integrate hold one lock per checkout (scripts/checkout_lock.py): a suite
    started while another holder runs is refused past the wait, naming the lock, and runs nothing."""
    commit(checkout)
    checkout_lock = work_tickets.checkout_lock
    monkeypatch.setattr(checkout_lock, "WAIT_SECONDS", 0.05)
    monkeypatch.setattr(work_tickets, "suite_budget", lambda root: pytest.fail("the suite ran"))
    with checkout_lock.exclusive(checkout_lock.lock_path(checkout), 1.0):
        assert work_tickets.main(["suite", "--worktree", str(checkout)]) == 1

    error = capsys.readouterr().err
    assert f"{checkout_lock.lock_path(checkout)} is still locked" in error
    assert "another suite or landing runs in this checkout" in error
