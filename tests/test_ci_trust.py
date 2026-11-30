"""The integrator's verdict where a host gives a repository no runners, and CI's door to GitHub's
REST API (scripts/ci_trust.py, docs/tests.md "Landing without CI"): which status is accepted, the
settings that name it and the suite hash it carries. A project's CI trusts no record of the
integrator's (docs/method.md "What goes with the second run"), so nothing here writes or reads one.
GitHub is a local HTTP server for the door."""

from __future__ import annotations

import http.server
import json
import threading
from pathlib import Path

import git_door
import pytest
import fake_git

import ci_trust  # scripts/ is on the path (tests/conftest.py)

ROOT = Path(__file__).resolve().parents[1]
TESTS = '[tests]\ncommand = ["uv", "run", "pytest", "-q"]\n'
OWNER = "alice"


IDENTITY = ("-c", "user.name=mb", "-c", "user.email=mb")  # a runner has no git identity
pytestmark = pytest.mark.usefixtures("fake_git_door")  # git is the fake behind the door (tests/fake_git.py)


def git(root: Path, *arguments: str) -> str:
    result = git_door.run(*arguments, root=root)
    assert result.returncode == 0, f"git {' '.join(arguments)}: {result.stderr.strip()}"
    return result.stdout.strip()


def commit(root: Path, files: dict[str, str], message: str = "change") -> str:
    for name, text in files.items():
        (root / name).write_text(text, encoding="utf-8")
    git(root, "add", "-A")
    git(root, *IDENTITY, "commit", "-q", "-m", message)
    return git(root, "rev-parse", "HEAD")


@pytest.fixture
def repo(tmp_path: Path) -> Path:
    """A project with one landing on main."""
    root = fake_git.init(tmp_path / "project", "-b", "main")
    commit(root, {"se.toml": TESTS, "a.txt": "a\n"}, "first landing")
    return root


def test_the_suite_hash_follows_the_tests_table_alone(repo: Path) -> None:
    before = ci_trust.suite_hash(repo, "HEAD")
    commit(repo, {"a.txt": "other\n"})
    assert ci_trust.suite_hash(repo, "HEAD") == before  # code changes the tree, not the suite
    commit(repo, {"se.toml": TESTS.replace('"-q"', '"-x"')})
    changed = ci_trust.suite_hash(repo, "HEAD")
    assert changed != before
    commit(repo, {"se.toml": TESTS.replace('"-q"', '"-x"') + '\n[project]\nversion = "1.0.0"\n'})
    assert ci_trust.suite_hash(repo, "HEAD") == changed  # only [tests] decides the suite


def test_the_integrator_is_the_owner_unless_se_toml_names_one(repo: Path) -> None:
    assert ci_trust.trust_settings(repo, "HEAD").integrator is None
    commit(repo, {"se.toml": TESTS + 'integrator = "integrator-bot"\n'})
    assert ci_trust.trust_settings(repo, "HEAD").integrator == "integrator-bot"


def test_no_trusted_landing_is_left() -> None:
    # SE#1768: trusted landings for projects are removed, their record workflow and action with them.
    assert not (ROOT / ".github" / "workflows" / "se-pass-record.yml").exists()
    assert not (ROOT / ".github" / "actions" / "integrator-pass").exists()
    for gone in ("decide", "judge", "record_inputs", "run_lookup", "Run", "RECORD_CHECK"):
        assert not hasattr(ci_trust, gone), gone
    assert ci_trust.main(["lookup", "--worktree", "."]) == 0  # deprecated for one release: a no-op


class LocalGitHub(http.server.BaseHTTPRequestHandler):
    answers: dict[str, object] = {}
    asked: list[str] = []

    def do_GET(self) -> None:  # noqa: N802 (http.server's name)
        self.asked.append(self.path)
        if self.path not in self.answers:
            self.send_response(404)
            self.end_headers()
            return
        body = json.dumps(self.answers[self.path]).encode("utf-8")
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *_: object) -> None:
        pass


def test_the_door_reads_the_rest_api_and_answers_none_for_a_missing_resource() -> None:
    LocalGitHub.answers = {"/repos/alice/project/commits/abc/status": {"state": "success"}}
    LocalGitHub.asked = []
    server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), LocalGitHub)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    api = ci_trust.Api(f"http://127.0.0.1:{server.server_address[1]}", "token", "alice/project")
    try:
        assert api.request("GET", "commits/abc/status") == {"state": "success"}
        assert api.request("GET", "commits/missing/status") is None
    finally:
        server.shutdown()
    assert LocalGitHub.asked == ["/repos/alice/project/commits/abc/status",
                                 "/repos/alice/project/commits/missing/status"]


# Landing without CI (docs/tests.md "Landing without CI"): the integrator's commit status, judged.

NO_CI = '[tests]\ncommand = ["uv", "run", "pytest", "-q"]\nci = false\n'
TREE, SUITE = "a" * 40, "b" * 64


def verdict(state: str = "success", tree: str = TREE, suite: str = SUITE, creator: str = OWNER,
            context: str = ci_trust.STATUS_CONTEXT, status_id: int = 1) -> dict:
    """A commit status as the host lists it."""
    return {"id": status_id, "state": state, "context": context, "creator": {"login": creator},
            "description": ci_trust.status_description(tree, suite),
            "url": f"https://api.example.com/statuses/{status_id}"}


def test_ci_is_on_by_default_and_off_only_where_se_toml_says_so(tmp_path: Path) -> None:
    root = fake_git.init(tmp_path / "project", "-b", "main")
    commit(root, {"se.toml": '[tests]\ncommand = ["true"]\n'})
    assert ci_trust.trust_settings(root, "HEAD").ci is True
    assert ci_trust.trust_settings(ROOT).ci is True  # SE's own landings keep CI
    commit(root, {"se.toml": NO_CI})
    assert ci_trust.trust_settings(root, "HEAD").ci is False


@pytest.mark.parametrize(("text", "named"), [
    ('[tests]\nci = "no"\n', "ci must be true or false"),
    ('[tests]\nintegrator = ""\n', "integrator must name the integrator's GitHub account"),
])
def test_a_malformed_setting_is_refused(tmp_path: Path, text, named) -> None:
    (tmp_path / "se.toml").write_text(text, encoding="utf-8")
    with pytest.raises(ci_trust.TrustError, match=named):
        ci_trust.trust_settings(tmp_path)


def test_the_status_description_fits_the_hosts_limit_and_names_tree_and_suite() -> None:
    description = ci_trust.status_description("c" * 64, SUITE)  # a sha256 repository's tree
    assert len(description) <= 140
    named = ci_trust.STATUS_PATTERN.fullmatch(description)
    assert (named["tree"], named["suite"]) == ("c" * 64, SUITE[:40])


def test_the_integrators_status_for_exactly_the_tree_and_suite_is_accepted() -> None:
    accepted, why = ci_trust.judge_status(verdict(), tree_hash=TREE, suite=SUITE, integrator="ALICE")
    assert accepted, why
    assert why == (f"the integrator ALICE's status se integrator verdict: tree {TREE[:12]} "
                   f"passed with suite {SUITE[:12]}")


@pytest.mark.parametrize(("status", "named"), [
    (None, "no status se integrator verdict"),
    (verdict(tree="d" * 40), "is of tree dddddddddddd"),
    (verdict(suite="e" * 64), "names suite eeeeeeeeeeee"),
    (verdict(state="failure"), "is failure, not success"),
    (verdict(state="pending"), "is pending, not success"),
    (verdict(creator="mallory"), "written by mallory, not by the integrator alice"),
    (verdict(context="ci/other"), "is of context 'ci/other'"),
    ({**verdict(), "description": "passed"}, "names no tree and suite"),
])
def test_any_other_status_is_not_accepted(status, named) -> None:
    accepted, why = ci_trust.judge_status(status, tree_hash=TREE, suite=SUITE, integrator=OWNER)
    assert not accepted
    assert named in why


def test_the_newest_status_of_the_context_is_the_one_judged() -> None:
    statuses = [verdict(status_id=3, state="failure"), verdict(status_id=2),
                verdict(status_id=9, context="ci/other")]
    assert ci_trust.newest_status(statuses)["id"] == 3  # a later failure outweighs an earlier pass
    assert ci_trust.newest_status([verdict(context="ci/other")]) is None


def pushed_status(root: Path, sha: str, **change: object) -> dict:
    """The integrator's pass for exactly `sha`'s tree and suite, changed as `change` names."""
    tree = git(root, "rev-parse", f"{sha}^{{tree}}")
    return verdict(tree=str(change.pop("tree", tree)), suite=str(change.pop("suite", ci_trust.suite_hash(root, sha))),
                   **change)


def test_a_pushed_commit_is_accepted_by_the_integrators_status_on_itself_or_on_the_head_that_landed_it(
        repo: Path) -> None:
    """`accepts`, the pre-push guard's question (components/delivery `verified`): the heads in order,
    the commit first, then each pull request head that landed it; the first whose newest status
    passes for exactly the commit's tree and suite accepts it, naming that head."""
    commit(repo, {"se.toml": TESTS + "ci = false\n"}, "turn ci off")
    head = commit(repo, {"b.txt": "b\n"}, "later")
    accepted, why = ci_trust.status_accepts(repo, head, OWNER, {head: [pushed_status(repo, head)]})
    assert accepted and why.endswith(f"(on {head[:12]})"), why
    landing = "c" * 40
    accepted, why = ci_trust.status_accepts(
        repo, head, OWNER, {head: [], landing: [pushed_status(repo, head, status_id=2)]})
    assert accepted and why.startswith(f"the integrator {OWNER}'s status se integrator verdict") and f"(on {landing[:12]})" in why


@pytest.mark.parametrize(("change", "named"), [
    ({"tree": "d" * 40}, "is of tree dddddddddddd"),
    ({"suite": "e" * 64}, "names suite eeeeeeeeeeee"),
    ({"creator": "mallory"}, "written by mallory, not by the integrator alice"),
    ({"state": "failure"}, "is failure, not success"),
    ({"context": "ci/other"}, "no status se integrator verdict"),
])
def test_any_other_status_on_every_head_refuses_naming_each_head(repo: Path, change: dict, named: str) -> None:
    head = commit(repo, {"b.txt": "b\n"}, "later")
    landing = "c" * 40
    accepted, why = ci_trust.status_accepts(repo, head, OWNER, {head: [], landing: [pushed_status(repo, head, **change)]})
    assert not accepted
    assert why.startswith(f"no accepted status se integrator verdict: {head[:12]}: no status se integrator verdict; "
                          f"{landing[:12]}: "), why
    assert named in why


def test_the_integrator_who_counts_is_named_by_the_pushed_commits_parent(repo: Path) -> None:
    commit(repo, {"se.toml": TESTS + 'integrator = "integrator-bot"\n'}, "name the integrator")
    head = commit(repo, {"b.txt": "b\n"}, "later")
    assert ci_trust.status_accepts(repo, head, OWNER, {head: [pushed_status(repo, head, creator="integrator-bot")]})[0]
    assert not ci_trust.status_accepts(repo, head, OWNER, {head: [pushed_status(repo, head)]})[0]


def test_accepts_reads_the_heads_on_stdin_and_answers_json(repo: Path, monkeypatch, capsys) -> None:
    head = git(repo, "rev-parse", "HEAD")
    import io
    monkeypatch.setattr("sys.stdin", io.StringIO(json.dumps({head: [pushed_status(repo, head)]})))
    assert ci_trust.main(["accepts", "--worktree", str(repo), "--commit", head, "--owner", OWNER]) == 0
    answer = json.loads(capsys.readouterr().out)
    assert answer["accepted"] is True and answer["why"].endswith(f"(on {head[:12]})")


# The CI probe (SE#1867): the host's own answers, cheapest first, recorded per session.

NOW = 1_800_000_000.0
DISABLED = "The job was not started because hosted runners are disabled for this repository."


def host(runs: list[dict], jobs: dict[int, list[dict]], notes: dict[int, list[dict]] | None = None):
    """A read of GitHub's REST paths the probe asks: the newest runs, each run's jobs and each
    job's annotations; with the paths read, in order."""
    read: list[str] = []

    def answer(path: str) -> object:
        read.append(path)
        if path.startswith("actions/runs?"):
            return {"workflow_runs": runs}
        if path.startswith("actions/runs/"):
            return {"jobs": jobs[int(path.split("/")[2])]}
        if path.startswith("check-runs/"):
            return (notes or {}).get(int(path.split("/")[1]), [])
        if path.startswith(f"actions/workflows/{ci_trust.PROBE_WORKFLOW}/runs"):
            return {"workflow_runs": runs}
        raise AssertionError(path)
    return answer, read


def no_dispatch(path: str, data: dict) -> None:
    raise AssertionError(f"dispatched {path} where a run was there to read")


def test_a_run_whose_jobs_never_got_a_runner_means_no_ci():
    read, _ = host([{"id": 1, "status": "completed", "html_url": "run/1"}],
                   {1: [{"id": 11, "name": "check", "status": "completed", "steps": [], "runner_name": None}]},
                   {11: [{"message": DISABLED}]})
    found = ci_trust.probe(read, no_dispatch, "main", NOW, lambda seconds: None, "github.com", "s1")
    assert found.ci is False
    assert found.line() == ("CI: none on github.com, landing on the local suite verdict "
                            "(run run/1: no job got a runner)")


@pytest.mark.parametrize("conclusion", ["success", "failure"])
def test_a_job_that_ran_steps_means_ci_whether_it_passed_or_failed(conclusion):
    """A run that reached a runner and failed is a failure, never a fallback to the local verdict."""
    read, _ = host([{"id": 1, "status": "completed", "conclusion": conclusion, "html_url": "run/1"}],
                   {1: [{"id": 11, "name": "check", "status": "completed", "conclusion": conclusion,
                         "steps": [{"name": "Set up job"}], "runner_name": "GitHub Actions 2"}]})
    found = ci_trust.probe(read, no_dispatch, "main", NOW, lambda seconds: None, "github.com", "s1")
    assert found.ci is True and found.line().startswith("CI: cloud (run run/1: job check ran on")


def test_a_run_queued_past_the_limit_means_no_ci():
    read, _ = host([{"id": 2, "status": "queued", "html_url": "run/2",
                     "created_at": "2027-01-15T07:00:00Z"}], {})
    found = ci_trust.probe(read, no_dispatch, "main", NOW, lambda seconds: None)
    assert found.ci is False and "queued" in found.evidence and "without a runner" in found.evidence


def test_without_a_run_to_read_the_probe_job_is_dispatched_and_waited_for_bounded():
    runs: list[dict] = []
    read, _ = host(runs, {5: [{"id": 51, "name": "probe", "status": "completed", "steps": [{"name": "os"}],
                               "runner_name": "GitHub Actions 9"}]})
    dispatched, waits = [], []

    def dispatch(path, data):
        dispatched.append((path, data))
    def wait(seconds):  # the runner takes the job on the second poll
        waits.append(seconds)
        if len(waits) == 2:
            runs.append({"id": 5, "status": "completed", "html_url": "run/5",
                         "created_at": "2027-01-15T08:00:00Z"})
    found = ci_trust.probe(read, dispatch, "main", NOW, wait)
    assert dispatched == [(f"actions/workflows/{ci_trust.PROBE_WORKFLOW}/dispatches", {"ref": "main"})]
    assert found.ci is True and found.evidence.startswith("the probe's run run/5")
    runs.clear()
    waits.clear()
    nobody = ci_trust.probe(read, dispatch, "main", NOW, lambda seconds: None)
    assert nobody.ci is False and "no runner took the probe job within 5 minutes" in nobody.evidence


def test_the_record_holds_for_its_session_alone(tmp_path):
    found = ci_trust.Probe(False, "run run/1: no job got a runner", "github.com", "s1", "2027-01-15T08:00:00Z")
    ci_trust.write_record(tmp_path, found)
    assert ci_trust.read_record(tmp_path, "s1") == found
    assert ci_trust.read_record(tmp_path, "s2") is None  # a new session probes again
    assert ci_trust.read_record(tmp_path, "unknown") is None
