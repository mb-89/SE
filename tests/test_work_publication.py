"""The integrator's merge of main onto a delivered branch: a push that adds only merges of the
integration branch onto a branch origin already holds needs no intake (docs/fleet.md "Work
publication"). The checkout and its helpers are the push guard's (tests/test_push_guard.py)."""
from test_push_guard import WORK_BRANCH, accept_head, accepted, checkout, commit, git, work_tickets

__all__ = ["checkout"]  # the push guard's fixture, which the test here takes


def test_the_integrators_merge_of_main_onto_a_delivered_branch_pushes_without_an_intake(
        checkout, monkeypatch, capsys):
    """The integrator's checkout holds no intake: a push that adds only a merge of main onto a
    branch origin already holds is accepted; an authored commit there is still refused (SE#1864)."""
    monkeypatch.setattr(work_tickets, "push_gate", lambda root, branch: None)
    git(checkout, "switch", "-q", "-c", WORK_BRANCH)
    commit(checkout, name="fix.txt")
    git(checkout, "push", "-q", "origin", WORK_BRANCH)  # the worker's delivery
    git(checkout, "switch", "-q", "main")
    accepted(checkout, name="main.txt")
    git(checkout, "push", "-q", "origin", "main")
    git(checkout, "fetch", "-q", "origin")
    git(checkout, "switch", "-q", WORK_BRANCH)
    git(checkout, "merge", "-q", "--no-ff", "-m", "Merge main", "main")
    accept_head(checkout)

    assert work_tickets.main(["push", "--worktree", str(checkout)]) == 0
    assert "gains only merges of main, the integrator's update of a delivered branch" in (
        capsys.readouterr().out)
    accepted(checkout, name="more.txt")
    assert work_tickets.main(["push", "--worktree", str(checkout)]) == 1
    assert "records no work issue and has no field report" in capsys.readouterr().err
