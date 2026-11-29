"""Nothing is pushed, to any branch, without a passing suite and public check recorded on exactly
the tree pushed, the one acceptance (work_tickets.acceptance): `work_tickets.py push`, the pre-push
hook and `accept` refuse alike.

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
    monkeypatch.setattr(work_tickets, "local_config_path", lambda: tmp_path / "no-local.toml")
    build_checkout(tmp_path)
    return tmp_path / "main"


def work_issue(root: Path, branch: str, *labels: str, repo: str = "git.example/o/origin") -> None:
    """Record the work issue titled `branch` in `root`, as intake does; by default it is for the
    repository origin names (origin.git), by its `repo:` label."""
    work_tickets.save_snapshot(root, {
        "repo": repo, "number": 7, "url": f"https://{repo}/issues/7", "title": branch,
        "body": "", "labels": [{"name": label} for label in (labels or ("repo:origin",))],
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


def push_with(pusher: str, root: Path, capfd) -> tuple[bool, str]:
    """Push main with work_tickets.py push, or with a plain git push through se's hooks."""
    if pusher == "push":
        code = work_tickets.main(["push", "main", "--worktree", str(root)])
        said = ""
    else:
        git(root, "config", "core.hooksPath", str(PROJECT / ".githooks"))
        pushed = git_door.run("push", "-q", "origin", "main", root=root)
        code, said = pushed.returncode, pushed.stdout + pushed.stderr
    captured = capfd.readouterr()
    return code == 0, captured.out + captured.err + said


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


@pytest.mark.parametrize("pusher", ["push", "hook"])
@pytest.mark.parametrize("case", CASES)
def test_push_and_the_hook_agree_on_the_suite_verdict(checkout, capfd, pusher, case):
    prepare, passes, refusal = CASES[case]
    prepare(checkout)
    before = origin_main(checkout)
    pushed, output = push_with(pusher, checkout, capfd)
    assert pushed is passes, output
    if passes:
        assert origin_main(checkout) == git(checkout, "rev-parse", "HEAD")
        return
    assert origin_main(checkout) == before
    head = git(checkout, "rev-parse", "HEAD")
    assert f"{refusal} for commit {head[:12]}" in output
    assert "Remedy: check out" in output and "work_tickets.py suite" in output


GO_SUITE = '[tests.beside.go-components]\ncommand = ["go", "test", "./..."]\n'


@HOOKS_RUN
def test_a_branch_failing_only_the_go_suite_is_refused_at_push_not_at_landing(
        checkout, capfd, fake_processes):
    """The one acceptance (work_tickets.acceptance) holds a work branch as it holds the landing: its
    complete suite passes but the suite beside it, the Go tests, fails, so `push` and the hook
    refuse it and origin never sees it; once the Go suite passes on that tree, both let it go."""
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
    run_suite(checkout)
    capfd.readouterr()

    assert work_tickets.main(["push", "topic", "--worktree", str(checkout)]) == 1
    git(checkout, "config", "core.hooksPath", str(PROJECT / ".githooks"))
    assert git_door.run("push", "-q", "origin", "topic", root=checkout).returncode != 0

    head = git(checkout, "rev-parse", "HEAD")
    output = "".join(capfd.readouterr())
    assert f"suite: its recorded verdict is a failure for commit {head[:12]}" in output
    assert "not acceptable on the integration branch main" in output
    assert git_door.run("rev-parse", "--verify", "--quiet", "refs/heads/topic",
                        root=checkout.parent / "origin.git").returncode != 0
    go["code"] = 0
    run_suite(checkout)
    assert work_tickets.main(["push", "topic", "--worktree", str(checkout)]) == 0
    assert git(checkout.parent / "origin.git", "rev-parse", "topic") == head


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


def test_accept_names_what_a_tree_misses_and_says_when_it_carries_all(checkout, capsys):
    """`accept`, the step CI's check job runs after the suite, reads the same decision."""
    head = commit(checkout)
    assert work_tickets.main(["accept", "--worktree", str(checkout)]) == 1
    error = capsys.readouterr().err
    assert f"Not accepted: HEAD's tree is not acceptable on the integration branch main" in error
    assert f"suite: no verdict is recorded for commit {head[:12]}" in error
    assert "public-check: no verdict is recorded" in error
    accept_head(checkout)
    assert work_tickets.main(["accept", "--worktree", str(checkout)]) == 0
    assert "Accepted: HEAD carries the verdicts the integration branch main needs" in capsys.readouterr().out


def test_accept_run_runs_only_the_checks_the_tree_misses(checkout, capsys, fake_processes):
    """`accept --run`, as deliver runs it after merging main: the suite runs where its verdict is
    missing, and not again once it passed on exactly that tree."""
    head = commit(checkout)
    verdicts.record(checkout, "public-check", head, True)
    ran = []
    fake_processes.on(INTERPRETER.name, lambda call: (ran.append(call), suite_of_verdict(call))[1])
    assert work_tickets.main(["accept", "--run", "--worktree", str(checkout)]) == 0
    assert len(ran) == 1 and "Accepted: HEAD" in capsys.readouterr().out
    assert work_tickets.main(["accept", "--run", "--worktree", str(checkout)]) == 0
    assert len(ran) == 1


@HOOKS_RUN
@pytest.mark.parametrize("landing", ["squash", "fast-forward"])
def test_a_published_commit_github_made_merged_in_passes_the_push_gates_a_new_one_does_not(
        checkout, tmp_path, capfd, landing):
    """A squash landing's commit on origin's main is GitHub's (web-flow committer, the account's
    noreply author): the strict identity gate (fast-forward landings) refuses it, but a branch
    that merges main pushes only its own commits, so `push` and the hook gate those no remote
    holds yet."""
    if landing == "fast-forward":
        with (checkout / "se.toml").open("a", encoding="utf-8") as config:
            config.write('\n[integrate]\nlanding = "fast-forward"\n')
        git(checkout, "commit", "-qam", "Land by fast-forward")
        git(checkout, "push", "-q", "origin", "main")
    git(checkout, "switch", "-q", "-c", "topic")
    accepted(checkout, name="topic.txt")
    work_issue(checkout, "topic")
    assert work_tickets.main(["push", "topic", "--worktree", str(checkout)]) == 0
    origin = tmp_path / "origin.git"
    main = git(origin, "rev-parse", "refs/heads/main")
    squash = git_door.run("commit-tree", f"{main}^{{tree}}", "-p", main, "-m", "Integrate x",
                          root=origin, env={**os.environ, "GIT_AUTHOR_NAME": "owner",
                                            "GIT_AUTHOR_EMAIL": "1+owner@users.noreply.github.com",
                                            "GIT_COMMITTER_NAME": "GitHub",
                                            "GIT_COMMITTER_EMAIL": "noreply" + "@github.com"})
    assert squash.returncode == 0, squash.stderr
    git(origin, "update-ref", "refs/heads/main", squash.stdout.strip(), main)
    git(checkout, "fetch", "-q", "origin")
    git(checkout, "merge", "-q", "--no-edit", "origin/main")
    accept_head(checkout)
    git(checkout, "config", "core.hooksPath", str(PROJECT / ".githooks"))
    capfd.readouterr()

    assert work_tickets.main(["push", "topic", "--worktree", str(checkout)]) == 0

    assert "foreign-identity" not in capfd.readouterr().out
    (checkout / "foreign.txt").write_text("foreign", encoding="utf-8")
    git(checkout, "add", "foreign.txt")
    foreign = git_door.run("commit", "-q", "-m", "Add foreign.txt", root=checkout,
                           env={**os.environ, "GIT_AUTHOR_NAME": "bob", "GIT_AUTHOR_EMAIL": "bob"})
    assert foreign.returncode == 0, foreign.stderr
    assert work_tickets.main(["push", "topic", "--worktree", str(checkout)]) == 1
    assert git_door.run("push", "-q", "origin", "topic", root=checkout).returncode != 0
    out = capfd.readouterr()
    assert "author: foreign-identity 'bob <bob>'" in out.out + out.err


def verified(root: Path, ref: str = "refs/heads/main") -> int:
    return work_tickets.main(["verified", ref, "HEAD", "--worktree", str(root)])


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


@pytest.mark.parametrize(("public_check", "passes"), [
    (None, False), (False, False), ("other tree", False), (True, True),
])
def test_the_guard_needs_a_passing_public_check_on_the_tree(checkout, capsys, public_check, passes):
    """The hook's guard (`verified`), which push runs too, on each public-check verdict."""
    head = commit(checkout)
    verdicts.record(checkout, "suite", head, True)
    if public_check == "other tree":
        verdicts.record(checkout, "public-check", "HEAD~1", True)
    elif public_check is not None:
        verdicts.record(checkout, "public-check", head, public_check)
    assert verified(checkout) == (0 if passes else 1)
    error = capsys.readouterr().err
    if not passes:
        assert "public-check: " in error and f"commit {head[:12]}" in error
        assert "public_check.py --repo <checkout> --rev" in error


def test_without_a_public_check_the_guard_needs_the_suite_only(checkout):
    (checkout / "se.toml").write_text(f"{IDENTITY}public_check = false\n[tests]\ncommand = {SUITE}\n",
                                      encoding="utf-8")
    verdicts.record(checkout, "suite", commit(checkout), True)
    assert verified(checkout) == 0
    assert verified(checkout, "refs/heads/topic") == 0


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


def with_caches(root: Path, pytest_version: str) -> None:
    """The ignored local caches a suite run resolves (docs/modules.md "The lock"): uv.lock holding
    pytest at `pytest_version`, se.lock holding one component."""
    (root / ".gitignore").write_text("se.lock\nuv.lock\n", encoding="utf-8")
    (root / "uv.lock").write_text(f'version = 1\n\n[[package]]\nname = "pytest"\nversion = "{pytest_version}"\n',
                                  encoding="utf-8")
    (root / "se.lock").write_text(f'[components.lib]\nversion = "1.3.0"\nref = "{"a" * 40}"\n', encoding="utf-8")


def test_a_changed_resolved_version_on_the_same_tree_finds_no_verdict(checkout, capsys):
    """The suite's verdict is keyed by the versions it resolved beside the tree hash: a dependency
    that moved on the same tree invalidates it (docs/modules.md "The lock")."""
    with_caches(checkout, "9.2.0")
    head = commit(checkout)
    verdicts.record(checkout, "public-check", head, True)
    run_suite(checkout)
    tree = git(checkout, "rev-parse", "HEAD^{tree}")
    resolved = verdicts.resolved_versions(checkout)
    assert resolved == {"component lib": "1.3.0", "python pytest": "9.2.0"}
    assert verdicts.verdict(checkout, "suite", tree, resolved)["resolved"] == resolved
    assert work_tickets.acceptance(checkout, head) == []
    with_caches(checkout, "9.3.0")
    assert verdicts.verdict(checkout, "suite", tree, verdicts.resolved_versions(checkout)) is None
    refused = work_tickets.acceptance(checkout, head)
    assert len(refused) == 1 and "suite: no verdict is recorded" in refused[0]
    assert "with the versions the local caches resolve now" in refused[0]


def test_a_failed_suite_names_each_dependency_that_moved_since_the_integration_branchs_last_pass(
        checkout, capsys):
    with_caches(checkout, "9.2.0")
    commit(checkout)
    run_suite(checkout)
    git(checkout, "push", "-q", "origin", "main")
    with_caches(checkout, "9.3.0")
    commit(checkout, "fail", text="broken")
    capsys.readouterr()
    run_suite(checkout)
    out = capsys.readouterr().out
    passed = git(checkout, "rev-parse", "HEAD~1")
    assert f"Dependencies moved since the last passing suite on origin/main (commit {passed[:12]}):" in out
    assert "  python pytest: 9.2.0 -> 9.3.0" in out
    assert "component lib" not in out


def test_a_failed_suite_without_a_pass_on_the_integration_branch_says_so(checkout, capsys):
    with_caches(checkout, "9.2.0")
    commit(checkout, "fail")
    run_suite(checkout)
    assert ("Dependencies: no passing suite on origin/main is recorded here to compare the resolved "
            "versions with") in capsys.readouterr().out


def test_the_suite_resolves_its_components_fresh_and_its_python_packages_first(checkout, fake_processes,
                                                                                  monkeypatch):
    """Every suite run resolves again before its setup: se.toml's components at the newest release
    each range admits (sync --fresh), a pyproject.toml's packages by `uv lock --upgrade`."""
    se_modules = work_tickets.sibling("se_modules")
    placed: list[bool] = []
    monkeypatch.setattr(se_modules, "load_manifest", lambda root: ["lib"])
    monkeypatch.setattr(se_modules, "place_tree", lambda root, local, fresh=False: placed.append(fresh) or ([], []))
    fake_processes.on("uv", lambda call: fake_processes_module.Answer(0))
    (checkout / "pyproject.toml").write_text("[project]\nname = \"app\"\n", encoding="utf-8")
    commit(checkout)
    run_suite(checkout)
    assert placed == [True]
    assert [call.words for call in fake_processes.calls if call.words[0] == "uv"] == [["uv", "lock", "--upgrade"]]


def test_a_failed_resolution_refuses_the_suite_before_it_runs(checkout, fake_processes):
    fake_processes.on("uv", lambda call: fake_processes_module.Answer(1, "", "no solution for pytest>=99\n"))
    (checkout / "pyproject.toml").write_text("[project]\nname = \"app\"\n", encoding="utf-8")
    commit(checkout)
    with pytest.raises(work_tickets.QueueError, match=r"(?s)Resolving the Python packages failed .*no solution"):
        work_tickets.run_suite(checkout)
    assert not [call for call in fake_processes.calls if call.words[0] == INTERPRETER.name]


def test_the_suite_on_a_changed_checkout_records_nothing(checkout, capsys):
    commit(checkout)
    (checkout / "untracked.txt").write_text("x", encoding="utf-8")
    run_suite(checkout)
    assert verdicts.verdict(checkout, "suite", git(checkout, "rev-parse", "HEAD^{tree}")) is None
    assert "Suite verdict not recorded" in capsys.readouterr().out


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


@pytest.mark.parametrize(("content", "passed"), [("clean\n", True), ("/" + "home/alice\n", False)])
def test_the_public_check_of_a_rev_records_its_verdict(checkout, content, passed):
    public_check = work_tickets.sibling("public_check")
    commit(checkout, name="file.txt", text=content)
    public_check.main(["--repo", str(checkout), "--rev", "HEAD", "--range", "HEAD~1..HEAD"])
    recorded = verdicts.verdict(checkout, "public-check", git(checkout, "rev-parse", "HEAD^{tree}"))
    assert recorded["passed"] is passed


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


# A push of the work branch after its delivery (docs/fleet.md "Late push", scripts/late_push.py).
late_push = work_tickets.sibling("late_push")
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
def test_a_push_before_any_delivery_names_no_late_push(checkout, capfd):
    git(checkout, "switch", "-q", "-c", WORK_BRANCH)
    accepted(checkout, name="fix.txt")
    code, said = hook_push(checkout)
    output = said + "".join(capfd.readouterr())
    assert code == 0, output
    assert "late push" not in output


@HOOKS_RUN
def test_a_push_after_the_delivery_names_the_stale_delivery_and_goes_through(checkout, capfd):
    tip = delivered_work_branch(checkout)
    later = accepted(checkout, name="late.txt")
    code, said = hook_push(checkout)
    output = said + "".join(capfd.readouterr())
    assert code == 0, output
    assert git(checkout.parent / "origin.git", "rev-parse", WORK_BRANCH) == later
    lines = [line for line in output.splitlines() if "late push" in line]
    assert lines == [f"warning: late push: {WORK_BRANCH} was delivered at {tip[:12]} and this "
                     f"push moves it to {later[:12]}: the delivery is now stale and the "
                     "integrator will refuse it; run work_tickets.py deliver again after this "
                     "push"]


def test_a_push_of_the_delivered_tip_or_of_another_branch_names_no_late_push(checkout, capsys):
    delivered_work_branch(checkout)
    assert verified(checkout, f"refs/heads/{WORK_BRANCH}") == 0
    accepted(checkout, name="late.txt")
    assert verified(checkout, "refs/heads/other") == 0
    assert "late push" not in "".join(capsys.readouterr())


@HOOKS_RUN
def test_with_the_setting_on_a_push_after_the_delivery_is_refused(checkout, capfd):
    (checkout / "se.toml").write_text(
        f'{IDENTITY}[deliver]\nlate_push = "refuse"\n[tests]\ncommand = {SUITE}\n', encoding="utf-8")
    tip = delivered_work_branch(checkout)
    commit(checkout, name="late.txt")
    code, said = hook_push(checkout)
    output = said + "".join(capfd.readouterr())
    assert code != 0, output
    assert git(checkout.parent / "origin.git", "rev-parse", WORK_BRANCH) == tip
    assert f"error: late push: {WORK_BRANCH} was delivered at {tip[:12]}" in output
    assert "work_tickets.py push --redeliver" in output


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
    assert late_push.load(checkout / ".se" / "work") == {"branch": WORK_BRANCH, "tip": later}


def test_a_failed_redelivery_push_puts_the_record_back(checkout, monkeypatch):
    tip = delivered_work_branch(checkout)
    commit(checkout, name="late.txt")

    def refused(root, branch=None):
        raise work_tickets.QueueError("push refused")

    monkeypatch.setattr(work_tickets, "push", refused)
    assert work_tickets.main(["push", "--redeliver", "--worktree", str(checkout)]) == 1
    assert late_push.load(checkout / ".se" / "work") == {"branch": WORK_BRANCH, "tip": tip}


@pytest.mark.parametrize("value", ['"loud"', "true"])
def test_an_unknown_late_push_setting_is_refused_naming_the_values(checkout, capsys, value):
    (checkout / "se.toml").write_text(
        f'{IDENTITY}[deliver]\nlate_push = {value}\n[tests]\ncommand = {SUITE}\n', encoding="utf-8")
    assert verified(checkout, f"refs/heads/{WORK_BRANCH}") == 1
    assert "deliver.late_push must be one of warn, refuse" in capsys.readouterr().err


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


def test_without_ci_the_guard_accepts_the_integrators_status_on_the_pushed_commit(
        checkout, host, capsys):
    head = without_ci(checkout)
    host.write(checkout, head)
    assert verified(checkout) == 0
    tree = git(checkout, "rev-parse", "HEAD^{tree}")
    assert (f"Verified: HEAD carries the integrator alice's status {CONTEXT}: tree "
            f"{tree[:12]} passed") in capsys.readouterr().out


def test_without_ci_the_guard_accepts_the_status_on_the_landing_head_that_landed_it(
        checkout, host, capsys):
    head = without_ci(checkout)
    landing = git(checkout, "commit-tree", "HEAD^{tree}", "-p", "HEAD~1", "-m", "Integrate it")
    host.write(checkout, landing)  # the squash commit carries none; its landing head does
    host.landed_by[head] = [landing]
    assert verified(checkout) == 0
    assert f"(on {landing[:12]})" in capsys.readouterr().out


def test_without_ci_push_accepts_the_status_as_the_hook_does(checkout, host, capfd):
    head = without_ci(checkout)
    host.write(checkout, head)
    pushed, output = push_with("push", checkout, capfd)
    assert pushed, output
    assert origin_main(checkout) == git(checkout, "rev-parse", "HEAD")
    assert f"carries the integrator alice's status {CONTEXT}" in output


@pytest.mark.parametrize(("status", "named"), [
    ({}, "no status se integrator verdict"),
    ({"tree": "d" * 40}, "is of tree dddddddddddd"),
    ({"suite": "e" * 64}, "names suite eeeeeeeeeeee"),
    ({"creator": "mallory"}, "written by mallory, not by the integrator alice"),
    ({"state": "failure"}, "is failure, not success"),
    ({"context": "ci/other"}, "no status se integrator verdict"),
])
def test_without_ci_the_guard_refuses_any_other_status(checkout, host, capsys, status, named):
    head = without_ci(checkout)
    if status:
        host.write(checkout, head, **status)
    assert verified(checkout) == 1
    error = capsys.readouterr().err
    assert "Refusing to push HEAD" in error and "suite: no verdict is recorded" in error
    assert named in error


@pytest.mark.distinct("asserts the refusal's text")
def test_with_ci_the_guard_reads_no_status_and_refuses_as_before(checkout, host, capsys):
    head = commit(checkout, name="later.txt")
    host.write(checkout, head)  # a status that would pass where ci were off
    assert verified(checkout) == 1
    assert host.reads == []
    error = capsys.readouterr().err
    assert "Refusing to push HEAD: its tree is not acceptable on the integration branch main" in error
    assert CONTEXT not in error


def test_a_pushed_commit_cannot_turn_ci_off_for_itself(checkout, host, capsys):
    (checkout / "se.toml").write_text(NO_CI, encoding="utf-8")
    head = commit(checkout, name="later.txt")  # the setting arrives with the commit pushed
    host.write(checkout, head)
    assert verified(checkout) == 1
    assert host.reads == []  # its parent keeps CI on: no status is read


# Work publication (docs/fleet.md "Work publication"): a work branch goes only to the repository its
# recorded work issue is for, never to whatever origin happens to be.
def origin_has(root: Path, branch: str) -> bool:
    return git_door.run("rev-parse", "--verify", "--quiet", f"refs/heads/{branch}",
                        root=root.parent / "origin.git").returncode == 0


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


UNRESOLVED = {
    "no work issue recorded": (None, "this checkout records no work issue and has no field report"),
    "another branch's work issue": (("other-branch", "repo:origin"),
                                    "the recorded work issue #7 is titled 'other-branch'"),
    "two repo labels": ((WORK_BRANCH, "repo:origin", "repo:elsewhere"),
                        "carries 2 repo: labels (repo:elsewhere, repo:origin)"),
}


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
    work_tickets.save_snapshot(checkout, {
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


TERM = "example-hush"  # the made-up term of the remote tests' local lists; no output may print it


def with_a_mirror(checkout: Path, tmp_path: Path, local_list: str) -> str:
    """A second made-up remote `mirror` beside origin, the local list `local_list` (ignored, as
    setup ignores it), and branch `topic` with one commit whose file and message hold TERM;
    se's hooks on. Returns that commit."""
    fake_git.init(tmp_path / "mirror.git", "--bare", "-b", "main")
    git(checkout, "remote", "add", "mirror", str(tmp_path / "mirror.git"))
    git(checkout, "fetch", "-q", "mirror")
    (checkout / ".git" / "info").mkdir(exist_ok=True)
    (checkout / ".git" / "info" / "exclude").write_text(".public-check.local\n", encoding="utf-8")
    (checkout / ".public-check.local").write_text(local_list, encoding="utf-8")
    git(checkout, "switch", "-q", "-c", "topic")
    (checkout / "topic.txt").write_text(f"built for {TERM}Corp\n", encoding="utf-8")
    git(checkout, "add", "-A")
    git(checkout, "commit", "-q", "-m", f"Port the {TERM} tool")
    work_issue(checkout, "topic")
    git(checkout, "config", "core.hooksPath", str(PROJECT / ".githooks"))
    verdicts.record(checkout, "suite", "HEAD", True)  # the public check's verdict is the push's own
    return git(checkout, "rev-parse", "HEAD")


def push_topic(checkout: Path, remote: str, capfd) -> tuple[int, str]:
    pushed = git_door.run("push", "-q", remote, "topic", root=checkout)
    captured = capfd.readouterr()
    return pushed.returncode, pushed.stdout + pushed.stderr + captured.out + captured.err


@HOOKS_RUN
@pytest.mark.parametrize("pusher", ["push", "hook"])
def test_a_remote_line_stops_a_push_to_its_remote_and_lets_the_commit_go_to_the_other(
        checkout, tmp_path, capfd, pusher):
    """`remote:mirror <term>` applies to pushes to mirror only: the commit reaches origin, and
    once origin holds it, it is still checked on its way to mirror, which does not; the refusal
    names the commit and the local list's line, never the term."""
    head = with_a_mirror(checkout, tmp_path, f"# made up\nremote:mirror {TERM}\\w*\n")

    if pusher == "push":
        assert work_tickets.main(["push", "topic", "--worktree", str(checkout)]) == 0, capfd.readouterr()
    else:
        assert push_topic(checkout, "origin", capfd)[0] == 0
    assert git(tmp_path / "origin.git", "rev-parse", "topic") == head
    code, output = push_topic(checkout, "mirror", capfd)

    assert code != 0
    assert f"commit {head[:12]} topic.txt:1:11: local-term:2" in output
    assert f"commit {head[:12]} message:1: local-term:2" in output
    assert TERM not in output.lower()
    assert git_door.run("rev-parse", "--verify", "--quiet", "refs/heads/topic",
                        root=tmp_path / "mirror.git").returncode != 0


@HOOKS_RUN
@pytest.mark.parametrize("remote", ["origin", "mirror"])
def test_a_line_without_remote_stops_the_push_to_every_remote(checkout, tmp_path, capfd, remote):
    with_a_mirror(checkout, tmp_path, f"{TERM}\\w*\n")

    code, output = push_topic(checkout, remote, capfd)

    assert code != 0
    assert "topic.txt:1:11: local-term:1" in output and TERM not in output.lower()


def test_push_gates_its_branch_for_origin_with_the_remote_lines_for_origin(checkout, tmp_path,
                                                                        capsys):
    head = with_a_mirror(checkout, tmp_path, f"remote:origin {TERM}\\w*\n")

    assert work_tickets.main(["push", "topic", "--worktree", str(checkout)]) == 1

    error = capsys.readouterr().err
    assert f"commit {head[:12]} topic.txt:1:11: local-term:1" in error and TERM not in error.lower()


@pytest.mark.parametrize(("remote", "recorded"), [(None, True), ("origin", True), ("mirror", False)])
def test_only_a_check_for_origin_records_the_verdict_origin_pushes_need(checkout, remote, recorded):
    """A refusal for another remote's `remote:` term would otherwise stand as origin's verdict."""
    public_check = work_tickets.sibling("public_check")
    commit(checkout, name="file.txt", text="clean\n")
    public_check.main(["--repo", str(checkout), "--rev", "HEAD", "--range", "HEAD~1..HEAD",
                       *(["--remote", remote] if remote else [])])
    tree = git(checkout, "rev-parse", "HEAD^{tree}")
    assert (verdicts.verdict(checkout, "public-check", tree) is not None) is recorded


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
    """A work branch behind origin's main merges it before the push, never rebases, and says so;
    the merge is a new tree, so its own verdicts are needed, as for any tree pushed."""
    git(checkout, "switch", "-q", "-c", WORK_BRANCH)
    accepted(checkout, name="fix.txt")
    work_issue(checkout, WORK_BRANCH)
    landed = fake_git.clone(tmp_path / "origin.git", tmp_path / "landed")
    git(landed, "config", "user.name", "alice")
    git(landed, "config", "user.email", "alice@example.com")
    main_tip = commit(landed, name="landed.txt")
    git(landed, "push", "-q", "origin", "main")

    assert work_tickets.main(["push", "--worktree", str(checkout)]) == 1
    captured = capsys.readouterr()
    assert (f"push: merged origin/main ({main_tip[:7]}) into {WORK_BRANCH}, which was 1 "
            "commit(s) behind it") in captured.out
    assert "suite: no verdict is recorded" in captured.err
    assert git_door.run("merge-base", "--is-ancestor", main_tip, "HEAD", root=checkout).returncode == 0
    assert not origin_has(checkout, WORK_BRANCH)

    accept_head(checkout)
    assert work_tickets.main(["push", "--worktree", str(checkout)]) == 0
    assert "merged origin/main" not in capsys.readouterr().out  # current now: nothing to merge
    assert git(tmp_path / "origin.git", "rev-parse", WORK_BRANCH) == git(checkout, "rev-parse", "HEAD")


def test_the_hook_lets_a_claims_branch_through_and_nothing_with_a_commit_of_its_own(checkout, capsys):
    """A claim pushes the issue's branch at a commit origin's main already holds: the pre-push
    guard passes it without a verdict, as it publishes no commit of its own; a commit of the
    branch's own still needs its verdicts."""
    git(checkout, "fetch", "-q", "origin")
    main_tip = git(checkout, "rev-parse", "origin/main")
    assert verdicts.refusal(checkout, "suite", main_tip, "") is not None  # no verdict on it

    assert work_tickets.main(["verified", f"refs/heads/{WORK_BRANCH}", main_tip,
                              "--worktree", str(checkout)]) == 0
    assert "a claim's branch publishing no commit of its own" in capsys.readouterr().out

    own = commit(checkout, name="own.txt")
    assert work_tickets.main(["verified", f"refs/heads/{WORK_BRANCH}", own,
                              "--worktree", str(checkout)]) == 1
    assert "suite: no verdict is recorded" in capsys.readouterr().err
