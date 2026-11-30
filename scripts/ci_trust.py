#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""The integrator's verdict where a host gives a repository no runners, and CI's door to GitHub's
REST API (docs/tests.md "Landing without CI").

Where the host gives the repository no runners, `[tests] ci = false` makes the integrator's commit
status `se integrator verdict` the verdict: `judge_status` accepts one only for exactly the
commit's tree and suite hash, written by the integrator (`[tests] integrator`, default the
repository's owner). `Api` is the one door CI's scripts (scripts/ci_reuse.py, scripts/ci_queue.py)
reach GitHub's REST API by, with the Actions token. A project's CI trusts no record of the
integrator's: it runs its own tests its own way (docs/method.md "What goes with the second run").
Standard library only: it runs with the runner's `python3` (3.11 or later). Its commands of
trusted landings are deprecated no-ops until the next major removes them."""

from __future__ import annotations

import hashlib
import json
import os
import re
import sys
import time
import tomllib
import urllib.error
import urllib.request
from collections.abc import Callable
from dataclasses import dataclass
from datetime import datetime, timezone
from pathlib import Path

import git_door
import se_script

SESSION_VARIABLES = ("SE_SESSION", "CLAUDE_CODE_SESSION_ID")
RETRY_SECONDS = 5
SUITE_FORMAT = 1  # a status naming another suite format is stale
STATUS_CONTEXT = "se integrator verdict"  # the commit status a landing without CI is judged by
SUITE_DIGITS = 40  # of the suite hash a status names: a sha256 tree and the hash fit in 140
STATUS_PATTERN = re.compile(r"passed tree (?P<tree>[0-9a-f]{40}|[0-9a-f]{64}) "
                            r"suite (?P<suite>[0-9a-f]{40})")


class TrustError(Exception):
    """A setup error: se.toml, git or GitHub's API refused; exit code 2."""


@dataclass(frozen=True)
class Trust:
    """se.toml `[tests]`'s settings of a landing without CI (docs/tests.md "Landing without CI")."""

    integrator: str | None  # the account whose status counts; None: the owner
    ci: bool = True  # ci, default true; false: the integrator's status is the verdict


def git(root: Path, *arguments: str) -> str:
    return git_door.output(*arguments, root=root, error=TrustError, binary=False).strip()


def project(root: Path, rev: str | None = None) -> dict:
    """se.toml of `root`'s working tree, or of commit `rev`; {} where it has none."""
    try:
        text = (git(root, "show", f"{rev}:se.toml") if rev
                else (root / "se.toml").read_text(encoding="utf-8"))
    except (OSError, TrustError):
        return {}
    try:
        return tomllib.loads(text)
    except tomllib.TOMLDecodeError as error:
        raise TrustError(f"se.toml{' at ' + rev if rev else ''} in {root} is not TOML: {error}")


def trust_settings(root: Path, rev: str | None = None) -> Trust:
    """Read and check the settings of `[tests]`; refuse a malformed one, naming it."""
    tests = project(root, rev).get("tests") or {}
    where = f"[tests] in {root / 'se.toml'}"
    integrator = tests.get("integrator")
    if integrator is not None and not (isinstance(integrator, str) and integrator.strip()):
        raise TrustError(f"{where}: integrator must name the integrator's GitHub account")
    ci = tests.get("ci", True)
    if not isinstance(ci, bool):
        raise TrustError(f"{where}: ci must be true or false (default true; false where the host "
                         "gives the repository no runners, docs/tests.md \"Landing without CI\")")
    return Trust(integrator.strip() if integrator else None, ci)


def suite_hash(root: Path, rev: str | None = None) -> str:
    """The hash of what decides the suite: se.toml `[tests]`, with the format; a status naming
    another is stale."""
    suite = {"format": SUITE_FORMAT, "tests": project(root, rev).get("tests") or {}}
    text = json.dumps(suite, sort_keys=True, separators=(",", ":"), default=str)
    return hashlib.sha256(text.encode("utf-8")).hexdigest()


def tree(root: Path, rev: str = "HEAD") -> str:
    return git(root, "rev-parse", "--verify", "--quiet", f"{rev}^{{tree}}")


def session(environ: dict[str, str] | None = None) -> str:
    env = os.environ if environ is None else environ
    return next((env[name] for name in SESSION_VARIABLES if env.get(name)), "unknown")


def status_description(tree_hash: str, suite: str) -> str:
    """The description of the status `se integrator verdict` for a pass on `tree_hash` whose
    suite hashes to `suite` (docs/tests.md "Landing without CI"): the tree, and the suite hash's first
    SUITE_DIGITS digits, so a sha256 repository's tree fits the host's 140 characters too."""
    return f"passed tree {tree_hash} suite {suite[:SUITE_DIGITS]}"


def newest_status(statuses: list[dict]) -> dict | None:
    """The newest status of the context `se integrator verdict` among a commit's `statuses`."""
    named = [status for status in statuses
             if isinstance(status, dict) and status.get("context") == STATUS_CONTEXT]
    return max(named, key=lambda status: int(status.get("id") or 0)) if named else None


def judge_status(status: dict | None, *, tree_hash: str, suite: str,
                 integrator: str) -> tuple[bool, str]:
    """Whether a landing without CI may take `status`, the newest status `se integrator verdict`
    on a commit, as the verdict for its tree `tree_hash` whose suite hashes to `suite`. Why."""
    if status is None:
        return False, f"no status {STATUS_CONTEXT}"
    url = str(status.get("target_url") or status.get("url") or status.get("id"))
    if status.get("context") != STATUS_CONTEXT:
        return False, f"the status {url} is of context {status.get('context')!r}, not {STATUS_CONTEXT!r}"
    creator = str((status.get("creator") or {}).get("login") or "")
    if creator.lower() != integrator.lower():
        return False, (f"the status {url} was written by {creator or 'nobody known'}, not by the "
                       f"integrator {integrator}")
    if status.get("state") != "success":
        return False, f"the status {url} is {status.get('state')}, not success"
    named = STATUS_PATTERN.fullmatch(str(status.get("description") or ""))
    if named is None:
        return False, f"the status {url} names no tree and suite: {status.get('description')!r}"
    if named["tree"] != tree_hash:
        return False, (f"the status {url} is of tree {named['tree'][:12]}, the commit's tree is "
                       f"{tree_hash[:12]}")
    if named["suite"] != suite[:SUITE_DIGITS]:
        return False, (f"the status {url} names suite {named['suite'][:12]}, this tree's suite is "
                       f"{suite[:12]}: stale")
    return True, (f"the integrator {integrator}'s status {STATUS_CONTEXT}: tree {tree_hash[:12]} "
                  f"passed with suite {suite[:12]}")


# The CI probe (SE#1867): whether cloud CI runs for the repository, measured once per session from
# the host's own answers, cheapest first. The newest workflow runs and their jobs: a job that ran
# steps or names its runner means CI, failed or not; one that never got a runner (no runner, no
# steps, an annotation that hosted runners are disabled), or a run queued past QUEUED_LIMIT, means
# none. Only where the repository has no run to read, the probe workflow (PROBE_WORKFLOW, one job
# that prints the runner's OS) is dispatched and waited for, bounded; it never runs the suite. The
# answer is recorded per session (PROBE_RECORD), which every later command of the session reads.

PROBE_RECORD = Path(".se") / ".runtime" / "ci-probe.json"
PROBE_WORKFLOW = "ci-probe.yml"
QUEUED_LIMIT_SECONDS = 30 * 60  # a run still queued after it took no runner
PROBE_POLLS, PROBE_POLL_SECONDS = 20, 15  # five minutes for a runner to take the probe job
NO_RUNNER = re.compile(r"hosted runners? (?:are|is) disabled|no runner|runners? (?:are )?not available",
                       re.IGNORECASE)


@dataclass(frozen=True)
class Probe:
    """The probe's answer: `ci` True (cloud CI runs), False (no runner takes a job) or None (the
    host's answer decided nothing, so the landing keeps CI's `check`), with its evidence."""

    ci: bool | None
    evidence: str
    host: str = ""
    session: str = ""
    at: str = ""

    def line(self) -> str:
        """The greeting's line and the landing's: `CI: cloud` or `CI: none on <host>, ...`."""
        if self.ci is None:
            return f"CI: not known ({self.evidence}); landing on CI's check"
        if self.ci:
            return f"CI: cloud ({self.evidence})"
        return f"CI: none on {self.host or 'the host'}, landing on the local suite verdict ({self.evidence})"


def _stamp(value: object) -> float | None:
    try:
        return datetime.fromisoformat(str(value).replace("Z", "+00:00")).timestamp()
    except ValueError:
        return None


def job_verdict(job: dict, annotations: list[dict]) -> bool | None:
    """One job's evidence: True where it ran (steps, or a runner named), False where it never got a
    runner (completed without either, or an annotation saying no runner takes it), else None."""
    if job.get("steps") or job.get("runner_name"):
        return True
    if any(NO_RUNNER.search(str(note.get("message") or "")) for note in annotations):
        return False
    return False if job.get("status") == "completed" else None


def run_verdict(read: Callable[[str], object], run: dict) -> tuple[bool | None, str]:
    """A workflow run's evidence (job_verdict over its jobs): CI where one job ran."""
    jobs = (read(f"actions/runs/{run.get('id')}/jobs") or {}).get("jobs") or []
    url = str(run.get("html_url") or run.get("id"))
    verdicts = []
    for job in jobs:
        notes = read(f"check-runs/{job.get('id')}/annotations") if not job.get("steps") else []
        verdict = job_verdict(job, notes if isinstance(notes, list) else [])
        if verdict:
            return True, f"run {url}: job {job.get('name')} ran on {job.get('runner_name') or 'a runner'}"
        verdicts.append(verdict)
    if verdicts and all(verdict is False for verdict in verdicts):
        return False, f"run {url}: no job got a runner"
    return None, f"run {url}: its jobs show no runner either way"


def probe(read: Callable[[str], object], dispatch: Callable[[str, dict], object], ref: str,
          now: float, wait: Callable[[float], None], host: str = "", session_id: str = "") -> Probe:
    """Probe whether cloud CI runs for the repository `read` and `dispatch` reach (GitHub REST
    paths under `repos/<owner>/<repository>/`), at `now` (seconds since the epoch)."""
    def answer(ci: bool | None, evidence: str) -> Probe:
        return Probe(ci, evidence, host, session_id,
                     datetime.fromtimestamp(now, timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"))
    runs = (read("actions/runs?per_page=10") or {}).get("workflow_runs") or []
    for run in runs:
        created = _stamp(run.get("created_at"))
        if run.get("status") == "queued" and created is not None and now - created > QUEUED_LIMIT_SECONDS:
            return answer(False, f"run {run.get('html_url') or run.get('id')} queued "
                                 f"{int((now - created) // 60)} minutes without a runner")
    completed = [run for run in runs if run.get("status") == "completed"]
    if completed:
        return answer(*run_verdict(read, completed[0]))
    try:
        dispatch(f"actions/workflows/{PROBE_WORKFLOW}/dispatches", {"ref": ref})
    except Exception as error:  # a repository without the probe workflow: nothing decided
        return answer(None, f"no run to read and the probe workflow {PROBE_WORKFLOW} could not be "
                            f"dispatched: {error}")
    for _ in range(PROBE_POLLS):
        wait(PROBE_POLL_SECONDS)
        found = (read(f"actions/workflows/{PROBE_WORKFLOW}/runs?per_page=1") or {}).get("workflow_runs") or []
        if found and (_stamp(found[0].get("created_at")) or 0) >= now - 60:
            ci, evidence = run_verdict(read, found[0])
            if ci is not None:
                return answer(ci, f"the probe's {evidence}")
    return answer(False, f"no runner took the probe job within "
                         f"{PROBE_POLLS * PROBE_POLL_SECONDS // 60} minutes")


def read_record(root: Path, session_id: str) -> Probe | None:
    """This session's recorded probe (PROBE_RECORD), None where none was recorded in it."""
    try:
        data = json.loads((root / PROBE_RECORD).read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return None
    if not isinstance(data, dict) or data.get("session") != session_id or session_id == "unknown":
        return None
    ci = data.get("ci")
    return Probe(ci if isinstance(ci, bool) else None, str(data.get("evidence") or ""),
                 str(data.get("host") or ""), session_id, str(data.get("at") or ""))


def write_record(root: Path, found: Probe) -> None:
    """Record `found` for its session, which every later command of the session reads."""
    path = root / PROBE_RECORD
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps({"ci": found.ci, "evidence": found.evidence, "host": found.host,
                                "session": found.session, "at": found.at}, indent=2) + "\n",
                    encoding="utf-8", newline="\n")


class Api:
    """The one door to GitHub's REST API, with the Actions token; tests replace it."""

    def __init__(self, base: str, token: str, repository: str) -> None:
        self.base, self.token, self.repository = base.rstrip("/"), token, repository

    def request(self, method: str, path: str, data: dict | None = None) -> object:
        body = None if data is None else json.dumps(data).encode("utf-8")
        request = urllib.request.Request(
            f"{self.base}/repos/{self.repository}/{path}", data=body, method=method,
            headers={"Authorization": f"Bearer {self.token}", "Accept": "application/vnd.github+json",
                     "X-GitHub-Api-Version": "2022-11-28",
                     **({"Content-Type": "application/json"} if body else {})})
        for attempt in (1, 2):
            try:
                with urllib.request.urlopen(request, timeout=30) as response:
                    text = response.read().decode("utf-8")
                    return json.loads(text) if text.strip() else {}
            except urllib.error.HTTPError as error:
                if error.code == 404 and method == "GET":
                    return None
                if error.code >= 500 and attempt == 1:
                    time.sleep(RETRY_SECONDS)
                    continue
                raise TrustError(f"{method} {path}: HTTP {error.code}") from error
            except urllib.error.URLError as error:
                raise TrustError(f"{method} {path}: {error.reason}") from error
        raise AssertionError("unreachable: the second attempt returns or raises")


def output(environ: dict[str, str], **values: str) -> None:
    target = environ.get("GITHUB_OUTPUT")
    if target:
        with open(target, "a", encoding="utf-8") as handle:
            handle.writelines(f"{key}={value}\n" for key, value in values.items())


def summary(environ: dict[str, str], text: str) -> None:
    target = environ.get("GITHUB_STEP_SUMMARY")
    if target:
        with open(target, "a", encoding="utf-8") as handle:
            handle.write(text + "\n")


def status_accepts(root: Path, commit: str, owner: str, heads: dict[str, list[dict]]) -> tuple[bool, str]:
    """Whether the integrator's status accepts `commit` for the integration branch, and why: the
    newest status `se integrator verdict` of each of `heads` in order (the commit, then the heads
    of the pull requests that landed it, each with its statuses), judged for exactly the commit's
    tree and suite hash, written by `[tests] integrator` of its first parent (default `owner`)."""
    integrator = trust_settings(root, f"{commit}^").integrator or owner
    tree_hash, suite = tree(root, commit), suite_hash(root, commit)
    reasons = []
    for head, statuses in heads.items():
        accepted, why = judge_status(newest_status(statuses), tree_hash=tree_hash, suite=suite,
                                     integrator=integrator)
        if accepted:
            return True, f"{why} (on {head[:12]})"
        reasons.append(f"{head[:12]}: {why}")
    return False, f"no accepted status {STATUS_CONTEXT}: " + "; ".join(reasons)


def main(argv: list[str] | None = None) -> int:
    """`accepts`, the integrator status's verdict on a pushed commit, which the pre-push guard asks
    (components/delivery `verified`); the deprecated commands of trusted landings, each of which
    says it is gone and does nothing."""
    parser = se_script.parser(prog="ci_trust.py", description=__doc__.split("\n\n")[0])
    parser.add_argument("command", nargs="?", help="accepts: read {head: [statuses]} as JSON on stdin and "
                        "print whether the integrator's status accepts --commit, as JSON {accepted, why}; "
                        "deprecated: lookup, record, full-pass or finding")
    parser.add_argument("--worktree", type=Path, default=Path("."), help="the checkout (for the deprecated "
                        "commands: trusted landings are gone, docs/method.md \"What goes with the second run\"; "
                        "removed in the next major)")
    parser.add_argument("--commit", help="accepts: the pushed commit")
    parser.add_argument("--owner", help="accepts: origin's owner, the integrator where [tests] names none")
    args = parser.parse_args(argv)
    if args.command != "accepts":
        print("ci_trust.py: trusted landings are gone; this command does nothing and goes in the next major")
        return 0
    if not args.commit or not args.owner:
        parser.error("accepts needs --commit and --owner")
    try:
        heads = json.loads(sys.stdin.read() or "{}")
        accepted, why = status_accepts(args.worktree.resolve(), args.commit, args.owner, heads)
    except (TrustError, ValueError) as error:
        print(f"ci_trust.py accepts: {error}", file=sys.stderr)
        return 2
    print(json.dumps({"accepted": accepted, "why": why}))
    return 0


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
