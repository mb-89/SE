"""Publication requires the public check; landing requires the suite as well.

Every program the guard runs, its suite, se's hooks and the scripts they run, is answered in this
process by the process door's fake (`fake_processes`, tests/fake_processes.py): the suite by
`suite_of_verdict`, the hooks and scripts by their logic and `main`; the hooks' own shell runs in
their entry tests (tests/test_public_check.py). git is the door's fake (`door_fake`,
tests/conftest.py): in memory, or behind a state file (`HOOKS_RUN`) for a test whose git runs se's
hooks, which only that fake runs."""
import importlib.util
import json
import os
from pathlib import Path
import sys

import pytest

import child_environment
import fake_git
import fake_processes as fake_processes_module
import git_door


PROJECT = Path(__file__).resolve().parents[1]
SPEC = importlib.util.spec_from_file_location("work_tickets", PROJECT / "scripts" / "work_tickets.py")
work_tickets = importlib.util.module_from_spec(SPEC)
sys.modules.setdefault("work_tickets", work_tickets)
SPEC.loader.exec_module(work_tickets)
verdicts = work_tickets.sibling("verdicts")
# The interpreter by its bare name: se.toml is committed and public-checked, so it carries no
# machine path (a runner's /home/<name>/...).
INTERPRETER = Path(sys.executable)
SUITE = f'["{INTERPRETER.name}", "-c", "import sys; sys.exit(open(\'verdict.txt\').read().strip() != \'pass\')"]'


def suite_of_verdict(call: fake_processes_module.Invocation) -> fake_processes_module.Answer:
    """`SUITE` as the process door's fake answers it: it passes where verdict.txt, in the checkout
    the suite runs in, says pass."""
    return fake_processes_module.Answer(int((call.cwd / "verdict.txt").read_text(encoding="utf-8").strip() != "pass"))


def git(root: Path, *arguments: str) -> str:
    result = git_door.run(*arguments, root=root)
    assert result.returncode == 0, result.stderr
    return result.stdout.strip()


def commit(root: Path, verdict: str = "pass", name: str = "work.txt", text: str = "work") -> str:
    (root / "verdict.txt").write_text(verdict, encoding="utf-8")
    (root / name).write_text(text, encoding="utf-8")
    git(root, "add", "-A")
    git(root, "commit", "-q", "-m", f"Change {name}")
    return git(root, "rev-parse", "HEAD")


def accepted(root: Path, **change: str) -> str:
    """`commit`, with the passing suite and public check verdicts on its tree that every push needs
    (work_tickets.acceptance): for a test of what a push does besides."""
    head = commit(root, **change)
    verdicts.record(root, "suite", head, True)
    verdicts.record(root, "public-check", head, True)
    return head


def accept_head(root: Path) -> None:
    """The passing verdicts on HEAD's tree, as `accepted` records them: for a merge commit."""
    verdicts.record(root, "suite", "HEAD", True)
    verdicts.record(root, "public-check", "HEAD", True)


IDENTITY = '[project]\nidentity = "alice <alice@example.com>"\n'


def build_checkout(tmp_path: Path) -> None:
    origin, root = tmp_path / "origin.git", tmp_path / "main"
    fake_git.init(origin, "--bare", "-b", "main")
    fake_git.clone(origin, root)
    git(root, "config", "user.name", "alice")
    git(root, "config", "user.email", "alice@example.com")
    git(root, "config", "core.hooksPath", str(tmp_path / "no-hooks"))
    (root / "se.toml").write_text(f"{IDENTITY}[tests]\ncommand = {SUITE}\n", encoding="utf-8")
    commit(root, name="base.txt")
    git(root, "push", "-q", "origin", "main")


# A test whose git runs se's hooks takes the fake git behind a state file, the one that runs them;
# so does a test whose `pusher` is the hook.
HOOKS_RUN = pytest.mark.usefixtures("shared_fake_git")


@pytest.fixture
def checkout(tmp_path: Path, monkeypatch, request: pytest.FixtureRequest, fake_processes) -> Path:
    """A clone of a bare origin on main, the integration branch, without hooks; its suite passes
    where verdict.txt says pass (`suite_of_verdict`). Its git is the fake in memory, or the state
    file where the test's git runs se's hooks (`HOOKS_RUN`, or the hook as its `pusher`)."""
    callspec = getattr(request.node, "callspec", None)
    hooked = "shared_fake_git" in request.fixturenames or (callspec and callspec.params.get("pusher") == "hook")
    request.getfixturevalue("shared_fake_git" if hooked else "fake_git_door")
    fake_processes.on(INTERPRETER.name, suite_of_verdict)
    # The pre-push hook's guard is the Go delivery component's (`se delivery verified`), whose tests
    # hold its verdicts; a push through the hooks here passes it, for a test of what else it gates.
    fake_processes.on(fake_processes_module.is_se_delivery, fake_processes_module.se_delivery(
        {"verified": "Verified: the hook's guard passes\n"}))
    monkeypatch.setattr(work_tickets, "local_config_path", lambda: tmp_path / "no-local.toml")
    build_checkout(tmp_path)
    return tmp_path / "main"


def save_snapshot(root: Path, issue: dict) -> None:
    """Record `issue` as intake's snapshot of the work issue (`se issues intake`, components/delegation)."""
    work = root / ".se" / "work"
    work.mkdir(parents=True, exist_ok=True)
    (work / "issue.json").write_text(json.dumps(issue, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")


def work_issue(root: Path, branch: str, *labels: str, repo: str = "git.example/o/origin",
               comments: tuple[str, ...] = ()) -> None:
    """Record the work issue titled `branch` in `root`, as intake does, with the comments' bodies;
    by default it is for the repository origin names (origin.git), by its `repo:` label."""
    save_snapshot(root, {
        "repo": repo, "number": 7, "url": f"https://{repo}/issues/7", "title": branch,
        "body": "", "labels": [{"name": label} for label in (labels or ("repo:origin",))],
        "comments": [{"id": str(index), "body": body} for index, body in enumerate(comments)],
    })


def test_the_fixture_commits_no_machine_path(checkout):
    """A checkout under /home/<name> (a CI runner's) would fail the fixture's own public check."""
    text = (checkout / "se.toml").read_text(encoding="utf-8")
    assert INTERPRETER.parent.as_posix() not in text and str(INTERPRETER.parent) not in text


def run_suite(root: Path) -> None:
    try:
        work_tickets.run_suite(root)
    except work_tickets.QueueError:
        pass


def origin_main(root: Path) -> str:
    return git(root.parent / "origin.git", "rev-parse", "main")


def push_main(root: Path, capfd) -> tuple[bool, str]:
    """Push main with work_tickets.py push: whether it pushed, and what it said. The pre-push hook's
    guard, `se delivery verified`, is the Go delivery component's, whose tests hold its verdicts
    (components/delivery/verified_test.go)."""
    code = work_tickets.main(["push", "main", "--worktree", str(root)])
    captured = capfd.readouterr()
    return code == 0, captured.out + captured.err


CASES = {
    "no verdict": (lambda root: commit(root), False, "suite: no verdict is recorded"),
    "a failing verdict": (
        lambda root: (commit(root, "fail"), run_suite(root)), False,
        "suite: its recorded verdict is a failure"),
    "a passing verdict for another tree": (
        lambda root: (commit(root), run_suite(root), commit(root, name="later.txt")), False,
        "suite: no verdict is recorded"),
    "a passing verdict for this tree": (lambda root: (commit(root), run_suite(root)), True, ""),
}


@pytest.mark.parametrize("case", CASES)
def test_push_needs_a_passing_suite_verdict_on_the_tree_it_pushes(checkout, capfd, case):
    prepare, passes, refusal = CASES[case]
    prepare(checkout)
    before = origin_main(checkout)
    pushed, output = push_main(checkout, capfd)
    assert pushed is passes, output
    if passes:
        assert origin_main(checkout) == git(checkout, "rev-parse", "HEAD")
        return
    assert origin_main(checkout) == before
    head = git(checkout, "rev-parse", "HEAD")
    assert f"{refusal} for commit {head[:12]}" in output
    assert "Remedy: check out" in output and "work_tickets.py suite" in output


GO_SUITE = '[tests.beside.go-components]\ncommand = ["go", "test", "./..."]\n'


@pytest.mark.parametrize("run_failed_suite", [False, True])
def test_work_branch_publication_does_not_require_a_suite_verdict(
        checkout, capfd, fake_processes, run_failed_suite):
    """Publication is not landing acceptance, even if a recorded suite failed."""
    (checkout / "se.toml").write_text(f"{IDENTITY}[tests]\ncommand = {SUITE}\n{GO_SUITE}",
                                      encoding="utf-8")
    go = {"code": 1}
    fake_processes.on("go", lambda call: fake_processes_module.Answer(
        go["code"], "--- FAIL: TestFleet (0.00s)\nFAIL\n" if go["code"] else "ok\n"))
    git(checkout, "switch", "-q", "-c", "topic")
    commit(checkout)
    work_issue(checkout, "topic")
    (checkout / ".git" / "info").mkdir(exist_ok=True)  # the work issue's record, as setup ignores it
    (checkout / ".git" / "info" / "exclude").write_text(".se/\n", encoding="utf-8")
    if run_failed_suite:
        run_suite(checkout)
        capfd.readouterr()
    head = git(checkout, "rev-parse", "HEAD")
    assert work_tickets.main(["push", "topic", "--worktree", str(checkout)]) == 0
    assert git(checkout.parent / "origin.git", "rev-parse", "topic") == head


def test_focused_suite_routes_targets_and_keeps_evidence_out_of_resume_and_landing(
        checkout, monkeypatch, capsys):
    (checkout / "se.toml").write_text(
        '[tests]\ncommand = ["uv", "run", "pytest", "-q"]\n'
        '[tests.beside.go]\ncommand = ["go", "test", "-timeout=0", "./..."]\n'
        'directory = "components"\n', encoding="utf-8")
    (checkout / "tests").mkdir()
    (checkout / "tests" / "test_sample.py").write_text("def test_sample(): pass\n", encoding="utf-8")
    (checkout / "components" / "sample").mkdir(parents=True)
    monkeypatch.setattr(work_tickets, "resolve_dependencies", lambda root: None)
    calls = []

    def python_run(root, command):
        calls.append(command)
        return work_tickets.SuiteRun(1.0, 0, "1 passed in 1.0s", "1 passed in 1.0s", [])

    def go_run(root, suite, command, keyed):
        calls.append(command)
        assert keyed == {}
        (work_tickets.battery_folder() / "go.jsonl").write_text(
            '{"Action":"pass","Package":"example/sample","Test":"TestOne"}\n', encoding="utf-8")
        return 2.0, 0, "ok  \texample/sample\t2.0s"

    monkeypatch.setattr(work_tickets, "time_suite", python_run)
    monkeypatch.setattr(work_tickets, "run_go_json", go_run)
    battery_dir = work_tickets.checkout_lock.lock_path(checkout).parent / "se-battery"
    battery_dir.mkdir(exist_ok=True)
    (battery_dir / "verdicts.json").write_text('{"existing": {"verdict": "passed"}}', encoding="utf-8")
    assert work_tickets.main(["suite", "--focus", "--python-file", "tests/test_sample.py::test_sample",
                              "--go-package", "./sample", "--go-run", "^TestOne$",
                              "--worktree", str(checkout)]) == 0
    assert calls == [["uv", "run", "pytest", "-q", "-vv", "-n", "0", "tests/test_sample.py::test_sample"],
                     ["go", "test", "-timeout=0", "-count=1", "-run", "^TestOne$", "./sample"]]
    evidence_file, = battery_dir.glob("focused-*.json")
    evidence = json.loads(evidence_file.read_text(encoding="utf-8"))
    assert evidence["passed"] and evidence["go_run"] == "^TestOne$"
    assert evidence["runs"][1]["tests"][0]["test"] == "TestOne"
    assert json.loads((battery_dir / "verdicts.json").read_text(encoding="utf-8")) == {
        "existing": {"verdict": "passed"}}
    assert not list(verdicts.store(checkout, "suite").glob("*.json"))
    assert "not a suite verdict" in capsys.readouterr().out


def test_focused_suite_refuses_missing_or_invalid_targets_without_running_suite(checkout, monkeypatch, capsys):
    monkeypatch.setattr(work_tickets, "run_suite", lambda *args, **kwargs: pytest.fail("full suite ran"))
    for args in (["--focus"], ["--focus", "--go-run", "TestX"],
                 ["--focus", "--python-file", "../outside.py"],
                 ["--python-file", "tests/test_sample.py"]):
        assert work_tickets.main(["suite", *args, "--worktree", str(checkout)]) == 1
        assert "suite" in capsys.readouterr().err


def test_landing_reads_exact_tree_evidence_without_starting_a_suite(checkout, monkeypatch):
    head = commit(checkout)
    monkeypatch.setattr(work_tickets, "run_suite", lambda *args, **kwargs: pytest.fail("suite ran"))
    with pytest.raises(work_tickets.QueueError, match="no suite was started") as error:
        work_tickets.require_landing_suite(checkout)
    assert head in str(error.value)
    assert "work_tickets.py suite --worktree <checkout>" in str(error.value)
    verdicts.record(checkout, "suite", head, True, selection={"tests": ["tests/test_example.py"]})
    assert "passing suite evidence" in work_tickets.require_landing_suite(checkout)


def test_landing_refuses_evidence_for_a_different_tree_without_starting_a_suite(checkout, monkeypatch):
    head = commit(checkout)
    verdicts.record(checkout, "suite", head, True)
    current = commit(checkout, text="another tree")
    monkeypatch.setattr(work_tickets, "run_suite", lambda *args, **kwargs: pytest.fail("suite ran"))

    with pytest.raises(work_tickets.QueueError, match="no suite was started") as error:
        work_tickets.require_landing_suite(checkout)

    assert current in str(error.value)
    assert "work_tickets.py suite --worktree <checkout>" in str(error.value)


def test_a_failed_check_of_the_tree_fails_the_suite_before_its_tests_run(checkout, fake_processes):
    """se.toml [tests.checks] run before the suite (work_tickets.TreeCheck): one that fails records
    a failed verdict and refuses, naming it and its refusal rather than its warnings, and the
    tests never run; so the one acceptance holds it wherever the suite runs."""
    (checkout / "se.toml").write_text(
        f'{IDENTITY}[tests]\ncommand = {SUITE}\n[tests.checks.layout]\ncommand = ["lint", "--check"]\n',
        encoding="utf-8")
    ran = []
    fake_processes.on("lint", lambda call: fake_processes_module.Answer(
        1, "lint: warning: an old habit\nlint: skills/x.md differs from its source\n"))
    fake_processes.on(INTERPRETER.name, lambda call: (ran.append(call), suite_of_verdict(call))[1])
    head = commit(checkout)

    with pytest.raises(work_tickets.QueueError) as refused:
        work_tickets.run_suite(checkout)

    assert ran == []
    assert "check layout failed: lint --check in . exited 1 ([tests.checks.layout] in se.toml)" in str(refused.value)
    assert "skills/x.md differs from its source" in str(refused.value)
    assert "an old habit" not in str(refused.value)
    assert verdicts.verdict(checkout, "suite", git(checkout, "rev-parse", f"{head}^{{tree}}"))["passed"] is False


@pytest.mark.parametrize("table", ['[tests.checks.x]\ncommand = "lint"\n',
                                   '[tests.checks.x]\ncommand = ["lint"]\ndirectory = "../up"\n',
                                   '[tests.checks.x]\ncommand = ["lint"]\npaths = ["a/"]\n'])
def test_a_malformed_check_of_the_tree_is_refused_naming_its_table(checkout, table):
    (checkout / "se.toml").write_text(f"{IDENTITY}[tests]\ncommand = {SUITE}\n{table}", encoding="utf-8")
    with pytest.raises(work_tickets.QueueError, match=r"\[tests\.checks\.x\] in "):
        work_tickets.suite_budget(checkout)


def _cut_from_the_other_host(checkout: Path, tmp_path: Path, tagged: bool) -> None:
    """Branch `topic` with one own commit on a main only the remote `other` holds; `tagged` also
    puts a local tag on that main, as a tag fetched from the other host does."""
    other = tmp_path / "other.git"
    fake_git.init(other, "--bare", "-b", "main")
    git(checkout, "remote", "add", "other", str(other))
    settings = (checkout / "se.toml").read_text(encoding="utf-8")
    git(checkout, "switch", "-q", "--orphan", "elsewhere")
    (checkout / "se.toml").write_text(settings, encoding="utf-8")
    commit(checkout, name="elsewhere.txt")
    git(checkout, "push", "-q", "other", "elsewhere:main")
    git(checkout, "fetch", "-q", "other")
    if tagged:
        git(checkout, "tag", "v9.9.9", "other/main")
    git(checkout, "switch", "-q", "-c", "topic", "other/main")
    commit(checkout, name="topic.txt")


@pytest.mark.parametrize("public_check", [True, False], ids=["checked", "unchecked"])
@pytest.mark.parametrize("tagged", [False, True], ids=["untagged", "tagged"])
def test_push_refuses_a_branch_carrying_history_only_another_remote_holds(checkout, tmp_path, capsys,
                                                                          tagged, public_check):
    """A project on two hosts shares trees, not histories: a branch cut from the other host's main
    must not copy that host's commits to origin, however its own commits look and whether or not
    the public check is on; a local tag on that history proves nothing about origin."""
    if not public_check:
        (checkout / "se.toml").write_text(f"{IDENTITY}public_check = false\n[tests]\ncommand = {SUITE}\n",
                                          encoding="utf-8")
    _cut_from_the_other_host(checkout, tmp_path, tagged)
    verdicts.record(checkout, "suite", "HEAD", True)
    verdicts.record(checkout, "public-check", "HEAD", True)

    assert work_tickets.main(["push", "topic", "--worktree", str(checkout)]) == 1

    assert "carries 1 commit(s) that another remote holds but origin does not" in capsys.readouterr().err
    assert git_door.run("rev-parse", "--verify", "--quiet", "refs/heads/topic",
                        root=tmp_path / "origin.git").returncode != 0
    git(checkout, "switch", "-q", "-c", "clean", "origin/main")
    accepted(checkout, name="clean.txt")
    work_issue(checkout, "clean")
    assert work_tickets.main(["push", "clean", "--worktree", str(checkout)]) == 0


@pytest.mark.parametrize("argument", ["HEAD:refs/heads/topic", "topic:main", "+topic", "v9.9.9"])
def test_push_refuses_anything_but_a_local_branch_even_without_a_public_check(checkout, tmp_path,
                                                                             capsys, argument):
    """A refspec, tag or commit would reach git push unresolved, past the history guard."""
    (checkout / "se.toml").write_text(f"{IDENTITY}public_check = false\n[tests]\ncommand = {SUITE}\n",
                                      encoding="utf-8")
    _cut_from_the_other_host(checkout, tmp_path, tagged=True)

    assert work_tickets.main(["push", argument, "--worktree", str(checkout)]) == 1

    assert "is no local branch; nothing was pushed" in capsys.readouterr().err
    origin = tmp_path / "origin.git"
    assert git_door.run("rev-parse", "--verify", "--quiet", "refs/heads/topic", root=origin).returncode != 0
    assert git_door.run("rev-parse", "--verify", "--quiet", "refs/tags/v9.9.9", root=origin).returncode != 0
    assert git_door.run("rev-list", "--count", "main", root=origin).stdout.strip() == "1"


def test_the_suite_records_pass_and_fail_on_the_tree_of_its_commit(checkout, capsys):
    head = commit(checkout)
    run_suite(checkout)
    tree = git(checkout, "rev-parse", "HEAD^{tree}")
    recorded = verdicts.verdict(checkout, "suite", tree)
    assert recorded["passed"] is True and recorded["commit"] == head
    assert recorded["seconds"] is not None
    commit(checkout, "fail")
    run_suite(checkout)
    assert verdicts.verdict(checkout, "suite", git(checkout, "rev-parse", "HEAD^{tree}"))["passed"] is False
    assert "Suite verdict recorded: failed" in capsys.readouterr().out


def test_the_suite_on_a_changed_checkout_records_nothing(checkout, capsys):
    commit(checkout)
    (checkout / "untracked.txt").write_text("x", encoding="utf-8")
    run_suite(checkout)
    assert verdicts.verdict(checkout, "suite", git(checkout, "rev-parse", "HEAD^{tree}")) is None
    assert "Suite verdict not recorded" in capsys.readouterr().out


def test_the_suite_beside_se_s_own_untracked_lock_records_its_verdict(checkout, capsys):
    """SE's own untracked files do not keep the suite from recording evidence."""
    commit(checkout)
    (checkout / "se.lock").write_text("# written by se\n", encoding="utf-8")
    runtime = checkout / ".se" / ".runtime"
    runtime.mkdir(parents=True)
    (runtime / "ci-probe.json").write_text("{}", encoding="utf-8")
    run_suite(checkout)
    assert verdicts.verdict(checkout, "suite", git(checkout, "rev-parse", "HEAD^{tree}"))["passed"]
    assert "Suite verdict recorded: passed" in capsys.readouterr().out


def test_local_work_keeps_tracked_changes_in_se_folder(monkeypatch, checkout):
    status = "?? .se/.runtime/relay/answer.json\0 M .se/tracked.txt\0?? other.txt\0"
    monkeypatch.setattr(work_tickets, "checked_git", lambda *args: status)
    assert work_tickets.local_work(checkout) == {".se/tracked.txt", "other.txt"}


def test_a_suite_over_its_limit_records_a_pass(checkout, monkeypatch):
    """No time budget refuses (rule tst-003): a passing suite over its limit passes the push gate."""
    commit(checkout)
    ticks = iter([0.0, 500.0])
    monkeypatch.setattr(work_tickets, "clock", lambda: next(ticks))
    run_suite(checkout)
    assert verdicts.verdict(checkout, "suite", git(checkout, "rev-parse", "HEAD^{tree}"))["passed"] is True


def test_a_worktree_shares_the_verdicts_of_its_repository(checkout, tmp_path):
    head = commit(checkout)
    verdicts.record(checkout, "suite", head, True)
    git(checkout, "worktree", "add", "-q", str(tmp_path / "other"), head)
    assert verdicts.refusal(tmp_path / "other", "suite", head, "x") is None


def test_a_release_commit_carries_its_parents_suite_verdict(checkout):
    (checkout / "se.toml").write_text(
        f'{IDENTITY}version = "1.0.0"\n[tests]\ncommand = {SUITE}\n', encoding="utf-8")
    commit(checkout)
    git(checkout, "tag", "v1.0.0")
    git(checkout, "switch", "-q", "-c", "fix/topic-20261106")
    commit(checkout, name="fix.txt")
    git(checkout, "switch", "-q", "main")
    git(checkout, "merge", "-q", "--no-ff", "-m", "Integrate fix/topic-20261106: fix",
        "-m", "Release-kind: patch", "fix/topic-20261106")
    run_suite(checkout)
    merge_tree = git(checkout, "rev-parse", "HEAD^{tree}")
    assert work_tickets.release(checkout, "main") == ("v1.0.1", [("fix/topic-20261106", "patch")])
    release_tree = git(checkout, "rev-parse", "HEAD^{tree}")
    assert git(checkout, "log", "-1", "--format=%s") == "Release v1.0.1"
    recorded = verdicts.verdict(checkout, "suite", release_tree)
    assert recorded["passed"] is True and recorded["carried_from"] == merge_tree


def test_the_suite_notes_its_time_and_limit_in_the_metrics_line(checkout, tmp_path, monkeypatch,
                                                                 capsys):
    """docs/running.md "Metrics": the suite's wall time and its [tests] limit, which the report flags. One
    clock that ticks a second at each reading times the command and its suite, which the process
    door's fake answers at once."""
    path = tmp_path / "metrics.jsonl"
    monkeypatch.setenv("SE_METRICS", str(path))
    ticks = iter(range(1000))
    tick = lambda: float(next(ticks))  # noqa: E731
    monkeypatch.setattr(work_tickets, "clock", tick)
    monkeypatch.setattr(work_tickets.metrics, "clock", tick)

    assert work_tickets.main(["suite", "--worktree", str(checkout)]) == 0

    line = json.loads(path.read_text(encoding="utf-8"))
    assert line["command"] == "work_tickets.py suite" and line["suite_limit_seconds"] == 120
    assert 0 < line["suite_seconds"] <= line["wall_seconds"]


# A push of the work branch after its delivery (docs/fleet.md "Late push", components/delivery/latepush.go).
WORK_BRANCH = "fix/topic-20261114"


def hook_push(root: Path, branch: str = WORK_BRANCH) -> tuple[int, str]:
    """Push `branch` with a plain git push through se's hooks: its exit code and what it said."""
    git(root, "config", "core.hooksPath", str(PROJECT / ".githooks"))
    pushed = git_door.run("push", "-q", "origin", branch, root=root)
    return pushed.returncode, pushed.stdout + pushed.stderr


def delivered_work_branch(root: Path) -> str:
    """The work branch, pushed and delivered at its tip (as deliver records it); its tip."""
    git(root, "switch", "-q", "-c", WORK_BRANCH)
    tip = accepted(root, name="fix.txt")
    work_issue(root, WORK_BRANCH)
    assert work_tickets.main(["push", "--worktree", str(root)]) == 0
    work_tickets.record_delivered_tip(root, WORK_BRANCH, tip)
    return tip


@HOOKS_RUN
def test_push_redeliver_records_its_tip_first_so_even_the_refusing_setting_lets_it_through(
        checkout, capfd):
    (checkout / "se.toml").write_text(
        f'{IDENTITY}[deliver]\nlate_push = "refuse"\n[tests]\ncommand = {SUITE}\n', encoding="utf-8")
    delivered_work_branch(checkout)
    later = accepted(checkout, name="late.txt")
    git(checkout, "config", "core.hooksPath", str(PROJECT / ".githooks"))
    assert work_tickets.main(["push", "--redeliver", "--worktree", str(checkout)]) == 0
    assert "late push" not in "".join(capfd.readouterr())
    assert fake_processes_module.delivered_tip(checkout / ".se" / "work") == {"branch": WORK_BRANCH, "tip": later}


def test_a_failed_redelivery_push_puts_the_record_back(checkout, monkeypatch):
    tip = delivered_work_branch(checkout)
    commit(checkout, name="late.txt")

    def refused(root, branch=None):
        raise work_tickets.QueueError("push refused")

    monkeypatch.setattr(work_tickets, "push", refused)
    assert work_tickets.main(["push", "--redeliver", "--worktree", str(checkout)]) == 1
    assert fake_processes_module.delivered_tip(checkout / ".se" / "work") == {"branch": WORK_BRANCH, "tip": tip}


# Landing without CI (docs/tests.md "Landing without CI"): where se.toml on the pushed commit's parent sets
# [tests] ci = false, the integrator's commit status stands in for missing local verdicts.

NO_CI = f"{IDENTITY}[tests]\ncommand = {SUITE}\nci = false\n"
CONTEXT = work_tickets.trust.STATUS_CONTEXT


class StatusHost:
    """The host's commit statuses as work_tickets' door reads them, the integrator alice (the
    owner of origin, git.example/alice/project); no network."""

    def __init__(self) -> None:
        self.listed: dict[str, list[dict]] = {}
        self.landed_by: dict[str, list[str]] = {}
        self.reads: list[str] = []

    def __call__(self, root: Path, repo: str) -> "StatusHost":
        return self

    def statuses(self, sha: str) -> list[dict]:
        self.reads.append(sha)
        return list(reversed(self.listed.get(sha, [])))

    def merged_heads(self, sha: str) -> list[str]:
        return self.landed_by.get(sha, [])

    def write(self, root: Path, sha: str, *, tree: str | None = None, suite: str | None = None,
              creator: str = "alice", state: str = "success", context: str = CONTEXT) -> None:
        """A status on `sha`, by default the integrator's pass for exactly `sha`'s tree and suite."""
        tree = tree or git(root, "rev-parse", f"{sha}^{{tree}}")
        suite = suite or work_tickets.trust.suite_hash(root, sha)
        listed = self.listed.setdefault(sha, [])
        listed.append({"id": len(listed) + 1, "state": state, "context": context,
                       "creator": {"login": creator},
                       "description": work_tickets.trust.status_description(tree, suite)})


@pytest.fixture
def host(monkeypatch) -> StatusHost:
    fake = StatusHost()
    monkeypatch.setattr(work_tickets, "GitHub", fake)
    monkeypatch.setattr(work_tickets, "hand_off", lambda: False)
    monkeypatch.setattr(work_tickets, "remote_repo", lambda root: "git.example/alice/project")
    return fake


def without_ci(root: Path) -> str:
    """main's se.toml with ci = false, then a commit on it whose tree has no local verdict."""
    (root / "se.toml").write_text(NO_CI, encoding="utf-8")
    commit(root, name="setting.txt")
    return commit(root, name="later.txt")


def test_without_ci_push_accepts_the_status_as_the_hook_does(checkout, host, capfd, fake_processes):
    """push prints the line by which the guard of an integration-branch push accepts the
    integrator's status and pushes; which status it accepts is the Go guard's tests'
    (components/delivery/verified_test.go TestWithoutCITheGuardAsksCiTrustOfTheStatusesOfEachHead)."""
    head = without_ci(checkout)
    host.write(checkout, head)
    fake_processes.on(fake_processes_module.is_se_delivery, fake_processes_module.se_delivery({
        "guard-push": f"Verified: {head[:12]} carries the integrator alice's status {CONTEXT}: tree x passed\n"}))
    pushed, output = push_main(checkout, capfd)
    assert pushed, output
    assert origin_main(checkout) == git(checkout, "rev-parse", "HEAD")
    assert f"carries the integrator alice's status {CONTEXT}" in output


# Work publication (docs/fleet.md "Work publication"): a work branch goes only to the repository its
# recorded work issue is for, never to whatever origin happens to be.
def origin_has(root: Path, branch: str) -> bool:
    return git_door.run("rev-parse", "--verify", "--quiet", f"refs/heads/{branch}",
                        root=root.parent / "origin.git").returncode == 0



def test_push_makes_a_shallow_clone_whole_first_and_says_so(checkout, tmp_path, capsys):
    """A cloud clone is shallow: push fetches its whole history before the public check's range
    reads it, naming the step, and then pushes."""
    origin = tmp_path / "origin.git"
    commit(checkout, name="second.txt")
    git(checkout, "push", "-q", "origin", "main")
    shallow = fake_git.clone(origin.as_uri(), tmp_path / "shallow", "--depth", "1")
    git(shallow, "config", "user.name", "alice")
    git(shallow, "config", "user.email", "alice@example.com")
    git(shallow, "config", "core.hooksPath", str(tmp_path / "no-hooks"))
    git(shallow, "remote", "set-url", "origin", str(origin))
    assert git(shallow, "rev-parse", "--is-shallow-repository") == "true"
    git(shallow, "switch", "-q", "-c", WORK_BRANCH)
    tip = accepted(shallow, name="fix.txt")
    work_issue(shallow, WORK_BRANCH)

    assert work_tickets.main(["push", "--worktree", str(shallow)]) == 0

    assert "fetched the clone's whole history from origin (git fetch --unshallow)" in \
        capsys.readouterr().out
    assert git(shallow, "rev-parse", "--is-shallow-repository") == "false"
    assert git(origin, "rev-parse", WORK_BRANCH) == tip


def test_push_brings_a_work_branch_onto_current_main_naming_the_merge(checkout, tmp_path, capsys):
    """A work branch behind origin's main merges it before publication, never rebases, and says so."""
    git(checkout, "switch", "-q", "-c", WORK_BRANCH)
    accepted(checkout, name="fix.txt")
    work_issue(checkout, WORK_BRANCH)
    landed = fake_git.clone(tmp_path / "origin.git", tmp_path / "landed")
    git(landed, "config", "user.name", "alice")
    git(landed, "config", "user.email", "alice@example.com")
    main_tip = commit(landed, name="landed.txt")
    git(landed, "push", "-q", "origin", "main")

    assert work_tickets.main(["push", "--worktree", str(checkout)]) == 0
    captured = capsys.readouterr()
    assert (f"push: merged origin/main ({main_tip[:7]}) into {WORK_BRANCH}, which was 1 "
            "commit(s) behind it") in captured.out
    assert git_door.run("merge-base", "--is-ancestor", main_tip, "HEAD", root=checkout).returncode == 0
    assert git(tmp_path / "origin.git", "rev-parse", WORK_BRANCH) == git(checkout, "rev-parse", "HEAD")


