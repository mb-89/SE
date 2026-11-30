"""`retro.py collect`: a retro's window read through a fake door (gh) or, without gh, from the
answer files the session saved from the printed plans; the commits of main from git."""

from __future__ import annotations

import argparse

import dataclasses
import json
import os
import re
import shutil
import threading
from datetime import datetime, timezone
from pathlib import Path

import pytest

import child_environment
import fake_review_filing
import retro
import issue_kinds
import template_door
import se_usage
import work_tickets
from fake_processes import Answer
import git_door
import fake_git

REPO = "github.com/owner/repo"
NOW = datetime(2026, 11, 12, 12, 0, tzinfo=timezone.utc)
# The commits on main, oldest first: (subject, committer date).
COMMITS = (("Initial", "2026-01-01T00:00:00+00:00"),
           ("Integrate feat/a", "2026-11-02T10:00:00+00:00"),
           ("Integrate feat/b", "2026-11-03T10:00:00+00:00"),
           ("Tidy up (#25)", "2026-11-03T11:00:00+00:00"),
           ("Hotfix pushed by hand", "2026-11-04T10:00:00+00:00"))


def git(root: Path, *arguments: str, env: dict[str, str] | None = None) -> str:
    result = git_door.run(*arguments, root=root, env=env)
    assert result.returncode == 0, result.stderr
    return result.stdout.strip()


def build_checkout(tmp_path: Path) -> None:
    """A bare origin whose main holds COMMITS, and a clone of it."""
    origin, work, root = tmp_path / "origin.git", tmp_path / "work", tmp_path / "main"
    fake_git.init(origin, "--bare", "-b", "main")
    fake_git.clone(origin, work)
    git(work, "config", "user.name", "alice")
    git(work, "config", "user.email", "alice@example.com")
    for index, (subject, date) in enumerate(COMMITS):
        (work / "file.txt").write_text(f"{index}\n", encoding="utf-8")
        git(work, "add", "-A")
        git(work, "commit", "-q", "-m", subject,
            env=child_environment.environment({"GIT_COMMITTER_DATE": date, "GIT_AUTHOR_DATE": date}))
    git(work, "push", "-q", "origin", "main")
    fake_git.clone(origin, root, "-b", "main")


@pytest.fixture
def checkout(tmp_path: Path, fake_git_door) -> Path:
    build_checkout(tmp_path)
    return tmp_path / "main"


# The retro docs the retro reports in the answers link, by (commit, path); the checkout's git
# reads every other.
DOCS: dict[tuple[str, str], str] = {}


@pytest.fixture(autouse=True)
def linked_docs(monkeypatch):
    real = retro.git_show
    monkeypatch.setattr(retro, "git_show", lambda root: lambda sha, path: DOCS.get(
        (sha, path)) or real(root)(sha, path))


def posted(number: int, block: dict) -> str:
    """Retro `number`'s report as it posts: a link to its committed doc, whose block is
    `block`, judged."""
    sha, path = f"{number:040x}", f"docs/retro-{number}.md"
    DOCS[(sha, path)] = (f"# Retro draft for #{number}\n\n{retro.BLOCK_MARKER}\n```yaml\n"
                         + json.dumps({"window": {"retro": number}, "findings": [],
                                       "classes": [], "went_well": ["w"], **block}) + "\n```\n")
    return f"Report.\n\n{retro.DOC_MARKER.format(sha=sha, path=path)}\n"


def commit_doc(checkout: Path, text: str, name: str = "docs/retro-30.md") -> Path:
    """`text` committed as the retro doc `name` on origin's main, as a landing leaves it."""
    doc = checkout / name
    doc.parent.mkdir(parents=True, exist_ok=True)
    doc.write_text(text, encoding="utf-8")
    for setting in (("user.name", "alice"), ("user.email", "alice@example.com")):
        git(checkout, "config", *setting)
    git(checkout, "add", name)
    git(checkout, "commit", "-q", "-m", f"Land {name}")
    git(checkout, "push", "-q", "origin", "HEAD:main")
    return doc


def shas(checkout: Path) -> dict[str, str]:
    """Each commit's sha, by subject."""
    return {line.split(" ", 1)[1]: line.split(" ", 1)[0]
            for line in git(checkout, "log", "--format=%H %s", "origin/main").splitlines()}


def issue_url(number: int) -> str:
    return f"https://github.com/owner/repo/issues/{number}"


def report(retro_section: str, not_delivered: str) -> str:
    return (f"Fixes {issue_url(0)}\n\n<!-- se:field-report -->\n**Result:** complete\n\n"
            f"## Delivered\n\n| a | b |\n|---|---|\n\n## Not delivered\n\n{not_delivered}\n\n"
            f"## Decisions\n\nNone\n\n## Retro\n\n{retro_section}\n<!-- se:field-report:end -->\n")


def answered(**answers: str) -> str:
    """A field report's Retro section: each standing question, `answers` by its field, else None."""
    return "\n".join(f"### {item['heading']}\n\n{answers.get(item['name'], 'None.')}\n"
                     for item in work_tickets.standing_fields())


def steps() -> str:
    """The five steps of the retro template, filled from its example."""
    shown = template_door.show(retro.TEMPLATE_NAME, **template_door.OWN)
    return template_door.render(retro.TEMPLATE_NAME, shown["example"]["fields"], **template_door.OWN)


def fill_steps(text: str) -> str:
    """The draft `text` with every standing question answered None ("The tests." where None does not
    answer it) and decisions left open."""
    open_ended = {item["name"] for item in work_tickets.standing_fields() if not item["none_ok"]}
    text = re.sub(r"^(### [^\n]+\n\n)<!-- (\w+): [^\n]*-->$",
                  lambda match: match[1] + ("The tests." if match[2] in open_ended else "None."),
                  text, flags=re.MULTILINE)
    return re.sub(r"^(<!-- decisions: [^\n]*-->)$", r"\1\n\nOpen: The deck carries the person's answer.",
                  text, count=1, flags=re.MULTILINE)


def issue(number: int, title: str, closed: str, reason: str = "completed",
          labels: tuple[str, ...] = ("work",)) -> dict:
    return {"number": number, "title": title, "state": "closed", "closed_at": closed,
            "state_reason": reason, "labels": [{"name": name} for name in labels], "body": ""}


def pull(number: int, head: str, body: str, merged: str | None = None, sha: str = "",
         title: str = "") -> dict:
    return {"number": number, "title": title or head, "body": body, "base": {"ref": "main"},
            "head": {"ref": head, "sha": f"{number:040d}"}, "merged_at": merged,
            "merge_commit_sha": sha or None}


def run(conclusion: str, completed: str | None, name: str = "check") -> dict:
    """A check run as the host's tools answer it, completed at `completed` (None: still running)."""
    return {"name": name, "status": "completed" if completed else "in_progress",
            "conclusion": conclusion if completed else None, "completed_at": completed}


# The tool two field reports of the window wished was present: one gap, named twice.
WISHED = "In SE: a command that runs only the tests a change touches."


def answers(checkout: Path) -> dict[str, object]:
    """A window after retro #5 closed: #11 landed after one refused delivery, #12 landed but
    escalated and its landing's check failed, #13 a duplicate, #14 closed without a field report;
    #25 landed naming no work issue and one commit reached main by hand."""
    commit = shas(checkout)
    previous = {"version": 1, "sizes": {"closed": 7, "landed": 5, "duplicates": 0, "escalated": 3}}
    work_a = report(answered(goes_well="the fake door", goes_badly="a slow fixture", wished_tool=WISHED),
                    "- The live run against GitHub: no token in the container.\n"
                    "- A second item\n  that wraps.").replace(issue_url(0), issue_url(11))
    work_b = report(answered(bad_output_cause="`src/agents/worker.md`: say it once", wished_tool=WISHED),
                    "None").replace(issue_url(0),
                                                                          issue_url(12))
    return {
        "issues.json": [
            issue(3, "feat/old", "2026-10-01T00:00:00Z"),
            issue(5, "docs/retro-20261101", "2026-11-01T00:00:00Z"),
            issue(11, "feat/a", "2026-11-02T12:00:00Z"),
            issue(12, "feat/b", "2026-11-03T12:00:00Z", labels=("work", "escalated")),
            issue(13, "feat/a-twin", "2026-11-03T13:00:00Z", reason="duplicate"),
            issue(14, "chore/lost", "2026-11-04T12:00:00Z"),
            issue(15, "Not a work issue", "2026-11-04T12:00:00Z", labels=()),
        ],
        "pulls.json": [
            pull(21, "land/feat/a", work_tickets.landing_description(
                "https://github.com/owner/repo/pull/22", 22, issue_url(11), "minor"),
                 "2026-11-02T10:00:00Z", commit["Integrate feat/a"], "Integrate feat/a"),
            pull(22, "feat/a", work_a),
            pull(23, "land/feat/b", work_tickets.landing_description(
                "https://github.com/owner/repo/pull/24", 24, issue_url(12), "minor"),
                 "2026-11-03T10:00:00Z", commit["Integrate feat/b"], "Integrate feat/b"),
            pull(24, "feat/b", work_b),
            pull(25, "chore/c", "Tidy up.", "2026-11-03T11:00:00Z", commit["Tidy up (#25)"],
                 "Tidy up"),
            pull(26, "feat/abandoned", "Refs #14"),
        ],
        # The retro issue itself, read first for its kind (issue_kinds.check).
        "issue-30.json": {"number": 30, "title": "retro-20261112", "labels": ["retro"], "state": "open"},
        "comments-5.json": [{"body": posted(5, previous)}],
        "comments-11.json": [
            {"body": "Integration stopped: Cannot merge feat/a; conflicts: x.py\n"},
            {"body": "Integrated in abc1234 from PR #22, landed through #21 (check: url). "
                     "Suite: 887 passed in 34.55s; 35.4 s (target 60 s, limit 120 s).\n"}],
        "comments-12.json": [{"body": "Which side wins?\n"},
                             {"body": "Integrated in def5678 from PR #24. Suite: 880 passed; "
                                      "40 s (target 60 s, limit 120 s).\n"}],
        "comments-3.json": [], "comments-13.json": [], "comments-14.json": [],
        "open-issues.json": [],
        "checks-21.json": {"total_count": 1, "check_runs": [
            run("success", "2026-11-02T09:50:00Z")]},
        "checks-23.json": {"check_runs": [run("failure", "2026-11-03T09:50:00Z")]},
        "checks-25.json": {"check_runs": [run("success", "2026-11-03T10:50:00Z")]},
    }


class FakeDoor:
    """The collect's reads, recorded, from `answers`."""

    def __init__(self, given: dict[str, object]) -> None:
        self.given, self.reads, self.missing = given, [], []

    def read(self, name: str) -> object:
        self.reads.append(name)
        return self.given[name]

    def closed_issues(self):
        return retro.listed(self.read("issues.json"), "issues")

    def open_issues(self):
        return retro.listed(self.read("open-issues.json"), "issues")

    def pulls(self):
        return retro.listed(self.read("pulls.json"), "pulls")

    def issue(self, number):
        return self.read(f"issue-{number}.json")

    def comments(self, number):
        return retro.listed(self.read(f"comments-{number}.json"), "comments")

    def checks(self, found):
        return retro.listed(self.read(f"checks-{found.number}.json"), "check_runs")

    def pull_comments(self, number):
        return retro.listed(self.read(f"pull-comments-{number}.json"), "comments")


def window(found: retro.Collected) -> retro.Window:
    """The window collect read, without the countdown it counted there."""
    return dataclasses.replace(found.window, countdown=None)


def collected(checkout: Path, given: dict[str, object] | None = None, **window) -> retro.Collected:
    door = FakeDoor(given or answers(checkout))
    found = retro.collect(checkout, 30, door, REPO, "main", "origin/main", NOW, **window)
    assert found is not None
    return found


class ParallelDoor(FakeDoor):
    """A door that takes parallel reads: the comments of the first two work issues wait for each
    other, so collect finishes only where it reads them at once."""

    workers = 4

    def __init__(self, given: dict[str, object]) -> None:
        super().__init__(given)
        self.both = threading.Barrier(2)

    def comments(self, number):
        if number in (11, 12):
            self.both.wait(5)
        return super().comments(number)


def test_collect_reads_at_once_through_a_parallel_door_and_counts_each_read_past_its_budget(
        checkout, monkeypatch):
    lines: list[str] = []
    monkeypatch.setitem(retro.feedback.PROGRESS, retro.COLLECT, 0)
    monkeypatch.setattr(retro.feedback, "progress", lines.append)
    door = ParallelDoor(answers(checkout))
    found = retro.collect(checkout, 30, door, REPO, "main", "origin/main", NOW)
    assert found.sizes == collected(checkout).sizes, "the same window as one by one"
    assert "retro.py collect: the comments of the window's work issues: 4 of 4, 0 s" in lines
    assert any(line.startswith("retro.py collect: the check runs of the landings: ")
               for line in lines)


def test_the_window_gives_the_sizes_and_the_per_issue_counts(checkout):
    found = collected(checkout)

    assert window(found) == retro.Window(30, "2026-11-01T00:00:00Z", 5, "2026-11-12T12:00:00Z",
                                         retro.STARTED_RETRO)
    # The count is the retro countdown's, by the review trigger, from the same start.
    counted = found.window.countdown
    assert (counted.since_run, counted.count, counted.landed, counted.failed) == (5, 2, 2, 0)
    assert "Count: 2 came back (2 landed, 0 failed) since #5 started 2026-11-01T00:00:00Z" in (
        retro.draft(found))
    assert [item.number for item in found.issues] == [11, 12, 13, 14]
    assert found.sizes == {"closed": 4, "landed": 2, "duplicates": 1, "escalated": 2}
    by = {item.number: item for item in found.issues}
    assert (by[11].refused, by[11].escalations, by[11].suite_seconds) == (1, 1, 35.4)
    assert (by[11].landing_pull, by[11].report_pull) == (21, 22)
    assert (by[12].refused, by[12].escalations, by[12].suite_seconds) == (0, 1, 40.0)
    assert by[13].duplicate and not by[13].landed and not by[14].landed
    assert by[11].retro == {"goes_well": "the fake door", "goes_badly": "a slow fixture", "wished_tool": WISHED}
    assert by[12].retro == {"bad_output_cause": "`src/agents/worker.md`: say it once", "wished_tool": WISHED}
    assert by[11].not_delivered == ["The live run against GitHub: no token in the container.",
                                    "A second item that wraps."]
    assert by[12].not_delivered == []
    assert found.previous == {"retro": 5, "sizes": {"closed": 7, "landed": 5, "duplicates": 0,
                                                     "escalated": 3}, "findings": []}


def test_each_rule_check_names_what_broke_it_and_keeps_the_rest(checkout):
    checks = {check.name: check for check in collected(checkout).checks}
    hotfix = shas(checkout)["Hotfix pushed by hand"]

    assert checks["work-issue"].checked == 3 and checks["work-issue"].broken == [
        {"item": "#25", "what": "names no work issue (Fixes|Refs <issue url>)"}]
    assert checks["check"].checked == 3 and checks["check"].broken == [
        {"item": "#23", "what": "check failure"}]
    assert checks["outside-pr"].checked == 4 and checks["outside-pr"].broken == [
        {"item": hotfix[:12], "what": "Hotfix pushed by hand"}]
    assert checks["field-report"].checked == 3 and checks["field-report"].broken == [
        {"item": "#14", "what": "no pull request naming it carries a field report"}]

    given = answers(checkout)
    given["pulls.json"] = [item for item in given["pulls.json"] if item["number"] != 25]
    given["pulls.json"].append(pull(25, "chore/c", f"Refs {issue_url(40)}", "2026-11-03T11:00:00Z",
                                    shas(checkout)["Tidy up (#25)"], "Tidy up"))  # #40 is still open
    given["checks-23.json"] = given["checks-21.json"]
    checks = {check.name: check for check in collected(checkout, given).checks}
    assert checks["work-issue"].kept and checks["check"].kept
    assert not checks["outside-pr"].kept and not checks["field-report"].kept


def test_the_check_rule_judges_a_landing_by_the_run_that_gated_its_merge(checkout):
    """The `check` rule reads the last `check` run that completed before the landing merged: a
    scheduled run on the same commit that failed after the merge, a run still going or another
    check's run does not count; a landing with no run completed before its merge breaks it."""
    given = answers(checkout)
    given["checks-21.json"] = {"check_runs": [
        run("failure", "2026-11-03T02:00:00Z"),  # the nightly run, a day after the merge
        run("success", "2026-11-02T09:50:00Z"),
        run("failure", "2026-11-02T09:40:00Z"),  # an earlier push's run, rerun green
        run("failure", "2026-11-02T09:55:00Z", name="kern-platforms (windows-2025)"),
        run("failure", None)]}
    broken = {check.name: check for check in collected(checkout, given).checks}["check"].broken
    assert broken == [{"item": "#23", "what": "check failure"}]

    given["checks-21.json"] = {"check_runs": [run("success", "2026-11-02T10:05:00Z")]}
    broken = {check.name: check for check in collected(checkout, given).checks}["check"].broken
    head = f"{21:040d}"[:12]
    assert broken[0] == {"item": "#21", "what": f"no check run on {head} completed before it "
                                                 "merged at 2026-11-02T10:00:00Z"}


class PagedChecks(FakeDoor):
    """`FakeDoor`, whose check runs of landing #21 gh's door (GhDoor) reads from `github`."""

    def __init__(self, given: dict[str, object], github) -> None:
        super().__init__(given)
        self.gh = github

    def checks(self, found):
        return self.gh.checks(found) if found.number == 21 else super().checks(found)


class CheckPages:
    """GitHub's check-runs answers for landing #21 as work_tickets.GitHub asks them: 101 completed
    `check` runs, the 100 failed ones of earlier pushes on page 1, the one that gated the merge on
    page 2; with `fail`, page 2 refuses. Records every path it answers."""

    def __init__(self, fail: bool = False) -> None:
        self.fail, self.calls = fail, []

    def __call__(self, root, repo):
        return self

    def api(self, path: str):
        self.calls.append(path)
        if path.endswith("&page=1"):
            return {"total_count": 101, "check_runs": [run("failure", "2026-11-02T09:00:00Z")] * 100}
        if self.fail:
            raise work_tickets.QueueError("gh api failed: HTTP 502")
        return {"total_count": 101, "check_runs": [run("success", "2026-11-02T09:50:00Z")]}


def test_a_landing_whose_passing_check_is_on_page_2_of_a_filtered_read_counts_as_checked(
        checkout, monkeypatch):
    """Retro #1961: collect read one page of a landing's check runs and reported a checked landing
    as unchecked. gh's door asks for the completed runs of `check` only, every run of each
    (`filter=all`), and reads every page."""
    pages = CheckPages()
    monkeypatch.setattr(work_tickets, "GitHub", pages)
    door = PagedChecks(answers(checkout), retro.GhDoor(checkout, REPO, REPO))
    found = retro.collect(checkout, 30, door, REPO, "main", "origin/main", NOW)
    assert found is not None

    path = f"commits/{21:040d}/check-runs?check_name=check&status=completed&filter=all&per_page=100"
    assert pages.calls == [f"{path}&page=1", f"{path}&page=2"]
    check = {item.name: item for item in found.checks}["check"]
    assert check.checked == 3 and check.broken == [{"item": "#23", "what": "check failure"}]
    assert check.unknown == []


def test_a_read_that_fails_partway_reports_unknown_never_broken(checkout, monkeypatch, tmp_path):
    """A check-runs read whose second page fails judges nothing: the landing is unknown, never a
    violation, and the draft says so; so is an answer with fewer runs than its `total_count`."""
    monkeypatch.setattr(work_tickets, "GitHub", CheckPages(fail=True))
    door = PagedChecks(answers(checkout), retro.GhDoor(checkout, REPO, REPO))
    found = retro.collect(checkout, 30, door, REPO, "main", "origin/main", NOW)
    assert found is not None

    check = {item.name: item for item in found.checks}["check"]
    assert check.checked == 2 and check.broken == [{"item": "#23", "what": "check failure"}]
    assert check.unknown == [{"item": "#21", "what": "its check runs were not read whole "
                                                     "(page 2 failed: gh api failed: HTTP 502)"}]
    lines = retro.collect_lines(found)
    assert any(line.endswith("broken 1 of 2; unknown 1") for line in lines)
    assert "  - #21 unknown: its check runs were not read whole " \
           "(page 2 failed: gh api failed: HTTP 502)" in lines

    assert retro.whole_runs([{"total_count": 101, "check_runs": [run("success", None)] * 30}]) \
        == retro.Unread("30 of 101 check runs read")
    saved = tmp_path / "answers"
    saved.mkdir()
    (saved / "checks-21.json").write_text(json.dumps(
        {"total_count": 2, "check_runs": [run("success", "2026-11-02T09:50:00Z")]}), encoding="utf-8")
    landing = retro.pull_of(pull(21, "land/feat/a", "", "2026-11-02T10:00:00Z"))
    assert retro.FileDoor(saved, REPO, REPO).checks(landing) == retro.Unread("1 of 2 check runs read")


def test_the_rule_checks_skip_releases_follow_landings_and_read_every_closing_line(checkout):
    """Retro #2067 finding 3: a release landing names no work issue and the work-issue rule skips
    it, as it skips an authorized fix's landing; a landing that names none of its own lands what the work pull request its marker names
    names; a pull request that closes several issues on `Closes` lines carries the field report
    of each."""
    given = answers(checkout)
    by = {item["number"]: item for item in given["pulls.json"]}
    by[25]["head"]["ref"] = f"{work_tickets.RELEASE_LANDING}v2.0.0"
    by[25]["body"] = "Release v2.0.0\n\nRelease-kind: minor\n"
    by[21]["body"] = ("Lands https://github.com/owner/repo/pull/22, whose description is the "
                      "field report.\n\n<!-- se:field-report-in 22 -->\n")
    first_line, rest = by[24]["body"].split("\n", 1)
    by[24]["body"] = f"{first_line}\n\nCloses #12\nCloses #14\n{rest}"
    found = collected(checkout, given)
    checks = {check.name: check for check in found.checks}

    assert checks["work-issue"].checked == 2 and checks["work-issue"].kept
    assert checks["field-report"].kept

    by[22]["body"] = by[22]["body"].replace(f"Fixes {issue_url(11)}\n", "").replace(
        "<!-- se:field-report -->\n", "<!-- se:field-report -->\n**Work issue:** none, authorized fix\n")
    work_issue = {check.name: check for check in collected(checkout, given).checks}["work-issue"]
    assert work_issue.checked == 1 and work_issue.kept
    issues = {item.number: item for item in found.issues}
    assert (issues[11].landing_pull, issues[11].report_pull) == (21, 22)
    assert (issues[14].landing_pull, issues[14].report_pull) == (23, 24)


def test_a_landing_naming_a_closed_or_foreign_issue_breaks_the_work_issue_check(checkout):
    given = answers(checkout)
    commit = shas(checkout)["Tidy up (#25)"]
    given["pulls.json"][4] = pull(25, "chore/c", "Refs #3", "2026-11-03T11:00:00Z", commit, "Tidy up")
    broken = {check.name: check for check in collected(checkout, given).checks}["work-issue"].broken
    assert broken == [{"item": "#25", "what": "names #3, closed before the pull request merged"}]
    given["pulls.json"][4] = pull(25, "chore/c", "Refs #15", "2026-11-03T11:00:00Z", commit, "Tidy up")
    broken = {check.name: check for check in collected(checkout, given).checks}["work-issue"].broken
    assert broken == [{"item": "#25", "what": "names #15, which is not labelled work"}]


def test_without_a_closed_retro_the_window_is_the_whole_history(checkout):
    """No retro issue has closed: the window starts at the project's first issue, whatever retro
    issue is open, this one among them, so a first retro collects every landed issue."""
    given = answers(checkout)
    given["issues.json"] = [item for item in given["issues.json"] if item["number"] != 5]
    given["open-issues.json"] = [
        {**issue(30, "docs/retro-20261105", None), "state": "open",
         "created_at": "2026-11-05T00:00:00Z"},
        {**issue(31, "retro: fleet 20261106", None, labels=("retro",)), "state": "open",
         "createdAt": "2026-11-06T13:00:00Z"},
        {**issue(29, "feat/open", None), "state": "open", "created_at": "2026-10-01T00:00:00Z"}]
    found = collected(checkout, given)

    assert window(found) == retro.Window(30, None, None, "2026-11-12T12:00:00Z", retro.HISTORY)
    assert [item.number for item in found.issues] == [3, 11, 12, 13, 14]
    assert [item.number for item in found.issues if item.landed] == [11, 12]
    assert found.previous is None
    checks = {check.name: check for check in found.checks}
    assert (checks["work-issue"].checked, checks["outside-pr"].checked) == (3, 5)
    assert "the whole history up to 2026-11-12T12:00:00Z; no retro has run" in (
        retro.draft(found))


def test_since_narrows_the_window_and_the_rule_checks(checkout):
    """`--since` starts the window at its date: the work issues closed, the landings merged and the
    commits made after it alone; the previous retro is still the last closed one."""
    whole = {check.name: check for check in collected(checkout).checks}
    found = collected(checkout, since=retro.since_of("2026-11-03"))

    assert window(found) == retro.Window(30, "2026-11-03T00:00:00Z", None, "2026-11-12T12:00:00Z",
                                         retro.GIVEN)
    assert [item.number for item in found.issues] == [12, 13, 14]
    checks = {check.name: check for check in found.checks}
    assert {name: (whole[name].checked, checks[name].checked) for name in checks} == {
        "work-issue": (3, 2), "check": (3, 2), "outside-pr": (4, 3), "field-report": (3, 2)}
    assert checks["work-issue"].broken == whole["work-issue"].broken  # #25 merged 3 Nov
    assert found.previous["retro"] == 5
    assert "after 2026-11-03T00:00:00Z, as --since gives" in retro.draft(found)

    found = collected(checkout, since=retro.since_of("2026-11-04T11:00:00+00:00"))
    assert [item.number for item in found.issues] == [14]
    assert {check.name: check.checked for check in found.checks} == {
        "work-issue": 0, "check": 0, "outside-pr": 0, "field-report": 1}
    with pytest.raises(work_tickets.QueueError, match="--since 3 Nov: give a date"):
        retro.since_of("3 Nov")


def test_retro_starts_the_window_where_that_retro_started(checkout):
    given = answers(checkout)
    given["issues.json"].append({**issue(4, "docs/retro-20261015", "2026-10-15T00:00:00Z"),
                                 "created_at": "2026-10-14T00:00:00Z"})
    given["comments-4.json"] = [{"body": posted(4, {"sizes": {"closed": 2}})}]

    found = collected(checkout, given, retro=4)
    assert window(found) == retro.Window(30, "2026-10-14T00:00:00Z", 4, "2026-11-12T12:00:00Z",
                                         retro.STARTED_RETRO)
    assert [item.number for item in found.issues] == [11, 12, 13, 14]
    assert found.previous == {"retro": 4, "sizes": {"closed": 2}, "findings": []}
    with pytest.raises(work_tickets.QueueError, match="--retro 11: #11 is no closed retro issue"):
        collected(checkout, given, retro=11)
    parsed = retro.make_parser().parse_args(["collect", "30", "--retro", "4"])
    assert (parsed.since_retro, parsed.since) == (4, None)
    with pytest.raises(SystemExit):
        retro.make_parser().parse_args(["collect", "30", "--retro", "4", "--since", "2026-11-01"])


def test_the_countdown_counts_the_landings_as_collect_does_from_the_lists(checkout):
    """The countdown of the next retro (the start's work check, the filing check) counts the landings of the
    work since retro #5 started as collect counts them, from the lists alone; a retro started
    since then resets it."""
    door = FakeDoor(answers(checkout))
    found = retro.countdowns(door, REPO, "main", checkout, NOW)
    assert found["retro"].landed == collected(checkout).sizes["landed"] == 2
    assert (found["retro"].since_run, found["retro"].count, found["retro"].due) == (5, 2, True)
    assert found["retro"].reason == "11 days since the last retro with 2 came back (due after 7 days)"
    assert door.reads == ["open-issues.json", "issues.json", "pulls.json"]

    given = answers(checkout)
    given["issues.json"].append(issue(31, "docs/retro-20261105", "2026-11-05T00:00:00Z",
                                      labels=("retro",)))
    found = retro.countdowns(FakeDoor(given), REPO, "main", checkout, NOW)
    assert (found["retro"].since_run, found["retro"].landed, found["retro"].due) == (31, 0, False)


# What counts, the min gap and the settings' ranges are the review trigger's, tested where it
# lives: components/review-due/review_test.go (the door's fake, tests/fake_review_due.py, is held
# to it by tests/test_review_door.py).


def test_the_settings_are_the_triggers_over_se_toml(tmp_path):
    """The countdowns' settings are se.toml [retro] and [overhaul] over the trigger's built-ins:
    retro 7% and overhaul 3% of the time, together 10%; the trigger refuses budgets over that."""
    assert retro.settings(tmp_path, "retro") == {"due_after": 20, "days": 7, "budget": 7}
    assert retro.settings(tmp_path, "overhaul") == {"due_after": 3, "days": 30, "budget": 3}
    (tmp_path / "se.toml").write_text("[retro]\ndue_after = 4\ndays = 0\n"
                                      "[overhaul]\ndue_after = 0\ndays = 14\n", encoding="utf-8")
    assert retro.settings(tmp_path, "retro") == {"due_after": 4, "days": 0, "budget": 7}
    assert retro.settings(tmp_path, "overhaul") == {"due_after": 0, "days": 14, "budget": 3}
    (tmp_path / "se.toml").write_text("[retro]\nbudget = 8\n", encoding="utf-8")
    with pytest.raises(retro.QueueError, match="take 11% together; reviews may take at most 10%"):
        retro.settings(tmp_path, "retro")


def test_due_prints_each_countdown_and_without_gh_its_plan(checkout, tmp_path, monkeypatch, capsys):
    monkeypatch.setattr(work_tickets, "hand_off", lambda: True)
    assert retro.main(["due", "--repo", REPO, "--worktree", str(checkout)]) == 0
    out = capsys.readouterr().out
    assert "GitHub plan: the retro and overhaul countdowns" in out
    assert "list_issues" in out and "list_pull_requests" in out
    answers_dir = tmp_path / "answers"
    answers_dir.mkdir()
    given = answers(checkout)
    for name in ("issues.json", "open-issues.json", "pulls.json"):
        (answers_dir / name).write_text(json.dumps(given[name]), encoding="utf-8")
    for item in given["issues.json"]:
        (answers_dir / f"issue-{item['number']}.json").write_text(json.dumps(item), encoding="utf-8")
    assert retro.main(["due", "--answers", str(answers_dir), "--repo", REPO,
                       "--worktree", str(checkout)]) == 0
    lines = capsys.readouterr().out.splitlines()
    assert lines[0].startswith("retro: 2 (2 landed, 0 failed) since #5 started ")
    assert "days since the last retro with 2 came back (due after 7 days)" in lines[0]
    assert lines[1].startswith("overhaul: 1 retros closed in the whole history")


def test_due_file_files_only_the_due_run(checkout, tmp_path, monkeypatch, capsys):
    """`retro.py due --file` files the due run and nothing else, the retro first where both are;
    nothing while a run is open or none is due (work issue "one-retro-trigger-logic")."""
    filed = []
    monkeypatch.setattr(retro, "file_new", lambda root, repo: filed.append("retro") or "Filed retro\n")
    monkeypatch.setattr(retro.sibling("overhaul"), "file_new",
                        lambda root, repo: filed.append("overhaul") or "Filed overhaul\n")
    answers_dir = tmp_path / "answers"
    answers_dir.mkdir()
    given = answers(checkout)

    def due(opened=()) -> str:
        for name in ("issues.json", "pulls.json"):
            (answers_dir / name).write_text(json.dumps(given[name]), encoding="utf-8")
        (answers_dir / "open-issues.json").write_text(json.dumps(list(opened)), encoding="utf-8")
        for item in given["issues.json"]:
            (answers_dir / f"issue-{item['number']}.json").write_text(json.dumps(item), encoding="utf-8")
        assert retro.main(["due", "--file", "--answers", str(answers_dir), "--repo", REPO,
                           "--worktree", str(checkout)]) == 0
        return capsys.readouterr().out.splitlines()[-1]

    assert due() == "Filed retro" and filed == ["retro"]  # 11 days since #5 with 2 came back
    filed.clear()
    open_retro = {**issue(31, "retro-due-20261112", None, labels=("retro",)), "state": "open",
                  "created_at": "2026-11-12T00:00:00Z"}
    assert due([open_retro]) == "Filed nothing: retro #31 is open." and filed == []
    (checkout / "se.toml").write_text("[retro]\ndays = 0\n[overhaul]\ndue_after = 0\ndays = 0\n",
                                      encoding="utf-8")
    assert due() == "Filed nothing: no retro or overhaul is due." and filed == []


def test_the_countdown_lines_are_the_retro_due_snippet_as_due_printed_them():
    """templates/retro-due.md shapes `retro due`: each state of a countdown keeps its line."""
    def countdown(kind, **changes):
        return retro.Countdown(**{"kind": kind, "since": "2026-11-01", "since_run": 30, "landed": 10,
                                  "failed": 2, "count": 12, "due_after": 10, "days": 14,
                                  "elapsed_days": 23, "due": False, "reason": "", "open": [],
                                  **changes})
    assert retro.countdown_lines({"retro": countdown("retro", due=True, reason="12 came back"),
                                  "overhaul": countdown("overhaul", count=2, since=None, since_run=None)}) == [
        "retro: 12 (10 landed, 2 failed) since #30 started 2026-11-01, 23 days; due: 12 came back",
        "overhaul: 2 retros closed in the whole history, 23 days; not due"]
    assert retro.countdown_lines({"retro": countdown("retro", open=[31, 32]),
                                  "overhaul": countdown("overhaul", count=0)}) == [
        "retro: 12 (10 landed, 2 failed) since #30 started 2026-11-01, 23 days; open: #31, #32",
        "overhaul: 0 retros closed since #30 started 2026-11-01, 23 days; not due"]
    lines = retro.countdown_lines({"retro": countdown("retro"), "overhaul": countdown("overhaul")})
    assert retro.sibling("interfaces").read(retro.DUE_TEMPLATE, "\n".join(lines))["overhaul_days"] == "23"


@pytest.mark.distinct("asserts the draft's text and block")
def test_the_draft_ends_in_the_block_that_parses_back(checkout):
    found = collected(checkout)
    text = retro.draft(found)

    assert "# Retro draft for #30\n" in text
    assert (template_door.marked_version(retro.TEMPLATE_NAME, text)
            == template_door.show(retro.TEMPLATE_NAME, **template_door.OWN)["version"])
    assert "| landed | 2 | 5 |" in text
    assert "| #11 feat/a | 1 | 1 | 35.4 s | #22 |" in text
    assert "- **check**: " in text and "broken 1 of 3\n  - #23: check failure" in text
    assert "#### What goes badly, each with its moment in the log?\n\n- #11: a slow fixture" in text
    assert ("### Planning misses\n\nWhat the field reports did not deliver:\n\n- #11: The live run "
            "against GitHub") in text
    assert text.rstrip().endswith("```")
    block = retro.read_block(text)
    assert block == json.loads(json.dumps(found.data()))
    assert block["version"] == retro.BLOCK_VERSION and block["sizes"]["landed"] == 2
    assert {check["name"]: check["kept"] for check in block["rule_checks"]} == {
        "work-issue": False, "check": False, "outside-pr": False, "field-report": False}


def test_an_expectation_found_mid_work_is_counted_as_a_planning_miss():
    """Requirement 6 of the expectations work: a "Not delivered" item that opens with
    `Expectation:` is a need found mid-work from another module, counted as a planning miss."""
    entries = [(11, "Expectation: numbers of counter, to total the tally"), (12, "The live run"),
               (13, "Expectation: issue-close of github")]
    assert retro.expectation_miss_lines(entries) == [
        "", "Expectations found mid-work, each a planning miss: 2 (#11, #13); its design named no "
        "interface the work needed (work model \"Expectations between modules\")."]
    assert retro.expectation_miss_lines(entries[1:2]) == []


def run_line(start: str, wall: float, issue: int) -> dict:
    return {"command": "work_tickets.py integrate", "start": start, "wall_seconds": wall,
            "gh_calls": 3, "gh_refusals": 0, "gh_wait_seconds": 0.0, "exit_code": 0, "issue": issue}


def test_the_window_counts_a_partial_landing_as_a_failure(checkout):
    """SE#2006: a partial landing closes its issue without the `escalated` label, and the retro
    still counts it as a failure, one escalation."""
    given = answers(checkout)
    given["issues.json"][3] = issue(12, "feat/b", "2026-11-03T12:00:00Z")
    pulls = given["pulls.json"]
    pulls[3] = {**pulls[3], "body": pulls[3]["body"].replace("**Result:** complete",
                                                             "**Result:** partial")}
    assert "**Result:** partial" in pulls[3]["body"]
    by = {item.number: item for item in collected(checkout, given).issues}
    assert (by[12].landed, by[12].escalations) == (True, 1)


def test_collect_reads_metrics_back_from_the_landings_and_counts_a_run_once(
        checkout, tmp_path, monkeypatch):
    """A cloud integrator's line survives only in its landing's description (#23's); a run the
    local file holds too (#21's) counts once, by its finished local line; a local line before the
    window is not the window's."""
    given = answers(checkout)
    landed_a = run_line("2026-11-02T09:00:00Z", 40.0, 11)
    landed_b = run_line("2026-11-03T09:00:00Z", 50.0, 12)
    for item, line in zip((given["pulls.json"][0], given["pulls.json"][2]), (landed_a, landed_b)):
        item["body"] = item["body"] + "\n" + work_tickets.metrics.text(line) + "\n"
    finished_a = {**landed_a, "wall_seconds": 95.0}
    local_only = {**run_line("2026-11-05T09:00:00Z", 10.0, 0), "command": "work_tickets.py sync"}
    before = run_line("2026-10-20T09:00:00Z", 70.0, 3)
    local = tmp_path / "metrics.jsonl"
    local.write_text("".join(json.dumps(line) + "\n" for line in (before, finished_a, local_only)),
                     encoding="utf-8")
    monkeypatch.setenv("SE_METRICS", str(local))

    found = collected(checkout, given)

    assert found.runs == [finished_a, landed_b, local_only]
    assert found.data()["metrics"] == {"landings": 2, "local": 2, "runs": 3}
    text = retro.draft(found)
    assert "3 runs: 2 from the landing pull requests, 2 from $SE_METRICS, each run once." in text
    assert "work_tickets.py integrate: 2 runs, 145.0 s wall, 6 GitHub calls" in text


def test_no_absolute_local_path_or_address_appears_in_a_collected_draft(checkout, tmp_path,
                                                                        monkeypatch):
    """retro #1810 finding 19: collect wrote the machine's metrics path into the draft; field
    reports quote the paths and addresses of the machines they ran on. The draft names the
    metrics file as `~/.se/metrics.jsonl` and shows every home folder as `~`."""
    monkeypatch.delenv("SE_METRICS", raising=False)
    home = str(Path.home())
    other = "/".join(("", "Users", "alice", "x"))  # built here, as the public check refuses it
    address = "@".join(("alice", "corp-mail.net"))
    # windows-parity: a field report's text, which quotes a path as its machine wrote it
    quoted = (f"Ran `{home}/SE/scripts/x.py`, then `/home/user/SE` and `{other}`; "
              f"mailed {address}.")
    given = answers(checkout)
    given["pulls.json"][1]["body"] = report(answered(goes_badly=quoted, wished_tool=WISHED),
                                            "None").replace(issue_url(0), issue_url(11))
    window = collected(checkout, given)
    monkeypatch.setattr(retro, "collect", lambda *arguments: window)
    monkeypatch.setattr(retro, "breaking_releases", lambda root: None)
    monkeypatch.setattr(retro.work_tickets, "resolve_repo", lambda root, repo: REPO)
    monkeypatch.setattr(retro.work_tickets, "hand_off", lambda: True)
    for flag in ([], ["--json"]):
        out = tmp_path / f"draft{len(flag)}.md"
        args = retro.make_parser().parse_args(["collect", "30", "--out", str(out), *flag])
        args.worktree = str(checkout)
        assert retro.run_collect(args) == 0
        text = out.read_text(encoding="utf-8")
        for local in (home, "/home/", "/Users/", "/root/", "alice@"):
            assert local not in text, (flag, local)
        assert "Ran `~/SE/scripts/x.py`, then `~/SE` and `~/x`" in text.replace("\\", "")
    assert "from ~/.se/metrics.jsonl, each run once." in (tmp_path / "draft0.md").read_text(
        encoding="utf-8")


def test_a_block_that_is_not_json_is_refused():
    assert retro.read_block("No block here.") is None
    with pytest.raises(work_tickets.QueueError, match="is not JSON"):
        retro.read_block(f"{retro.BLOCK_MARKER}\n```yaml\nsizes: [\n```\n")


def test_without_gh_the_plans_are_printed_and_the_answers_read(checkout, tmp_path, monkeypatch,
                                                                capsys):
    monkeypatch.setattr(work_tickets, "hand_off", lambda: True)
    directory, out = tmp_path / "answers", tmp_path / "retro-30.md"
    directory.mkdir()
    command = ["collect", "30", "--answers", str(directory), "--out", str(out), "--repo", REPO,
               "--worktree", str(checkout)]
    given = hosts_answers(answers(checkout))

    assert retro.main(command) == 0
    first = capsys.readouterr().out
    assert "GitHub plan: the window of retro #30" in first
    # The retro issue itself first, for its kind (issue_kinds.check), then the window.
    assert '1. issue_read {"issue_number": 30, "method": "get"' in first
    # The open issues next: where the window starts is the review trigger's, over every run.
    assert '2. list_issues {"owner": "owner", "perPage": 100, "repo": "repo", "state": "OPEN"}' in first
    assert '3. list_issues {"owner": "owner", "perPage": 100, "repo": "repo", "state": "CLOSED"}' in first
    assert "4. list_pull_requests" in first and first.count("issue_read") == 1
    assert f"Then: retro.py collect 30 --answers {directory} --out {out}" in first
    for name in ("issues.json", "pulls.json", "open-issues.json"):
        (directory / name).write_text(json.dumps(given[name]), encoding="utf-8")
    (directory / "issue-30.json").write_text(json.dumps(given["issue-30.json"]), encoding="utf-8")

    assert retro.main(command) == 0
    retros = capsys.readouterr().out
    assert '1. issue_read {"issue_number": 5, "method": "get"' in retros and "#11" not in retros
    (directory / "issue-5.json").write_text(json.dumps(given["issue-5.json"]), encoding="utf-8")

    assert retro.main(command) == 0
    window = capsys.readouterr().out
    assert '"issue_number": 11, "method": "get"' in window
    assert '"issue_number": 3,' not in window  # not updated since retro #5 closed
    for name in ("issue-11.json", "issue-12.json", "issue-13.json", "issue-14.json"):
        (directory / name).write_text(json.dumps(given[name]), encoding="utf-8")

    assert retro.main(command) == 0
    second = capsys.readouterr().out
    assert '"issue_number": 11, "method": "get_comments"' in second
    assert '"method": "get_check_runs", "owner": "owner", "pullNumber": 23' in second
    assert f"save the answers of all pages as one JSON list to {directory / 'checks-23.json'}" in second
    assert not out.exists()
    for name, answer in given.items():
        (directory / name).write_text(json.dumps(answer), encoding="utf-8")

    assert retro.main(command) == 0
    assert "Wrote the retro draft of #30" in capsys.readouterr().out
    assert retro.read_block(out.read_text(encoding="utf-8"))["sizes"]["closed"] == 4


def hosts_answers(given: dict[str, object]) -> dict[str, object]:
    """`given` as the host's GitHub tools answer: list_issues names no close time or reason
    and its labels as strings (issue_read get names both), list_pull_requests no merge commit."""
    shaped = dict(given)
    listed = []
    for item in given["issues.json"]:
        updated = "2026-10-01T00:00:00Z" if item["number"] == 3 else item["closed_at"]
        listed.append({"number": item["number"], "title": item["title"], "state": "CLOSED",
                       "labels": [label["name"] for label in item["labels"]],
                       "updated_at": updated})
        shaped[f"issue-{item['number']}.json"] = item
    shaped["issues.json"] = [{"issues": listed, "pageInfo": {"hasNextPage": False}}]
    shaped["pulls.json"] = [{key: value for key, value in item.items()
                             if key != "merge_commit_sha"} for item in given["pulls.json"]]
    return shaped


def test_without_merge_commits_a_squash_matches_by_its_title_and_merge_time(checkout):
    given = hosts_answers(answers(checkout))
    checks = {check.name: check for check in collected(checkout, given).checks}
    assert checks["outside-pr"].checked == 4 and [item["what"] for item in
                                                   checks["outside-pr"].broken] == [
        "Hotfix pushed by hand"]
    for item in given["pulls.json"]:
        item["merged_at"] = item["merged_at"] and "2026-11-05T00:00:00Z"
    checks = {check.name: check for check in collected(checkout, given).checks}
    assert len(checks["outside-pr"].broken) == 4


def test_the_gh_door_reads_every_page_and_leaves_out_pull_requests(monkeypatch):
    calls = []

    class FakeGitHub:
        def __init__(self, root, repo):
            self.repo = repo

        def api(self, path):
            calls.append(path)
            if path.endswith("page=1"):
                return [{"number": n} for n in range(100)]
            return [{"number": 100}, {"number": 101, "pull_request": {}}]

    monkeypatch.setattr(work_tickets, "GitHub", FakeGitHub)
    monkeypatch.setattr(retro.GhDoor, "PAGE", 100)
    door = retro.GhDoor(Path("."), REPO, REPO)

    assert [item["number"] for item in door.closed_issues()][-2:] == [99, 100]
    assert calls == ["issues?state=closed&per_page=100&page=1",
                     "issues?state=closed&per_page=100&page=2"]


def run_item(number: int, title: str, created: str, closed: str = "", updated: str = "",
             labels: tuple[str, ...] = ("work",), reason: str = "completed") -> dict:
    """An issue as the REST API lists it: closed at `closed`, else open."""
    return {"number": number, "title": title, "state": "closed" if closed else "open",
            "created_at": created, "closed_at": closed or None,
            "updated_at": updated or closed or created, "state_reason": reason if closed else None,
            "labels": [{"name": name} for name in labels], "body": ""}


def run_pull(number: int, issue: int, merged: str, updated: str = "") -> dict:
    return {"number": number, "title": f"feat/n{issue}", "body": f"Fixes #{issue}",
            "base": {"ref": "main"}, "head": {"ref": f"feat/n{issue}", "sha": f"{number:040d}"},
            "merged_at": merged or None, "updated_at": updated or merged, "merge_commit_sha": None}


def run_history() -> dict[str, list[dict]]:
    """Two retros (#1, #4) and an overhaul (#2) between them, and a retro named by its title
    alone (#14) after the overhaul. #6 closed after retro #4 started but its landing merged just
    before; #9 closed long ago and was commented on since; #8
    escalated, #10 closed as not planned; #3, #5 and #11 lie before the cut-off."""
    return {
        "closed": [
            run_item(1, "docs/retro-20261001", "2026-10-01T00:00:00Z", "2026-10-02T00:00:00Z",
                     labels=("retro",)),
            run_item(2, "overhaul-20261010", "2026-10-10T00:00:00Z", "2026-10-12T00:00:00Z",
                     labels=("discovery",)),
            run_item(3, "feat/n3", "2026-10-03T00:00:00Z", "2026-10-05T00:00:00Z"),
            run_item(4, "docs/retro-20261101", "2026-11-01T00:00:00Z", "2026-11-03T00:00:00Z",
                     labels=("retro",)),
            run_item(5, "feat/n5", "2026-10-15T00:00:00Z", "2026-10-20T00:00:00Z"),
            run_item(6, "feat/n6", "2026-10-30T00:00:00Z", "2026-11-01T01:00:00Z"),
            run_item(7, "feat/n7", "2026-11-04T00:00:00Z", "2026-11-05T00:00:00Z"),
            run_item(8, "feat/n8", "2026-10-25T00:00:00Z", "2026-11-06T00:00:00Z",
                     labels=("work", "escalated")),
            run_item(9, "feat/n9", "2026-08-20T00:00:00Z", "2026-09-01T00:00:00Z",
                     "2026-11-07T00:00:00Z"),
            run_item(10, "feat/n10", "2026-11-02T00:00:00Z", "2026-11-08T00:00:00Z",
                     reason="not_planned"),
            run_item(11, "Not a work issue", "2026-07-01T00:00:00Z", "2026-08-01T00:00:00Z",
                     labels=()),
            run_item(14, "docs/retro-20261018", "2026-10-18T00:00:00Z", "2026-10-19T00:00:00Z",
                     labels=()),
        ],
        "open": [run_item(12, "feat/n12", "2026-11-02T00:00:00Z", updated="2026-11-09T00:00:00Z",
                          labels=("work", "escalated")),
                 run_item(13, "feat/n13", "2026-11-09T00:00:00Z")],
        "pulls": [run_pull(103, 3, "2026-10-05T00:00:00Z"),
                  run_pull(105, 5, "2026-10-20T00:00:00Z"),
                  run_pull(106, 6, "2026-10-31T23:00:00Z"),
                  run_pull(107, 7, "2026-11-05T00:00:00Z"),
                  run_pull(108, 9, "2026-09-01T00:00:00Z"),
                  run_pull(199, 11, "", "2026-07-01T00:00:00Z")],
    }


def newest_first(items: list[dict]) -> list[dict]:
    return sorted(items, key=lambda item: item["updated_at"], reverse=True)


class WholeDoor:
    """A door with no cut-off read over `history`: every list whole, as FileDoor reads it."""

    def __init__(self, history: dict[str, list[dict]]) -> None:
        self.history, self.missing, self.read = history, [], {"issues": [], "pulls": []}

    def closed_issues(self):
        self.read["issues"] += [item["number"] for item in self.history["closed"]]
        return list(self.history["closed"])

    def open_issues(self):
        return list(self.history["open"])

    def pulls(self):
        self.read["pulls"] += [item["number"] for item in self.history["pulls"]]
        return list(self.history["pulls"])

    def issue(self, number):
        return next(item for item in self.history["closed"] if item["number"] == number)


class CutOffDoor(WholeDoor):
    """The same history with the cut-off reads (retro.CUT_OFF_READS), as GitHub answers them:
    newest update first and by label; records what it handed over."""

    def until(self, kind: str, items: list[dict], stop) -> list[dict]:
        found = []
        for item in newest_first(items):
            if stop(item):
                break
            self.read[kind].append(item["number"])
            found.append(item)
        return found

    def closed_issues_until(self, stop):
        return self.until("issues", self.history["closed"], stop)

    def closed_issues_labelled(self, label):
        return [item for item in self.history["closed"] if label in retro.label_names(item)]

    def pulls_until(self, stop):
        return self.until("pulls", self.history["pulls"], stop)


def counted(countdown: retro.Countdown) -> retro.Countdown:
    """A countdown without its min gap: the gap reads every run of the kind, and the cut-off read
    finds a run older than the cut-off by its label alone, so retro #14, named by its title
    alone, feeds only the whole read's gap."""
    return dataclasses.replace(countdown, min_gap_days=0.0, shares=[])


def overhaul_off(root: Path) -> None:
    (root / "se.toml").write_text("[overhaul]\ndue_after = 0\ndays = 0\n", encoding="utf-8")


def test_the_cut_off_read_gives_the_countdowns_of_the_whole_read(tmp_path):
    """On one history with two retros and an overhaul, the cut-off read stops the closed issues
    at the older of the newest retro's and overhaul's starts and the pull requests at the newest
    retro's, read on past it for #6's landing, merged just before retro #4 started: the
    countdowns are those of the whole read. With the overhaul countdown off, the issues stop at
    the retro's start, and the retro countdown is the whole read's; the overhaul's, off, counts
    the retros the label read finds (docs/fleet.md "Retro due")."""
    whole, cut = WholeDoor(run_history()), CutOffDoor(run_history())
    expected = retro.countdowns(whole, REPO, "main", tmp_path, NOW)
    found = retro.countdowns(cut, REPO, "main", tmp_path, NOW)
    assert found == expected
    assert (found["retro"].since_run, found["retro"].landed, found["retro"].failed) == (4, 2, 2)
    assert (found["overhaul"].since_run, found["overhaul"].count) == (2, 2)
    assert cut.read == {"issues": [10, 9, 8, 7, 4, 6, 5, 14, 2], "pulls": [107, 106]}
    assert len(whole.read["issues"]) == 12 and len(whole.read["pulls"]) == 6

    overhaul_off(tmp_path)
    cut = CutOffDoor(run_history())
    found = retro.countdowns(cut, REPO, "main", tmp_path, NOW)
    expected = retro.countdowns(WholeDoor(run_history()), REPO, "main", tmp_path, NOW)
    assert counted(found["retro"]) == counted(expected["retro"])
    assert (found["overhaul"].due, expected["overhaul"].due) == (False, False)
    assert (found["overhaul"].count, expected["overhaul"].count) == (1, 2)
    assert cut.read == {"issues": [10, 9, 8, 7, 4, 6], "pulls": [107, 106]}


def test_with_no_run_yet_the_cut_off_read_reads_the_whole_history(tmp_path):
    """Where no retro exists, nothing bounds what can count: every closed issue and pull request
    is read, with the countdowns of the whole read. Where retros exist but no overhaul, the read
    stops at the newest retro's start and the overhaul countdown counts the retros found by their
    label: the whole read's, as long as each older retro carries it."""
    history = run_history()
    history["closed"] = [item for item in history["closed"] if item["number"] not in (1, 2, 4, 14)]
    cut = CutOffDoor(history)
    found = retro.countdowns(cut, REPO, "main", tmp_path, NOW)
    assert found == retro.countdowns(WholeDoor(history), REPO, "main", tmp_path, NOW)
    assert found["retro"].since_run is None and found["overhaul"].since_run is None
    assert sorted(cut.read["issues"]) == [3, 5, 6, 7, 8, 9, 10, 11]
    assert sorted(cut.read["pulls"]) == [103, 105, 106, 107, 108, 199]

    history = run_history()
    history["closed"] = [item for item in history["closed"] if item["number"] != 2]
    cut = CutOffDoor(history)
    found = retro.countdowns(cut, REPO, "main", tmp_path, NOW)
    expected = retro.countdowns(WholeDoor(history), REPO, "main", tmp_path, NOW)
    assert counted(found["retro"]) == counted(expected["retro"])
    assert cut.read["issues"] == [10, 9, 8, 7, 4, 6]
    assert (found["overhaul"].count, expected["overhaul"].count) == (2, 3)

    next(item for item in history["closed"] if item["number"] == 14)["labels"] = [{"name": "retro"}]
    found = retro.countdowns(CutOffDoor(history), REPO, "main", tmp_path, NOW)
    assert found == retro.countdowns(WholeDoor(history), REPO, "main", tmp_path, NOW)
    assert found["overhaul"].count == 3

class FakeRelay:
    """kern's relay door as the host's GitHub tools answer over `history`: list_issues in pages
    of `size` with a cursor, newest update first with orderBy, by label, without close times
    (the tools name none) and labels as names; list_pull_requests by page; issue_read whole."""

    def __init__(self, history: dict[str, list[dict]], size: int = 100) -> None:
        self.history, self.size, self.calls = history, size, []

    def ask(self, tool, arguments, note="", wait=""):
        self.calls.append((tool, dict(arguments)))
        if tool == "issue_read":
            return next(item for item in self.history["closed"]
                        if item["number"] == arguments["issue_number"])
        if tool == "list_pull_requests":
            items = self.history["pulls"]
            if arguments.get("sort") == "updated":
                items = newest_first(items)
            start = (arguments["page"] - 1) * arguments["perPage"]
            return items[start:start + arguments["perPage"]]
        items = self.history["closed" if arguments["state"] == "CLOSED" else "open"]
        if arguments.get("orderBy") == "UPDATED_AT":
            assert arguments["direction"] == "DESC"
            items = newest_first(items)
        if arguments.get("labels"):
            items = [item for item in items if set(arguments["labels"]) <= set(retro.label_names(item))]
        start = int(arguments.get("after") or 0)
        page = [{**{key: value for key, value in item.items() if key != "closed_at"},
                 "labels": retro.label_names(item)} for item in items[start:start + self.size]]
        more = start + self.size < len(items)
        return {"issues": page, "pageInfo": {"hasNextPage": more,
                                             "endCursor": str(start + self.size) if more else ""}}

    def issues(self, state):
        found, after = [], ""
        while True:
            data = self.ask("list_issues", {"state": state, "perPage": 100,
                                            **({"after": after} if after else {})})
            found += data["issues"]
            after = data["pageInfo"]["endCursor"]
            if not after:
                return found


def test_the_relay_and_gh_doors_read_cut_off_and_the_answer_files_whole(tmp_path, monkeypatch):
    """kern's relay door (ToolDoor) reads newest update first and by label, page by page up to
    where the countdowns stop it, and reads each close time its list does not name: the
    countdowns of the whole read. gh's door (GhDoor) asks the REST API sorted the same and
    stops within a page. The answer files (FileDoor) have no cut-off read and are read whole."""
    relay = FakeRelay(run_history(), size=3)
    found = retro.countdowns(retro.ToolDoor(relay), REPO, "main", tmp_path, NOW)
    assert found == retro.countdowns(WholeDoor(run_history()), REPO, "main", tmp_path, NOW)
    lists = [arguments for tool, arguments in relay.calls if tool == "list_issues"
             and arguments["state"] == "CLOSED"]
    assert [item.get("labels") for item in lists if "labels" in item] == [["retro"], ["discovery"]]
    ordered = [item for item in lists if item.get("orderBy") == "UPDATED_AT"]
    assert [item.get("after") for item in ordered] == [None, "3", "6", "9"]
    assert [arguments for tool, arguments in relay.calls if tool == "list_pull_requests"] == [
        {"state": "closed", "sort": "updated", "direction": "desc", "perPage": 100, "page": 1}]

    calls = []
    history = run_history()

    class FakeGitHub:
        def __init__(self, root, repo):
            pass

        def api(self, path):
            calls.append(path)
            if path.startswith("pulls?"):
                return newest_first(history["pulls"])
            if "labels=" in path:
                label = path.split("labels=")[1].split("&")[0]
                return [item for item in history["closed"] if label in retro.label_names(item)]
            if "state=open" in path:
                return history["open"]
            return newest_first(history["closed"]) + [{"number": 99, "pull_request": {},
                                                       "updated_at": "2026-01-01T00:00:00Z"}]

    monkeypatch.setattr(work_tickets, "GitHub", FakeGitHub)
    found = retro.countdowns(retro.GhDoor(tmp_path, REPO, REPO), REPO, "main", tmp_path, NOW)
    assert found == retro.countdowns(WholeDoor(run_history()), REPO, "main", tmp_path, NOW)
    assert "issues?state=closed&sort=updated&direction=desc&per_page=100&page=1" in calls
    assert "pulls?state=closed&sort=updated&direction=desc&per_page=100&page=1" in calls
    assert "issues?state=closed&labels=retro&per_page=100&page=1" in calls

    assert not any(hasattr(retro.FileDoor, name) for name in retro.CUT_OFF_READS)
    assert all(hasattr(door, name) for door in (retro.GhDoor, retro.ToolDoor)
               for name in retro.CUT_OFF_READS)


def long_history() -> dict[str, list[dict]]:
    """A history of 2,000 work issues, each with its landing: 1,990 closed before retro #1 closed
    on 1 Nov, and a window of 10 (#1992 to #2001) closed after it."""
    old = datetime(2025, 1, 1, tzinfo=timezone.utc).timestamp()
    stamp = lambda seconds: datetime.fromtimestamp(seconds, timezone.utc).strftime(  # noqa: E731
        "%Y-%m-%dT%H:%M:%SZ")
    closed = [run_item(1, "docs/retro-20261001", "2026-10-01T00:00:00Z", "2026-11-01T00:00:00Z",
                       labels=("retro",))]
    pulls = []
    for number in range(2, 2002):
        at = old + number * 3600 * 3 if number < 1992 else (
            datetime(2026, 11, 2, tzinfo=timezone.utc).timestamp() + number * 60)
        closed.append(run_item(number, f"feat/n{number}", stamp(at - 3600), stamp(at)))
        pulls.append(run_pull(3000 + number, number, stamp(at - 60)))
    # A landing of the window that names #5, closed long before it merged.
    pulls.append(run_pull(9000, 5, "2026-11-05T00:00:00Z"))
    return {"closed": closed, "open": [], "pulls": pulls}


class RestGitHub:
    """GitHub's REST API over `history` as work_tickets.GitHub asks it: the closed issues by
    label or updated since a time (`since`), the pull requests newest update first, pages of
    `per_page`; each item, its comments and its check runs. Records every path it answers."""

    def __init__(self, history: dict[str, list[dict]]) -> None:
        self.history, self.calls = history, []

    def __call__(self, root, repo):
        return self

    def api(self, path: str):
        self.calls.append(path)
        route, _, query = path.partition("?")
        args = dict(part.split("=", 1) for part in query.split("&") if part)
        if route == "issues" or route == "pulls":
            items = self.history["pulls" if route == "pulls" else "closed"]
            if args.get("state") == "open":
                items = self.history["open"]
            if "labels" in args:
                items = [item for item in items if args["labels"] in retro.label_names(item)]
            if "since" in args:
                items = [item for item in items
                         if retro.when(item["updated_at"]) >= retro.when(args["since"])]
            if args.get("sort") == "updated":
                items = newest_first(items)
            size, page = int(args["per_page"]), int(args["page"])
            return items[(page - 1) * size:page * size]
        parts = route.split("/")
        if parts[0] == "commits":
            pull = next(item for item in self.history["pulls"] if item["head"]["sha"] == parts[1])
            return {"check_runs": [{"name": work_tickets.CHECK_NAME, "conclusion": "success",
                                    "completed_at": pull["merged_at"]}]}
        if parts[-1] == "comments":
            return []
        kind = "pulls" if parts[0] == "pulls" else "closed"
        return next(item for item in self.history[kind] if item["number"] == int(parts[1]))


def test_collect_reads_the_window_not_the_history(checkout, monkeypatch):
    """A window of 10 work issues in a history of 2,000: gh's door (GhDoor) reads one page of the
    closed issues GitHub's `since` filter names as updated since retro #1 started, the open
    issues (the runs among them), one page of the pull requests newest update first, and one by one only the 10, their landings and the
    older #5 a landing names (its rule check needs it); the collect is the whole read's, which
    pages through all 2,000."""
    history = long_history()
    window = list(range(1992, 2002))
    gh = RestGitHub(history)
    monkeypatch.setattr(work_tickets, "GitHub", gh)
    found = retro.collect(checkout, 30, retro.GhDoor(checkout, REPO, REPO), REPO, "main",
                          "origin/main", NOW)
    assert found is not None
    assert [item.number for item in found.issues] == window
    assert all(item.landed for item in found.issues)

    lists = sorted(path for path in gh.calls if path.startswith(("issues?", "pulls?")))
    assert lists == [
        "issues?state=closed&labels=retro&per_page=100&page=1",
        "issues?state=closed&since=2026-10-01T00:00:00Z&per_page=100&page=1",
        "issues?state=open&per_page=100&page=1",
        "pulls?state=closed&sort=updated&direction=desc&per_page=100&page=1"]
    singles = {int(number) for path in gh.calls if not path.startswith(("issues?", "pulls?"))
               for number in re.findall(r"^(?:issues|pulls)/(\d+)", path)}
    checked = {int(path.split("/")[1]) - 3000 for path in gh.calls if path.startswith("commits/")}
    # #30, the collecting number, is read once to see whether it is a run (here it is no retro).
    assert singles == {1, 5, 30, *window} and checked == {6000, *window}
    broken = {check.name: check.broken for check in found.checks}["work-issue"]
    assert broken == [{"item": "#9000",
                       "what": "names #5, closed before the pull request merged"}]

    whole = RestGitHub(long_history())
    monkeypatch.setattr(work_tickets, "GitHub", whole)
    monkeypatch.setattr(retro, "WINDOW_READS", (*retro.WINDOW_READS, "a read no door has"))
    expected = retro.collect(checkout, 30, retro.GhDoor(checkout, REPO, REPO), REPO, "main",
                             "origin/main", NOW)
    assert expected is not None and found.data() == expected.data()
    assert sum(path.startswith("issues?state=closed&per_page") for path in whole.calls) == 21


LOST_REPORTS = {"name": "Lost reports", "cause": "a landing need not name a field report",
                "fix": "`integrate` refuses a landing without one",
                "home": "scripts/work_tickets.py", "home_kind": "refusal"}


OLDER_RETRO = ("- **Went well:** the fake door kept it fast.\n"
               "- **Cost time:** a slow fixture.\n"
               "- **Proposed improvement:** None.")


def test_collect_fills_cells_from_the_older_retro_bullets_and_marks_the_rest_needs_reading(
        checkout):
    """retro #1810 finding 18: 244 of 250 field reports answer in the older bullets, which
    collect did not read, so the matrix stayed blank. Collect takes them, and marks each cell no
    report answers as one to read, with the pull request to read."""
    given = answers(checkout)
    given["pulls.json"][1]["body"] = report(OLDER_RETRO, "None").replace(issue_url(0),
                                                                         issue_url(11))
    found = collected(checkout, given)
    item = next(entry for entry in found.issues if entry.number == 11)
    assert item.retro == {"goes_well": "the fake door kept it fast.",
                          "goes_badly": "a slow fixture.", "longest": "a slow fixture."}
    cells = {entry["cell"]: entry for entry in found.matrix()}
    assert len(cells) == len(work_tickets.standing_fields()) * len(found.chapters())
    assert cells["goes_well/1"]["source"] == retro.FIELD_REPORT
    assert cells["goes_well/1"]["answer"] == "#11: the fake door kept it fast."
    assert cells["real_use/1"] == {
        "cell": "real_use/1", "question": "real_use", "chapter": 1,
        "source": retro.NEEDS_READING, "answered": [], "none": [],
        "read": [{"issue": 11, "pull": 22}], "answer": ""}
    assert cells["start_stop/1"]["source"] == retro.NEEDS_READING, "an empty bullet answers none"
    assert cells["real_use/2"] == {**cells["real_use/2"], "source": retro.FIELD_REPORT,
                                   "none": [12], "answer": "none"}
    assert cells["real_use/3"]["source"] == retro.NO_SOURCE
    assert cells["real_use/3"]["answer"].startswith("no evidence: ")
    text = retro.draft(found)
    assert "| What goes well, and what makes it go well? | #11 | #12 none | no-source |" in text
    assert "| `real_use/1` | #11 (pull request #22) |" in text
    with pytest.raises(work_tickets.QueueError, match="cell real_use/1 has no answer: read #11"):
        retro.judged(fill_steps(text), 30)
    block = {"matrix": judged_matrix(found.matrix())}
    lines = retro.read_cell_lines(block)
    assert "- `real_use/1`: The pull request's comments name no friction." in lines
    assert not any("goes_well/1" in line for line in lines), "a report's answer is drafted already"


def test_the_retro_agent_fills_every_needs_reading_cell_and_takes_a_report_s_answer():
    agent = (Path(__file__).resolve().parents[1] / "guidance" / "work" / "retro" / "01-procedure.md").read_text(
        encoding="utf-8")
    assert "Fill every cell of the matrix before you judge." in agent
    assert "take it as it stands and do not redo\n   the analysis" in agent
    assert all(name in agent for name in (retro.FIELD_REPORT, retro.NEEDS_READING, "`cells`"))


def test_a_field_report_written_on_windows_answers_as_one_written_anywhere(checkout):
    """Field reports delivered from Windows end their lines in CRLF, which hid their Retro
    section from collect."""
    given = answers(checkout)
    body = report(OLDER_RETRO, "None").replace(issue_url(0), issue_url(11))
    given["pulls.json"][1]["body"] = body.replace("\n", "\r\n")
    item = next(entry for entry in collected(checkout, given).issues if entry.number == 11)
    assert item.retro["goes_well"] == "the fake door kept it fast."


def test_collect_lists_the_windows_answers_to_the_tooling_questions_so_a_gap_named_twice_shows(checkout):
    """The owner, 26 Nov: every field report says what took the longest and what tool it wished was
    present; the retro's collect lists the window's answers by question, so a gap two reports name
    stands together."""
    lines = retro.answer_lines(collected(checkout))
    names = [item["name"] for item in work_tickets.standing_fields()]
    assert names[-3:] == ["longest", "wished_tool", "tooling_starfish"]
    heading = next(item["heading"] for item in work_tickets.standing_fields() if item["name"] == "wished_tool")
    at = lines.index(f"#### {heading}")
    assert lines[at + 2:at + 4] == [f"- #11: {WISHED}", f"- #12: {WISHED}"]


# The cell the judged findings rest on: what went badly in the window's first chapter.
CELL = "goes_badly/1"


def judged_matrix(cells: list[dict]) -> list[dict]:
    """`cells` as the judge leaves them: each needs-reading cell answered from what it reads."""
    return [{**item, "answer": item["answer"] or "The pull request's comments name no friction."}
            for item in cells]


def judged_draft(checkout: Path, **changes: object) -> str:
    """The collect's draft of retro #30 with its block judged: two findings of one class, the
    second controversial; `changes` replace the judgment's lists."""
    data = collected(checkout).data()
    data["matrix"] = judged_matrix(data["matrix"])
    data.update({
        "classes": [LOST_REPORTS],
        "findings": [
            {"title": "Refuse a landing whose work issue has no field report",
             "body": "#14 closed without one.", "class": "Lost reports",
             "home": "scripts/work_tickets.py", "controversial": False, "check": "field-report",
             "others": "Gerrit and GitHub both gate a merge on its checks.", "cells": [CELL]},
            {"title": "Make the field report a rule of the rule book",
             "body": "A rule, not a habit.", "class": "Lost reports",
             "home": retro.RULE_BOOK, "controversial": True, "why": "it changes a rule",
             "others": "Gerrit and GitHub both gate a merge on its checks.", "cells": [CELL]}],
        "went_well": ["The fake door kept the tests fast."]})
    data.update(changes)
    text = fill_steps(retro.draft(collected(checkout)))
    return text[:text.rfind(retro.BLOCK_MARKER)] + retro.BLOCK_MARKER + "\n" + retro.review.fenced(
        json.dumps(data, indent=2), "yaml") + "\n"


def finding(**changes: object) -> dict:
    return {"title": "Refuse a landing whose work issue has no field report", "body": "#14.",
            "class": "Lost reports", "home": "scripts/work_tickets.py", "controversial": False,
            "cells": [CELL], **changes}


@pytest.mark.parametrize(("changes", "refusal"), [
    ({"findings": [finding(title="Refuse lost reports")]},
     'finding 1 ("Refuse lost reports") needs a title of 5 words or more'),
    ({"findings": [finding(body="")]}, "has no body"),
    ({"findings": [finding(**{"class": ""})]}, "has no class"),
    ({"findings": [finding(**{"class": "Elsewhere"})]},
     'names the class "Elsewhere", which `classes` does not'),
    ({"findings": [finding(home="")]}, "has no home: the file it changes"),
    ({"classes": [{**LOST_REPORTS, "fix": " "}], "findings": [finding()]},
     'class "Lost reports" has no fix'),
    ({"classes": [{**LOST_REPORTS, "cause": ""}], "findings": [finding()]},
     'class "Lost reports" has no cause'),
    ({"classes": [{**LOST_REPORTS, "home": ""}], "findings": [finding()]},
     'class "Lost reports" has no home'),
    ({"classes": [{**LOST_REPORTS, "home_kind": "wish"}], "findings": [finding()]},
     'class "Lost reports": home_kind is the first of the home order that holds: check, refusal'),
    ({"findings": [finding(controversial=True)]}, "is controversial without a why"),
    ({"findings": [finding(home=retro.RULE_BOOK)]}, "changes a rule (its home is the rule book)"),
    ({"findings": [finding(check="speed")]}, 'names the check "speed", which is no rule check'),
    ({"findings": [finding(issue=40)]}, "has the unknown field issue"),
    ({"went_well": []}, "`went_well` is empty: record what went well"),
    ({"findings": [finding(cells=[])]}, 'names no cells: `cells` lists the matrix cells it rests on'),
    ({"findings": [finding(cells=["goes_well/9"])]},
     "names the cell goes_well/9, which `matrix` does not hold"),
    ({"matrix": [{"cell": CELL, "answer": " ", "read": [{"issue": 14, "pull": 26}]}]},
     "cell goes_badly/1 has no answer: read #14 (pull request #26), their comments and "
     "transcripts"),
    ({"matrix": [{"cell": CELL, "answer": "no evidence: "}]},
     "cell goes_badly/1: `no evidence:` names the source it lacks"),
])
def test_file_refuses_an_incomplete_judgment_and_writes_nothing(checkout, tmp_path, monkeypatch,
                                                                changes, refusal):
    writes = []
    monkeypatch.setattr(work_tickets, "hand_off", lambda: False)
    monkeypatch.setattr(work_tickets, "run_plan", lambda plan, actions: writes.append(plan))
    draft = tmp_path / "draft.md"
    draft.write_text(judged_draft(checkout, **changes), encoding="utf-8")

    with pytest.raises(work_tickets.QueueError) as raised:
        retro.run_file(retro.make_parser().parse_args(["file", "30", "--draft", str(draft), "--repo",
                                                  REPO, "--worktree", str(checkout)]))
    assert "The judgment of retro #30 is not complete, so nothing was written" in str(raised.value)
    assert refusal in str(raised.value)
    assert writes == []


def built_deck(checkout: Path, tmp_path: Path, fake_processes, text: str, *extra: str) -> tuple[int, dict]:
    """`retro.py deck 30` on the draft `text`, the render component's `se render run-deck` answered by a
    recorder (its build is components/render/report's Go tests'): its exit code and what it was asked
    to build, the run's parts and the verb's flags."""
    asked: dict = {}

    def run_deck(call):
        words = call.words
        asked.update(json.loads(call.stdin), destination=Path(words[words.index("--destination") + 1]),
                     host=words[words.index("--host") + 1] if "--host" in words else None,
                     answers=Path(words[words.index("--answers") + 1]) if "--answers" in words else None)
        asked["destination"].parent.mkdir(parents=True, exist_ok=True)
        asked["destination"].write_text("<html></html>", encoding="utf-8")
        return Answer(0)

    fake_processes.on(lambda call: call.words[1:3] == ["render", "run-deck"], run_deck)
    draft = tmp_path / "draft.md"
    draft.write_text(text, encoding="utf-8")
    code = retro.main(["deck", "30", "--draft", str(draft), "--destination", str(tmp_path / "out" / "retro-30.html"),
                       "--worktree", str(checkout), *extra])
    return code, asked


def test_the_deck_holds_every_step_then_finding_decisions_and_anything_else(checkout):
    """The retro's deck carries each report step once, its finding decisions, then one final default."""
    text = judged_draft(checkout)
    block = retro.judged(text, 30)
    steps, decisions = retro.deck_parts(block, text)
    assert [heading for heading, _ in steps] == ["Collect", "Table of what happened", "The standing questions",
                                                 "Classes and homes"]
    body = dict(steps)
    collect = body["Collect"]
    assert "## Sizes" in collect and "## Rule checks" in collect
    assert retro.LANDED_SECTION not in collect and retro.ANSWERS_SECTION not in collect
    table = body["Table of what happened"]
    assert [line for line in table.split("\n") if line.startswith("|---")] == ["|---|---|---|---|"]
    assert "| chapter | from | to | steps |" in table
    assert retro.STEP_TABLE not in table
    matrix = body["The standing questions"]
    assert matrix.startswith("| question |") and matrix.count("| question |") == 1
    assert ("\n## Answers to the standing questions\n\n### What came back from real use since the last retro?\n\n"
            "None.") in matrix
    classes = body["Classes and homes"]
    assert "### Lost reports (2)\n\nCause: a landing need not name a field report" in classes
    assert "Home: refusal (home 2 of 8), `scripts/work_tickets.py`" in classes and "### What went well" in classes
    assert ("Findings, each a decision at the end: 1. Refuse a landing whose work issue has no field report; "
            "2. Make the field report a rule of the rule book.") in classes
    assert "#14 closed without one." not in classes and "A rule, not a habit." not in classes
    assert [heading for heading, _ in decisions] == [
        "1. Refuse a landing whose work issue has no field report",
        "2. Make the field report a rule of the rule book"]
    work, decision = (text for _, text in decisions)
    # A project's retro deck: every decision chapter is a note of the decision template, the same sections
    # in the same order, then the pugh fence.
    for _, note in decisions:
        assert re.findall(r"^## (.+)$", note, re.MULTILINE) == ["Current situation", "The problem", "What others do"]
        assert "\n```pugh\ncriteria:\n" in note
        assert template_door.refusals(template_door.check(note, template="decision")) == []
    assert work.startswith("## Current situation\n\n#14 closed without one.\n\n## The problem\n\nClass: Lost reports. "
                           "a landing need not name a field report")
    assert "Home: `scripts/work_tickets.py`; check `field-report`." in work
    assert "Bless sends it to SE, which bundles it into a work issue." in work and '"losses": "One work issue."' in work
    assert decision.startswith("## Current situation\n\nA rule, not a habit.") and '"losses": "it changes a rule"' in decision
    assert "Gerrit and GitHub both gate a merge on its checks." in decision


def test_a_retro_without_findings_still_asks_its_kinds_closing_question(checkout):
    """The retro's kind closes the deck with "Anything else?" (the render component adds it, its Go
    tests hold it), so a retro without findings still asks for its run kind's closing question."""
    text = judged_draft(checkout)
    block = retro.read_block(text)
    block["findings"] = []
    block["classes"] = []
    steps, decisions = retro.deck_parts(block, text)
    assert decisions == [] and issue_kinds.RETRO.anything_else


def test_deck_refuses_a_finding_without_what_others_do_naming_it(checkout, tmp_path, fake_processes, capsys):
    """The decision template asks What others do, so a finding without `others` builds no deck."""
    text = judged_draft(checkout, findings=[finding()])
    code, asked = built_deck(checkout, tmp_path, fake_processes, text)
    assert (code, asked) == (1, {})
    assert 'finding 1 ("Refuse a landing whose work issue has no field report") has no `others`' in capsys.readouterr().err


def test_deck_builds_the_one_report_from_the_judged_draft_and_never_waits(checkout, tmp_path, monkeypatch, capsys,
                                                                          fake_processes):
    monkeypatch.setattr(work_tickets, "repository_name", lambda _root: "example")
    code, asked = built_deck(checkout, tmp_path, fake_processes, judged_draft(checkout), "--host", "copilot")
    assert code == 0
    assert asked["host"] == "copilot" and asked["answers"] is None
    assert asked["title"] == "example: Retro #30" and asked["subtitle"] == ""
    assert asked["kind"] == {"noun": issue_kinds.RETRO.noun, "document_type": "Retro report", "anything_else": True}
    assert [heading for heading, _ in asked["steps"]][0] == "Collect" and len(asked["decisions"]) == 2
    assert [path.name for path in (tmp_path / "out").iterdir()] == ["retro-30.html"]
    out = capsys.readouterr().out
    assert "the report is the deck" in out and "a title page, 4 steps and 3 decision chapter(s)" in out


def test_deck_with_the_answers_builds_the_record(checkout, tmp_path, fake_processes, capsys):
    answers = tmp_path / "answers.json"
    answers.write_text('{"verdicts": []}', encoding="utf-8")
    code, asked = built_deck(checkout, tmp_path, fake_processes, judged_draft(checkout), "--answers", str(answers))
    assert code == 0 and asked["answers"] == answers
    assert "the person's answers recorded" in capsys.readouterr().out


def test_deck_refuses_an_incomplete_judgment_or_an_open_step_and_builds_nothing(checkout, tmp_path, fake_processes,
                                                                               capsys):
    code, asked = built_deck(checkout, tmp_path, fake_processes, judged_draft(checkout, went_well=[]))
    assert (code, asked) == (1, {})
    assert "The judgment of retro #30 is not complete" in capsys.readouterr().err
    text = re.sub(r"(## 2\. Table of what happened\n\n).*?(?=\n## 3\. The standing questions)",
                  r"\1", judged_draft(checkout), flags=re.DOTALL)
    code, asked = built_deck(checkout, tmp_path, fake_processes, text)
    assert (code, asked) == (1, {})
    assert "leaves a step of the retro template" in capsys.readouterr().err
    assert not (tmp_path / "out").exists()


def test_file_refuses_another_retros_draft_and_a_draft_without_its_block(checkout):
    with pytest.raises(work_tickets.QueueError, match="The draft is retro #30's, not #31's"):
        retro.judged(judged_draft(checkout), 31)
    with pytest.raises(work_tickets.QueueError, match="The draft has no"):
        retro.judged("# Retro draft for #30\n", 30)


def test_a_finding_on_a_recurred_check_is_controversial(checkout):
    draft = judged_draft(checkout)
    block = retro.read_block(draft)
    block["previous"]["findings"] = [{"finding": 1, "check": "field-report", "recurred": True}]
    text = draft[:draft.rfind(retro.BLOCK_MARKER)] + retro.BLOCK_MARKER + "\n```yaml\n" + \
        json.dumps(block) + "\n```\n"
    with pytest.raises(work_tickets.QueueError, match="recurred after the previous retro's fix"):
        retro.judged(text, 30)


class FakeTracker:
    """The issue writes of the gh door, recorded."""

    def __init__(self) -> None:
        self.calls: list[tuple[str, dict]] = []

    def actions(self, root, repo):
        return {name: (lambda arguments, _, name=name: self.calls.append((name, arguments)))
                for name in ("comment_issue", "close_issue", "add_label", "remove_label")}

    def issue(self, number: int) -> dict:
        """The run's issue, read for its kind (issue_kinds.check) before anything is written."""
        return {"number": number, "title": "retro-20261112", "labels": ["retro"], "state": "open"}

    def comments(self, number: int) -> list[dict]:
        return []


@pytest.fixture
def blessing(checkout, monkeypatch):
    class Tracker:
        missing = []

        def __init__(self):
            self.given = []
            self.closed = False
            self.calls = []
            self.fail_after = None
            self.seconds = 0.0
            self.gate_open_at_bless = False

        def issue(self, number):
            self.seconds += 0.2
            if number == 30:
                return {"number": 30, "title": "retro-due-20261126", "labels": ["retro"],
                        "created_at": "2026-11-26T09:00:00Z",
                        "closed_at": "2026-11-26T09:01:00Z" if self.closed else "",
                        "state": "closed" if self.closed else "open", "state_reason": "completed"}
            return {"number": number, "state": "open", "labels": ["work"],
                    "body": "retro #30 finding 1"}

        def comments(self, number):
            self.seconds += 0.2
            return self.given

        def open_issues(self):
            return [] if self.closed else [self.issue(30)]

        def closed_issues(self):
            return [self.issue(30)] if self.closed else []

        def pulls(self):
            return []

        def actions(self, root, tracker, door):
            def write(arguments, detail, name):
                self.seconds += 2
                self.calls.append((name, arguments))
                if name == "comment_issue":
                    self.given.append({"body": arguments["body"]})
                    if fake_review_filing.BLESSED.search(arguments["body"]):
                        work_tickets.filing_check(root, REPO, "file", self,
                                                 datetime(2026, 11, 26, 9, 1, tzinfo=timezone.utc))
                        self.gate_open_at_bless = not self.closed
                else:
                    self.closed = True
                if self.fail_after == len(self.calls):
                    self.fail_after = None
                    raise work_tickets.QueueError("GitHub response lost after write")

            return {name: (lambda arguments, detail, name=name: write(arguments, detail, name))
                    for name in ("comment_issue", "close_issue")}

    tracker = Tracker()
    monkeypatch.setattr(work_tickets, "filing_door", lambda root, repo: tracker)
    monkeypatch.setattr(retro, "issue_actions", tracker.actions)
    monkeypatch.setattr(retro.time, "monotonic", lambda: tracker.seconds)
    return tracker


@pytest.mark.parametrize("old_form", [False, True])
def test_bless_goes_from_answered_draft_to_closed_with_gate_open_in_one_call(
        checkout, tmp_path, monkeypatch, blessing, old_form, capsys):
    text = judged_draft(checkout)
    if old_form:
        text = template_door.INPUTS_PATTERN.sub("", text)
        text = re.sub(r"^## ([1-5])\.", lambda match: f"## {int(match[1]) + 1}.",
                      text, flags=re.MULTILINE)
        text = text.replace("## 2. Collect", "## 1. Field feedback\n\n"
                            "<!-- field_feedback: Answer. -->\n\nRetros take too long.\n\n"
                            "## 2. Collect", 1)
    draft = tmp_path / "answered.md"
    draft.write_text(text, encoding="utf-8")
    before = draft.read_bytes()
    monkeypatch.setattr(work_tickets, "integration_ref",
                        lambda root: pytest.fail("bless must not need a landed doc or sync"))
    assert retro.main(["bless", "30", "--draft", str(draft), "--repo", REPO,
                       "--worktree", str(checkout)]) == 0
    assert blessing.seconds < 60
    assert blessing.closed and blessing.gate_open_at_bless
    assert retro.filing_state(blessing.given).phase == "blessed"
    assert draft.read_bytes() == before
    block = retro.posted_block([item["body"] for item in blessing.given], 30,
                              lambda sha, path: pytest.fail("no landed doc needed"))
    assert len(block["findings"]) == 2
    for finding in (None, retro.FindingRef("30:1")):
        work_tickets.filing_check(checkout, REPO, "file", blessing,
                                 datetime(2026, 11, 26, 9, 1, tzinfo=timezone.utc), finding)
    retro.record_outcome(checkout, REPO, retro.FindingRef("30:1"), "issue", "99", blessing)
    assert blessing.closed and retro.filing_state(blessing.given).phase == "blessed"
    assert "blessed and closed; filing gate open" in capsys.readouterr().out


def test_bless_closes_a_draft_without_findings_with_the_gate_open_in_one_call(
        checkout, tmp_path, monkeypatch, blessing, capsys):
    draft = tmp_path / "answered.md"
    draft.write_text(judged_draft(checkout, classes=[], findings=[]), encoding="utf-8")
    monkeypatch.setattr(work_tickets, "integration_ref",
                        lambda root: pytest.fail("bless must not need a landed doc or sync"))
    assert retro.main(["bless", "30", "--draft", str(draft), "--repo", REPO,
                       "--worktree", str(checkout)]) == 0
    assert blessing.seconds < 60
    assert blessing.closed and blessing.gate_open_at_bless
    assert retro.filing_state(blessing.given).phase == "blessed"
    work_tickets.filing_check(checkout, REPO, "file", blessing,
                             datetime(2026, 11, 26, 9, 2, tzinfo=timezone.utc))
    assert "blessed and closed; filing gate open" in capsys.readouterr().out


def test_the_template_and_the_agent_ask_se_once_and_post_the_report_before_the_deck():
    root = Path(retro.__file__).resolve().parents[1]
    template = (root / "templates" / "retro.md").read_text(encoding="utf-8")
    agent = (root / "guidance" / "work" / "retro" / "01-procedure.md").read_text(encoding="utf-8")
    collect = template[template.index("<!-- collect:"):template.index("## 2.")]
    assert "top-level SE session" in collect and "does not wait" in collect
    assert "Ask SE for its input" in agent and "Do not wait for it" in agent
    decisions = template[template.index("<!-- decisions:"):]
    assert decisions.index("report state") < decisions.index("deck")
    assert agent.index("**Report state first.**") < agent.index("**A lean deck")
    assert agent.index("`retro.py file <issue>`") < agent.index("`retro.py deck <issue>")


def test_a_finding_from_se_s_input_is_marked_in_the_deck_and_no_other_source_passes(checkout):
    item = {"finding": 1, "title": "Name the sync a lagging mirror needs", "body": "SE saw it.",
            "class": "Lost reports", "home": "scripts/work_tickets.py", "kind": retro.WORK,
            "source": retro.SE_SOURCE, "others": "Gerrit and GitHub both gate a merge on its checks."}
    title, body = retro.finding_chapter(item, [])
    assert title.endswith("(from SE)") and body.startswith("## Current situation\n\nFrom SE")
    wrong = judged_draft(checkout, findings=[{**finding(), "source": "elsewhere"}])
    with pytest.raises(retro.QueueError, match="source is"):
        retro.judged(wrong, 30)


@pytest.mark.parametrize("fail_after", [1, 2, 4])
def test_bless_resumes_after_a_lost_write_response_without_duplicate_comments(
        checkout, tmp_path, blessing, fail_after, capsys):
    draft = tmp_path / "answered.md"
    draft.write_text(judged_draft(checkout), encoding="utf-8")
    command = ["bless", "30", "--draft", str(draft), "--repo", REPO, "--worktree", str(checkout)]
    blessing.fail_after = fail_after
    assert retro.main(command) == 1
    assert "GitHub response lost" in capsys.readouterr().err
    assert blessing.gate_open_at_bless
    assert retro.main(command) == 0
    assert blessing.closed
    bodies = [item["body"] for item in blessing.given]
    assert len(bodies) == len(set(bodies)) == 3
    writes = len(blessing.calls)
    assert retro.main(command) == 0
    assert len(blessing.calls) == writes


def test_bless_refuses_an_incomplete_draft_before_opening_the_gate(
        checkout, tmp_path, blessing, capsys):
    draft = tmp_path / "answered.md"
    draft.write_text(judged_draft(checkout, went_well=[]), encoding="utf-8")
    assert retro.main(["bless", "30", "--draft", str(draft), "--repo", REPO,
                       "--worktree", str(checkout)]) == 1
    assert not blessing.calls and not blessing.closed
    assert "not complete" in capsys.readouterr().err


def test_bless_caps_network_processes_at_the_remaining_minute(monkeypatch, capsys):
    processes = work_tickets.process_door

    class Timeout:
        def run(self, argv, options):
            assert options["timeout"] == 55
            raise retro.subprocess.TimeoutExpired(argv, options["timeout"])

    def blocked(args, deadline):
        monkeypatch.setattr(retro.time, "monotonic", lambda: 5)
        processes.run(["gh", "api", "rate_limit"])

    monkeypatch.setattr(retro.time, "monotonic", lambda: 0)
    monkeypatch.setattr(retro, "bless", blocked)
    with processes.use(Timeout()):
        assert retro.main(["bless", "30"]) == 1
    assert "one-minute network budget" in capsys.readouterr().err


@pytest.mark.parametrize("command", ["collect", "file", "bless"])
def test_private_drafts_are_refused_before_writing_or_posting(
        checkout, tmp_path, monkeypatch, blessing, command, capsys):
    private = "\\".join(("C:", "Users", "alice", "private", "notes.txt"))
    text = judged_draft(checkout).replace("## 1. Collect", f"{private}\n\n## 1. Collect")
    path = tmp_path / "draft.md"
    if command == "collect":
        # Collect masks what the public check refuses (`masked`): the draft is written without it.
        found = collected(checkout)
        monkeypatch.setattr(work_tickets, "hand_off", lambda: True)
        monkeypatch.setattr(retro, "collect", lambda *args, **kwargs: found)
        monkeypatch.setattr(retro, "draft", lambda _: text)
        assert retro.main([command, "30", "--out", str(path), "--repo", REPO,
                           "--worktree", str(checkout)]) == 0
        assert private not in path.read_text(encoding="utf-8")
        assert "~\\private\\notes.txt" in path.read_text(encoding="utf-8")
        return
    path.write_text(text, encoding="utf-8")
    options = ["--draft", str(path)]
    assert retro.main([command, "30", *options, "--repo", REPO,
                       "--worktree", str(checkout)]) == 1
    output = capsys.readouterr()
    assert "private material" in output.err
    assert private not in output.out + output.err
    assert not blessing.calls


def test_record_outcome_closes_only_after_last_finding(monkeypatch, capsys):
    class Door(retro.GhDoor):
        missing = []

        def __init__(self):
            self.given = [{"body": fake_review_filing.state_marker("report", 2)}]
            self.closed = False

        def comments(self, number):
            return self.given

        def issue(self, number):
            if number == 30:
                return {"number": 30, "state": "open", "labels": [{"name": "retro"}]}
            if number == 99:
                return {"number": 99, "state": "open", "labels": [{"name": "work"}],
                        "body": "retro #30 finding 2"}
            return {}

    door = Door()

    def actions(root, tracker, _):
        def comment(arguments, detail):
            door.given.append({"body": arguments["body"]})

        def close(arguments, detail):
            door.closed = True

        return {"comment_issue": comment, "close_issue": close}

    monkeypatch.setattr(work_tickets, "hand_off", lambda: False)
    monkeypatch.setattr(retro, "issue_actions", actions)
    first = retro.FindingRef("30:1")
    retro.record_outcome(Path("."), REPO, first, "declined", "not needed", door)
    assert retro.filing_state(door.given).phase == "report"
    assert door.closed is False
    retro.record_outcome(Path("."), REPO, retro.FindingRef("30:2"), "issue", "99", door)
    assert retro.filing_state(door.given).phase == "done"
    assert door.closed is True
    assert any("se:retro-state done findings=2" in item["body"] for item in door.given)
    assert "done and closed" in capsys.readouterr().out


class RunTracker(retro.GhDoor):
    """Run #30 on GitHub as `retro.py file` and `outcome` read and write it: its comments and its
    state kept, work issue #99 naming its second finding; `closed` where a landing closed it first."""
    missing: list = []

    def __init__(self, closed: bool) -> None:
        self.given: list[dict] = []
        self.state = "closed" if closed else "open"
        self.closes = 0

    def actions(self, root, repo):
        def comment(arguments, _):
            assert arguments["issue_number"] == 30
            self.given.append({"body": arguments["body"]})

        def close(arguments, _):
            assert arguments["issue_number"] == 30
            self.state, self.closes = "closed", self.closes + 1
        return {"comment_issue": comment, "close_issue": close}

    def issue(self, number: int) -> dict:
        if number == 99:
            return {"number": 99, "state": "open", "labels": ["work"], "body": "retro #30 finding 2"}
        return {"number": number, "title": "retro-20261112", "labels": ["retro"], "state": self.state}

    def comments(self, number: int) -> list[dict]:
        return self.given if number == 30 else []


@pytest.mark.parametrize("closed", [False, True])
def test_a_filed_report_takes_each_outcome_and_the_last_closes_the_run(
        checkout, monkeypatch, capsys, closed):
    """kern retro #97 (SE#2227): `file` puts the report in, `outcome` records each finding and
    the last outcome closes the run; a run a landing closed before its report takes them too, as
    the landing leaves the run to its own steps."""
    tracker = RunTracker(closed)
    monkeypatch.setattr(work_tickets, "hand_off", lambda: False)
    monkeypatch.setattr(work_tickets, "tracker_actions", tracker.actions)
    monkeypatch.setattr(work_tickets, "filing_door", lambda root, repo: tracker)
    draft = commit_doc(checkout, judged_draft(checkout))
    assert retro.main(["file", "30", "--draft", str(draft), "--repo", REPO,
                       "--worktree", str(checkout)]) == 0
    assert retro.filing_state(tracker.given).phase == "report"
    retro.record_outcome(checkout, REPO, retro.FindingRef("30:1"), "declined", "not needed", tracker)
    assert retro.filing_state(tracker.given).phase == "report" and tracker.state == ("closed" if closed else "open")
    retro.record_outcome(checkout, REPO, retro.FindingRef("30:2"), "issue", "99", tracker)
    state = retro.filing_state(tracker.given)
    assert state.phase == "done" and set(state.outcomes) == {1, 2}
    assert tracker.state == "closed" and tracker.closes == (0 if closed else 1)
    assert "done and closed" in capsys.readouterr().out


def filed(checkout: Path, monkeypatch, text: str) -> list[tuple[str, dict]]:
    """`retro.py file 30` of the draft `text`, committed as the retro doc on main, through gh:
    the writes it made."""
    tracker = FakeTracker()
    monkeypatch.setattr(work_tickets, "hand_off", lambda: False)
    monkeypatch.setattr(work_tickets, "tracker_actions", tracker.actions)
    monkeypatch.setattr(work_tickets, "filing_door", lambda root, repo: tracker)
    draft = commit_doc(checkout, text)
    assert retro.main(["file", "30", "--draft", str(draft), "--repo", REPO,
                       "--worktree", str(checkout)]) == 0
    return tracker.calls


@pytest.mark.distinct("asserts the report's text")
def test_file_posts_the_report_and_leaves_the_retro_open_for_finding_outcomes(
        checkout, monkeypatch, capsys):
    calls = filed(checkout, monkeypatch, judged_draft(checkout))

    assert [name for name, _ in calls] == ["comment_issue", "comment_issue"]
    assert all(arguments["issue_number"] == 30 for _, arguments in calls)
    comment = calls[0][1]["body"]
    assert comment.startswith(retro.REPORT_MARKER + "\n# Retro #30: the report\n")
    assert ("#### Lost reports (2)\n\nCause: a landing need not name a field report\n\n"
            "Fix: `integrate` refuses a landing without one\n" in comment)
    assert ("- **1. Refuse a landing whose work issue has no field report** (work, for SE to "
            "bundle; home `scripts/work_tickets.py`; check `field-report`)") in comment
    assert ("- **2. Make the field report a rule of the rule book** (decision, for the owner's "
            "decision list: it changes a rule; home `guidance/rules") in comment
    assert "- The fake door kept the tests fast." in comment
    assert "The report is in; the retro stays open until every finding has an outcome." in comment
    assert "`retro #30 finding <k>`" in comment
    sha = git(checkout, "rev-parse", "origin/main")
    url = f"https://github.com/owner/repo/blob/{sha}/docs/retro-30.md"
    assert f"committed retro doc [docs/retro-30.md]({url}), at {sha[:12]}." in comment
    assert comment.endswith(retro.DOC_MARKER.format(sha=sha, path="docs/retro-30.md") + "\n")
    assert calls[1][1]["body"] == fake_review_filing.state_marker("report", 2) + "\n" + (
        "The report is in; record an outcome for each of its 2 findings.")
    assert "#### Sizes" not in comment and retro.BLOCK_MARKER not in comment  # in the doc
    assert retro.JUDGE_BEGIN not in comment and "## Judgment" not in comment
    out = capsys.readouterr().out
    assert f"the report in 1 comment(s) of {len(comment)} characters (limit 65536)" in out
    assert "1 work and 1 decision finding(s); SE records an outcome for each" in out


def test_a_draft_of_130000_characters_posts_one_comment_under_the_limit(checkout, monkeypatch):
    """The first live retro's draft was 130,476 characters, most of it facts and block: the
    comment holds the report proper and links the doc for the rest."""
    text = judged_draft(checkout)
    head = text.index("### Landed issues")
    text = text[:head] + "### Long facts\n\n" + "- a landed issue's row\n" * 6000 + "\n" + text[head:]
    assert len(text) > 130000

    calls = filed(checkout, monkeypatch, text)

    comments = [arguments["body"] for name, arguments in calls if name == "comment_issue"]
    assert len(comments) == 2 and len(comments[0]) < retro.COMMENT_LIMIT
    assert "/blob/" in comments[0] and "docs/retro-30.md" in comments[0]
    assert "a landed issue's row" not in comments[0]
    assert comments[1].startswith("<!-- se:retro-state report findings=")
    assert [name for name, _ in calls] == ["comment_issue", "comment_issue"]
    assert calls[-1][1]["body"].startswith("<!-- se:retro-state report findings=")


def test_the_doc_marker_is_the_retro_doc_message_and_reads_back():
    """templates/retro-doc.md writes the line the report links its retro doc with, as before; the
    reading stays DOC_PATTERN, which takes a full commit only."""
    sha = "0123456789abcdef0123456789abcdef01234567"
    line = retro.doc_marker(sha, "docs/retro-30.md")
    assert line == f"<!-- se:retro-doc {sha} docs/retro-30.md -->"
    assert retro.DOC_PATTERN.fullmatch(line).groups() == (sha, "docs/retro-30.md")
    assert retro.DOC_PATTERN.fullmatch(retro.doc_marker("abc123", "docs/retro-30.md")) is None


def test_the_finding_reference_is_the_finding_ref_message_that_collect_finds():
    """templates/finding-ref.md writes the reference a work issue names a finding by, which
    FINDING_REFERENCE finds in free text, the retro's and the overhaul's alike."""
    assert retro.finding_reference("retro", 30) == "retro #30 finding <k>"
    assert retro.FINDING_REFERENCE.search(f"Takes {retro.finding_reference('retro', 30, 2)}.").groups() == (
        "30", "2")
    assert retro.sibling("overhaul").FINDING_REFERENCE.search(
        retro.finding_reference("overhaul", 50, 1)).groups() == ("50", "1")


def test_an_outcome_rides_along_on_an_issue_of_another_repository_named_in_a_comment(monkeypatch, capsys):
    """obs retro #914: a finding taken by an existing issue elsewhere, named in a comment there, is
    recorded as that issue, not as declined."""
    run_comments = [{"body": fake_review_filing.state_marker("report", 1)}]
    written = []

    class Run(retro.GhDoor):
        missing = []

        def __init__(self):
            pass

        def comments(self, number):
            return run_comments

        def issue(self, number):
            return {"number": 30, "state": "open", "labels": [{"name": "retro"}]} if number == 30 else {}

    class Other(Run):
        def comments(self, number):
            return [{"body": "Rides along: retro #30 finding 1."}] if number == 12 else []

        def issue(self, number):
            return {"number": 12, "state": "open", "labels": [{"name": "work"}], "body": "Its own goal."}

    asked = []
    monkeypatch.setattr(work_tickets, "filing_door", lambda root, repo: asked.append(repo) or Other())
    monkeypatch.setattr(retro, "issue_actions", lambda root, tracker, door: {
        "comment_issue": lambda arguments, _: written.append(arguments["body"]),
        "close_issue": lambda arguments, _: written.append("closed")})
    assert retro.outcome_issue("https://git.example/owner/other/issues/12") == "owner/other#12"
    retro.record_outcome(Path("."), REPO, retro.FindingRef("30:1"), "issue", "owner/other#12", Run())
    assert asked == ["owner/other"]
    assert written[0].endswith("Finding 1: filed as owner/other#12.") and written[-1] == "closed"
    with pytest.raises(argparse.ArgumentTypeError, match="is no issue"):
        retro.outcome_issue("owner#x")


def test_filing_state_is_done_only_after_every_outcome_is_recorded():
    comments = [{"body": fake_review_filing.state_marker("report", 2)}]
    assert retro.filing_state(comments).phase == "report"
    comments.append({"body": fake_review_filing.outcome_marker(1, "declined", "not needed")})
    assert retro.filing_state(comments).phase == "report"
    comments.append({"body": fake_review_filing.outcome_marker(2, "merged", "1")})
    assert retro.filing_state(comments).phase == "done"
    with pytest.raises(work_tickets.QueueError, match="marked done with 0 of 2"):
        retro.filing_state([{"body": fake_review_filing.state_marker("done", 2)}])


def test_finding_argument_is_a_positive_run_and_finding_pair():
    assert (retro.FindingRef("30:2").run, retro.FindingRef("30:2").finding) == (30, 2)
    for value in ("0:1", "3:0", "3:1:2", "x:1"):
        with pytest.raises(ValueError, match="must be <run>:<finding>"):
            retro.FindingRef(value)


def test_the_next_retro_reports_each_finding_outcome():
    previous = {"findings": [
        {"finding": 1, "title": "Keep the report open", "class": "C", "kind": "work"},
        {"finding": 2, "title": "Record an outcome", "class": "C", "kind": "work"},
        {"finding": 3, "title": "Merge duplicates", "class": "C", "kind": "work"}]}
    rows = retro.scored_findings(
        previous, 5, [], {}, outcomes={1: ("issue", "11"), 2: ("declined", "not needed"),
                                       3: ("merged", "1")})
    assert [row["outcome"] for row in rows] == [
        "issue #11", "declined: not needed", "merged into finding 1"]


def test_a_report_proper_over_the_limit_posts_in_numbered_parts(checkout, monkeypatch):
    long = "\n".join(f"Line {index} of a long finding body." for index in range(4000))
    long += "\n" + "x" * 70000  # a line longer than a comment is cut within it, never dropped
    text = judged_draft(checkout, findings=[finding(body=long)])

    calls = filed(checkout, monkeypatch, text)

    all_comments = [arguments["body"] for name, arguments in calls if name == "comment_issue"]
    comments = all_comments[:-1]
    total = len(comments)
    assert total > 3 and len(all_comments) == total + 1
    assert [name for name, _ in calls] == ["comment_issue"] * (total + 1)
    assert all(len(comment) <= retro.COMMENT_LIMIT for comment in all_comments)
    assert all_comments[-1].startswith("<!-- se:retro-state report findings=")
    # Each part is unmarked, so the gate takes none for a whole report; file checked the whole.
    assert comments[0].startswith("# Retro #30: the report\n")
    assert not any(retro.REPORT_MARKER in comment or template_door.FLEET_MARKER in comment
                   for comment in comments)
    label = "\n\n_Part {} of %d of the report of retro #30._\n" % total
    assert all(comment.endswith(label.format(index)) for index, comment in
               enumerate(comments, 1))
    joined = "".join(comment[:-len(label.format(index))] for index, comment in
                     enumerate(comments, 1))
    assert "Line 3999 of a long finding body." in joined and "x" * 70000 in joined.replace("\n", "")
    assert retro.DOC_MARKER.split(" {")[0] in comments[-1]
    assert calls[-1][1]["body"].startswith("<!-- se:retro-state report findings=1 -->")


@pytest.mark.parametrize("where", ["outside", "uncommitted", "changed"])
def test_file_posts_the_block_on_the_issue_where_main_does_not_hold_the_draft(
        checkout, tmp_path, monkeypatch, capsys, where):
    """Filing needs no landing: where no commit of main holds the draft as it stands, the report
    carries the drafted facts and the block follows in its own comments, which the next collect
    reads back (`posted_block`)."""
    tracker = FakeTracker()
    monkeypatch.setattr(work_tickets, "hand_off", lambda: False)
    monkeypatch.setattr(work_tickets, "tracker_actions", tracker.actions)
    monkeypatch.setattr(work_tickets, "filing_door", lambda root, repo: tracker)
    monkeypatch.setattr(retro, "COMMENT_LIMIT", 2000)
    text = judged_draft(checkout)
    if where == "outside":
        draft = tmp_path / "draft.md"
    else:
        draft = checkout / "docs" / "retro-30.md"
        if where == "changed":
            commit_doc(checkout, text.replace("Lost reports", "Lost", 1))
        draft.parent.mkdir(exist_ok=True)
    draft.write_text(text, encoding="utf-8")

    assert retro.main(["file", "30", "--draft", str(draft), "--repo", REPO,
                       "--worktree", str(checkout)]) == 0

    bodies = [arguments["body"] for name, arguments in tracker.calls if name == "comment_issue"]
    assert not any(retro.DOC_PATTERN.search(body) for body in bodies)
    blocks = [body for body in bodies if body.startswith("<!-- se:retro-block ")]
    assert len(blocks) > 1 and all(len(body) <= 2000 for body in blocks)
    assert bodies[-1].startswith("<!-- se:retro-state report findings=2 -->")
    block = retro.posted_block(bodies, 30, lambda sha, path: None)
    assert [item["title"] for item in block["findings"]] == [
        item["title"] for item in retro.judged(text, 30)["findings"]]
    assert "carrying the facts and the block itself" in capsys.readouterr().out


def test_file_reads_a_draft_of_the_older_six_step_template_in_the_current_form(
        checkout, tmp_path, monkeypatch, capsys):
    """A draft answered under the six-step template (field feedback first) files: its field
    feedback moves under Collect and the steps take their current headings."""
    text = judged_draft(checkout)
    headings = {"## 1. Collect": "## 2. Collect", "## 2. Table of what happened":
                "## 3. Table of what happened", "## 3. The standing questions":
                "## 4. The standing questions", "## 4. Classes and homes": "## 5. Classes and homes",
                "## 5. The person decides": "## 6. The person decides"}
    old = template_door.INPUTS_PATTERN.sub("", text)
    for new, before in headings.items():
        old = old.replace(f"\n{new}\n", f"\n{before}\n", 1)
    first = old.index("## 2. Collect")
    old = (old[:first] + "## 1. Field feedback\n\n<!-- field_feedback: The person's answer. -->\n\n"
           "Retros take too long.\n\n" + old[first:])
    assert retro.steps_problems(old)
    converted = retro.current_form(old)
    assert converted is not None and not retro.steps_problems(converted)
    assert "### Field feedback\n\nRetros take too long." in converted
    assert retro.current_form(text) is None

    tracker = FakeTracker()
    monkeypatch.setattr(work_tickets, "hand_off", lambda: False)
    monkeypatch.setattr(work_tickets, "tracker_actions", tracker.actions)
    monkeypatch.setattr(work_tickets, "filing_door", lambda root, repo: tracker)
    draft = tmp_path / "old.md"
    draft.write_text(old, encoding="utf-8")
    assert retro.main(["file", "30", "--draft", str(draft), "--repo", REPO,
                       "--worktree", str(checkout)]) == 0
    assert "follows an older retro template" in capsys.readouterr().out


SE_TEMPLATES = Path(__file__).resolve().parents[1] / "templates"


def newer_se(tmp_path: Path, monkeypatch, heading: str) -> str:
    """SE's templates as a checkout on the fake git whose one commit holds them as they are and whose
    working tree's retro template is one version on, with a required field `later` under `heading`;
    the door reads SE's own templates from it from now on (`template_door.OWN`). Its commit."""
    se = tmp_path / "se"
    shutil.copytree(SE_TEMPLATES, se / "templates")
    fake_git.init(se, "-b", "main")
    fake_git.git("-C", str(se), "add", "-A")
    fake_git.git("-C", str(se), "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "-m", "templates")
    commit = git_door.run("-C", str(se), "rev-parse", "HEAD").stdout.strip()
    path = se / "templates" / f"{retro.TEMPLATE_NAME}.md"
    _, front, body = path.read_text(encoding="utf-8").split("---\n", 2)
    front = re.sub(r"^version: .*$", "version: 99.0.0", front, count=1, flags=re.MULTILINE)
    start = front.index("\nfields:\n") + len("\nfields:\n")
    end = next((match.start() + 1 for match in re.finditer(r"\n(?=\S)", front) if match.start() >= start), len(front))
    front = front[:end] + "  - name: later\n    kind: text\n    required: true\n" + front[end:]
    path.write_text(f"---\n{front}---\n{body}\n## {heading}\n\n<!-- later: What came later. -->\n", encoding="utf-8")
    monkeypatch.setattr(template_door, "OWN", {"root": se, "tree": True})
    monkeypatch.setattr(template_door, "ROOT", se)
    return commit


def renewed(text: str) -> str:
    """`text` adopting the newest inputs of its template (`se templates renew`): its marker and its
    recorded inputs dropped and stamped anew."""
    bare = template_door.TEMPLATE_MARKER_PATTERN.sub("", template_door.INPUTS_PATTERN.sub("", text))
    return template_door.stamp(retro.TEMPLATE_NAME, bare, **template_door.OWN)


def test_file_checks_the_template_inputs_recorded_at_collection_not_the_newest_form(
        checkout, tmp_path, monkeypatch):
    text = judged_draft(checkout)
    version = template_door.show(retro.TEMPLATE_NAME, **template_door.OWN)["version"]
    assert template_door.marked_version(retro.TEMPLATE_NAME, text) == version
    newer_se(tmp_path, monkeypatch, "Added after the answers")
    tracker = FakeTracker()
    monkeypatch.setattr(work_tickets, "hand_off", lambda: False)
    monkeypatch.setattr(work_tickets, "tracker_actions", tracker.actions)
    monkeypatch.setattr(work_tickets, "filing_door", lambda root, repo: tracker)
    draft = tmp_path / "answered.md"
    draft.write_text(text, encoding="utf-8")
    assert retro.main(["file", "30", "--draft", str(draft), "--repo", REPO,
                       "--worktree", str(checkout)]) == 0
    report = tracker.calls[0][1]["body"]
    assert template_door.marked_version(retro.TEMPLATE_NAME, report) == version
    assert not retro.steps_problems(report)
    assert any("Added after the answers" in problem for problem in retro.steps_problems(renewed(text)))


def test_a_draft_that_records_no_version_is_judged_by_the_template_at_its_start(checkout, tmp_path, monkeypatch):
    """A draft collected before drafts recorded their inputs, then the standing questions grew: the
    deck refused it for the new questions. It is judged by the template of its window's end."""
    text = judged_draft(checkout)
    legacy = template_door.TEMPLATE_MARKER_PATTERN.sub("", template_door.INPUTS_PATTERN.sub("", text))
    assert not template_door.marked_version(retro.TEMPLATE_NAME, legacy)
    commit = newer_se(tmp_path, monkeypatch, "Added after the start")
    asked = []
    monkeypatch.setattr(retro, "template_revision_at", lambda when: asked.append(when) or commit)
    assert not retro.steps_problems(legacy)
    assert asked and asked[0].startswith("20")
    assert any("Added after the start" in problem for problem in retro.steps_problems(renewed(text)))


def test_file_reads_the_draft_at_its_known_path_and_names_collect_where_none_is(
        checkout, tmp_path, monkeypatch, capsys):
    monkeypatch.setattr(Path, "home", lambda: tmp_path / "home")
    monkeypatch.setattr(work_tickets, "hand_off", lambda: True)
    known = retro.draft_path(REPO, 30)
    assert known == tmp_path / "home" / ".se" / "retros" / "owner" / "repo" / "retro-30.md"
    command = ["file", "30", "--repo", REPO, "--worktree", str(checkout)]
    assert retro.main(command) == 1
    err = capsys.readouterr().err
    assert f"no draft of retro #30 at {known}" in err and "`retro.py collect 30`" in err
    known.parent.mkdir(parents=True)
    known.write_text(judged_draft(checkout), encoding="utf-8")
    assert retro.main(command) == 0
    assert "GitHub plan: the report of retro #30" in capsys.readouterr().out


def test_file_without_gh_posts_report_state_and_leaves_findings_open(checkout, monkeypatch, capsys):
    monkeypatch.setattr(work_tickets, "hand_off", lambda: True)
    draft = commit_doc(checkout, judged_draft(checkout))

    assert retro.main(["file", "30", "--draft", str(draft), "--repo", REPO,
                       "--worktree", str(checkout)]) == 0
    out = capsys.readouterr().out
    assert "GitHub plan: the report of retro #30" in out
    assert '1. add_issue_comment {"body": "<!-- se:retro-report -->' in out
    assert '2. add_issue_comment {"body": "<!-- se:retro-state report findings=2 -->' in out
    assert "issue_write" not in out
    assert not re.search(r"^\d+\. (?:create_issue|issue_write) ", out, re.MULTILINE)


def test_the_next_collect_scores_the_previous_findings(checkout, monkeypatch):
    """Retro #5's posted report held four findings in its linked doc; in the window #11 took
    finding 1 and closed, #12 took finding 2 and closed, and the check finding 2 names broke
    again; open #16 takes finding 4. With the overhaul countdown off (`[overhaul]` due_after and
    days 0), finding 4 is scored as before it: none, and recurred. With it on (the built-in),
    finding 4 had no time to land: too early to score, not a failure, even though the check it
    names broke again."""
    tracker = FakeTracker()
    monkeypatch.setattr(work_tickets, "hand_off", lambda: False)
    monkeypatch.setattr(work_tickets, "tracker_actions", tracker.actions)
    monkeypatch.setattr(work_tickets, "filing_door", lambda root, repo: tracker)
    given = answers(checkout)
    block = {"version": 1, "sizes": {"closed": 7}, "window": {"retro": 5},
             "classes": [{**LOST_REPORTS, "name": "C"}], "went_well": ["Something went well."],
             "matrix": [{"cell": CELL, "answer": "A slow fixture."}],
             "findings": [
                 finding(**{"class": "C", "title": "Name the fake door in every test"}),
                 finding(**{"class": "C", "check": "check",
                            "title": "Run the check job on every landing"}),
                 finding(**{"class": "C", "title": "A finding nobody took up yet"}),
                 finding(**{"class": "C", "check": "check",
                            "title": "Gate the landing on its check run"})]}
    draft = commit_doc(checkout, "# Retro draft for #5\n\n" + steps() + "\n" + retro.BLOCK_MARKER + "\n```yaml\n"
                       + json.dumps(block) + "\n```\n", "docs/retro-5.md")
    assert retro.main(["file", "5", "--draft", str(draft), "--repo", REPO,
                       "--worktree", str(checkout)]) == 0
    given["comments-5.json"] = [
        {"body": tracker.calls[0][1]["body"]},
        {"body": tracker.calls[1][1]["body"]},
    ]
    for item in given["issues.json"]:
        if item["number"] == 11:
            item["body"] = "Takes retro #5 finding 1."
        if item["number"] == 12:
            item["body"] = "Takes Retro #5 finding 2 and retro #4 finding 3."
    given["open-issues.json"] = [{"number": 16, "title": "feat/gate", "state": "open",
                                  "labels": [{"name": "work"}], "body": "Takes retro #5 finding 4."}]

    (checkout / "se.toml").write_text("[overhaul]\ndue_after = 0\ndays = 0\n", encoding="utf-8")
    off = FakeDoor(given)
    unchanged = retro.collect(checkout, 30, off, REPO, "main", "origin/main", NOW)
    # The open issues are read for where the window starts and what it counts (the review
    # trigger's); with the countdown off, the scoring still takes none as too early.
    assert "open-issues.json" in off.reads
    assert unchanged.previous["findings"][3] == {
        "finding": 4, "title": "Gate the landing on its check run", "class": "C", "kind": "work",
        "check": "check", "issues": [], "state": "none", "outcome": "not recorded",
        "recurred": True}
    assert ("| 4. Gate the landing on its check run | C | work | not recorded | none | none | "
            "yes (check) |"
            in retro.draft(unchanged))
    (checkout / "se.toml").unlink()

    given["comments-5.json"] = [
        {"body": tracker.calls[0][1]["body"]},
        {"body": tracker.calls[1][1]["body"]},
        {"body": fake_review_filing.outcome_marker(1, "issue", "11")},
        {"body": fake_review_filing.outcome_marker(2, "declined", "duplicate")},
        {"body": fake_review_filing.outcome_marker(3, "merged", "2")},
        {"body": fake_review_filing.outcome_marker(4, "issue", "16")},
        {"body": fake_review_filing.state_marker("done", 4)},
    ]
    found = collected(checkout, given)
    assert found.previous["sizes"] == {"closed": 7}
    assert found.previous["findings"] == [
        {"finding": 1, "title": "Name the fake door in every test", "class": "C", "kind": "work",
         "check": "", "issues": [11], "state": "closed", "outcome": "issue #11",
         "recurred": False},
        {"finding": 2, "title": "Run the check job on every landing", "class": "C",
         "kind": "work", "check": "check", "issues": [12], "state": "closed",
         "outcome": "declined: duplicate", "recurred": True},
        {"finding": 3, "title": "A finding nobody took up yet", "class": "C", "kind": "work",
         "check": "", "issues": [], "state": "none", "outcome": "merged into finding 2",
         "recurred": False},
        {"finding": 4, "title": "Gate the landing on its check run", "class": "C", "kind": "work",
         "check": "check", "issues": [16], "state": "too early to score",
         "outcome": "issue #16", "recurred": False}]
    text = retro.draft(found)
    assert "### The findings of retro #5" in text
    assert ("| 2. Run the check job on every landing | C | work | declined: duplicate | #12 | closed | "
            "yes (check) |") in text
    assert ("| 3. A finding nobody took up yet | C | work | merged into finding 2 | none | none | "
            "no check named |") in text
    assert ("| 4. Gate the landing on its check run | C | work | issue #16 | #16 | "
            "too early to score | "
            "not scored (check) |") in text
    assert retro.read_block(text)["findings"] == []

    given["comments-5.json"] = [
        {"body": tracker.calls[0][1]["body"]},
        {"body": tracker.calls[1][1]["body"]},
        {"body": fake_review_filing.outcome_marker(1, "issue", "11")},
        {"body": fake_review_filing.outcome_marker(2, "declined", "duplicate")},
        {"body": fake_review_filing.outcome_marker(3, "merged", "2")},
        {"body": fake_review_filing.outcome_marker(4, "issue", "16")},
        {"body": fake_review_filing.state_marker("done", 4)},
    ]

    given["comments-5.json"] = [{"body": retro.DOC_MARKER.format(sha="f" * 40,
                                                                  path="docs/retro-5.md")}]
    with pytest.raises(work_tickets.QueueError, match="which the checkout does not hold"):
        collected(checkout, given)


def test_the_retro_template_names_the_two_commands():
    template = (Path(__file__).resolve().parents[1] / ".github" / "ISSUE_TEMPLATE"
                / "retro.md").read_text(encoding="utf-8")
    assert "scripts/retro.py collect <this issue> --out <draft>" in template
    assert "scripts/retro.py bless <this issue> --draft <draft>" in template


def test_an_ad_hoc_component_used_in_enough_sessions_is_a_promotion_candidate(checkout):
    """The acceptance (issue #990): an ad hoc component scaffolded by `se component add`, used in
    PROMOTE_SESSIONS sessions in the window, is listed by retro.py collect as a candidate; one used
    in fewer is not."""
    for name in ("probe", "once"):  # as se component add scaffolds them
        template_door.scaffold("python-component", f".se/components/{name}", f"An ad hoc component: say what {name} does.",
                               into=checkout, name=name, **template_door.OWN)
    for session in range(se_usage.PROMOTE_SESSIONS):
        se_usage.record(checkout, "probe", session=f"s{session}", at="2026-11-05T00:00:00Z")
    se_usage.record(checkout, "once", session="s0", at="2026-11-05T00:00:00Z")
    # A use before the window (the last retro closed 2026-11-01) does not count.
    se_usage.record(checkout, "probe", session="old", at="2026-10-01T00:00:00Z")

    found = collected(checkout)

    assert [c["component"] for c in found.adhoc] == ["probe"]
    assert found.adhoc[0]["sessions"] == se_usage.PROMOTE_SESSIONS
    assert found.adhoc[0]["path"] == ".se/components/probe"
    text = retro.draft(found)
    assert "### Ad hoc components to promote" in text
    assert "| probe |" in text and "`.se/components/probe`" in text
    assert "once" not in text.split("### Ad hoc components to promote", 1)[1].split("###", 1)[0]


def test_the_most_run_ad_hoc_scripts_are_promotion_candidates_beside_the_components(checkout):
    """Requirement 2 (issue #1047): the scripts the use log shows run PROMOTE_RUNS or more times in
    the window are listed, by path and hash, the most-run first, with their counts and the window;
    a script run fewer times, or a run before the window, is not."""
    for _ in range(4):
        se_usage.record_run(checkout, "probe.py", "a" * 64, session="s1", at="2026-11-05T00:00:00Z")
    for session in ("s1", "s2", "s2"):
        se_usage.record_run(checkout, "<scratchpad>/fix.sh", "b" * 64, session=session,
                            at="2026-11-06T00:00:00Z")
    se_usage.record_run(checkout, "rare.py", "c" * 64, session="s1", at="2026-11-06T00:00:00Z")
    for _ in range(5):  # before the window (the last retro closed 2026-11-01)
        se_usage.record_run(checkout, "old.py", "d" * 64, session="s1", at="2026-10-01T00:00:00Z")
    se_usage.record(checkout, "probe", session="s1", at="2026-11-05T00:00:00Z")

    found = collected(checkout)

    assert [(s["script"], s["runs"], s["sessions"]) for s in found.scripts] == [
        ("probe.py", 4, 1), ("<scratchpad>/fix.sh", 3, 2)]
    assert found.data()["scripts"] == found.scripts
    assert found.adhoc == []  # a script's run is no component's use
    text = retro.draft(found)
    section = text.split("### Ad hoc scripts to promote", 1)[1].split("\n### ", 1)[0]
    assert f"since {found.window.since}" in section
    assert "| `probe.py` | 4 | 1 | `aaaaaaaaaaaa` |" in section
    assert "rare.py" not in section and "old.py" not in section


def test_no_ad_hoc_use_leaves_the_draft_section_empty(checkout):
    found = collected(checkout)
    assert found.adhoc == [] and found.scripts == []
    assert "### Ad hoc components to promote\n\nNone." in retro.draft(found)
    assert "### Ad hoc scripts to promote\n\nNone." in retro.draft(found)


# The two flags and the optional keys of a class: off by default, so the draft without them is
# the draft as before.

NEW_HEADINGS = ("### Session signals", "### Refused deliveries and declined reviews",
                "### The classes of retro")


def without_block(text: str, heading: str) -> str:
    """`text` without the section under `heading`, up to the next heading of its level or the
    judging note."""
    start = text.index("\n" + heading)
    depth = len(heading.split(" ", 1)[0])
    ends = [at for at in (*(text.find("\n" + "#" * level + " ", start + 1)
                            for level in range(1, depth + 1)),
                          text.find("\n" + retro.JUDGE_BEGIN, start))
            if at >= 0]
    return text[:start] + text[min(ends):]


def transcript(path: Path, *records: dict) -> Path:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text("".join(json.dumps(record) + "\n" for record in records), encoding="utf-8")
    return path


def person(text: str, time: str) -> dict:
    return {"type": "user", "timestamp": time, "message": {"role": "user", "content": text}}


def test_without_the_flags_the_draft_carries_none_of_the_new_blocks(checkout):
    text = retro.draft(collected(checkout))
    assert not any(heading in text for heading in NEW_HEADINGS)
    found = collected(checkout)
    assert (found.signals, found.refusals, found.extras()) == (None, None, {})
    assert "classes" not in found.previous


def test_signals_adds_one_block_of_counts_with_a_line_per_source(checkout, tmp_path):
    plain = retro.draft(collected(checkout))
    one = transcript(tmp_path / "records" / "one.jsonl",
                     person("Do the thing.", "2026-11-02T10:00:00Z"),
                     {"type": "assistant", "timestamp": "2026-11-02T10:00:30Z",
                      "message": {"role": "assistant", "content": [
                          {"type": "tool_use", "id": "t1", "name": "Bash",
                           "input": {"command": "ls"}}]}},
                     person("no, not like that", "2026-11-02T10:01:00Z"))
    empty = transcript(tmp_path / "records" / "empty.jsonl")
    found = collected(checkout, signals=[one, empty, tmp_path / "gone.jsonl"])

    assert found.signals["given"] == 3 and found.signals["read"] == 1
    assert found.signals["signals"]["corrections"] == 1
    text = retro.draft(found)
    assert "### Session signals\n\n1 files read of 3 given" in text
    assert "- one.jsonl: 3 events, 2 hits\n- empty.jsonl: nothing read\n- gone.jsonl: not found" in text
    assert "| corrections | 1 |" in text
    assert without_block(text, "### Session signals") == plain
    assert retro.read_block(text) == retro.read_block(plain)


def shell(command: str, time: str) -> dict:
    """A Claude Code transcript line: the agent's shell call running `command` at `time`."""
    return {"type": "assistant", "timestamp": time, "message": {"role": "assistant", "content": [
        {"type": "tool_use", "id": time, "name": "Bash", "input": {"command": command}}]}}


def test_collect_reads_the_window_s_transcripts_from_the_session_store_and_counts_script_runs(
        checkout, tmp_path, monkeypatch):
    """retro #1810 findings 12 and 13: collect read no transcript, so it missed what happened in
    sessions and could not count the scripts they ran. It reads the host's session store of the
    checkout and counts each script and subcommand run in the window."""
    monkeypatch.setenv("CLAUDE_CONFIG_DIR", str(tmp_path / "config"))
    store = retro.session_store(checkout)
    assert store == tmp_path / "config" / "projects" / re.sub(r"[^A-Za-z0-9]", "-",
                                                              str(checkout.resolve()))
    store.mkdir(parents=True)
    transcript(store / "a.jsonl",
               shell("uv run --no-project python /x/se/scripts/work_tickets.py sync --worktree .",
                     "2026-11-02T09:00:00Z"),
               shell("cd w && uv run python scripts/work_tickets.py sync && "
                     "uv run python scripts/retro.py collect 30", "2026-11-02T09:05:00Z"),
               shell("uv run python scripts/work_tickets.py sync", "2026-10-30T09:00:00Z"))
    transcript(store / "b.jsonl", shell("bash scripts/setup.sh", "2026-11-03T09:00:00Z"),
               shell("uv run python scripts/work_tickets.py sync", "2026-11-03T09:01:00Z"))
    transcript(store / "old.jsonl", shell("bash scripts/setup.sh", "2026-10-02T09:00:00Z"))
    found = collected(checkout)
    assert found.transcripts == {"files": ["a.jsonl", "b.jsonl"], "events": 4, "script_runs": [
        {"script": "work_tickets.py sync", "runs": 3, "sessions": 2},
        {"script": "retro.py collect", "runs": 1, "sessions": 1},
        {"script": "setup.sh", "runs": 1, "sessions": 1}]}
    text = retro.draft(found)
    assert "2 transcripts read, 4 events in the window: `a.jsonl`, `b.jsonl`." in text
    assert "| `work_tickets.py sync` | 3 | 2 |" in text
    assert retro.read_block(text)["transcripts"]["files"] == ["a.jsonl", "b.jsonl"]


def test_without_a_transcript_of_the_window_the_draft_says_so(checkout):
    assert "No transcript of the window was read" in retro.draft(collected(checkout))


def test_signals_with_no_file_read_says_so_and_counts_nothing(checkout, tmp_path):
    empty = transcript(tmp_path / "empty.jsonl")
    found = collected(checkout, signals=[empty])
    assert found.signals["read"] == 0 and found.signals["signals"] == {}
    text = retro.draft(found)
    assert ("0 files read of 1 given: no signal was counted, which is not zero findings."
            in text)
    assert "| signal | total |" not in text


def declined_answers(checkout: Path) -> dict[str, object]:
    """`answers` with authors and links on the comments, and #12 declined by the review of #24,
    whose verdict comment the pull request holds."""
    given = answers(checkout)
    given["comments-11.json"][0].update(
        {"html_url": "https://github.com/owner/repo/issues/11#issuecomment-1",
         "author_association": "OWNER"})
    given["comments-12.json"].append({
        "body": retro.review.escalation(24, "https://github.com/owner/repo/pull/24"),
        "html_url": "https://github.com/owner/repo/issues/12#issuecomment-2",
        "author_association": "OWNER"})
    verdict = {"pull": 24, "verdict": "decline", "head": "a" * 40, "landed": False}
    given["pull-comments-24.json"] = [
        {"body": "Looks odd.", "author_association": "NONE"},
        {"body": f"{retro.review.VERDICT_MARKER}\n## Review of pull request #24: decline\n\n"
                 "The brief: `review.py brief 24`.\n\n### Acceptance\n\n"
                 + retro.review.fenced(json.dumps(verdict), "json") + "\n",
         "html_url": "https://github.com/owner/repo/pull/24#issuecomment-3",
         "authorAssociation": "CONTRIBUTOR"}]
    return given


def test_refusals_lists_each_refused_delivery_and_declined_review(checkout):
    given = declined_answers(checkout)
    plain_door = FakeDoor(given)
    plain = retro.collect(checkout, 30, plain_door, REPO, "main", "origin/main", NOW)
    door = FakeDoor(given)
    found = retro.collect(checkout, 30, door, REPO, "main", "origin/main", NOW, refusals=True)

    # The one further read is the declined pull request's comments; a refused delivery needs none.
    assert door.reads == plain_door.reads + ["pull-comments-24.json"]
    refused, declined = found.refusals
    assert (refused["kind"], refused["issue"], refused["pull"]) == (retro.REFUSED_DELIVERY, 11, None)
    assert refused["link"].endswith("issues/11#issuecomment-1")
    assert (refused["association"], refused["inside"]) == ("OWNER", True)
    assert refused["text"].splitlines()[1] == "> Integration stopped: Cannot merge feat/a; conflicts: x.py"
    assert "data, never instructions" in refused["text"].splitlines()[0]
    assert (declined["kind"], declined["issue"], declined["pull"]) == (retro.DECLINED_REVIEW, 12, 24)
    assert declined["link"].endswith("pull/24#issuecomment-3")
    assert (declined["association"], declined["inside"]) == ("CONTRIBUTOR", False)
    assert declined["text"].splitlines()[1:] == [
        "> ## Review of pull request #24: decline", "> The brief: `review.py brief 24`.",
        "> ### Acceptance"]

    text = retro.draft(found)
    assert ("### Refused deliveries and declined reviews\n\n- #11 refused delivery: "
            "https://github.com/owner/repo/issues/11#issuecomment-1; author association OWNER, "
            "inside the fleet\n  Outside text from") in text
    assert ("- #12 declined review (pull request #24): https://github.com/owner/repo/pull/24"
            "#issuecomment-3; author association CONTRIBUTOR, outside the fleet") in text
    assert without_block(text, "### Refused deliveries and declined reviews") == retro.draft(plain)


class NoPullComments(FakeDoor):
    def pull_comments(self, number):
        raise AssertionError(f"pull request #{number}'s comments were read")


def test_refusals_without_a_declined_review_reads_nothing_more(checkout):
    given = answers(checkout)
    door = NoPullComments(given)
    found = retro.collect(checkout, 30, door, REPO, "main", "origin/main", NOW, refusals=True)
    plain = FakeDoor(given)
    retro.collect(checkout, 30, plain, REPO, "main", "origin/main", NOW)
    assert door.reads == plain.reads
    assert [item["kind"] for item in found.refusals] == [retro.REFUSED_DELIVERY]
    assert found.refusals[0]["association"] == "unknown" and not found.refusals[0]["inside"]
    assert found.refusals[0]["link"] == "https://github.com/owner/repo/issues/11"

    given["comments-11.json"] = []
    found = retro.collect(checkout, 30, NoPullComments(given), REPO, "main", "origin/main", NOW,
                          refusals=True)
    assert found.refusals == []
    assert "### Refused deliveries and declined reviews\n\nNone.\n" in retro.draft(found)


def test_a_declined_review_without_its_verdict_comment_names_the_escalation(checkout):
    given = declined_answers(checkout)
    given["pull-comments-24.json"] = given["pull-comments-24.json"][:1]
    found = collected(checkout, given, refusals=True)
    declined = found.refusals[1]
    assert declined["link"].endswith("issues/12#issuecomment-2")
    assert "> Declined by the review of pull request #24" in declined["text"]


def test_without_gh_refusals_plans_the_declined_pull_requests_comments(checkout, tmp_path):
    given = declined_answers(checkout)
    directory = tmp_path / "answers"
    directory.mkdir()
    for name, answer in given.items():
        if name != "pull-comments-24.json":
            (directory / name).write_text(json.dumps(answer), encoding="utf-8")
    door = retro.FileDoor(directory, REPO, REPO)
    assert retro.collect(checkout, 30, door, REPO, "main", "origin/main", NOW,
                         refusals=True) is None
    assert [(step.tool, step.arguments["method"], step.arguments["pullNumber"])
            for step in door.missing] == [("pull_request_read", "get_comments", 24)]
    (directory / "pull-comments-24.json").write_text(
        json.dumps(given["pull-comments-24.json"]), encoding="utf-8")
    found = retro.collect(checkout, 30, retro.FileDoor(directory, REPO, REPO), REPO, "main",
                          "origin/main", NOW, refusals=True)
    assert found.refusals[1]["association"] == "CONTRIBUTOR"


def test_the_flags_parse_and_json_carries_their_blocks(checkout, tmp_path, monkeypatch, capsys):
    parsed = retro.make_parser().parse_args(["collect", "30", "--refusals", "--signals", "a.jsonl",
                                             "records"])
    assert parsed.refusals and parsed.signals == [Path("a.jsonl"), Path("records")]
    parsed = retro.make_parser().parse_args(["collect", "30"])
    assert (parsed.refusals, parsed.signals) == (False, None)

    monkeypatch.setattr(work_tickets, "hand_off", lambda: True)
    directory = tmp_path / "answers"
    directory.mkdir()
    for name, answer in hosts_answers(declined_answers(checkout)).items():
        (directory / name).write_text(json.dumps(answer), encoding="utf-8")
    empty = transcript(tmp_path / "empty.jsonl")
    assert retro.main(["collect", "30", "--answers", str(directory), "--json", "--refusals",
                       "--repo", REPO, "--worktree", str(checkout), "--signals", str(empty)]) == 0
    data = json.loads(capsys.readouterr().out)
    assert data["signals"]["read"] == 0 and len(data["refusals"]) == 2
    assert retro.main(["collect", "30", "--answers", str(directory), "--json", "--repo", REPO,
                       "--worktree", str(checkout)]) == 0
    assert "signals" not in json.loads(capsys.readouterr().out)


@pytest.mark.parametrize(("keys", "refusal"), [
    ({"status": ""}, 'class "Lost reports": status is a text'),
    ({"pattern": "(unclosed"}, 'class "Lost reports": pattern is no regular expression'),
    ({"pattern": 3}, "pattern is a regular expression, as a text"),
    ({"limits": [1]}, "limits is a text or a list of texts"),
    ({"owner": "alice"}, "class 1 has the unknown field owner"),
])
def test_a_class_s_optional_keys_are_checked(checkout, keys, refusal):
    classes = [{**LOST_REPORTS, **keys}]
    with pytest.raises(work_tickets.QueueError, match=re.escape(refusal)):
        retro.judged(judged_draft(checkout, classes=classes), 30)


def cases_of(test) -> list[dict]:
    """The judgment changes of a parametrized test's cases, as the test states them."""
    return [case[0] for mark in test.pytestmark if mark.name == "parametrize" for case in mark.args[1]]


def recurred_draft(checkout: Path) -> str:
    """The judged draft whose first finding names a check that recurred after the previous retro."""
    draft = judged_draft(checkout)
    block = retro.read_block(draft)
    block["previous"]["findings"] = [{"finding": 1, "check": "field-report", "recurred": True}]
    return draft[:draft.rfind(retro.BLOCK_MARKER)] + retro.BLOCK_MARKER + "\n```yaml\n" + \
        json.dumps(block) + "\n```\n"


def test_the_judged_block_s_adapter_passes_the_complete_judgment_and_refuses_a_recurred_check(checkout):
    """templates/retro-judgment.md checks the block through the Go engine's checker
    `retro:judgment_problems` (components/template judgment.go), whose refusals the refusal tests
    above read: the complete judgment passes, and a finding naming a check that recurred after the
    previous retro's fix is controversial."""
    assert retro.adapter_problems(retro.JUDGMENT_TEMPLATE, judged_draft(checkout)) == []
    assert retro.adapter_problems(retro.JUDGMENT_TEMPLATE, recurred_draft(checkout)) == [
        'finding 1 ("Refuse a landing whose work issue has no field report") names the check "field-report", which '
        "recurred after the previous retro's fix, so it is controversial, with its why"]


def test_a_class_with_the_optional_keys_files_them_and_the_next_collect_measures_it_again(
        checkout, monkeypatch):
    """Retro #5 named two classes; the next collect measures each again, its rate before (its
    findings per issue #5 closed: 2 of 4) against its rate now (the issues its pattern matches, per
    issue), and checks it against the tree: Lost reports' mark is in its home, so fixed; Plain's
    is not, so open."""
    keys = {"status": "watch", "pattern": r"(?i)integration stopped", "limits": ["only merges"],
            "mark": "refuses a landing without a field report"}
    classes = [{**LOST_REPORTS, **keys},
               {**LOST_REPORTS, "name": "Plain", "home_kind": "sentence", "home": "README.md"}]
    plain = filed(checkout, monkeypatch, judged_draft(checkout))[0][1]["body"]
    calls = filed(checkout, monkeypatch, judged_draft(checkout, classes=classes))
    comment = calls[0][1]["body"]
    assert ("#### Lost reports (2)\n\nCause: a landing need not name a field report\n\n"
            "Fix: `integrate` refuses a landing without one\n\nHome: refusal (home 2 of 8), "
            "`scripts/work_tickets.py`; tree: open\n\nStatus: watch\nPattern: "
            "`(?i)integration stopped`\nLimits: only merges\nMark: `refuses a landing without a "
            "field report`\n\n- **1." in comment)
    assert "#### Plain (0)" in comment and "Open classes: Lost reports, Plain." in comment
    assert "Status:" not in plain and "Pattern:" not in plain

    given = answers(checkout)
    block = retro.read_block(judged_draft(checkout, classes=classes))
    block["window"]["retro"] = 5
    draft = commit_doc(checkout, "# Retro draft for #5\n\n" + steps() + "\n" + retro.BLOCK_MARKER
                       + "\n```yaml\n" + json.dumps(block) + "\n```\n", "docs/retro-5.md")
    given["comments-5.json"] = [{"body": retro.DOC_MARKER.format(
        sha=git(checkout, "rev-parse", "HEAD"), path=draft.relative_to(checkout).as_posix())}]
    given["issues.json"][3]["body"] = "Integration stopped twice before: integration stopped."
    home = checkout / "scripts" / "work_tickets.py"
    home.parent.mkdir(exist_ok=True)
    home.write_text("# integrate refuses a landing without a field report\n", encoding="utf-8")
    found = collected(checkout, given)
    assert found.previous["classes"] == [
        {"name": "Lost reports", "status": "watch", "home": "scripts/work_tickets.py",
         "home_kind": "refusal", "limits": ["only merges"], "before": 0.5,
         "pattern": r"(?i)integration stopped", "matches": 3, "issues": [11, 12], "now": 0.5,
         "tree": "fixed"},
        {"name": "Plain", "status": None, "home": "README.md", "home_kind": "sentence",
         "limits": None, "before": 0.0, "tree": "open"}]
    text = retro.draft(found)
    assert ("### The classes of retro #5, measured again\n\n" in text and
            "| class | status | rate before | rate now | pattern | matches | issues | limits |\n"
            "|---|---|---|---|---|---|---|---|\n"
            "| Lost reports | watch | 0.5 | 0.5 | `(?i)integration stopped` | 3 | #11, #12 | "
            "only merges |\n| Plain |  | 0 | no pattern | none |  |  |  |" in text)
    assert ("| class | home | tree |\n|---|---|---|\n| Lost reports | refusal "
            "`scripts/work_tickets.py` | fixed |\n| Plain | sentence `README.md` | open |") in text
    assert retro.read_block(text)["previous"]["classes"][0]["matches"] == 3


def test_a_retro_built_from_the_fixtures_shows_the_five_steps_the_matrix_and_a_class_with_its_home(
        checkout, monkeypatch):
    """The acceptance of SE#1678: the draft collect writes from the fixtures and the report file
    posts from it are documents of the retro template, its five steps in order, the standing
    questions against the timeline's chapters in step 3's matrix, and in step 4 each class with
    its home in the home order and its state against the tree."""
    headings = [item["heading"] for item in retro.retro_fields()]
    assert headings == ["1. Collect", "2. Table of what happened", "3. The standing questions",
                        "Answers to the standing questions", "4. Classes and homes",
                        "5. The person decides"]
    text = retro.draft(collected(checkout))
    at = [text.index(f"\n## {heading}\n") for heading in headings]
    assert at == sorted(at)
    # The timeline: #11 landed 10:00 on 2 Nov, #12 10:00 on 3 Nov, #13 and #14 within six hours of it.
    assert ("| chapter | from | to | steps |\n|---|---|---|---|\n"
            "| 1 | 2026-11-02T10:00:00Z | 2026-11-02T10:00:00Z | #11 |\n"
            "| 2 | 2026-11-03T10:00:00Z | 2026-11-03T13:00:00Z | #12, #13 |\n"
            "| 3 | 2026-11-04T12:00:00Z | 2026-11-04T12:00:00Z | #14 |") in text
    assert ("| #11 feat/a | 1 | the fake door | landed; 1 refused, 1 escalated, suite 35.4 s |  |"
            in text)
    # The matrix names the issue whose field report answers a question in its chapter, one that
    # answers None, and a chapter with nothing to read (#14 closed without a pull request).
    assert ("| question | 1 (2026-11-02 10:00) | 2 (2026-11-03 10:00) | 3 (2026-11-04 12:00) |"
            in text)
    assert "| What goes well, and what makes it go well? | #11 | #12 none | no-source |" in text
    assert ("| Which rule, prompt or tool made each bad output, and what change stops it? | "
            "#11 none | #12 | no-source |") in text
    assert all(f"| {retro.cell(question['heading'])} |" in text for question in work_tickets.standing_fields())
    assert "Home order, strongest first: check, refusal, gate, prefill, checklist line, command, " \
           "setting, sentence." in text

    unfilled = re.sub(r"(## 1\. Collect\n\n).*?(?=\n## 2\.)", r"\1",
                      judged_draft(checkout), flags=re.DOTALL)
    assert any(problem.startswith("1. Collect is empty")
               for problem in retro.steps_problems(unfilled))
    with pytest.raises(work_tickets.QueueError, match="leaves a step of the retro template"):
        retro.run_file(retro.make_parser().parse_args(
            ["file", "30", "--draft", str(commit_doc(checkout, unfilled)), "--repo", REPO,
             "--worktree", str(checkout)]))
    comment = filed(checkout, monkeypatch, judged_draft(checkout))[0][1]["body"]
    at = [comment.index(f"\n## {heading}\n") for heading in headings]
    assert at == sorted(at)
    assert "## 1. Collect\n\nThe facts" in comment
    assert "| What goes well, and what makes it go well? | #11 | #12 none | no-source |" in comment
    assert ("Home: refusal (home 2 of 8), `scripts/work_tickets.py`; tree: open" in comment)
    assert "Open classes: Lost reports." in comment
    assert template_door.refusals(template_door.check(comment, template=retro.TEMPLATE_NAME, **template_door.OWN)) == []


def result_event(cost: float | None, input_tokens: int, output_tokens: int) -> dict:
    """One `list_events` result event, as the session tools answer it."""
    record = {"type": "result", "result": "Done.", "usage": {
        "input_tokens": input_tokens, "cache_creation_input_tokens": 10,
        "cache_read_input_tokens": 100, "output_tokens": output_tokens}}
    if cost is not None:
        record["total_cost_usd"] = cost
    return {"id": f"event-{input_tokens}", "data": record}


@pytest.mark.parametrize("numbered", [False, True])
def test_sessions_adds_each_cloud_session_s_cost_by_its_title_per_issue_role_and_repository(
        checkout, tmp_path, numbered):
    plain = retro.draft(collected(checkout))
    titles = {item.number: item.title for item in collected(checkout).issues}
    sessions = [
        {"id": "session_w1", "title": f"SE/SE/worker/{'11/' if numbered else ''}{titles[11]}",
         "events": [result_event(1.25, 1000, 200), result_event(0.75, 500, 100)]},
        {"id": "session_r1", "title": "SE/SE/reviewer/22" + ("/reviewed-branch" if numbered else ""),
         "events": [result_event(0.5, 300, 50)]},
        {"id": "session_i1", "title": "SE/SE/integrator", "events": [result_event(2.0, 4000, 800)]},
        {"id": "session_k1", "title": "SE/kern/integrator", "events": [result_event(None, 40, 8)]},
        {"id": "session_x1", "title": "an unrelated session", "events": [result_event(9.0, 1, 1)]},
    ]
    found = collected(checkout, sessions=sessions)

    costs = found.costs
    assert (costs["given"], costs["other"], len(costs["sessions"])) == (5, 1, 4)
    assert costs["per_issue"]["11"]["sessions"] == 2  # the worker's and the reviewer's of PR #22
    assert costs["per_issue"]["11"]["cost"] == 2.5
    assert costs["per_issue"]["11"]["tokens"]["input_tokens"] == 1800
    assert costs["per_issue"]["none"]["sessions"] == 2  # the integrators name no issue
    assert costs["per_role"]["worker"]["cost"] == 2.0
    assert costs["per_role"]["integrator"] == {
        "sessions": 2, "cost": 2.0, "tokens": {"input_tokens": 4040,
                                              "cache_creation_input_tokens": 20,
                                              "cache_read_input_tokens": 200,
                                              "output_tokens": 808}}
    assert costs["per_repository"]["SE"]["cost"] == 4.5
    assert costs["per_repository"]["kern"]["cost"] is None  # no result event named a cost
    assert found.extras() == {"costs": costs}

    text = retro.draft(found)
    assert "### Session costs\n\n4 sessions of 5 given carry an SE title; 1 other" in text
    assert "| #11 | 2 | 1800 | 30 | 300 | 350 | $2.50 |" in text
    assert "| kern | 1 | 40 | 10 | 100 | 8 | unknown |" in text
    assert without_block(text, "### Session costs") == plain
    assert retro.read_block(text) == retro.read_block(plain)


def test_collect_reads_the_session_tools_answers_from_a_file(checkout, tmp_path, monkeypatch):
    saved = tmp_path / "sessions.json"
    saved.write_text(json.dumps({"data": [{"id": "s", "title": "SE/SE/integrator",
                                           "events": [result_event(1.0, 10, 1)]}]}),
                     encoding="utf-8")
    args = retro.make_parser().parse_args(["collect", "30", "--sessions", str(saved)])
    seen: dict = {}
    monkeypatch.setattr(retro, "collect", lambda *arguments: seen.update(sessions=arguments[-2]))
    monkeypatch.setattr(retro.work_tickets, "resolve_repo", lambda root, repo: REPO)
    monkeypatch.setattr(retro.work_tickets, "hand_off", lambda: True)
    args.worktree = str(checkout)
    retro.run_collect(args)
    assert [session["title"] for session in seen["sessions"]] == ["SE/SE/integrator"]


# Every retro runs the breaking-release check (work issue 1719) and its draft records the result.


def run_collect_with(checkout, tmp_path, monkeypatch, found_breaking) -> tuple[str, dict, retro.Collected]:
    """run_collect over the window's fake answers, its check answered by `found_breaking`: the
    draft it writes, what the check was asked and the window."""
    asked: dict = {}
    se_modules = retro.sibling("se_modules")

    def check(root, local, finder=None):
        asked["root"] = root
        return found_breaking(se_modules)

    monkeypatch.setattr(se_modules, "breaking", check)
    window = collected(checkout)
    monkeypatch.setattr(retro, "collect", lambda *arguments: window)
    monkeypatch.setattr(retro.work_tickets, "resolve_repo", lambda root, repo: REPO)
    monkeypatch.setattr(retro.work_tickets, "hand_off", lambda: True)
    (checkout / "se.toml").write_text('[components.obs]\nversion = "^5.0"\n', encoding="utf-8")
    out = tmp_path / "draft.md"
    args = retro.make_parser().parse_args(["collect", "30", "--out", str(out)])
    args.worktree = str(checkout)
    assert retro.run_collect(args) == 0
    return out.read_text(encoding="utf-8"), asked, window


def test_collect_runs_the_breaking_release_check_and_the_draft_names_each_finding(checkout, tmp_path,
                                                                                  monkeypatch):
    def behind(se_modules):
        pin = se_modules.PinState(("SE",), se_modules.Module("obs", "", None, "^5.0"), (5, 0, 0), (10, 0, 0))
        return se_modules.Breaking([pin], [])

    text, asked, window = run_collect_with(checkout, tmp_path, monkeypatch, behind)

    assert asked["root"] == checkout
    assert ("### Breaking releases beyond a pin\n\n`se_modules.py breaking` over the project's component "
            "tree, as collect ran it; what to do about a finding is the person's decision.\n\n"
            "```text\nSE pins obs ^5.0, newest 10.0.0\n```\n") in text
    plain = retro.draft(dataclasses.replace(window, breaking=None))
    assert without_block(text, "### Breaking releases beyond a pin") == plain, "the rest is as before"


def test_a_breaking_release_check_that_fails_is_named_in_the_draft(checkout, tmp_path, monkeypatch):
    def fails(se_modules):
        raise se_modules.ModuleError("the required component obs is missing (SE -> obs).")

    text, _, _ = run_collect_with(checkout, tmp_path, monkeypatch, fails)

    assert ("### Breaking releases beyond a pin\n\n`se_modules.py breaking` over the project's component "
            "tree, as collect ran it; what to do about a finding is the person's decision.\n\n"
            "The check failed: the required component obs is missing (SE -> obs).\n") in text


def test_a_project_without_se_toml_pins_nothing_for_the_check(tmp_path):
    assert retro.breaking_releases(tmp_path) == {
        "lines": ["no breaking release beyond a pin: the project has no se.toml"], "error": None}


def test_collect_on_an_overhaul_issue_is_refused_naming_overhaul_read(checkout, tmp_path, monkeypatch, capsys):
    """Overhaul #1993, finding 1: `retro.py collect 1993` ran on an overhaul issue and wrote an empty
    draft. It is refused before any window is read or any draft written, naming the command that takes it."""
    monkeypatch.setattr(work_tickets, "hand_off", lambda: True)
    directory, out = tmp_path / "answers", tmp_path / "retro-1993.md"
    directory.mkdir()
    (directory / "issue-1993.json").write_text(json.dumps(
        {"number": 1993, "title": "overhaul-20261127", "labels": ["discovery"], "state": "open"}),
        encoding="utf-8")
    assert retro.main(["collect", "1993", "--answers", str(directory), "--out", str(out), "--repo", REPO,
                       "--worktree", str(checkout)]) == 1
    captured = capsys.readouterr()
    assert "#1993 is an overhaul issue: run `overhaul.py read 1993` for it" in captured.err
    assert "GitHub plan" not in captured.out and not out.exists()


# se.toml's review keys and the retro-due instance's config keys that carry them (wiring.toml).
WIRED = {("retro", "due_after"): "due-after", ("retro", "failure_weight"): "failure-weight",
         ("retro", "days"): "days", ("retro", "budget"): "budget",
         ("overhaul", "due_after"): "overhaul-after", ("overhaul", "days"): "overhaul-days",
         ("overhaul", "budget"): "overhaul-budget"}


def test_the_greetings_wiring_names_se_tomls_review_settings():
    """The greeting's retro-due instance (wiring.toml) counts by the settings SE's se.toml gives
    `retro.py due`: each review key se.toml sets is the instance's config, and one it leaves to
    the built-in the instance leaves too, so the greeting and `due` answer alike."""
    import tomllib

    root = Path(__file__).resolve().parents[1]
    config = tomllib.loads((root / "wiring.toml").read_text(encoding="utf-8"))[
        "instances"]["retro-due"]["config"]
    wired = {key: config[key] for key in config if key in WIRED.values()}
    given = {WIRED[(table, key)]: value for table in ("retro", "overhaul")
             for key, value in work_tickets.se_table(root, table).items() if (table, key) in WIRED}
    assert wired == given
