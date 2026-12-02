"""A run of `check` reuses the suite's result of an earlier run of the same tree, on every event of a
landing (scripts/ci_reuse.py, docs/tests.md "One suite run per tree"): which earlier run counts, that a
failed one keeps `check` failed, when everything runs, and the workflow steps that act on the decision.
GitHub is a fake door, or for the end-to-end decision a local HTTP server; the workflow is read as
text and the steps that act on the decision, one line of scripts/ci_steps.py each, run in
this process."""

from __future__ import annotations

import contextlib
import http.server
import io
import json
import re
import subprocess
import threading
from pathlib import Path

import git_door
import pytest
import fake_git

import ci_reuse  # scripts/ is on the path (tests/conftest.py)
import ci_steps

ROOT = Path(__file__).resolve().parents[1]
CHECK = ROOT / ".github" / "workflows" / "check.yml"
KEY = "0123456789abcdef"
HEAD = "a" * 40
WORK = "b" * 40  # the work pull request's head, which a landing's description links
LANDED = "c" * 40  # the commit a landing pushed to main
PULL_ACTIONS = ("edited", "labeled", "unlabeled", "opened", "synchronize", "reopened")
REPORT = ("Fixes https://github.com/alice/project/issues/7\n\n**Component kinds:** {kinds}\n\n"
          "<!-- se:field-report -->\n## Summary\n\nreport\n")

pytestmark = pytest.mark.usefixtures("fake_git_door")  # git is the fake behind the door (tests/fake_git.py)


def edit(action: str = "edited", attempt: int = 1, event: str = "pull_request") -> ci_reuse.Event:
    """This run: the pull request's event, run 9000, on HEAD."""
    return ci_reuse.Event(event, action, "9000", attempt, HEAD, "")


def earlier(run_id: int, *, key: str = KEY, suite: str = "success", legs: str = "success", conclusion: str | None = None, head: str = HEAD,
            status: str = "completed", showcase: str = "success") -> tuple[dict, list[dict]]:
    """An earlier run of check, as the runs API lists it, and its jobs as the jobs API answers:
    the reuse job's decision step named with its reuse key, the check job's suite step (the Go
    checks run in it) and
    the kern-platforms leg and showcase; `skipped` everywhere is a run that reused or stopped
    before them."""
    failed = "failure" in (suite, legs, showcase)
    run = {"id": run_id, "status": status, "head_sha": head, "event": "pull_request",
           "conclusion": conclusion or ("failure" if failed else "success"),
           "html_url": f"https://github.com/alice/project/actions/runs/{run_id}"}
    jobs = [{"name": "reuse", "conclusion": "success", "steps": [
                {"name": "Set up job", "conclusion": "success"},
                {"name": f"{ci_reuse.DECIDE_STEP} (reuse key {key})", "conclusion": "success"}]},
            {"name": "kern-platforms (windows-2025)", "conclusion": legs},
            {"name": "showcase", "conclusion": showcase},
            {"name": "check", "conclusion": "failure" if failed else "success", "steps": [
                {"name": "The pull request's field report follows the template",
                 "conclusion": "success"},
                {"name": "The complete suite and the suites beside it, within their budgets",
                 "conclusion": suite}]}]
    return run, jobs


def decide(*runs: tuple[dict, list[dict]], event: ci_reuse.Event | None = None,
           heads: tuple[str, ...] = ()) -> ci_reuse.Decision:
    jobs = {run["id"]: listed for run, listed in runs}
    return ci_reuse.decide(event or edit(), KEY, [run for run, _ in runs],
                           lambda run: jobs[run["id"]], heads)


# Acceptance: a run of a tree already checked takes the earlier result and names its run.


@pytest.mark.parametrize("action", PULL_ACTIONS)
def test_an_edit_or_label_change_takes_the_passed_result_of_the_tree_and_names_its_run(
        action: str) -> None:
    decision = decide(earlier(100), event=edit(action))
    assert (decision.suite, decision.result) == ("reused", "success")
    assert decision.source == "https://github.com/alice/project/actions/runs/100"
    assert decision.why == ("the run https://github.com/alice/project/actions/runs/100 of this "
                            "tree passed the suite, kern-platforms (windows-2025), "
                            "showcase")


def test_an_edit_after_a_reusing_run_takes_the_result_that_run_took() -> None:
    reused = earlier(101, suite="skipped", legs="skipped", conclusion="success")
    decision = decide(earlier(100), reused)
    assert (decision.suite, decision.source) == (
        "reused", "https://github.com/alice/project/actions/runs/100")


# Acceptance: after a failed suite, an edit leaves check failed.


@pytest.mark.parametrize(("part", "failed"), [
    ({"suite": "failure"}, "the suite"),
    ({"legs": "failure"}, "kern-platforms (windows-2025)"),
    # kern-platforms runs beside check: a leg that failed in a run whose report failed counts too.
    ({"legs": "failure", "suite": "skipped"}, "kern-platforms (windows-2025)"),
    ({"showcase": "failure"}, "showcase"),
])
def test_a_failed_earlier_result_keeps_check_failed_naming_its_run(part: dict, failed: str) -> None:
    decision = decide(earlier(100, **part))
    assert (decision.suite, decision.result) == ("reused", "failure")
    assert decision.why == (f"the run https://github.com/alice/project/actions/runs/100 of this "
                            f"tree failed {failed}")


def test_a_later_reuse_does_not_hide_an_earlier_failure() -> None:
    reused = earlier(101, suite="skipped", legs="skipped", conclusion="failure")
    assert decide(earlier(100, suite="failure"), reused).result == "failure"


# Where nothing may be reused, everything runs, as today.


@pytest.mark.parametrize(("runs", "named"), [
    ((), f"no completed run of check for the head {HEAD[:12]}"),
    ((earlier(100, status="in_progress"),), "no completed run of check"),
    ((earlier(100, head="b" * 40),), "no completed run of check"),
    ((earlier(100), earlier(101, conclusion="cancelled", suite="cancelled")),
     "the previous run https://github.com/alice/project/actions/runs/101 was cancelled"),
    ((earlier(100, key="fedcba9876543210"),), "checked another tree or other Component kinds"),
    ((earlier(100, suite="skipped", legs="success", conclusion="failure"),),
     "runs/100 ran the suite skipped"),
])
def test_without_an_earlier_result_of_the_tree_everything_runs(runs, named) -> None:
    decision = decide(*runs)
    assert decision.suite == "run" and decision.source == ""
    assert named in decision.why
    assert decision.why.endswith(": the suite, kern-platforms and showcase run")


def test_the_run_itself_is_never_its_own_earlier_run() -> None:
    own, jobs = earlier(9000)
    assert decide((own, jobs)).suite == "run"


@pytest.mark.parametrize(("event", "named"), [
    (edit("", event="schedule"), "a schedule run checks its tree"),
    (edit("edited", attempt=2), "attempt 2 is a re-run"),
    (edit("", event="push", attempt=2), "attempt 2 is a re-run"),
])
def test_the_safety_net_and_a_re_run_run_everything(event, named) -> None:
    decision = decide(earlier(100), event=event)
    assert decision.suite == "run" and named in decision.why


def test_a_landing_takes_the_result_of_its_work_pull_requests_run_of_the_same_tree() -> None:
    decision = decide(earlier(100, head=WORK), event=edit("opened"), heads=(HEAD, WORK))
    assert (decision.suite, decision.result, decision.source) == (
        "reused", "success", "https://github.com/alice/project/actions/runs/100")


def test_a_push_takes_the_result_of_the_pull_request_that_landed_it() -> None:
    push = ci_reuse.Event("push", "", "9000", 1, LANDED, "")
    decision = decide(earlier(100), earlier(101, head=WORK, key="fedcba9876543210"),
                      event=push, heads=(HEAD, WORK))
    assert (decision.suite, decision.result) == ("reused", "success")
    assert decision.source.endswith("/runs/100")


def test_a_cancelled_run_of_another_head_is_passed_over() -> None:
    decision = decide(earlier(100), earlier(101, head=WORK, conclusion="cancelled"),
                      heads=(HEAD, WORK))
    assert (decision.suite, decision.source) == ("reused", "https://github.com/alice/project/actions/runs/100")


# The reuse key: the tree checked out and the Component kinds the suite's release guard reads.


@pytest.mark.parametrize(("body", "kinds"), [
    (REPORT.format(kinds="se patch, app minor"), "app=minor,se=patch"),
    (REPORT.format(kinds=""), ""),
    ("Refs https://github.com/alice/project/issues/7\n\n<!-- se:field-report-in 12 -->\n", None),
    ("Switch the default agent\n", None),  # no field report: the step sets no kinds
])
def test_the_kinds_are_the_ones_checks_field_report_step_gives_the_suite(body, kinds) -> None:
    assert ci_reuse.stated_kinds(body) == kinds


def test_another_tree_or_other_kinds_is_another_key() -> None:
    keys = {ci_reuse.reuse_key(tree, kinds) for tree in ("1" * 40, "2" * 40)
            for kinds in (None, "se=patch")}
    assert len(keys) == 4 and all(re.fullmatch(r"[0-9a-f]{16}", key) for key in keys)


def test_no_kinds_stated_and_none_set_are_one_key() -> None:
    # kern's release guard skips empty entries, so "" refuses as unset does: a work pull request
    # that states no kinds and its landing, which sets none, check the same thing.
    assert ci_reuse.reuse_key("1" * 40, "") == ci_reuse.reuse_key("1" * 40, None)


def test_unreadable_kinds_are_no_key() -> None:
    with pytest.raises(ci_reuse.ReuseError, match="Component kinds"):
        ci_reuse.stated_kinds(REPORT.format(kinds="se huge"))


# The decision end to end: ci_reuse.py key and decide through the real door, against a local GitHub.


class LocalGitHub(http.server.BaseHTTPRequestHandler):
    answers: dict[str, object] = {}
    asked: list[str] = []

    def do_GET(self) -> None:  # noqa: N802 (http.server's name)
        self.asked.append(self.path)
        path = self.path.split("?")[0]
        if path not in self.answers:
            self.send_response(404)
            self.end_headers()
            return
        body = json.dumps(self.answers[path]).encode("utf-8")
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *_: object) -> None:
        pass


@pytest.fixture
def checkout(tmp_path: Path) -> Path:
    root = fake_git.init(tmp_path / "project", "-b", "main")
    (root / "a.txt").write_text("a\n", encoding="utf-8")
    assert git_door.run("add", "-A", root=root).returncode == 0
    assert git_door.run("-c", "user.name=mb", "-c", "user.email=mb", "commit", "-q", "-m", "a",
                        root=root).returncode == 0
    return root


def step_env(tmp_path: Path, action: str, port: int, name: str, *, event_name: str = "pull_request",
             body: str = REPORT.format(kinds="se patch"), head: str = HEAD) -> dict[str, str]:
    """The environment of the reuse job's step `name` as the runner gives it."""
    event = tmp_path / f"{name}.json"
    payload = ({"action": action, "pull_request": {"head": {"sha": head}, "body": body}}
               if event_name == "pull_request" else {"after": head})
    event.write_text(json.dumps(payload), encoding="utf-8")
    return {"GITHUB_EVENT_NAME": event_name, "GITHUB_EVENT_PATH": str(event), "GITHUB_SHA": head,
            "GITHUB_RUN_ID": "9000", "GITHUB_RUN_ATTEMPT": "1", "GITHUB_REPOSITORY": "alice/project",
            "GITHUB_TOKEN": "token", "GITHUB_OUTPUT": str(tmp_path / f"{name}.out"),
            "GITHUB_API_URL": f"http://127.0.0.1:{port}"}


def outputs(env: dict[str, str]) -> dict[str, str]:
    lines = Path(env["GITHUB_OUTPUT"]).read_text(encoding="utf-8").splitlines()
    return dict(line.split("=", 1) for line in lines)


@pytest.mark.parametrize("suite", ["success", "failure"])
def test_the_reuse_jobs_steps_decide_through_the_rest_api(checkout: Path, tmp_path: Path, capsys,
                                                         suite: str) -> None:
    server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), LocalGitHub)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    port = server.server_address[1]
    try:
        env = step_env(tmp_path, "edited", port, "key")
        assert ci_reuse.main(["key", "--worktree", str(checkout)], env) == 0
        key = outputs(env)["key"]
        assert re.fullmatch(r"[0-9a-f]{16}", key)
        run, jobs = earlier(100, key=key, suite=suite)
        LocalGitHub.answers = {
            "/repos/alice/project/actions/runs/9000": {"id": 9000, "workflow_id": 77},
            "/repos/alice/project/actions/workflows/77/runs": {"workflow_runs": [run]},
            "/repos/alice/project/actions/runs/100/jobs": {"jobs": jobs}}
        LocalGitHub.asked = []
        env = step_env(tmp_path, "edited", port, "decide")
        assert ci_reuse.main(["decide", "--worktree", str(checkout)], env) == 0
    finally:
        server.shutdown()
        server.server_close()
    answered = outputs(env)
    assert (answered["suite"], answered["result"]) == ("reused", suite)
    assert answered["source"] == "https://github.com/alice/project/actions/runs/100"
    # No status filter: on 22 Nov GitHub's `status=completed` with `head_sha` listed one of the
    # head's two completed runs, and the edit ran everything; the decision filters by status itself.
    assert LocalGitHub.asked[1] == (f"/repos/alice/project/actions/workflows/77/runs?head_sha={HEAD}"
                                    "&event=pull_request&per_page=100")
    assert "::notice title=se reused check::tree " in capsys.readouterr().out


def test_the_decision_runs_everything_where_github_cannot_be_read(checkout: Path, tmp_path: Path,
                                                                 capsys) -> None:
    env = step_env(tmp_path, "labeled", 9, "decide")  # nothing listens on port 9
    assert ci_reuse.main(["decide", "--worktree", str(checkout)], env) == 0
    assert outputs(env)["suite"] == "run"
    assert "::warning title=se reused check::the earlier runs could not be read" in \
        capsys.readouterr().out


def test_a_scheduled_run_reads_no_earlier_run(checkout: Path, tmp_path: Path) -> None:
    env = step_env(tmp_path, "", 9, "decide", event_name="schedule")  # a read would fail: nothing listens
    assert ci_reuse.main(["decide", "--worktree", str(checkout)], env) == 0
    assert outputs(env)["suite"] == "run"


# Acceptance: a landing whose tree has a passing verdict runs the suite zero more times on its pull
# request and on main. The work pull request 12 (head WORK) passed the tree; the landing pull
# request 20 (head HEAD) links it, and the push of LANDED to main was landed by it.


def test_a_landing_of_a_passed_tree_runs_no_suite_on_its_pull_request_or_on_main(
        checkout: Path, tmp_path: Path) -> None:
    landing_body = "Refs https://github.com/alice/project/issues/7\n\n<!-- se:field-report-in 12 -->\n"
    key = ci_reuse.reuse_key(ci_reuse.ci_trust.tree(checkout), None)  # the landing sets no kinds
    work_run, work_jobs = earlier(100, key=key, head=WORK)
    landing_run, landing_jobs = earlier(101, key=key, suite="skipped",
                                        legs="skipped", showcase="skipped")  # it reused 100
    server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), LocalGitHub)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    port = server.server_address[1]
    decided = {}
    try:
        LocalGitHub.answers = {
            "/repos/alice/project/actions/runs/9000": {"id": 9000, "workflow_id": 77},
            "/repos/alice/project/pulls/12": {"number": 12, "head": {"sha": WORK}},
            f"/repos/alice/project/commits/{LANDED}/pulls": [
                {"number": 20, "merged_at": "2026-11-27T12:00:00Z", "head": {"sha": HEAD},
                 "body": landing_body}],
            "/repos/alice/project/actions/workflows/77/runs": {"workflow_runs": [work_run]},
            "/repos/alice/project/actions/runs/100/jobs": {"jobs": work_jobs},
            "/repos/alice/project/actions/runs/101/jobs": {"jobs": landing_jobs}}
        LocalGitHub.asked = []
        for where, env in (("pull request", step_env(tmp_path, "opened", port, "pull",
                                                     body=landing_body)),
                           ("main", step_env(tmp_path, "", port, "push", event_name="push",
                                             head=LANDED))):
            if where == "main":  # by then the landing's own run, which reused 100, is listed too
                LocalGitHub.answers["/repos/alice/project/actions/workflows/77/runs"] = {
                    "workflow_runs": [work_run, landing_run]}
            assert ci_reuse.main(["decide", "--worktree", str(checkout)], env) == 0
            decided[where] = outputs(env)
    finally:
        server.shutdown()
        server.server_close()
    for where, answered in decided.items():
        assert (answered["suite"], answered["result"]) == ("reused", "success"), where
        assert answered["source"] == "https://github.com/alice/project/actions/runs/100", where
    asked = [path.split("?")[1] for path in LocalGitHub.asked if "/workflows/77/runs?" in path]
    assert f"head_sha={WORK}&event=pull_request&per_page=100" in asked  # the work pull request's runs


# The workflow: the reuse job decides, every gate reads its answer, check acts on a reused one.


def jobs_of_workflow() -> dict[str, str]:
    workflow = CHECK.read_text(encoding="utf-8")
    return dict(re.findall(r"(?ms)^  ([\w-]+):\n(.*?)(?=^  [\w-]+:\n|\Z)", workflow.split("\njobs:\n")[1]))


def test_the_reuse_job_names_its_decision_step_with_the_key_a_later_run_reads() -> None:
    reuse = jobs_of_workflow()["reuse"]
    assert "run: python3 scripts/ci_reuse.py key" in reuse
    assert (f"name: {ci_reuse.DECIDE_STEP} (reuse key ${{{{ steps.key.outputs.key }}}})"
            in reuse)
    assert "run: python3 scripts/ci_reuse.py decide\n" in reuse
    assert "integrator-pass" not in reuse and "trusted" not in reuse
    for name in ("suite", "source", "result", "why"):
        assert f"{name}: ${{{{ steps.reuse.outputs.{name} }}}}" in reuse
    check = jobs_of_workflow()["check"]
    # The names the decision reads in an earlier run's jobs.
    assert f"- name: {ci_reuse.SUITE_STEP}" in check
    assert "\n  kern-platforms:\n" in CHECK.read_text(encoding="utf-8")


def test_the_suite_the_go_checks_and_the_legs_run_only_where_the_decision_says_run() -> None:
    jobs = jobs_of_workflow()
    for gated in ("kern-platforms", "kern-platforms-queue", "showcase"):
        assert "needs: reuse\n    if: needs.reuse.outputs.suite == 'run'" in jobs[gated], gated
    for step in ("Install obs's adapter component obs-html",
                 "The complete suite and the suites beside it", "Keep the suite's file seconds",
                 "Keep the suite's test reports"):
        block = re.search(rf"(?ms)- name: {re.escape(step)}.*?\n(?=      - |\Z)", jobs["check"])[0]
        assert "needs.reuse.outputs.suite == 'run'" in block, step
    assert "trusted" not in CHECK.read_text(encoding="utf-8")


def run_step(step: str, **env: str) -> subprocess.CompletedProcess[str]:
    """The check job's step `step`, `ci_steps.py <step>` as its one line runs it, in this process
    with the variables its `env:` block hands it: its exit code and what it printed."""
    out = io.StringIO()
    with contextlib.redirect_stdout(out):
        code = ci_steps.main([step], env)
    return subprocess.CompletedProcess(["ci_steps.py", step], code, out.getvalue(), "")


def step_block(name: str) -> str:
    """The check job's step `name`, up to the next step or a comment, the job's own after its last step among them."""
    return re.split(r"\n(?:      [-#]|  #)", re.search(rf"(?ms)- name: {re.escape(name)}.*", jobs_of_workflow()["check"])[0])[0]


REUSED_STEP = "The suite, the Go checks and kern-platforms of an earlier run of this tree"
PLATFORM_STEP = "SE's start, hook and setup scripts passed on Windows"
SHOWCASE_STEP = "The README's one command ran green on a fresh runner"
SOURCE = "https://github.com/alice/project/actions/runs/100"


def test_the_steps_that_act_on_the_decision_are_one_line_of_their_script() -> None:
    for name, step, variables in ((REUSED_STEP, "reused", ("SOURCE", "RESULT", "WHY")),
                                  (PLATFORM_STEP, "platforms", ("PLATFORMS", "SUITE")),
                                  (SHOWCASE_STEP, "showcase", ("SHOWCASE", "SUITE"))):
        block = step_block(name)
        assert block.rstrip().endswith(f"run: python3 scripts/ci_steps.py {step}"), name
        for variable in variables:
            assert f"          {variable}: ${{{{ " in block, (name, variable)


def test_a_reused_pass_passes_naming_the_run_it_took() -> None:
    result = run_step("reused", SOURCE=SOURCE, RESULT="success", WHY="the run passed")
    assert result.returncode == 0, result.stdout + result.stderr
    assert result.stdout.startswith("::notice title=se reused check::")
    assert SOURCE in result.stdout
    block = re.search(rf"(?ms)- name: {re.escape(REUSED_STEP)}.*?\n(?=      - )",
                      jobs_of_workflow()["check"])[0]
    assert "if: needs.reuse.outputs.suite == 'reused'" in block
    platforms = run_step("platforms", SUITE="reused", PLATFORMS="skipped")
    assert platforms.returncode == 0 and "the earlier run's" in platforms.stdout


def test_a_reused_failure_fails_check_naming_the_run_and_the_remedy() -> None:
    result = run_step("reused", SOURCE=SOURCE, RESULT="failure", WHY="the run failed the suite")
    assert result.returncode == 1
    assert result.stdout.startswith("::error title=se reused check::the run failed the suite "
                                    f"({SOURCE})")
    assert "re-run all jobs of this run, which runs everything" in result.stdout


@pytest.mark.parametrize(("suite", "platforms", "passes"), [
    ("run", "success", True), ("run", "failure", False), ("run", "skipped", False),
    ("reused", "skipped", True), ("bypassed", "skipped", True), ("", "skipped", False),
])
def test_the_platform_step_passes_only_on_run_legs_or_an_earlier_answer(suite, platforms,
                                                                        passes) -> None:
    assert (run_step("platforms", SUITE=suite, PLATFORMS=platforms).returncode == 0) is passes


def test_a_temporary_bypass_decides_bypassed_without_reading_github(tmp_path: Path, capsys) -> None:
    (tmp_path / "se.toml").write_text('[tests]\ntemp_bypass = "the owner\'s decision"\n',
                                      encoding="utf-8")
    result = ci_reuse.run_decide(tmp_path, edit(), None, {})
    assert result.suite == "bypassed"
    assert "battery bypassed (the owner's decision)" in capsys.readouterr().out


@pytest.mark.parametrize(("suite", "showcase", "passes"), [
    ("run", "success", True), ("run", "failure", False), ("run", "skipped", False),
    ("trusted", "skipped", True), ("reused", "skipped", True), ("reused", "failure", False),
])
def test_the_showcase_step_passes_only_on_a_green_run_or_a_run_the_decision_skipped(suite, showcase,
                                                                                   passes) -> None:
    assert (run_step("showcase", SUITE=suite, SHOWCASE=showcase).returncode == 0) is passes
