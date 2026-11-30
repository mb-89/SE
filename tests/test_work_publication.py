"""Work publication (docs/fleet.md "Work publication"): a work branch goes only to the repository its
recorded work issue is for, never to whatever origin happens to be; the integration branch keeps its
own guard; the integrator's merge of main onto a delivered branch pushes without an intake. The
push gate's fixtures and helpers are tests/test_push_guard.py's."""
from pathlib import Path

import pytest

import interfaces

from test_push_guard import (  # noqa: F401  (the push gate's fixtures: checkout, its git and its suite)
    WORK_BRANCH, accept_head, accepted, checkout, commit, git, origin_has, origin_main, run_suite, save_snapshot,
    work_issue,
    work_tickets)


def test_a_work_branch_is_never_published_to_an_origin_its_work_issue_is_not_for(checkout, capsys):
    """The reproduction: deliver pushes through push, which ran git push -u origin <branch>
    whatever repository origin is; a work issue for another repository now stops it first."""
    git(checkout, "switch", "-q", "-c", WORK_BRANCH)
    commit(checkout, name="fix.txt")
    work_issue(checkout, WORK_BRANCH, "repo:elsewhere")

    assert work_tickets.main(["push", "--worktree", str(checkout)]) == 1

    error = capsys.readouterr().err
    assert ("push: origin is the repository origin, but work issue #7 is for elsewhere; nothing "
            f"was pushed to origin; {WORK_BRANCH} is a work branch") in error
    assert "git remote set-url origin" in error
    assert not origin_has(checkout, WORK_BRANCH)


def test_deliver_opens_no_pull_request_where_the_push_is_refused(checkout, monkeypatch):
    """deliver's pull request goes to origin too, so the refused push stops it before gh runs."""
    git(checkout, "switch", "-q", "-c", WORK_BRANCH)
    commit(checkout, name="fix.txt")
    work_issue(checkout, WORK_BRANCH, "repo:elsewhere")
    monkeypatch.setattr(work_tickets, "push_gate", lambda root, branch: None)
    asked: list[list[str]] = []
    monkeypatch.setattr(work_tickets, "open_pull_request_number",
                        lambda *arguments: asked.append(["list"]))
    monkeypatch.setattr(work_tickets, "run_gh_with_body",
                        lambda root, arguments, body: asked.append(arguments))

    with pytest.raises(work_tickets.QueueError, match="is for elsewhere; nothing was pushed"):
        work_tickets.delivered_pull_request(checkout, "git.example/o/origin", WORK_BRANCH, "report")

    assert asked == [] and not origin_has(checkout, WORK_BRANCH)


def started_comment(branch: str, commit: str) -> str:
    """The Started comment of a worker on `branch` from integration commit `commit`, its claim
    (templates/started-comment.md), as `se starts claim` posts it."""
    return interfaces.write("started-comment", {"branch": branch, "commit": commit}) + "\n"


UNRESOLVED = {
    "no work issue recorded": (None, "this checkout records no work issue and has no field report"),
    "another branch's work issue": (("other-branch", "repo:origin"),
                                    "the recorded work issue #7 is claimed for branch 'other-branch'"),
    "two repo labels": ((WORK_BRANCH, "repo:origin", "repo:elsewhere"),
                        "carries 2 repo: labels (repo:elsewhere, repo:origin)"),
}


def test_the_push_gate_takes_the_branch_its_claim_names_not_the_issue_s_title(checkout, capsys):
    """The reproduction (#1911): the push gate named the issue's title, not the claim's branch, which
    the oldest Started comment after the last `Claim undone:` answer names."""
    claimed = started_comment(WORK_BRANCH, "0" * 40)
    work_issue(checkout, "title-of-the-issue", comments=(
        started_comment("an-undone-claim", "1" * 40),
        work_tickets.UNCLAIMED_MARK + " no worker took it", claimed,
        started_comment("a-later-start", "2" * 40)))
    work_tickets.guard_work_publication(checkout, WORK_BRANCH)
    assert "publishing" not in capsys.readouterr().out
    with pytest.raises(work_tickets.QueueError, match=f"is claimed for branch '{WORK_BRANCH}'"):
        work_tickets.guard_work_publication(checkout, "title-of-the-issue")
    work_issue(checkout, "title-of-the-issue")  # no claim: its title names the branch
    work_tickets.guard_work_publication(checkout, "title-of-the-issue")


@pytest.mark.parametrize("case", UNRESOLVED)
def test_a_work_branch_whose_destination_is_unresolved_is_refused_before_any_push(
        checkout, capsys, case):
    recorded, refusal = UNRESOLVED[case]
    git(checkout, "switch", "-q", "-c", WORK_BRANCH)
    commit(checkout, name="fix.txt")
    if recorded is not None:
        work_issue(checkout, *recorded)

    assert work_tickets.main(["push", "--worktree", str(checkout)]) == 1

    error = capsys.readouterr().err
    assert refusal in error and "nothing was pushed to origin" in error
    assert not origin_has(checkout, WORK_BRANCH)


def test_a_checked_authorized_fix_is_published_without_an_issue_snapshot(
        checkout, monkeypatch, capsys):
    branch = "fix/authorized-example"
    git(checkout, "switch", "-q", "-c", branch)
    accepted(checkout, name="fix.txt")
    report = checkout / ".se" / "work" / "field-report.md"
    report.parent.mkdir(parents=True)
    report.write_text(
        "<!-- se:field-report -->\n"
        "**Work issue:** none, authorized fix  **Branch:** `fix/authorized-example`  "
        "**Result:** complete\n"
        "<!-- se:field-report:end -->\n",
        encoding="utf-8",
    )
    monkeypatch.setattr(work_tickets, "checked_report",
                        lambda root, file, issue_body: file.read_text(encoding="utf-8"))
    monkeypatch.setattr(work_tickets, "push_gate", lambda root, name: None)

    assert work_tickets.main(["push", "--worktree", str(checkout)]) == 0

    assert git(checkout.parent / "origin.git", "rev-parse", branch) == git(checkout, "rev-parse", "HEAD")
    assert "is an authorized fix without a work issue" in capsys.readouterr().out


@pytest.mark.parametrize(("labels", "repo", "tracker"), [
    (("repo:ORIGIN",), "git.example/o/tracker", None),
    ((), "git.example/someone/origin", None),
    ((), "git.example/o/tracker", "git.example/o/tracker"),
], ids=["its repo label in any case", "the repository holding it", "the checkout's tracker"])
def test_a_work_branch_is_published_where_its_work_issue_is_for(checkout, tmp_path, monkeypatch,
                                                                labels, repo, tracker):
    if tracker is not None:
        local = tmp_path / "local.toml"
        local.write_text(f'[trackers]\nmain = "{tracker}"\n', encoding="utf-8")
        monkeypatch.setattr(work_tickets, "local_config_path", lambda: local)
    git(checkout, "switch", "-q", "-c", WORK_BRANCH)
    tip = accepted(checkout, name="fix.txt")
    save_snapshot(checkout, {
        "repo": repo, "number": 7, "title": WORK_BRANCH, "body": "",
        "labels": [{"name": label} for label in labels]})

    assert work_tickets.main(["push", "--worktree", str(checkout)]) == 0

    assert git(checkout.parent / "origin.git", "rev-parse", WORK_BRANCH) == tip


def test_the_integration_branch_is_pushed_whatever_work_issue_the_checkout_records(checkout):
    """Work publication guards work branches only: the integration branch keeps its own guard."""
    work_issue(checkout, WORK_BRANCH, "repo:elsewhere")
    commit(checkout)
    run_suite(checkout)

    assert work_tickets.main(["push", "main", "--worktree", str(checkout)]) == 0

    assert origin_main(checkout) == git(checkout, "rev-parse", "HEAD")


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


def test_a_batch_boxs_second_issue_is_delivered_from_the_boxs_one_branch(checkout, monkeypatch, capsys):
    """Requirement 9 of atomic-issues-batched-boxes (kern#95 on gitfake-answers-delivery-reads): a
    box claims each issue of its batch for its one branch, so the second issue, recorded as current
    on the first issue's branch, passes field-report --draft's branch check, push and deliver; a
    branch no claim names is still refused."""
    git(checkout, "switch", "-q", "-c", WORK_BRANCH)  # the box's branch, its first issue's title
    tip = accepted(checkout, name="fix.txt")
    work_issue(checkout, "second-issue-of-the-batch", comments=(started_comment(WORK_BRANCH, "0" * 40),))
    issue = work_tickets.load_snapshot(checkout)

    assert work_tickets.delivery_branch(checkout, issue) == WORK_BRANCH  # field-report --draft's check
    assert work_tickets.main(["push", "--worktree", str(checkout)]) == 0
    assert git(checkout.parent / "origin.git", "rev-parse", WORK_BRANCH) == tip
    capsys.readouterr()

    monkeypatch.setattr(work_tickets, "push_gate", lambda root, branch: None)
    monkeypatch.setattr(work_tickets, "open_pull_request_number", lambda *arguments: None)
    opened: list[list[str]] = []
    monkeypatch.setattr(work_tickets, "run_gh_with_body",
                        lambda root, arguments, body: opened.append(arguments) or "https://git.example/o/origin/pull/9\n")
    work_tickets.delivered_pull_request(checkout, "git.example/o/origin", WORK_BRANCH, "report")
    assert opened and opened[0][:2] == ["pr", "create"]

    git(checkout, "switch", "-q", "-c", "unclaimed-branch")
    with pytest.raises(work_tickets.QueueError, match="does not match the work issue's claimed branch"):
        work_tickets.delivery_branch(checkout, issue)
    with pytest.raises(work_tickets.QueueError, match=f"is claimed for branch '{WORK_BRANCH}'"):
        work_tickets.guard_work_publication(checkout, "unclaimed-branch")
