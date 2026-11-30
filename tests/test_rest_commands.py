"""Each command that hands off a plan or waits on kern's relay where gh has no account runs in one
call where gh's REST API answers (issue #1844's requirement 2): `queue`, `fleet-check` and
`integrate`; the issues commands and the starts run in Go (components/delegation), whose
recordings hold their REST calls.

gh here is Claude Code's cloud's: `gh auth status` fails, `gh api` answers, and the porcelain that
reaches GraphQL is refused (tests/fake_rest_github.py). Nothing patches `run_gh`, `gh_usable` or
`hand_off`: each command reaches GitHub through the real door, and each test checks it printed no
plan, wrote no hand-off and never reached GraphQL."""

import json
import shutil
from pathlib import Path

import pytest

from fake_rest_github import RestGitHub
from test_work_ticket_issues import (  # noqa: F401  (fixtures: the checkouts, the landing's GitHub)
    FakeGitHub, IDENTITY, OUTSIDE_CONFIG, git_ok, git_run, local_config, main_checkout,
    origin_main, reported_at, run, suite_passed, work_tickets, worktree,
)

pytestmark = pytest.mark.usefixtures("fake_git_door")
HOST = "git.example"
REPO = f"{HOST}/owner/repo"
SLUG = "owner/repo"


@pytest.fixture
def rest_gh(monkeypatch, fake_processes) -> RestGitHub:
    """gh as the cloud has it, for the checkout's origin `git.example/owner/repo`."""
    which = shutil.which
    github = RestGitHub(host=HOST)
    monkeypatch.setattr(work_tickets, "_gh_backend", {})
    monkeypatch.setattr(work_tickets.shutil, "which",
                        lambda name, *rest: "gh" if name == "gh" else which(name, *rest))
    monkeypatch.setattr(work_tickets, "remote_repo", lambda root: REPO)
    fake_processes.on("gh", github)
    return github


def in_one_call(github: RestGitHub, out: str, root: Path | None = None) -> bool:
    """The command ran its GitHub steps itself: no plan printed, no hand-off written, every gh
    call the sign-in check or a REST call."""
    handed = root is not None and (root / ".se" / "handoff").exists() and any(
        (root / ".se" / "handoff").iterdir())
    return ("GitHub plan" not in out and "GitHub step through kern's relay" not in out
            and not handed and all(call[:2] == ["auth", "status"] or
                                   (call[0] == "api" and "graphql" not in call)
                                   for call in github.calls))


def test_queue_lists_delivered_escalated_and_ready_work_over_rest(worktree, rest_gh, monkeypatch, capsys):
    """The queue's own reads over REST; the startable work and the capacity are the Go starts'
    (`se starts ready --json`, `capacity --json`), whose recordings hold their REST calls."""
    monkeypatch.setattr(work_tickets, "sync", lambda root: "abc1234")
    monkeypatch.setattr(work_tickets, "go_startable", lambda root, repo, all_repos=False: [
        {"number": 2, "title": "feature/ready-20261106"}])
    monkeypatch.setattr(work_tickets, "go_capacity", lambda root, repo, all_repos=False: 2)
    rest_gh.issue(SLUG, 2, "feature/ready-20261106", labels=["work", "ready", "repo:repo"])
    rest_gh.issue(SLUG, 3, "feature/stuck-20261106", labels=["work", "escalated", "repo:repo"])
    rest_gh.pull(SLUG, 7, "feature/done-20261106", "feature/done-20261106", body=reported_at("abc1234"))
    rest_gh.pull(SLUG, 8, "feature/draft-20261106", "feature/draft-20261106", body="no report")

    assert run(worktree, "queue") == 0

    out = capsys.readouterr().out
    assert out.splitlines() == [
        f"delivered PR #7 feature/done-20261106 https://{HOST}/{SLUG}/pull/7",
        "Landing queue: 1 delivered of at most 10 ([workers] queue_limit in se.toml)",
        f"escalated #3 feature/stuck-20261106 https://{HOST}/{SLUG}/issues/3",
        out.splitlines()[3],  # the device's capacity
        "ready #2 feature/ready-20261106"]
    assert out.splitlines()[3].startswith("Capacity: ") and in_one_call(rest_gh, out, worktree)


def test_fleet_check_reads_the_fleet_over_rest(worktree, rest_gh, monkeypatch, capsys):
    monkeypatch.setattr(work_tickets, "origin_branches", lambda root: {})
    rest_gh.issue(SLUG, 1, "feat/no-branch", labels=["work", "in-progress"],
                  comments=[{"body": "Started: worker session s1 on branch `feat/no-branch`",
                             "created_at": "2026-01-01T00:00:00Z"}])

    assert run(worktree, "fleet-check") == 1

    out = capsys.readouterr().out
    assert "#1" in out and "remedy:" in out and in_one_call(rest_gh, out)


@pytest.mark.usefixtures("issue_rule_passes")
@pytest.mark.parametrize("cloud", [False, True], ids=["local", "cloud"])
def test_integrate_lands_and_closes_the_work_issue_over_rest(
        main_checkout, rest_gh, monkeypatch, capsys, cloud):
    """In the cloud the close-out claims none of three ready issues (SE#1881): no branch, no
    label changed, `Started: none here`."""
    branch = "feature/worker"
    worker = main_checkout.parent / "worker"
    git_ok("-C", str(main_checkout), "worktree", "add", "-q", "-b", branch, str(worker))
    (worker / "worker.txt").write_text("worker\n", encoding="utf-8", newline="\n")
    git_ok("-C", str(worker), "add", "worker.txt")
    git_ok("-C", str(worker), "commit", "-q", "-m", "Add the worker file")
    git_ok("-C", str(worker), "push", "-q", "origin", branch)
    head = git_run(worker, "rev-parse", "HEAD", check=True).stdout.strip()
    report = reported_at(head)
    rest_gh.issue(SLUG, 5, branch, "## Goal\n\nLand it.\n", labels=["work", "in-progress", "repo:repo"])
    rest_gh.pull(SLUG, 7, branch, branch, body=f"Fixes #5\n\n{report}", sha=head)  # as pr-body writes it
    github = FakeGitHub()  # the landing's pull requests and check runs on the bare origin
    monkeypatch.setattr(work_tickets, "GitHub", github)
    monkeypatch.setattr(work_tickets, "wait", lambda seconds: None)
    monkeypatch.setattr(work_tickets, "public_check_enabled", lambda root: False)
    monkeypatch.setattr(work_tickets, "run_project_command", lambda root, command, label: "1 passed")
    monkeypatch.setattr(work_tickets, "run_suite", lambda root, **_: suite_passed(root, "1 passed"))
    monkeypatch.setattr(work_tickets, "guard", lambda root, branch, report: [])
    ready = (9, 10, 11)
    if cloud:  # what a close-out that claimed would claim, read over REST like everything else
        monkeypatch.setenv("CLAUDE_CODE_REMOTE", "true")
        for number in ready:
            rest_gh.issue(SLUG, number, f"ready-{number}", "## Goal\n\nWait.\n",
                          labels=["work", "ready", "repo:repo"])
        # the close-out reads them as the Go starts do (`se starts ready --json`, `capacity --json`)
        monkeypatch.setattr(work_tickets, "go_startable", lambda root, repo: [
            {"number": number, "title": f"ready-{number}"} for number in ready])
        monkeypatch.setattr(work_tickets, "go_capacity", lambda root, repo, **_: None)
    else:
        monkeypatch.setattr(work_tickets, "go_startable", lambda root, repo: [])
        monkeypatch.setattr(work_tickets, "go_capacity", lambda root, repo, **_: 0)
    monkeypatch.setattr(work_tickets, "fetch_issue", lambda root, number, repo: {"body": report})

    assert run(main_checkout, "integrate", "7") == 0

    out = capsys.readouterr().out
    assert "Started: none here; start what is unblocked with the host's session tool\n" in out
    assert cloud or "Startable: none" in out
    if cloud:
        heads = git_run(main_checkout.parent / "origin.git", "for-each-ref", "--format=%(refname)",
                        "refs/heads/").stdout.split()
        assert not any(head.startswith("refs/heads/ready-") for head in heads)
        for number in ready:
            assert rest_gh.label_names(SLUG, number) == ["work", "ready", "repo:repo"]
            assert rest_gh.issues[SLUG][number]["body"] == "## Goal\n\nWait.\n"
    assert [call[0] for call in github.calls][:2] == ["open_pull", "create_pull"]
    landed = git_run(main_checkout.parent / "origin.git", "show", f"{origin_main(main_checkout)}:worker.txt")
    assert landed.stdout == "worker\n"  # squashed onto origin's main
    assert rest_gh.issues[SLUG][5]["state"] == "closed"
    assert in_one_call(rest_gh, out, main_checkout)


