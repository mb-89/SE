"""A suite never mutates its checkout (rule book tst-006): `work_tickets.py suite` refuses a run
that changed it, naming each file, and holds the checkout's lock (scripts/checkout_lock.py) that
`integrate` holds too. On test_push_guard.py's checkout, whose suite the process door's fake
answers."""
import pytest
from contextlib import contextmanager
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


def test_a_suite_waits_without_a_deadline_for_the_checkout_lock(
        checkout, capsys, monkeypatch):
    """The suite requests the checkout lock without imposing a deadline."""
    commit(checkout)
    requested = []

    @contextmanager
    def held(root, seconds=None):
        requested.append((root, seconds))
        yield

    monkeypatch.setattr(work_tickets.checkout_lock, "held", held)
    assert work_tickets.main(["suite", "--worktree", str(checkout)]) == 0
    assert requested == [(checkout, None)]
