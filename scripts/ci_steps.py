#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""The steps of the check job of .github/workflows/check.yml, each a one-line call of a subcommand.

Each step hands its inputs in the variables its `env:` block names and runs
`python3 scripts/ci_steps.py <step>`; what the step decides and prints is here, so its tests run it
in this process, and no step's logic is shell (the guidance note tests-spawn-no-processes).

- `gate` (BASE_REF, BEFORE, AFTER, BRANCH, DEFAULT), the public check's commit gate,
  guidance/project/public-safety.md. A pull request: its commits, those its head holds and its base branch does not,
  and the tree of the checked-out merge of its head into its base, the tree its landing lands,
  judged by that tree's allow list. A push: the pushed tree and the commits the check's
  `PushRange` takes. The check is the se binary's, `se public-check` (components/public-check),
  asked through scripts/public_check_door.py. A refusal ends with REFUSED, the remedy, and exit
  code 1.
- `field-report` (PR_BODY, REPOSITORY, BASE_REF, RUNNER_TEMP, GITHUB_ENV): a work pull request
  carries its field report; it is checked against its work issue, the issue its first line
  `Fixes|Refs <issue url>` names (`se delivery pr-issues --work-issue` owns how, asked through
  scripts/go_door.py), or is explicitly declared an authorized fix without one. A pull request without the report's marker (a switch pull request)
  has none to check. A landing pull request carries `<!-- se:field-report-in <n> -->` instead: the
  report is the description of the work pull request <n>, read from there (docs/settings.md
  "Landing on main"). A work pull request's Component kinds reach the suite's release guard through
  GITHUB_ENV (docs/settings.md "Component versions"); a landing's release commit carries the
  versions, so it sets none. Then SE's own surface, its release proof (docs/modules.md "SE's own
  surface"): `api_surface.py check` against the base.
- `claimed-files` (BASE_REF): a pull request's changed files that a template claims follow their
  templates, as SE's Go template engine checks them (`se templates check-files --changed
  origin/<base>`, through SE's door to its Go components, scripts/go_door.py).
- `reused` (SOURCE, RESULT, WHY): a run that took an earlier run's result of this tree (the job
  trust's decision, scripts/ci_reuse.py) passes or fails as that run did, naming it.
- `platforms` (PLATFORMS, SUITE): kern-platforms passed, or did not run as the trust job decided.
- `showcase` (SHOWCASE, SUITE): the README's one command ran green on a fresh runner, or did not
  run as the trust job decided.

GitHub is read through `gh` on the process door (scripts/process_door.py), SE's other scripts run
in this process or through that door. Exit code 0 passed, 1 refused.
"""

from __future__ import annotations

import argparse
import os
import re
import sys
from collections.abc import Mapping
from pathlib import Path

import process_door
import se_script

ROOT = Path(__file__).resolve().parents[1]
REFUSED = ("::error::public-check (components/public-check, guidance/project/public-safety.md) refused the commits it "
           "names: amend each named commit as its line says (for a Co-authored-by line, without the line, and "
           "turn off the editor's co-author setting, docs/install.md 'Install'), then push again")
FIELD_REPORT = "<!-- se:field-report -->"
LANDING = re.compile(r"(?m)^<!-- se:field-report-in ([0-9]+) -->[ \t\r]*$")
NO_WORK_ISSUE = ("::error::field-report: the description's first line must name a work issue (Fixes|Refs "
                 "<issue url> or Refs #<n>) or say 'Work issue: none, authorized fix' for an authorized fix")


def gate(env: Mapping[str, str]) -> int:
    import public_check_door
    base, after = env.get("BASE_REF", ""), env.get("AFTER", "")
    if base:
        commits = f"refs/remotes/origin/{base}..{after}"
        print(f"public-check: gating {commits}, the commits of the pull request into {env.get('BRANCH', '')}",
              flush=True)
        argv = ["--rev", "HEAD", "--range", commits]
    else:
        argv = ["--rev", after, "--push", env.get("BEFORE", ""), "--branch", env.get("BRANCH", ""),
                "--default-branch", env.get("DEFAULT", "")]
    code, output = public_check_door.check(Path("."), argv)
    print(output, end="", flush=True)
    if code:
        print(REFUSED)
        return 1
    return 0


def gh_body(path: str) -> tuple[int, str]:
    """The body of the GitHub object at the REST `path`, read with `gh api`."""
    done = process_door.run(["gh", "api", path, "--jq", ".body"], capture_output=True, text=True, check=False)
    if done.returncode:
        sys.stderr.write(done.stderr or "")
    return done.returncode, done.stdout


def uv_script(*arguments: str) -> int:
    sys.stdout.flush()
    return process_door.run(["uv", "run", "python", *arguments], cwd=ROOT, check=False).returncode


def work_issue(body: Path, repository: str) -> int | str | None:
    """The work issue the description in `body` names in `repository`, as the issue rule's one
    parser reads it (`se delivery pr-issues --work-issue`, components/delivery, through
    scripts/go_door.py): its number, "none" for an authorized fix, None where it names neither."""
    import go_door
    code, out = go_door.call(["delivery", "pr-issues", "--work-issue", str(body), "--repository", repository],
                             answered=(0, 1))
    if code:
        return None
    named = out.strip()
    return named if named == "none" else int(named)


def field_report(env: Mapping[str, str]) -> int:
    temp, repository = Path(env["RUNNER_TEMP"]), env.get("REPOSITORY", "")
    body = temp / "pr-body.md"
    text = env.get("PR_BODY", "") + "\n"
    work = LANDING.search(text)
    if work:
        print(f"field-report: the landing's report is the description of pull request {work[1]}")
        code, text = gh_body(f"repos/{repository}/pulls/{work[1]}")
        if code:
            return code
    body.write_text(text, encoding="utf-8", newline="\n")
    if FIELD_REPORT not in text:
        print("field-report: no field report in the description, nothing to check")
        return 0
    issue = work_issue(body, repository)
    issue_args: list[str] = []
    if issue is None:
        print(NO_WORK_ISSUE)
        return 1
    if issue == "none":
        print("field-report: authorized fix without a work issue")
    else:
        code, issue_text = gh_body(f"repos/{repository}/issues/{issue}")
        if code:
            return code
        (temp / "issue-body.md").write_text(issue_text, encoding="utf-8", newline="\n")
        issue_args = ["--issue-body", str(temp / "issue-body.md")]
    kinds = [] if work else ["--component-kinds-to", env.get("GITHUB_ENV", "")]
    code = uv_script("scripts/work_tickets.py", "field-report", "--check", str(body), *issue_args, *kinds)
    if code:
        return code
    return uv_script("scripts/api_surface.py", "check", "--base", f"origin/{env.get('BASE_REF', '')}",
                     "--report", str(body))


def reused(env: Mapping[str, str]) -> int:
    why, source = env.get("WHY", ""), env.get("SOURCE", "")
    if env.get("RESULT") == "success":
        print(f"::notice title=se reused check::the suite, the Go checks, kern-platforms and showcase did not run "
              f"again: {why} ({source})")
        return 0
    print(f"::error title=se reused check::{why} ({source}): push the fix, or re-run all jobs of this run, which "
          "runs everything")
    return 1


def platforms(env: Mapping[str, str]) -> int:
    suite, answer = env.get("SUITE", ""), env.get("PLATFORMS", "")
    if suite == "trusted" and answer == "skipped":
        print("kern-platforms did not run: the integrator's record of this tree is trusted")
    elif suite == "bypassed" and answer == "skipped":
        print("kern-platforms did not run: battery bypassed (se.toml [tests] temp_bypass, or the "
              "owner's godmode lease on this tree)")
    elif suite == "reused" and answer == "skipped":
        print("kern-platforms did not run: its result is the earlier run's, taken in the step above")
    elif answer != "success":
        print(f"::error::kern-platforms answered {answer}: SE's start, hook, setup and worktree tests on Windows "
              "(the job kern-platforms of this run) must pass")
        return 1
    return 0


def showcase(env: Mapping[str, str]) -> int:
    suite, answer = env.get("SUITE", ""), env.get("SHOWCASE", "")
    if suite != "run" and answer == "skipped":
        print(f"showcase did not run: this run's suite is {suite}")
    elif answer != "success":
        print(f"::error::showcase answered {answer}: the README's one command (the job showcase of this run) must "
              "run green on a fresh runner")
        return 1
    return 0


def claimed_files(env: Mapping[str, str]) -> int:
    """The claimed files changed since the pull request's base follow their templates: the Go
    engine's check-files lines, and its exit code."""
    import go_door

    words = ["templates", "check-files", "--changed", f"origin/{env.get('BASE_REF', '')}", "--root", str(ROOT),
             "--se", str(ROOT)]
    try:
        code, out = go_door.call(words, None, root=ROOT, answered=(0, 1))
    except go_door.GoDoorError as error:
        print(f"::error::claimed-files: {error}")
        return 1
    print(out, end="")
    return code


STEPS = {"gate": gate, "field-report": field_report, "claimed-files": claimed_files, "reused": reused,
         "platforms": platforms, "showcase": showcase}


def main(argv: list[str] | None = None, environ: Mapping[str, str] | None = None) -> int:
    parser = se_script.parser(prog="ci_steps.py", description=__doc__.splitlines()[0],
                              formatter_class=argparse.RawDescriptionHelpFormatter,
                              epilog="\n\n".join(__doc__.split("\n\n")[1:3]))
    parser.add_argument("step", choices=sorted(STEPS), help="the step of the check job to run")
    args = parser.parse_args(argv)
    return STEPS[args.step](os.environ if environ is None else environ)


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
