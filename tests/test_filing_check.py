"""The filing check (docs/fleet.md "Retro due"): `work_tickets.py file` and `backlog file` run it first;
a due retro or overhaul is filed first and every other filing is refused while one is due or open,
naming it. Running work goes on: only filing runs the check."""

from __future__ import annotations

import ast
from datetime import datetime, timezone
from pathlib import Path

import fake_processes as fake_programs
import pytest

import fake_review_filing
import overhaul_run
import retro
import work_tickets

REPO = "github.com/owner/repo"
NOW = datetime(2026, 11, 23, 12, 0, tzinfo=timezone.utc)
SCRIPTS = Path(__file__).resolve().parents[1] / "scripts"


def issue(number: int, title: str, closed: str | None = None, created: str = "",
          labels: tuple[str, ...] = ("work",), updated: str = "") -> dict:
    return {"number": number, "title": title, "state": "closed" if closed else "open",
            "closed_at": closed, "created_at": created, "updated_at": updated or closed or created,
            "state_reason": "completed" if closed else None, "body": "",
            "labels": [{"name": name} for name in labels]}


def landing(number: int, merged: str) -> dict:
    return {"number": 1000 + number, "title": f"n{number}", "body": f"Fixes #{number}",
            "base": {"ref": "main"}, "head": {"ref": f"n{number}", "sha": ""}, "merged_at": merged}


LAST_RETRO = issue(1, "retro-due-20261101", "2026-11-02T00:00:00Z", "2026-11-01T00:00:00Z",
                   ("retro",))
LAST_OVERHAUL = issue(2, "overhaul-20261101", "2026-11-02T00:00:00Z", "2026-11-01T00:00:00Z",
                      ("discovery",))


class Door:
    """The check's reads: the closed and open issues and the pull requests, as given."""

    def __init__(self, closed=(), opened=(), pulls=(), comments=None) -> None:
        self.closed = [LAST_RETRO, LAST_OVERHAUL, *closed]
        self.opened, self.given_pulls, self.missing = list(opened), list(pulls), []
        self.given_comments = comments or {}

    def closed_issues(self):
        return self.closed

    def open_issues(self):
        return self.opened

    def pulls(self):
        return self.given_pulls

    def issue(self, number):
        return next(item for item in [*self.closed, *self.opened] if item["number"] == number)

    def comments(self, number):
        return self.given_comments.get(number, [])


def landed(count: int, when: str = "2026-11-10T00:00:00Z") -> dict:
    """`count` work issues that came back: closed and landed."""
    return {"closed": [issue(n, f"n{n}", when) for n in range(10, 10 + count)],
            "pulls": [landing(n, when) for n in range(10, 10 + count)]}


@pytest.fixture
def filed(monkeypatch, tmp_path) -> list[str]:
    """The runs the check files, recorded; the checkout's integration branch is main."""
    runs: list[str] = []
    monkeypatch.setattr(work_tickets, "integration_branch", lambda root: "main")
    monkeypatch.setattr(retro, "file_new", lambda root, repo: runs.append("retro")
                        or f"Filed work issue https://github.com/owner/repo/issues/9{len(runs)}")
    monkeypatch.setattr(overhaul_run, "file_overhaul", lambda root, repo: runs.append("overhaul")
                        or f"Filed work issue https://github.com/owner/repo/issues/9{len(runs)}")
    return runs


def check(tmp_path: Path, door: Door, command: str = "file", finding=None) -> None:
    work_tickets.filing_check(tmp_path, REPO, command, door, NOW, finding)


def test_twenty_issues_opened_in_one_session_make_no_retro_due_and_filing_goes_on(tmp_path,
                                                                                   filed):
    """A productive session that files 20 issues is not held back by them: opening counts
    nothing."""
    opened = [issue(n, f"n{n}", created="2026-11-22T10:00:00Z") for n in range(10, 30)]
    check(tmp_path, Door(opened=opened))
    assert filed == []


@pytest.mark.distinct("asserts the refusal's text")
def test_twenty_that_come_back_file_the_retro_first_and_refuse_the_filing(tmp_path, filed):
    with pytest.raises(work_tickets.ReviewDueError) as refused:
        check(tmp_path, Door(**landed(20)))
    assert filed == ["retro"]
    assert str(refused.value) == (
        "work_tickets.py file: a retro is due (20 came back since the last retro (due at 20)), "
        "filed first: Filed work issue https://github.com/owner/repo/issues/91; file files no "
        "other issue until every finding has an outcome and the run is done; running work goes "
        "on (docs/fleet.md \"Retro due\")")
    assert issubclass(work_tickets.ReviewDueError, work_tickets.QueueError)


def test_filing_is_refused_while_a_retro_is_open_naming_it_and_nothing_is_filed(tmp_path, filed):
    """The open retro holds every filing back, due or not, until it is closed; what keeps coming
    back while it is open counts towards the next one."""
    open_retro = issue(40, "retro-due-20261120", created="2026-11-20T00:00:00Z", labels=("retro",))
    for command in ("file", "backlog file"):
        with pytest.raises(work_tickets.ReviewDueError,
                           match=rf"^work_tickets.py {command}: the retro #40 is open and its report "
                                 r"is not in; post it with `uv run --no-project python .*/scripts/retro.py file 40 "
                                 rf".*`retro.py collect 40` writes\), then file its findings with "
                                 rf"`--finding 40:<k>`; {command} files no other issue until every "
                                 "finding has an outcome"):
            check(tmp_path, Door(opened=[open_retro], **landed(25)), command)
    assert filed == []
    found = retro.countdowns(Door(opened=[open_retro], **landed(3, "2026-11-21T00:00:00Z")),
                             REPO, "main", tmp_path, NOW)
    assert (found["retro"].count, found["retro"].open) == (3, [40])


def test_report_state_allows_only_a_named_finding_issue(tmp_path, filed):
    open_retro = issue(40, "retro-due-20261120", created="2026-11-20T00:00:00Z", labels=("retro",))
    marker = fake_review_filing.state_marker("report", 2)
    door = Door(opened=[open_retro], comments={40: [{"body": marker}]})

    check(tmp_path, door, command="file", finding=retro.FindingRef("40:1"))

    with pytest.raises(work_tickets.ReviewDueError, match="retro #40 is in report state"):
        check(tmp_path, door)
    with pytest.raises(work_tickets.ReviewDueError, match="finding 3 is not in the report"):
        check(tmp_path, door, command="file", finding=retro.FindingRef("40:3"))
    assert filed == []


def test_report_state_refuses_finding_without_report_or_after_its_outcome(tmp_path, filed):
    open_retro = issue(40, "retro-due-20261120", created="2026-11-20T00:00:00Z", labels=("retro",))
    finding = retro.FindingRef("40:1")
    for comments, reason in (
        ([], "is running, not in report state"),
        ([{"body": fake_review_filing.state_marker("report", 2) + "\n"
           + fake_review_filing.outcome_marker(1, "declined", "not needed")}], "already recorded as declined"),
    ):
        with pytest.raises(work_tickets.ReviewDueError, match=reason):
            check(tmp_path, Door(opened=[open_retro], comments={40: comments}), finding=finding)
    assert filed == []


def test_an_open_overhaul_holds_filing_back_too(tmp_path, filed):
    open_overhaul = issue(41, "overhaul-20261120", created="2026-11-20T00:00:00Z",
                          labels=("discovery",))
    with pytest.raises(work_tickets.ReviewDueError, match=r"the overhaul #41 is open"):
        check(tmp_path, Door(opened=[open_overhaul]))
    assert filed == []


def test_a_due_overhaul_is_filed_first_and_a_due_retro_before_it(tmp_path, filed):
    """Three retros closed since the last overhaul started (#1, #20, #21) make one due; where a retro is due as
    well, the retro is filed first, as the overhaul reads the closed retros. Each retro blocked an hour,
    so the retro's min gap is at its floor, a day, and holds nothing back two days on."""
    retros = [issue(n, f"retro-due-202611{n}", f"2026-11-{n}T01:00:00Z", f"2026-11-{n}T00:00:00Z",
                    ("retro",)) for n in (20, 21)]
    with pytest.raises(work_tickets.ReviewDueError, match=r"^work_tickets.py file: an overhaul is "
                       r"due \(3 retros closed since the last overhaul \(due at 3\)\)"):
        check(tmp_path, Door(closed=retros))
    assert filed == ["overhaul"]
    filed.clear()
    late = {**landed(20, "2026-11-22T13:00:00Z")}
    with pytest.raises(work_tickets.ReviewDueError, match="a retro is due"):
        check(tmp_path, Door(closed=[*retros, *late["closed"]], pulls=late["pulls"]))
    assert filed == ["retro"]


@pytest.mark.distinct("asserts the reset")
def test_the_counters_reset_at_the_retros_start(tmp_path, filed):
    """Once the due retro has started (been filed) and closed, what it covered no longer counts:
    the next filing goes on."""
    door = Door(**landed(20))
    with pytest.raises(work_tickets.ReviewDueError):
        check(tmp_path, door)
    door.closed.append(issue(91, "retro-due-20261123", "2026-11-23T11:00:00Z",
                             "2026-11-23T10:00:00Z", ("retro",)))
    filed.clear()
    check(tmp_path, door)
    assert filed == []


def test_without_gh_or_relay_the_plan_names_the_check_first(tmp_path, monkeypatch, capsys):
    monkeypatch.setattr(work_tickets, "filing_door", lambda root, repo: None)
    work_tickets.filing_check(tmp_path, REPO, "file")
    assert capsys.readouterr().out == (
        f"Before filing: run `uv run --no-project python {work_tickets.SE_ROOT.as_posix()}/scripts/retro.py "
        f"due --worktree {tmp_path.as_posix()}` and its plan; while it names a retro or an "
        "overhaul due or open, file nothing else (docs/fleet.md \"Retro due\")\n")


def test_file_runs_the_check_first_and_fails_naming_the_open_retro(tmp_path, monkeypatch,
                                                                   capsys, fake_git_door):
    """The filing check `se issues file` and `backlog file` ask first (work_tickets.py filing-gate
    due, components/delegation) refuses while a retro is open, naming it."""
    open_retro = issue(40, "retro-due-20261120", created="2026-11-20T00:00:00Z", labels=("retro",))
    monkeypatch.setattr(work_tickets, "integration_branch", lambda root: "main")
    monkeypatch.setattr(work_tickets, "filing_door", lambda root, repo: Door(opened=[open_retro]))
    for command in ("file", "backlog file"):
        with pytest.raises(work_tickets.QueueError, match="the retro #40 is open"):
            work_tickets.filing_gate(tmp_path, "due", {"repo": REPO, "command": command,
                                                       "finding": None, "body": None})


def test_a_retro_the_check_files_comes_from_its_template_with_no_ready_label(
        tmp_path, monkeypatch, capsys, fake_processes):
    """The retro is filed from .github/ISSUE_TEMPLATE/retro.md through `se issues file`, labelled
    retro and not ready (a retro agent runs it, never a worker), past the check that filed it."""
    asked: list[list[str]] = []

    def answer(invocation):
        words = invocation.words
        asked.append([*words[1:], Path(words[words.index("--body-file") + 1]).read_text(encoding="utf-8")])
        return fake_programs.Answer(0, "Filed work issue https://github.com/o/repo/issues/9\n")
    fake_processes.on(lambda invocation: fake_programs.is_se(invocation)
                      and invocation.words[1:3] == ["issues", "file"], answer)
    monkeypatch.setattr(work_tickets, "today_stamp", lambda: "20261123")
    retro.file_new(tmp_path, REPO)
    words, body = asked[0][:-1], asked[0][-1]
    assert words[words.index("--title") + 1] == "retro-due-20261123"
    assert words[words.index("--label") + 1] == "retro" and {"--no-gate", "--not-ready"} <= set(words)
    assert "retro.py collect <this issue> --out <draft>" in body


def test_running_work_is_not_stopped_only_filing_runs_the_check():
    """Only the filing gate calls the check, which `se issues file` and `backlog file` ask
    (components/delegation door_test.go holds the Go side); start, deliver, integrate and every other
    command never do, so running work goes on while a retro is due or open."""
    tree = ast.parse((SCRIPTS / "work_tickets.py").read_text(encoding="utf-8"))
    callers = sorted(
        node.name for node in ast.walk(tree) if isinstance(node, ast.FunctionDef)
        and any(isinstance(call, ast.Call) and isinstance(call.func, ast.Name)
                and call.func.id == "filing_check" for call in ast.walk(node)))
    assert callers == ["filing_gate"]


# One open run of each kind that holds filing (retro.py RUN_KINDS), as the filing check reads it.
OPEN_RUNS = {"retro": issue(40, "retro-due-20261120", created="2026-11-20T00:00:00Z",
                            labels=("retro",)),
             "overhaul": issue(40, "overhaul-20261120", created="2026-11-20T00:00:00Z",
                               labels=("discovery",))}


def test_every_run_kind_that_holds_filing_is_one_the_table_names():
    """The class, not its instances (SE#2006): the filing check holds filing for each kind of
    RUN_KINDS and for no other, so a kind added there files its own findings the same way."""
    assert set(retro.RUN_KINDS) == set(OPEN_RUNS) == {"retro", "overhaul"}
    for name, kind in retro.RUN_KINDS.items():
        assert retro.run_kind_of(retro.issue_of(OPEN_RUNS[name])) is kind
        assert kind.reference.search(f"Takes {name} #40 finding 2.").groups() == ("40", "2")


@pytest.mark.parametrize("kind", sorted(retro.RUN_KINDS))
def test_every_run_kind_files_its_own_findings_once_its_report_is_in(tmp_path, filed, kind):
    """No run deadlocks the filing it holds (SE#2006, overhaul #1993 finding 4): while it runs,
    every filing is refused, its findings too; once its report is in, `file --finding <run>:<k>`
    passes for its findings alone and every other filing is still refused."""
    run = OPEN_RUNS[kind]
    with pytest.raises(work_tickets.ReviewDueError, match=rf"the {kind} #40 is open"):
        check(tmp_path, Door(opened=[run]))
    with pytest.raises(work_tickets.ReviewDueError, match="is running, not in report state"):
        check(tmp_path, Door(opened=[run]), finding=retro.FindingRef("40:1"))
    door = Door(opened=[run], comments={40: [{"body": fake_review_filing.state_marker("report", 2)}]})
    assert check_kind(tmp_path, door, retro.FindingRef("40:2")) == kind
    with pytest.raises(work_tickets.ReviewDueError, match=rf"{kind} #40 is in report state; file "
                                                          r"only its findings with `work_tickets.py "
                                                          r"file --finding 40:<k>`"):
        check(tmp_path, door)
    assert filed == []


def blessed_door(kind: str, closed: bool) -> "Door":
    """Run #40 of `kind`, blessed with two findings: open, or closed by its blessing."""
    run = dict(OPEN_RUNS[kind])
    if closed:
        run.update(state="closed", closed_at="2026-11-21T00:00:00Z", state_reason="completed")
    comments = {40: [{"body": fake_review_filing.state_marker("blessed", 2)}]}
    return Door(closed=[run], comments=comments) if closed else Door(opened=[run], comments=comments)


@pytest.mark.parametrize("kind", sorted(retro.RUN_KINDS))
def test_a_blessed_run_of_every_kind_holds_nothing_and_its_findings_stay_fileable(tmp_path, filed,
                                                                                  kind):
    """No run deadlocks the filing it holds (SE#2006): a blessed run, open while its closing write
    is pending or closed by it, refuses no filing, and its findings are filed with `file --finding`
    after it, the overhaul's as the retro's."""
    for closed in (False, True):
        door = blessed_door(kind, closed)
        check(tmp_path, door)
        assert check_kind(tmp_path, door, retro.FindingRef("40:1")) == kind
        with pytest.raises(work_tickets.ReviewDueError, match="finding 3 is not in the report"):
            check(tmp_path, door, finding=retro.FindingRef("40:3"))
    assert filed == []


@pytest.mark.parametrize("kind", sorted(retro.RUN_KINDS))
def test_every_run_kinds_report_opens_its_findings(kind, monkeypatch):
    """A retro's report puts it in report state, open for its findings until its blessing or its
    last outcome; an overhaul's report is its blessing, the gate open; a report with no finding
    closes either at once. The last outcome closes the run still open, a blessed overhaul too."""
    steps = retro.file_steps(REPO, 40, ["the report"], 2, what=kind).steps
    phase = "blessed" if kind == "overhaul" else "report"
    assert steps[1].arguments["body"].startswith(fake_review_filing.state_marker(phase, 2))
    assert [step.tool for step in steps] == ["add_issue_comment", "add_issue_comment"]
    assert [step.tool for step in retro.file_steps(REPO, 40, ["r"], 0, what=kind).steps][-1] == \
        "issue_write"

    class RunDoor(retro.GhDoor):
        missing: list = []

        def __init__(self):
            self.given = [{"body": fake_review_filing.state_marker(phase, 2)}]
            self.closed = False

        def comments(self, number):
            return self.given

        def issue(self, number):
            if number == 40:
                return OPEN_RUNS[kind]
            return {"number": 99, "state": "open", "labels": [{"name": "work"}],
                    "body": f"{kind} #40 finding 2"}

    door = RunDoor()
    monkeypatch.setattr(work_tickets, "hand_off", lambda: False)
    monkeypatch.setattr(retro, "issue_actions", lambda root, tracker, _: {
        "comment_issue": lambda arguments, _: door.given.append({"body": arguments["body"]}),
        "close_issue": lambda arguments, _: setattr(door, "closed", True)})
    retro.record_outcome(Path("."), REPO, retro.FindingRef("40:1"), "merged", "2", door)
    assert door.closed is False
    retro.record_outcome(Path("."), REPO, retro.FindingRef("40:2"), "issue", "99", door)
    assert door.closed is True
    assert retro.filing_state(door.given).outcomes == {1: ("merged", "2"), 2: ("issue", "99")}


def check_kind(tmp_path: Path, door: Door, finding) -> str | None:
    return work_tickets.filing_check(tmp_path, REPO, "file", door, NOW, finding)
