#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Retro commands: the mechanical half of a retro, the facts the judging agent starts from.

`retro.py collect <retro issue>` reads the window from GitHub: every work issue closed since the
last closed retro issue (titled `docs/retro-...` or labelled `retro`, other than this one) closed,
and the whole history, from the project's first issue, where none has (docs/fleet.md "Retro due":
a retro covers everything up to its start). `--since <date>` starts it at a date, `--retro <issue>` where that closed retro
issue closed (whose findings it then scores); the rule checks judge that window alone. Its
GitHub reads scale with the window, not the history: the retros by their label, then only the
closed issues GitHub's `since` filter names as updated since the window's start, the pull requests
newest update first back to it, and one by one the older items a check names (`read_window`); the
answer files are read whole. Each issue
comes with the field report of the pull request that landed
it, found through the landing pull request's `<!-- se:field-report-in <n> -->` marker. It writes a
draft that is a document of the retro template (TEMPLATE_NAME, `templates/retro.md`), its five steps
(collect, the table of what happened, the standing questions with their matrix, classes and homes,
the person's decisions; `draft`), each step's heading and instruction the
template's. Step 1, collect, holds

- the sizes: closed, landed, duplicates, escalated;
- per landed issue the deliveries `integrate` refused before it landed (its `Integration
  stopped:` comments), its escalations and the complete suite's time its `Integrated in` comment
  names;
- the field reports' answers to the standing questions (their Retro section, the block
  work_tickets.py `standing_questions` nests; `retro_entries`) by question, and their "Not
  delivered" items, the planning misses;
- the rule checks (RULE_CHECKS), each broken one with what broke it, and each item a read of
  its stopped early as unknown, never broken (`Unread`); the `check` rule judges a landing by its
  last `check` run completed before it merged (`gating_run`), not by a later one, from every page
  of the completed runs of `check` alone (`GhDoor.checks`); a pull request names each issue of its
  first reference and of each line that opens with Fixes, Refs or Closes (`closing`), a landing
  also those its work pull request names, and the work-issue rule skips release landings
  (`is_release`) and authorized fixes that name no work issue;
- the metrics of the window: the line each landing pull request's description ends in and the
  local metrics file's lines that started in the window, each run once (docs/running.md "Metrics");
- the previous retro's sizes, where its block is found;
- the breaking-release check over the project's component tree (se_modules.py `breaking`), which
  every collect runs once its answers are all there;

- the previous retro's findings, each scored: the work issues of the window that name it
  (`retro #<n> finding <k>`), its recorded outcome, whether one closed, and whether the rule check
  it names broke again
  (recurred); where the overhaul countdown is on (overhaul.py countdown_on), one that an open issue
  takes is too early to score (TOO_EARLY), neither;
- the previous retro's classes measured again (`class_patterns`): rate before, its findings per
  work issue it closed, against rate now, the issues of the window its pattern matches, per issue;

step 2 the timeline in chapters of up to CHAPTER_HOURS, by when each issue came back (`chapters`),
and per step (each issue) what went well, what it cost and whether a machine could do it, from its
record and field report; step 3 the matrix of the standing questions against the chapters
(`matrix_cells`, the block's `matrix`): each cell takes the answers of its chapter's field reports,
from their `### <question>` sections or the older bullets (OLDER_BULLETS), a None among them, and
is `field-report` where they answer it whole, `needs-reading` where an issue's report leaves it
open (naming the issue and pull request to read, its answer the judge's) and `no-source` where
nothing is there to read; then the questions for the judge to answer; step 4
the home order (HOMES) and the previous retro's classes against the tree (`tree_state`: FIXED, PAST
or OPEN). It ends in a JSON block under BLOCK_MARKER (JSON is YAML too), which `read_block` parses back for
`retro.py file` and later collects. The judge fills the block's `findings`, `classes` and
`went_well` and each `needs-reading` cell's `answer`, and each finding names the cells it rests
on (`cells`); `retro.py file` refuses a blank cell (`cell_problems`); a class has CLASS_FIELDS, one
cause and one fix, its home and the kind of home, the first of HOMES that holds.

The draft names no path or address of a machine: the metrics file as `~/.se/metrics.jsonl` (or
`$SE_METRICS`), every home folder a field report quotes as `~`, and each other term of the public
check's lists as `<label>` (`masked`).

Collect reads the window's transcripts, from the host's session store of the checkout
(`session_store`, Claude Code's `~/.claude/projects/<checkout>`) or the files `--transcripts`
names, and lists the script runs they hold, by script and subcommand (`window_transcripts`).

Off by default, three additions leave that draft as it is without them:

- `--signals FILE...` runs the pure functions of the transcript reader (transcript_signals.py, its
  more signals among them) over the session records given and adds a block of counts with a line
  per source; where no file was read it says so, never zero findings (`session_signals`).
- `--refusals` lists each refused delivery (the `Integration stopped:` comments collect already
  reads) and each declined review (the verdict block review.py writes on the pull request that a
  work issue's escalation comment names) with its link, its author's association, inside or
  outside by outside_text.py's `inside` over INSIDE, and its first FIRST_LINES lines in
  outside_text.py's envelope, as data (`refusal_records`).
- `--sessions FILE`, the session tools' answers (each session `list_sessions` lists with its
  `list_events` result events as `"events"`), adds each cloud session's cost, its tokens and its
  cost in dollars from its result events, found by its title (`SE/<repo>/<role>/<topic>`, the work
  model's Visible sessions) and summed per issue, role and repository (`cloud_costs`).
- A class of the judgment may carry the optional keys CLASS_KEYS (`status`, `pattern`, a regular
  expression, and `limits`); the next collect counts each earlier class's pattern over what it
  already reads of each work issue of the window (title, body, comments, field report) and lists
  the classes that carry one (`class_patterns`). A block without them is scored and filed as
  before.

`retro.py file <retro issue> --draft FILE` refuses an incomplete judgment (`judgment_problems`,
called through the adapter template `templates/retro-judgment.md`, JUDGMENT_TEMPLATE), writing
nothing, or a draft whose steps break its recorded retro template (a step or a standing question
left open; `steps_problems`); it files no issue
(wrk-007). It posts the report proper, a document of the retro template (`report`): the draft's
five steps, each class with its home and its state against the tree and each finding with its
proposed fix and kind (`work`, which SE bundles into work issues, or `decision`, for the owner's
decision list). The report and deck are prepared without waiting for the person's answers. The
legacy file path keeps the issue open until every finding has an outcome. The facts and block are
posted on the issue unless a committed retro doc already holds them. `retro.py bless <retro issue>`
opens the filing gate at approval, posts that self-contained report, closes the issue, and reads
the result back within one shared minute. Finding outcomes stay independent. A retry resumes
the same approved draft without duplicate comments. A report over GitHub's COMMENT_LIMIT is posted
in numbered parts, never cut, each ending
in its label, the message `templates/retro-part.md` (PART_TEMPLATE).

`retro.py due` prints the retro's and the overhaul's countdowns, one line each, the snippet
`templates/retro-due.md` (DUE_TEMPLATE, `countdown_lines`), or with `--json` their data.

`retro.py due` prints the retro and overhaul countdowns (`countdowns`,
docs/fleet.md "Retro due"), which the filing check runs before every filing. It reads the closed
issues and pull requests newest update first and only as far back as they can count: the runs by
their label, then back to the start of the newest counted retro (and of the newest overhaul, where
its countdown is on and one exists), the pull requests on until each work issue closed since then
has its landing; with no retro yet, everything (`recent_reads`). The answer files are read whole,
with the same countdowns.

GitHub is read through work_tickets.py's door (gh). Where gh is not signed in (Claude's cloud) the
command prints its GitHub steps as a plan for the session's GitHub tools and reads their answers
from the files the session saved into `--answers <dir>`, as the work model's "Without gh" says for
`integrate`: each run prints the steps whose answers are still missing (the closed issues and pull
requests; the close time of each retro issue and of each work issue updated in the window, which
the host's `list_issues` does not name; the comments and check runs) and, once every answer is
there, writes the draft. The host's tools name no merge commit, so a commit counts as a pull
request's squash merge by its subject (the pull request's title) and its committer time (the merge
time). The commits on the
integration branch come from git.

Standard library only.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import re
import subprocess
import sys
import time
from dataclasses import asdict, dataclass, field
from datetime import datetime, timezone
from pathlib import Path
from urllib.parse import quote, unquote
import se_script
import template_door


sibling = se_script.loader(__file__)


work_tickets = sibling("work_tickets")
review = sibling("review")
se_usage = sibling("se_usage")
QueueError = work_tickets.QueueError
Step, Plan = work_tickets.Step, work_tickets.Plan
metrics = work_tickets.metrics
feedback = work_tickets.feedback

BLOCK_MARKER = "<!-- se:retro-yaml -->"
REPORT_MARKER = "<!-- se:retro-report -->"
# The report's link to the committed retro doc that holds its facts and block, at a commit: the
# message DOC_TEMPLATE (templates/retro-doc.md), written through its generated schema (`doc_marker`).
# DOC_PATTERN reads it back, stricter than the message: a full commit.
DOC_TEMPLATE = "retro-doc"
DOC_MARKER = sibling("interfaces").generated(DOC_TEMPLATE)["message"]
DOC_PATTERN = re.compile(r"<!-- se:retro-doc ([0-9a-f]{40}) (\S+) -->")
# Where no commit of the integration branch holds the draft, `file` posts its judged block on the
# retro issue itself, as numbered comments each holding one fenced piece of the block's JSON under
# BLOCK_PART; `posted_block` joins them back. Filing a retro needs no landing.
BLOCK_PART = "<!-- se:retro-block {index}/{total} -->"
BLOCK_PART_PATTERN = re.compile(r"<!-- se:retro-block (\d+)/(\d+) -->\n(`{3,})json\n(.*?)\n\3[ \t]*$",
                                re.MULTILINE | re.DOTALL)
# Each draft's one known path on the machine, so any session finds it: DRAFTS under the home,
# then the tracker's path, then `retro-<n>.md` (`draft_path`).
DRAFTS = Path(".se") / "retros"
# GitHub's limit on an issue comment's body, in characters; a part's label needs at most
# PART_ROOM of them.
COMMENT_LIMIT = 65536
PART_ROOM = 100
# The label each part ends in (templates/retro-part.md).
PART_TEMPLATE = "retro-part"
JUDGE_BEGIN, JUDGE_END = "<!-- se:retro-judge -->", "<!-- se:retro-judge:end -->"
# A work issue names each retro finding it takes as `retro #<n> finding <k>`, the message
# FINDING_TEMPLATE (templates/finding-ref.md) the reports write (`finding_reference`); finding one
# stays a search in free text.
def finding_pattern(kind: str) -> re.Pattern:
    """How a work issue names a finding of a run of `kind`: `<kind> #<n> finding <k>`."""
    return re.compile(rf"\b{kind} #(\d+) finding (\d+)\b", re.IGNORECASE)


FINDING_REFERENCE = finding_pattern("retro")
FINDING_REF_ARGUMENT = re.compile(r"([1-9]\d*):([1-9]\d*)\Z")
RETRO_STATE = re.compile(r"<!-- se:retro-state (report|done|blessed) findings=(\d+) -->")
BLESSED_DRAFT = re.compile(r"<!-- se:retro-blessed sha256=([a-f0-9]{64}) -->")
BLESS_SECONDS = 60
RETRO_OUTCOME = re.compile(
    r"<!-- se:retro-outcome finding=(\d+) kind=(issue|declined|merged) "
    r"value=([A-Za-z0-9._~%-]+) -->")
FINDING_TEMPLATE = "finding-ref"
FINDING_FIELDS = ("title", "body", "class", "home", "controversial", "why", "check", "source", "others",
                  "cells")
#: The one `source` a finding may name: the top-level SE session's input, marked in the deck.
SE_SOURCE = "se"
# The draft's parts the deck leaves out, as they repeat what it shows once (SE#1826, requirements 8 and
# 9): step 1's per-issue table and its field reports' answers, which the matrix holds, and step 2's
# per-step table, as the chapters table is the deck's one table of what happened.
LANDED_SECTION = "Landed issues"
ANSWERS_SECTION = "The field reports' answers to the standing questions"
STEP_TABLE = "| step | chapter | what went well | what it cost | can a machine do it |"
# A class: one cause and one fix, the fix's home (the file it changes) and the kind of home it is,
# one of HOMES.
CLASS_FIELDS = ("name", "cause", "fix", "home", "home_kind")
# The optional keys of a class: its status, the pattern (a regular expression) the next collect
# counts over the window, the limits of its fix, and its mark, a text the fix leaves in its home,
# which the tree check looks for (`tree_state`).
CLASS_KEYS = ("status", "pattern", "limits", "mark")
# The homes of a fix, strongest first: a class's home is the first of them that holds (step 4).
HOMES = ("check", "refusal", "gate", "prefill", "checklist line", "command", "setting", "sentence")
# A class checked against the tree (`tree_state`): its fix is in its home (FIXED), it no longer
# comes back though its fix is not there (PAST), or neither (OPEN), which the person decides.
FIXED, PAST, OPEN = "fixed", "past", "open"
# The timeline's chapters: a chapter takes every event up to this many hours after its first.
CHAPTER_HOURS = 6
# The retro document template: the five steps, the standing questions nested in step 3.
TEMPLATE_NAME = "retro"
# The adapter template the judged block is checked through (templates/retro-judgment.md), whose
# checker is judgment_problems.
JUDGMENT_TEMPLATE = "retro-judgment"
# The field report's answers that say whether a machine could do a step (step 2).
MECHANIZE = ("machine_scripts", "shell_command")
# The author associations `--refusals` counts as inside the fleet (outside_text.inside).
INSIDE = ("OWNER", "MEMBER", "COLLABORATOR")
# How many of a refusal's first lines `--refusals` shows.
FIRST_LINES = 3
JUDGMENT = ("findings", "classes", "went_well")
TITLE_WORDS = 5
# A finding whose home is the rule book changes a rule: controversial.
RULE_BOOK = "src/skills/work-model/references/rules.md"
WORK, DECISION = "work", "decision"
BLOCK_VERSION = 1
RETRO_LABEL = sibling("issue_kinds").RETRO.labels[0]
RETRO_TITLE = "docs/retro-"
WORK_LABEL = work_tickets.WORK_LABELS[0]
ESCALATED_LABEL = "escalated"
REFUSED = "Integration stopped:"
# The escalation comment review.py writes on the work issue of a declined pull request.
DECLINED = re.compile(r"^Declined by the review of pull request #(\d+) \((\S+?)\)")
REFUSED_DELIVERY, DECLINED_REVIEW = "refused delivery", "declined review"
INTEGRATED = "Integrated in "
SUITE_TIME = re.compile(r"Suite: .*?(\d+(?:\.\d+)?) s \(target")
REPORT_IN = re.compile(r"<!-- se:field-report-in (\d+) -->")
REFERENCE = re.compile(
    r"\b(?:fixes|refs|closes)\s+(?:#(\d+)|https://[^/\s]+/([^/\s]+/[^/\s]+)/issues/(\d+))\b",
    re.IGNORECASE)
# A line of a description that opens with a closing reference: a pull request that takes several
# issues closes each on one such line (`Closes #2003`).
CLOSING_LINE = re.compile(
    r"^[ \t]*(?:fixes|refs|closes)\s+(?:#(\d+)|https://[^/\s]+/([^/\s]+/[^/\s]+)/issues/(\d+))\b",
    re.IGNORECASE | re.MULTILINE)
# The rule checks, by name: what each holds.
RULE_CHECKS = {
    "work-issue": "every landing pull request names a work issue that was open when it merged",
    "check": f"the check `{work_tickets.CHECK_NAME}` passed on every landing pull request's head "
             "in its last run before the merge",
    "outside-pr": "no commit reached the integration branch outside a pull request",
    "field-report": "every closed work issue has a field report",
}
# The state of an earlier run's finding whose issue is still open: it had no time to land, so the
# run lists it and scores it neither way (no failure, no recurrence).
TOO_EARLY = "too early to score"
EMPTY = {"", "none", "none.", "-", "n/a"}


def when(value: object) -> datetime | None:
    """`value`, an ISO time as GitHub writes it, as an aware datetime; None for none."""
    if not value:
        return None
    parsed = datetime.fromisoformat(str(value).replace("Z", "+00:00"))
    return parsed if parsed.tzinfo else parsed.replace(tzinfo=timezone.utc)


def github_time(value: str) -> str:
    """`value`, an ISO time or date, as GitHub's `since` filter takes it: UTC, to the second."""
    return when(value).astimezone(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def first(item: dict, *keys: str) -> object:
    """The first of `keys` `item` has a value for: REST answers are snake_case, the host's tools
    sometimes camelCase."""
    for key in keys:
        if item.get(key) not in (None, ""):
            return item[key]
    return None


def listed(answer: object, *keys: str) -> list[dict]:
    """The list in `answer`: the answer itself, its pages, or its `keys` (an API page wraps its
    list)."""
    if isinstance(answer, dict):
        answer = next((answer[key] for key in keys if isinstance(answer.get(key), list)), [])
    found: list[dict] = []
    for item in answer if isinstance(answer, list) else []:
        if isinstance(item, list):
            found += listed(item, *keys)
        elif isinstance(item, dict) and any(isinstance(item.get(key), list) for key in keys):
            found += listed(item, *keys)
        elif isinstance(item, dict):
            found.append(item)
    return found


def label_names(item: dict) -> list[str]:
    labels = item.get("labels") or []
    if isinstance(labels, dict):
        labels = labels.get("nodes") or []
    return [str(label.get("name") if isinstance(label, dict) else label) for label in labels]


@dataclass
class Issue:
    number: int
    title: str
    labels: list[str]
    closed_at: str
    state_reason: str
    body: str = ""
    updated_at: str = ""
    created_at: str = ""


@dataclass(frozen=True)
class RunKind:
    """A kind of run that holds filing while it is open (docs/fleet.md "Retro due"): its name, as
    the countdowns and a work issue's finding reference (`<name> #<n> finding <k>`) name it, and
    which issues are its runs. Every kind files its own findings the same way, once its report is
    in: `work_tickets.py file --finding <run>:<k>` files one, `retro.py outcome` records one
    declined or merged, and the last outcome closes the run, so no run can deadlock the filing it
    holds."""

    name: str
    reference: re.Pattern

    def of(self, issue: Issue) -> bool:
        return is_retro(issue) if self.name == "retro" else sibling("overhaul").is_overhaul(issue)


# Every run kind that holds filing, read by the filing check and the outcome records; one entry
# per kind, nothing about filing decided by a kind's name elsewhere.
RUN_KINDS = {name: RunKind(name, finding_pattern(name)) for name in ("retro", "overhaul")}


def run_kind_of(issue: Issue) -> RunKind | None:
    """The run kind `issue` is a run of (RUN_KINDS); None for any other issue."""
    return next((kind for kind in RUN_KINDS.values() if kind.of(issue)), None)


@dataclass(frozen=True, init=False)
class FindingRef:
    """Finding `finding` of run `run`, a retro or an overhaul (RUN_KINDS), as `<run>:<finding>`."""

    run: int
    finding: int

    def __init__(self, value: str) -> None:
        match = FINDING_REF_ARGUMENT.fullmatch(value)
        if match is None:
            raise ValueError(f"{value!r} must be <run>:<finding>, both positive issue numbers")
        object.__setattr__(self, "run", int(match[1]))
        object.__setattr__(self, "finding", int(match[2]))

    def __str__(self) -> str:
        return f"{self.run}:{self.finding}"


@dataclass(frozen=True)
class RetroState:
    phase: str
    findings: int | None
    outcomes: dict[int, tuple[str, str]]
    marker_phase: str | None


@dataclass
class Pull:
    number: int
    title: str
    body: str
    head: str
    head_sha: str
    base: str
    merged_at: str
    merge_sha: str


def issue_of(item: dict) -> Issue:
    return Issue(
        number=int(item.get("number") or 0), title=str(item.get("title") or ""),
        labels=label_names(item), closed_at=str(first(item, "closed_at", "closedAt") or ""),
        state_reason=str(first(item, "state_reason", "stateReason") or "").lower(),
        body=str(item.get("body") or ""),
        updated_at=str(first(item, "updated_at", "updatedAt") or ""),
        created_at=str(first(item, "created_at", "createdAt") or ""))


def filing_state(comments: list[dict]) -> RetroState:
    """The report/finding state recorded on a retro issue, from its machine-marked comments."""
    states = [match for item in comments
              if (match := RETRO_STATE.search(str(item.get("body") or "")))]
    outcomes: dict[int, tuple[str, str]] = {}
    for item in comments:
        body = str(item.get("body") or "")
        for match in RETRO_OUTCOME.finditer(body):
            finding, kind, value = int(match[1]), match[2], unquote(match[3])
            previous = outcomes.get(finding)
            if previous is not None and previous != (kind, value):
                raise QueueError(f"Retro finding {finding} has conflicting recorded outcomes")
            outcomes[finding] = (kind, value)
    if not states:
        if outcomes:
            raise QueueError("Retro finding outcomes exist without a recorded report state")
        return RetroState("running", None, {}, None)
    phase, total = states[-1][1], int(states[-1][2])
    if total < 0:
        raise QueueError("The retro report state has a negative finding count")
    invalid = sorted(finding for finding in outcomes if finding < 1 or finding > total)
    if invalid:
        raise QueueError(f"Retro finding outcome(s) {', '.join(map(str, invalid))} are outside "
                         f"the report's 1..{total} findings")
    if phase == "done" and len(outcomes) != total:
        raise QueueError(f"The retro is marked done with {len(outcomes)} of {total} finding "
                         "outcomes")
    return RetroState("blessed" if phase == "blessed" else
                      "done" if phase == "done" or len(outcomes) == total else "report",
                      total, outcomes, phase)


def report_state_comment(phase: str, findings: int) -> str:
    """The machine-readable state comment on a retro issue."""
    return f"<!-- se:retro-state {phase} findings={findings} -->"


def outcome_comment(finding: int, kind: str, value: str) -> str:
    """The machine-readable record and readable text for one finding's outcome."""
    encoded = quote(value, safe="")
    if kind == "issue":
        detail = f"Finding {finding}: filed as #{value}."
    elif kind == "declined":
        detail = f"Finding {finding}: declined — {value}."
    else:
        detail = f"Finding {finding}: merged into finding {value}."
    return (f"<!-- se:retro-outcome finding={finding} kind={kind} value={encoded} -->\n"
            f"{detail}")


def pull_of(item: dict) -> Pull:
    head = item.get("head") if isinstance(item.get("head"), dict) else {}
    base = item.get("base") if isinstance(item.get("base"), dict) else {}
    return Pull(
        number=int(item.get("number") or 0), title=str(item.get("title") or ""),
        body=str(item.get("body") or "").replace("\r\n", "\n"),  # one written on Windows
        head=str(head.get("ref") or item.get("headRefName") or ""),
        head_sha=str(head.get("sha") or item.get("headRefOid") or ""),
        base=str(base.get("ref") or item.get("baseRefName") or ""),
        merged_at=str(first(item, "merged_at", "mergedAt") or ""),
        merge_sha=str(first(item, "merge_commit_sha", "mergeCommitSha") or ""))


@dataclass
class Unread:
    """A read that stopped early: what the rule it feeds reports as unknown, never as broken."""

    reason: str


def whole_runs(pages: list[object]) -> "list[dict] | Unread":
    """The check runs of `pages`, the answers of one check-runs read; `Unread` where they hold
    fewer runs than an answer's `total_count` says the read has."""
    runs = listed(pages, "check_runs")
    totals = [int(answer["total_count"]) for answer in pages
              if isinstance(answer, dict) and isinstance(answer.get("total_count"), int)]
    if totals and len(runs) < max(totals):
        return Unread(f"{len(runs)} of {max(totals)} check runs read")
    return runs


class GhDoor:
    """The collect's GitHub reads through work_tickets.py's door: issues in `tracker`, pull
    requests and their check runs in `remote`; for the countdowns also the closed issues and
    pull requests newest update first, up to where they stop it, and the runs by their label
    (`recent_reads`)."""

    PAGE = 100
    workers = feedback.READ_WORKERS  # its one-by-one reads run at once (`reads`)

    def __init__(self, root: Path, tracker: str, remote: str) -> None:
        self.issues_door = work_tickets.GitHub(root, tracker)
        self.pulls_door = work_tickets.GitHub(root, remote)
        self.remote = remote
        self.missing: list[Step] = []

    def pages(self, door, path: str) -> list[dict]:
        found: list[dict] = []
        page = 1
        while True:
            answer = door.api(f"{path}&per_page={self.PAGE}&page={page}")
            items = answer if isinstance(answer, list) else []
            found += [item for item in items if isinstance(item, dict)]
            if len(items) < self.PAGE:
                return found
            page += 1

    def pages_until(self, door, path: str, stop) -> list[dict]:
        """`pages` of `path` sorted newest update first, up to the first item `stop` refuses."""
        found: list[dict] = []
        page = 1
        while True:
            answer = door.api(f"{path}&sort=updated&direction=desc&per_page={self.PAGE}&page={page}")
            items = [item for item in (answer if isinstance(answer, list) else [])
                     if isinstance(item, dict)]
            for item in items:
                if stop(item):
                    return found
                found.append(item)
            if len(items) < self.PAGE:
                return found
            page += 1

    def closed_issues_until(self, stop) -> list[dict]:
        return [item for item in self.pages_until(self.issues_door, "issues?state=closed", stop)
                if "pull_request" not in item]

    def closed_issues_labelled(self, label: str) -> list[dict]:
        return self.pages(self.issues_door, f"issues?state=closed&labels={label}")

    def pulls_until(self, stop) -> list[dict]:
        return self.pages_until(self.pulls_door, "pulls?state=closed", stop)

    def closed_issues_since(self, since: str | None) -> list[dict]:
        """The closed issues GitHub names as updated since `since` (its `since` filter); every
        closed issue where `since` is None."""
        if since is None:
            return self.closed_issues()
        return [item for item in self.pages(self.issues_door,
                                            f"issues?state=closed&since={github_time(since)}")
                if "pull_request" not in item]

    def pull(self, number: int) -> dict:
        answer = self.pulls_door.api(f"pulls/{number}")
        return answer if isinstance(answer, dict) else {}

    def closed_issues(self) -> list[dict]:
        return [item for item in self.pages(self.issues_door, "issues?state=closed")
                if "pull_request" not in item]

    def open_issues(self) -> list[dict]:
        return [item for item in self.pages(self.issues_door, "issues?state=open")
                if "pull_request" not in item]

    def pulls(self) -> list[dict]:
        return self.pages(self.pulls_door, "pulls?state=closed")

    def issue(self, number: int) -> dict:
        answer = self.issues_door.api(f"issues/{number}")
        return answer if isinstance(answer, dict) else {}

    def comments(self, number: int) -> list[dict]:
        return listed(self.issues_door.api(f"issues/{number}/comments?per_page=100"), "comments")

    def checks(self, pull: Pull) -> "list[dict] | Unread":
        """The completed runs of the check `check` on `pull`'s head, every page and every run of
        each (`filter=all`; GitHub's default keeps the latest only); `Unread` where a page fails
        or the pages hold fewer runs than GitHub counts."""
        path = (f"commits/{pull.head_sha}/check-runs?check_name={work_tickets.CHECK_NAME}"
                f"&status=completed&filter=all")
        pages: list[object] = []
        page = 1
        while True:
            try:
                answer = self.pulls_door.api(f"{path}&per_page={self.PAGE}&page={page}")
            except QueueError as error:
                return Unread(f"page {page} failed: "
                              f"{(str(error).strip().splitlines() or ['no answer'])[0]}")
            pages.append(answer)
            if len(listed(answer, "check_runs")) < self.PAGE:
                return whole_runs(pages)
            page += 1

    def pull_comments(self, number: int) -> list[dict]:
        return listed(self.pulls_door.api(f"issues/{number}/comments?per_page=100"), "comments")


class FileDoor:
    """The same reads from the answers the session saved with its GitHub tools into `directory`:
    `issues.json`, `pulls.json`, `issue-<issue>.json` (where the list names no close time, as
    the host's `list_issues` does not), `comments-<issue>.json`, `checks-<pull>.json` and, for
    `--refusals`, `pull-comments-<pull>.json` of each declined pull request. A missing
    answer reads as empty and is kept as the plan step that saves it (`missing`). It has no
    cut-off read: the saved lists are whole, so the countdowns read them whole."""

    def __init__(self, directory: Path, tracker: str, remote: str) -> None:
        self.directory, self.tracker, self.remote = directory, tracker, remote
        self.missing: list[Step] = []

    def read(self, name: str, step: Step) -> object:
        path = self.directory / name
        if not path.is_file():
            self.missing.append(step)
            return []
        try:
            return json.loads(work_tickets.read_file(path, f"the answer {name}"))
        except json.JSONDecodeError as error:
            raise QueueError(f"The answer {path} is not JSON: {error}") from error

    def closed_issues(self) -> list[dict]:
        return listed(self.read("issues.json", Step("issues.json", "list_issues", {
            **work_tickets.owner_repo(self.tracker), "state": "CLOSED", "perPage": 100},
            note=f"Every page (after the previous page's cursor); save the issues of all pages "
                 f"as one JSON list to {self.directory / 'issues.json'}")), "issues", "nodes")

    def open_issues(self) -> list[dict]:
        name = "open-issues.json"
        return listed(self.read(name, Step(name, "list_issues", {
            **work_tickets.owner_repo(self.tracker), "state": "OPEN", "perPage": 100},
            note=f"Every page; save the issues of all pages as one JSON list to "
                 f"{self.directory / name}")), "issues", "nodes")

    def pulls(self) -> list[dict]:
        return listed(self.read("pulls.json", Step("pulls.json", "list_pull_requests", {
            **work_tickets.owner_repo(self.remote), "state": "closed", "perPage": 100},
            note=f"Every page; save the pull requests of all pages as one JSON list to "
                 f"{self.directory / 'pulls.json'}")), "pull_requests", "pulls")

    def issue(self, number: int) -> dict:
        name = f"issue-{number}.json"
        answer = self.read(name, Step(name, "issue_read", {
            **work_tickets.owner_repo(self.tracker), "method": "get", "issue_number": number},
            note=f"Save the answer as JSON to {self.directory / name}"))
        return answer if isinstance(answer, dict) else {}

    def comments(self, number: int) -> list[dict]:
        name = f"comments-{number}.json"
        return listed(self.read(name, Step(name, "issue_read", {
            **work_tickets.owner_repo(self.tracker), "method": "get_comments",
            "issue_number": number, "perPage": 100},
            note=f"Save the answer as JSON to {self.directory / name}")), "comments")

    def checks(self, pull: Pull) -> "list[dict] | Unread":
        name = f"checks-{pull.number}.json"
        return whole_runs([self.read(name, Step(name, "pull_request_read", {
            **work_tickets.owner_repo(self.remote), "method": "get_check_runs",
            "pullNumber": pull.number},
            note=f"Every page; save the answers of all pages as one JSON list to "
                 f"{self.directory / name}"))])

    def pull_comments(self, number: int) -> list[dict]:
        name = f"pull-comments-{number}.json"
        return listed(self.read(name, Step(name, "pull_request_read", {
            **work_tickets.owner_repo(self.remote), "method": "get_comments",
            "pullNumber": number},
            note=f"Save the answer as JSON to {self.directory / name}")), "comments")


class ToolDoor:
    """The countdowns' reads through kern's relay door (work_tickets.RelayDoor), where a command
    runs as one call: each list page by page, as the host's GitHub tools answer it; the closed
    issues and pull requests newest update first, up to where the countdowns stop it, and the
    runs by their label (`recent_reads`)."""

    def __init__(self, door) -> None:
        self.door = door
        self.missing: list[Step] = []

    def closed_issues(self) -> list[dict]:
        return self.door.issues("CLOSED")

    def open_issues(self) -> list[dict]:
        return self.door.issues("OPEN")

    def closed_until(self, arguments: dict[str, object], stop=None) -> list[dict]:
        """The closed issues list_issues answers for `arguments`, page by page (with `after`),
        up to the first item `stop` refuses."""
        found: list[dict] = []
        after = ""
        while True:
            data = self.door.ask("list_issues", {"state": "CLOSED", "perPage": 100, **arguments,
                                                 **({"after": after} if after else {})})
            for item in work_tickets.tool_items(data, "issues"):
                item = {"state": "closed", **item}
                if stop is not None and stop(item):
                    return found
                found.append(item)
            page = data.get("pageInfo") if isinstance(data, dict) else None
            after = str((page or {}).get("endCursor") or "") if (page or {}).get("hasNextPage") else ""
            if not after:
                return found

    def closed_issues_until(self, stop) -> list[dict]:
        return self.closed_until({"orderBy": "UPDATED_AT", "direction": "DESC"}, stop)

    def closed_issues_labelled(self, label: str) -> list[dict]:
        return self.closed_until({"labels": [label]})

    def pulls_until(self, stop=None) -> list[dict]:
        """The closed pull requests, newest update first, page by page, up to the first item
        `stop` refuses."""
        found: list[dict] = []
        page = 1
        while True:
            items = work_tickets.tool_items(self.door.ask("list_pull_requests", {
                "state": "closed", "sort": "updated", "direction": "desc", "perPage": 100,
                "page": page}), "pull_requests")
            for item in items:
                if stop is not None and stop(item):
                    return found
                found.append(item)
            if len(items) < 100:
                return found
            page += 1

    def pulls(self) -> list[dict]:
        return self.pulls_until()

    def issue(self, number: int) -> dict:
        answer = self.door.ask("issue_read", {"method": "get", "issue_number": number})
        return answer if isinstance(answer, dict) else {}

    def comments(self, number: int) -> list[dict]:
        answer = self.door.ask("issue_read", {"method": "get_comments", "issue_number": number,
                                             "perPage": 100})
        return listed(answer, "comments")


def checked(door, number: int, command: str) -> None:
    """Refuse, before `command` writes anything, where retro issue `number` read through `door` is
    another kind of issue (issue_kinds.check); an answer the door does not hold yet is checked on the
    run that holds it."""
    issue = door.issue(number) if number else {}
    if issue:
        sibling("issue_kinds").check(issue, sibling("issue_kinds").RETRO, command, QueueError)


def is_retro(issue: Issue) -> bool:
    return issue.title.startswith(RETRO_TITLE) or RETRO_LABEL in issue.labels


def reference(pull: Pull, tracker: str) -> int | None:
    """The issue in `tracker` that `pull`'s description first names with Fixes, Refs or
    Closes."""
    match = REFERENCE.search(pull.body)
    if match is None:
        return None
    if match[1]:
        return int(match[1])
    return int(match[3]) if match[2].lower() == work_tickets.api_repo(tracker).lower() else None


def closing(pull: Pull, tracker: str) -> list[int]:
    """The issues in `tracker` that `pull`'s description names: the first reference
    (`reference`), then each line that opens with Fixes, Refs or Closes, in order, once each."""
    found = [] if (first_named := reference(pull, tracker)) is None else [first_named]
    for match in CLOSING_LINE.finditer(pull.body):
        if match[1]:
            number = int(match[1])
        elif match[2].lower() == work_tickets.api_repo(tracker).lower():
            number = int(match[3])
        else:
            continue
        if number not in found:
            found.append(number)
    return found


def is_release(pull: Pull) -> bool:
    """A release landing (`land/release-v<version>`): it lands no work issue, so the work-issue
    rule skips it, as pr_issues.py does."""
    return pull.head.startswith(work_tickets.RELEASE_LANDING)


def section(report: str, heading: str) -> str:
    """The text under `## <heading>` in `report`, up to the next heading of that level."""
    match = re.search(rf"^## {re.escape(heading)}[ \t]*\n(.*?)(?=^## |\Z)", report,
                      re.MULTILINE | re.DOTALL)
    return work_tickets.HTML_COMMENT_PATTERN.sub("", match[1]).strip() if match else ""


def report_of(body: str) -> str | None:
    if work_tickets.REPORT_BEGIN not in body or work_tickets.REPORT_END not in body:
        return None
    return work_tickets.report_in(body, "the pull request")


def one_line(text: str) -> str:
    return " ".join(text.split())


def questions() -> dict:
    """Where the Go engine reads the standing questions, the block the retro, the overhaul and the
    field report nest (work_tickets.py `standing_questions`)."""
    return work_tickets.standing_questions()


#: The bullets of the older Retro section (`**<bullet>:** <answer>`), which the field reports
#: carried before the standing questions (docs/upgrading.md "Field reports answer the 13 standing
#: questions"), each with the standing questions it answers.
OLDER_BULLETS = {"Went well": ("goes_well",), "Cost time": ("goes_badly", "longest"),
                 "Proposed improvement": ("start_stop", "bad_output_cause")}


def older_entries(text: str) -> dict[str, str]:
    """The older Retro section `text`'s answers (OLDER_BULLETS), by standing question field; an
    empty bullet answers none."""
    found: dict[str, str] = {}
    for bullet, names in OLDER_BULLETS.items():
        match = re.search(rf"\*\*{re.escape(bullet)}:?\*\*:?(.*?)(?=^\s*[-*] \*\*|\Z)", text,
                          re.MULTILINE | re.DOTALL)
        answer = one_line(match[1]) if match else ""
        if answer.lower() not in EMPTY:
            found.update({name: answer for name in names if name not in found})
    return found


def retro_entries(report: str) -> dict[str, str]:
    """The field report's answers to the standing questions (its Retro section), by question
    field, from its `### <question>` sections, else from the older bullets (`older_entries`); a
    question left out or answered None is not in it (`none_entries`)."""
    text = section(report, work_tickets.QUESTIONS_SECTION)
    found = {name: one_line(answer)
             for name, answer in template_door.answers(work_tickets.STANDING_QUESTIONS, text, **questions()).items()}
    return found or older_entries(text)


def none_entries(report: str) -> list[str]:
    """The standing questions the field report's Retro section answers None, by field: an answer
    the retro takes as it is, as `retro_entries` takes the others."""
    text = section(report, work_tickets.QUESTIONS_SECTION)
    read = template_door.parse(work_tickets.STANDING_QUESTIONS, text, **questions())
    return [item["name"] for item in work_tickets.standing_fields()
            if read.get(item["name"]) is not None
            and one_line(work_tickets.HTML_COMMENT_PATTERN.sub("", str(read[item["name"]])))
            .rstrip(".").casefold() == "none"]


def not_delivered(report: str) -> list[str]:
    """The field report's "Not delivered" items, one per bullet (or the whole text without any);
    none where it says None."""
    text = section(report, "Not delivered")
    if one_line(text).lower() in EMPTY:
        return []
    bullets = re.split(r"^\s*[-*] ", text, flags=re.MULTILINE)
    if len(bullets) == 1:
        return [one_line(text)]
    return [one_line(item) for item in bullets[1:] if one_line(item).lower() not in EMPTY]


# Where a window starts (Window.start): where the previous retro started, as the review trigger
# answers it at this retro's start (or where the one --retro names started), the time --since
# gives, or nowhere: the whole history, where no retro has run.
STARTED_RETRO, GIVEN, HISTORY = "started-retro", "given", "history"


@dataclass
class Window:
    retro: int
    since: str | None
    since_retro: int | None
    until: str
    start: str
    countdown: "Countdown | None" = None


@dataclass
class Closed:
    """One work issue of the window and what the record says of it."""

    number: int
    title: str
    state_reason: str
    duplicate: bool
    landed: bool
    refused: int
    escalations: int
    suite_seconds: float | None
    landing_pull: int | None
    report_pull: int | None
    # The field report's answers to the standing questions, by question field (`retro_entries`),
    # and the questions it answers None (`none_entries`).
    retro: dict[str, str] = field(default_factory=dict)
    none: list[str] = field(default_factory=list)
    not_delivered: list[str] = field(default_factory=list)
    # When it came back: its landing's merge, else its close; the timeline orders by it.
    at: str = ""


@dataclass
class RuleCheck:
    """A rule check of the window: how many items it `checked`, those that `broken` it and those
    it could not judge, `unknown`, as a read of theirs stopped early: never a violation."""

    name: str
    rule: str
    checked: int
    broken: list[dict] = field(default_factory=list)
    unknown: list[dict] = field(default_factory=list)

    @property
    def kept(self) -> bool:
        return not self.broken


@dataclass
class Collected:
    window: Window
    sizes: dict[str, int]
    issues: list[Closed]
    checks: list[RuleCheck]
    previous: dict | None
    runs: list[dict] = field(default_factory=list)  # the window's metrics lines, each run once
    run_sources: dict[str, int] = field(default_factory=dict)  # lines read per source
    adhoc: list[dict] = field(default_factory=list)  # the ad hoc components to promote (se_usage)
    scripts: list[dict] = field(default_factory=list)  # the most-run ad hoc scripts (se_usage)
    # Off by default, outside the block: the session signals (--signals) and the refused
    # deliveries and declined reviews (--refusals); None where not asked for.
    signals: dict | None = None
    refusals: list[dict] | None = None
    costs: dict | None = None  # the cloud sessions' costs (--sessions)
    # The breaking-release check of the project's component tree, which run_collect runs at every
    # retro (`breaking_releases`); None where it did not run.
    breaking: dict | None = None
    # The window's transcripts and the script runs they hold (`window_transcripts`).
    transcripts: dict = field(default_factory=dict)

    def extras(self) -> dict:
        """What the flags asked for, by name: `--json` adds it beside the block's data."""
        return {name: value for name, value in (("signals", self.signals),
                                                ("refusals", self.refusals),
                                                ("costs", self.costs),
                                                ("breaking", self.breaking))
                if value is not None}

    def chapters(self) -> list[dict]:
        """The window's timeline (`chapters`)."""
        return chapters(self.issues)

    def matrix(self) -> list[dict]:
        """The window's matrix (`matrix_cells`)."""
        return matrix_cells(self.issues, self.chapters())

    def data(self) -> dict:
        return {"version": BLOCK_VERSION, "window": asdict(self.window), "sizes": self.sizes,
                "issues": [asdict(item) for item in self.issues],
                "chapters": self.chapters(), "matrix": self.matrix(),
                "rule_checks": [{**asdict(check), "kept": check.kept} for check in self.checks],
                "metrics": {**self.run_sources, "runs": len(self.runs)},
                "adhoc": self.adhoc, "scripts": self.scripts, "transcripts": self.transcripts,
                "previous": self.previous, **{name: [] for name in JUDGMENT}}


def chapters(issues: list[Closed]) -> list[dict]:
    """The timeline of `issues` in chapters, oldest first: each takes the issues that came back
    (`Closed.at`) up to CHAPTER_HOURS after its first, with its first and last time; an issue
    without a time comes last, in a chapter of its own."""
    timed = sorted((item for item in issues if when(item.at)), key=lambda item: when(item.at))
    found: list[dict] = []
    for item in timed:
        moment = when(item.at)
        if not found or (moment - when(found[-1]["start"])).total_seconds() > CHAPTER_HOURS * 3600:
            found.append({"chapter": len(found) + 1, "start": item.at, "end": item.at, "issues": []})
        found[-1]["end"] = item.at
        found[-1]["issues"].append(item.number)
    untimed = [item.number for item in issues if not when(item.at)]
    if untimed:
        found.append({"chapter": len(found) + 1, "start": "", "end": "", "issues": untimed})
    return found


# Where a cell of the matrix takes its answer (`matrix_cells`): the field reports of its chapter,
# which answer it; the pull requests, comments and transcripts of the issues whose report does
# not, which the judge reads; or nothing to read, which collect answers NO_EVIDENCE.
FIELD_REPORT, NEEDS_READING, NO_SOURCE = "field-report", "needs-reading", "no-source"
NO_EVIDENCE = "no evidence:"  # an answer that names the source it lacks after it
NONE_ANSWER = "none"


def cell_id(question: str, chapter: int) -> str:
    """How a finding names a cell of the matrix: `<question field>/<chapter>`."""
    return f"{question}/{chapter}"


def matrix_cells(issues: list[Closed], timeline: list[dict]) -> list[dict]:
    """The matrix: each standing question against each chapter of `timeline`, one cell each, by
    question then chapter. A cell holds the answers of the chapter's field reports (`answered`,
    `#<issue>: <answer>`, or `none` where each answered None) and, where an issue's report leaves
    it open, what to read (`read`: the issue and its pull request), its `source` NEEDS_READING and
    its `answer` empty for the judge; a cell its reports answer whole is FIELD_REPORT, its `answer`
    theirs; a cell with neither is NO_SOURCE, its `answer` NO_EVIDENCE naming what is missing. A
    duplicate or an issue closed as not planned did no run and is in no cell."""
    by_number = {item.number: item for item in issues}
    cells: list[dict] = []
    for question in work_tickets.standing_fields():
        for chapter in timeline:
            ran = [by_number[number] for number in chapter["issues"]
                   if not by_number[number].duplicate
                   and by_number[number].state_reason != "not_planned"]
            answered = [f"#{item.number}: {item.retro[question['name']]}" for item in ran
                        if question["name"] in item.retro]
            nones = [item.number for item in ran if question["name"] in item.none]
            unanswered = [item for item in ran if question["name"] not in item.retro
                          and item.number not in nones]
            read = [{"issue": item.number, "pull": item.report_pull or item.landing_pull}
                    for item in unanswered if item.report_pull or item.landing_pull]
            if read:
                source, answer = NEEDS_READING, ""
            elif answered or nones:
                source, answer = FIELD_REPORT, "; ".join(answered) or NONE_ANSWER
            else:
                missing = ", ".join(f"#{item.number}" for item in unanswered)
                source, answer = NO_SOURCE, (
                    f"{NO_EVIDENCE} no pull request carries the field report of or lands "
                    f"{missing}" if missing else f"{NO_EVIDENCE} no work issue of the chapter ran")
            cells.append({"cell": cell_id(question["name"], chapter["chapter"]),
                          "question": question["name"], "chapter": chapter["chapter"],
                          "source": source, "answered": answered, "none": nones, "read": read,
                          "answer": answer})
    return cells


def cell_problems(block: dict) -> list[str]:
    """What keeps the matrix of `block` from being filled: a cell without an answer (an answer,
    `none` or `no evidence: <source>`), each named by its cell and what to read."""
    problems: list[str] = []
    for item in block.get("matrix") or []:
        if not isinstance(item, dict):
            problems.append("a cell of `matrix` is not an object")
            continue
        answer = review.words(item.get("answer"))
        name = item.get("cell") or cell_id(str(item.get("question")), item.get("chapter"))
        if not answer:
            sources = ", ".join(f"#{entry['issue']} (pull request #{entry['pull']})"
                                for entry in item.get("read") or [] if isinstance(entry, dict))
            problems.append(f"cell {name} has no answer: read {sources or 'its sources'}, their "
                            f"comments and transcripts and write its answer, `{NONE_ANSWER}` or "
                            f"`{NO_EVIDENCE} <source>`")
        elif answer.casefold().startswith(NO_EVIDENCE) and not answer[len(NO_EVIDENCE):].strip():
            problems.append(f"cell {name}: `{NO_EVIDENCE}` names the source it lacks")
    return problems


def read_block(text: str, marker: str = BLOCK_MARKER) -> dict | None:
    """The data of the last block under `marker` in `text`; None where it has none."""
    text = text.replace("\r\n", "\n")  # a draft saved on Windows
    at = text.rfind(marker)
    if at < 0:
        return None
    match = re.search(r"^(`{3,})[^\n]*\n(.*?)^\1[ \t]*$", text[at:], re.MULTILINE | re.DOTALL)
    if match is None:
        raise QueueError(f"The {marker} block has no fenced block under it")
    try:
        data = json.loads(match[2])
    except json.JSONDecodeError as error:
        raise QueueError(f"The {marker} block is not JSON: {error}") from error
    if not isinstance(data, dict):
        raise QueueError(f"The {marker} block is not an object")
    return data


def first_parent_commits(root: Path, ref: str) -> list[tuple[str, str, str]]:
    """The first-parent commits of `ref`, newest first: (sha, committer date, subject)."""
    output = work_tickets.checked_git(root, "log", "--first-parent", "--format=%H%x09%cI%x09%s",
                                      ref)
    return [tuple(line.split("\t", 2)) for line in output.splitlines() if line.count("\t") >= 2]


@dataclass
class Read:
    """What a window's reads give: the closed issues, the pull requests, the previous retro (where
    the retro countdown started at the collecting retro's start, or the one --retro names), where
    the window starts (`since`, from `since_retro`, by `start`) and ends (`until`, the collecting
    retro's start; None: now) and the work issues closed in it."""

    issues: list[Issue]
    pulls: list[Pull]
    last: Issue | None
    window: list[Issue]
    since: str | None
    since_retro: int | None
    start: str
    until: str | None = None
    opened: list[Issue] = field(default_factory=list)

    def in_window(self, value: str) -> bool:
        moment, since, until = when(value), when(self.since), when(self.until)
        return (moment is not None and (since is None or moment > since)
                and (until is None or moment <= until))


def window_start(last: Issue | None, since: str | None) -> tuple[str | None, int | None, str]:
    """Where the window starts, as (since, since_retro, start): the time `since` gives, else the
    start of `last`, the previous retro, else the whole history, from the project's first issue: a
    first retro covers everything up to its start (docs/fleet.md "Retro due")."""
    if since is not None:
        return since, None, GIVEN
    if last is not None:
        return last.created_at or last.closed_at, last.number, STARTED_RETRO
    return None, None, HISTORY


#: The reads a door offers for the window's server-side read (`read_window`): the runs by their
#: label, the closed issues GitHub filters by their update, the pull requests newest update first
#: and single items; a door without all of them (FileDoor, whose saved lists are whole) is read
#: whole.
WINDOW_READS = ("closed_issues_labelled", "closed_issues_since", "pulls_until", "pull")


def windowed(door) -> bool:
    """Whether `door` reads a window server-side (WINDOW_READS)."""
    return all(hasattr(door, name) for name in WINDOW_READS)


COLLECT = "retro.py collect"  # its progress budget's key (feedback.PROGRESS)


def reads(door, what: str, items, call) -> list:
    """`call(item)` for each of `items`, the results in their order: at once through a door that
    takes parallel reads (its `workers`, GhDoor's), else one by one, each one done counted past
    collect's progress budget (feedback.parallel)."""
    return feedback.parallel(COLLECT, what, items, call, getattr(door, "workers", 1))


def complete_closes(door, chosen: list[Issue]) -> bool:
    """Each of `chosen` with its close time and reason, read one by one where the list named
    none (the host's `list_issues`); False while the door still misses answers."""
    unclosed = [issue for issue in chosen if not issue.closed_at]
    for issue, item in zip(unclosed, reads(door, "close times", unclosed,
                                           lambda issue: door.issue(issue.number))):
        read = issue_of(item)
        issue.closed_at, issue.state_reason = read.closed_at, read.state_reason
        issue.body = issue.body or read.body
        issue.created_at = issue.created_at or read.created_at
    return not door.missing


def closed_since(door, labels: tuple[str, ...], start, extra: tuple[int, ...] = ()) -> list[Issue] | None:
    """The closed issues a window needs, from a door that reads it server-side (`windowed`): the
    runs by their `labels` and the issues `extra` names, each close time completed; then the
    closed issues GitHub names as updated since `start(runs)`, the window's start (None: every
    closed issue), which takes every issue closed in the window, a run named by its title alone
    among them: a close is an update. None while the door still misses answers."""
    runs: dict[int, Issue] = {}
    for label in labels:
        for item in door.closed_issues_labelled(label):
            if "pull_request" not in item:
                runs[int(item.get("number") or 0)] = issue_of(item)
    for number in extra:
        if number not in runs:
            item = door.issue(number)
            if "pull_request" not in item and str(item.get("state") or "").lower() == "closed":
                runs[number] = issue_of(item)
    if not complete_closes(door, list(runs.values())):
        return None
    recent = {issue.number: issue for issue in map(issue_of, door.closed_issues_since(
        start(list(runs.values()))))}
    return list({**recent, **runs}.values())


def window_pulls(door, since: datetime | None, window: list[Issue], tracker: str,
                 branch: str) -> list[Pull]:
    """The closed pull requests a window needs, newest update first: back to its start `since`
    (None: every one) and on while a work issue of `window` has no landing read yet, down to that
    issue's creation, as a landing merged before the window started counts for an issue closed
    in it (`recent_reads` reads the countdowns' the same way)."""
    waiting = {issue.number: when(issue.created_at) for issue in window}
    return [pull_of(item) for item in door.pulls_until(landings_read(since, waiting, tracker, branch))]


def landings_read(since: datetime | None, waiting: dict[int, datetime | None], tracker: str,
                  branch: str):
    """The stop of a read of closed pull requests, newest update first: past `since` once no work
    issue of `waiting` (number: creation) still lacks its landing on `branch`, each landing read
    taking its issue out of `waiting`."""

    def stop(item: dict) -> bool:
        updated = when(first(item, "updated_at", "updatedAt"))
        if since and updated and updated < since and all(
                created and updated < created for created in waiting.values()):
            return True
        found = pull_of(item)
        if found.merged_at and found.base == branch:
            waiting.pop(reference(found, tracker), None)
        return False

    return stop


def last_retro(issues: list[Issue], number: int, retro: int | None, root: Path,
               now: datetime, door=None, opened: list[Issue] = ()) -> Issue | None:
    """The previous retro of retro `number` among `issues` (0: of the next retro): the one
    `retro` names, else the one the review trigger starts the retro's countdown at, at the start
    of retro `number` (`ask_due` with `run`), so collect's window is the one the countdown counted.
    Retro `number` itself is read through `door` where `issues` lack it."""
    if retro is not None:
        last = next((issue for issue in issues if issue.number == retro and is_retro(issue)
                     and issue.number != number and when(issue.closed_at)), None)
        if last is None:
            raise QueueError(f"--retro {retro}: #{retro} is no closed retro issue (titled "
                             f"{RETRO_TITLE}... or labelled {RETRO_LABEL}) other than #{number}")
        return last
    return previous_run("retro", issues, number, root, now, door, opened)


def previous_run(kind: str, issues: list[Issue], number: int, root: Path, now: datetime,
                 door=None, opened: list[Issue] = ()) -> Issue | None:
    """The run of `kind` among `issues` where the review trigger starts that kind's countdown at
    the start of run `number` (0: now), with the runs of every kind it is given; run `number`
    itself is read through `door` where `issues` and the open issues `opened` lack it. The
    trigger answers it, so a run's window is the one its countdown counted."""
    runs = {issue.number: issue for issue in issues if run_kind_of(issue)}
    opened = {issue.number: issue for issue in opened
              if run_kind_of(issue) and issue.number not in runs}
    if number and number not in runs and number not in opened and door is not None:
        item = door.issue(number)
        issue = issue_of(item) if item and "pull_request" not in item else None
        if issue is not None and run_kind_of(issue):
            if str(item.get("state") or "").lower() == "open":
                opened[number] = issue
            else:
                runs[number] = issue
    target = runs.get(number) or opened.get(number)
    # A run that names no start (a list that gives no creation, an open run) is counted as of now.
    run = number if target is not None and (target.created_at or target.closed_at) else 0
    found = ask_due(due_request(list(runs.values()), list(opened.values()), [], "", "", root, now,
                                run))
    return {**opened, **runs}.get(found[kind].since_run or 0)


def run_started(door, issues: list[Issue], number: int) -> str | None:
    """When run `number` started (its creation, else its close): where its window ends; None for
    the next retro (0) or one the reads do not name as a run."""
    issue = next((issue for issue in issues if issue.number == number), None)
    if issue is None and number:
        item = door.issue(number)
        issue = issue_of(item) if item and "pull_request" not in item else None
    if issue is None or not run_kind_of(issue):
        return None
    return issue.created_at or issue.closed_at or None


def read_window(door, number: int, root: Path, now: datetime, since: str | None = None,
                retro: int | None = None, tracker: str = "", branch: str = "") -> Read | None:
    """The window of retro `number` (0: of the next retro) read through `door`, from where the
    retro countdown started at its start (`last_retro`), or from `since`, or from where the closed
    retro `retro` started, up to its own start (`run_started`; the next retro's: now); None where
    the door is still missing answers (`door.missing`).

    A door that reads the window server-side (`windowed`) reads the retros by their label (and
    the one `retro` names), then only the closed issues updated since the window's start
    (`closed_since`) and the pull requests back to it (`window_pulls`): the reads scale with
    the window, not with the history. Any other door is read whole."""
    cut = windowed(door)
    opened = [issue_of(item) for item in door.open_issues()]
    if cut:
        def start(runs: list[Issue]) -> str | None:
            if since is not None:
                return since
            last = last_retro([issue for issue in runs if is_retro(issue)], number, retro, root,
                              now, door, opened)
            return (last.created_at or last.closed_at) if last else None

        found_issues = closed_since(door, (RETRO_LABEL,), start,
                                    (retro,) if retro is not None and since is None else ())
        if found_issues is None:
            return None
        issues, pulls = found_issues, []
    else:
        issues = [issue_of(item) for item in door.closed_issues()]
        pulls = [pull_of(item) for item in door.pulls()]
    if door.missing:
        return None
    if not complete_closes(door, [issue for issue in issues
                                  if is_retro(issue) and issue.number != number]):
        return None
    last = last_retro(issues, number, retro, root, now, door, opened)
    start = window_start(last, since)
    moment = when(start[0])
    until = run_started(door, issues, number)
    if door.missing:
        return None
    # An issue closed in the window was updated in it: only those are read one by one.
    if not complete_closes(door, [issue for issue in issues if WORK_LABEL in issue.labels
                                  and not is_retro(issue) and (moment is None or not issue.updated_at
                                                               or when(issue.updated_at) > moment)]):
        return None
    found = Read(issues, pulls, last, [], *start, until=until, opened=opened)
    found.window = sorted((issue for issue in issues if WORK_LABEL in issue.labels
                           and not is_retro(issue) and found.in_window(issue.closed_at)),
                          key=lambda issue: issue.number)
    if cut:
        found.pulls = window_pulls(door, moment, found.window, tracker, branch)
        if door.missing:
            return None
    return found


def gating_run(runs: list[dict], merged_at: str) -> dict | None:
    """The `check` run of `runs` (the check runs on a landing's head) that gated its merge at
    `merged_at`: the last to complete before it. A later run on the same commit, a nightly one
    say, judges the commit, not the landing; one still running gated nothing."""
    merged = when(merged_at)
    gating = [(moment, run) for run in runs if run.get("name") == work_tickets.CHECK_NAME
              and (moment := when(first(run, "completed_at", "completedAt"))) is not None
              and merged is not None and moment <= merged]
    return max(gating, key=lambda item: item[0])[1] if gating else None


def landing_of(issue: Issue, naming: list[Pull], branch: str) -> Pull | None:
    """The newest pull request of `naming` (those naming `issue`) merged into `branch`."""
    return next((pull for pull in sorted(naming, key=lambda p: -p.number)
                 if pull.merged_at and pull.base == branch), None)


def is_duplicate(issue: Issue) -> bool:
    return issue.state_reason == "duplicate" or "duplicate" in issue.labels


def landed(issue: Issue, landing: Pull | None) -> bool:
    """Whether a work issue of the window landed: a pull request naming it merged into the
    integration branch, and it closed neither as a duplicate nor as not planned."""
    return landing is not None and not is_duplicate(issue) and issue.state_reason != "not_planned"


@dataclass
class Countdown:
    """One kind's countdown, as SE's one review trigger answers it (components/review-due,
    asked through scripts/review_door.py; docs/fleet.md "Retro due"): what came back since the
    newest run of that kind started (`since`, from run `since_run`; None: the whole history),
    weighted into `count`, the days since that start, whether that makes one due (`reason`) or the
    kind's min gap holds it (`held`), the min gap and the control loop's points, and the runs of
    that kind still open."""

    kind: str
    since: str | None
    since_run: int | None
    landed: int
    failed: int
    count: int
    due_after: int
    days: int
    elapsed_days: int
    due: bool
    reason: str
    open: list[int] = field(default_factory=list)
    held: str = ""
    min_gap_days: float = 0.0
    budget: int = 0
    shares: list[dict] = field(default_factory=list)
    counted: list[int] = field(default_factory=list)


def countdown_of(answer: dict) -> Countdown:
    """A kind's countdown from the trigger's answer for that kind."""
    settings = answer.get("settings") or {}
    return Countdown(answer["kind"], answer.get("since") or None, answer.get("since_run") or None,
                     answer.get("landed", 0), answer.get("failed", 0), answer.get("count", 0),
                     settings.get("due_after", 0), settings.get("days", 0),
                     answer.get("elapsed_days", 0), bool(answer.get("due")), answer.get("reason", ""),
                     list(answer.get("open") or []), answer.get("held_reason", ""),
                     answer.get("min_gap_days", 0.0), settings.get("budget", 0),
                     list(answer.get("shares") or []), list(answer.get("counted") or []))


def issue_json(issue: Issue, state: str) -> dict:
    """An issue as the trigger reads it (components/review-due Issue)."""
    return {"number": issue.number, "title": issue.title, "state": state,
            "state_reason": issue.state_reason, "labels": list(issue.labels),
            "closed_at": issue.closed_at, "created_at": issue.created_at,
            "updated_at": issue.updated_at}


def pull_json(pull: Pull) -> dict:
    """A pull request as the trigger reads it (components/review-due Pull)."""
    return {"number": pull.number, "base": pull.base, "body": pull.body,
            "merged_at": pull.merged_at}


def due_request(closed: list[Issue], opened: list[Issue], pulls: list[Pull], tracker: str,
                branch: str, root: Path, now: datetime, run: int = 0) -> dict:
    """The trigger's request over what was read: the closed and the open issues, the pull
    requests, the project's [retro] and [overhaul] tables as written, and with `run` the run
    whose window it reads."""
    request = {"now": now.astimezone(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
               "tracker": tracker, "base": branch,
               "settings": {table: work_tickets.se_table(root, table) for table in RUN_KINDS},
               "issues": [*(issue_json(issue, "closed") for issue in closed),
                          *(issue_json(issue, "open") for issue in opened)],
               "pulls": [pull_json(pull) for pull in pulls]}
    if run:
        request["run"] = run
    return request


def ask_due(request: dict) -> dict[str, Countdown]:
    """Both countdowns of `request` from SE's one review trigger (scripts/review_door.py); its
    refusal, a setting out of range among them, as QueueError."""
    review_door = sibling("review_door")
    try:
        answer = review_door.ask(request)
    except review_door.ReviewDoorError as error:
        raise QueueError(f"the review trigger refused: {error}") from error
    return {kind: countdown_of(answer[kind]) for kind in RUN_KINDS}


def settings(root: Path, table: str) -> dict[str, int]:
    """`[<table>]` of se.toml as the trigger reads it, each key over its built-in (`retro` or
    `overhaul`), by asking the trigger itself, which owns the built-ins and the ranges."""
    # No issue read, so no moment matters: the epoch, not the clock.
    found = ask_due(due_request([], [], [], "", "", root, datetime.fromtimestamp(0, timezone.utc)))[table]
    return {"due_after": found.due_after, "days": found.days, "budget": found.budget}


#: The reads a door offers for the cut-off read of the countdowns (`recent_reads`); a door
#: without all of them is read whole.
CUT_OFF_READS = ("closed_issues_labelled", "closed_issues_until", "pulls_until")


def run_starts(runs: list[Issue], opened: list[Issue], root: Path,
               now: datetime) -> dict[str, datetime | None]:
    """Where each kind's countdown starts, by the trigger over the runs alone (a start depends on
    nothing else): the newest counted run's start, None for the whole history."""
    found = ask_due(due_request(runs, [issue for issue in opened if run_kind_of(issue)], [], "",
                                "", root, now))
    return {kind: when(item.since) if item.since else None for kind, item in found.items()}


def recent_reads(door, opened: list[Issue], overhauls: bool, tracker: str, branch: str,
                 root: Path, now: datetime) -> tuple[list[Issue], list[Pull]]:
    """The closed issues and pull requests the countdowns need, from a door that reads them newest
    update first (`closed_issues_until`, `pulls_until`) and the runs by their label
    (`closed_issues_labelled`, RETRO_LABEL and the overhaul's): the runs first, then the closed
    issues back to where the retro's countdown starts and, with `overhauls` and an overhaul found,
    the overhaul's, whichever is older (`run_starts`, the trigger's answer); an older issue cannot
    count, as its update is never before its creation or its close. With no retro yet, every
    closed issue is read.

    The pull requests are read back to the retro's start and on while a work issue closed since
    then has no landing read yet, down to that issue's creation: a landing merged before the retro
    started counts for an issue closed after it.

    The countdowns are those of the whole read wherever every run older than the cut-off carries
    its label, as the filing labels them (overhaul.py file_run)."""
    overhaul = sibling("overhaul")
    runs: dict[int, Issue] = {}
    for label in (RETRO_LABEL, overhaul.OVERHAUL_LABEL):
        for item in door.closed_issues_labelled(label):
            issue = issue_of(item)
            if "pull_request" not in item and run_kind_of(issue):
                runs[issue.number] = issue
    if not complete_closes(door, list(runs.values())):
        return list(runs.values()), []
    starts = run_starts(list(runs.values()), opened, root, now)
    kinds = ("retro", "overhaul") if overhauls else ("retro",)
    limits = [starts[kind] for kind in kinds if kind == "retro" or starts[kind]]
    limit = None if None in limits else min(limits)
    closed: dict[int, Issue] = {}

    def stop_issue(item: dict) -> bool:
        issue = issue_of(item)
        updated = when(issue.updated_at)
        if limit and updated and updated < limit:
            return True
        if "pull_request" not in item:
            closed[issue.number] = issue
        return False

    door.closed_issues_until(stop_issue)
    closed = {**runs, **closed}
    since = starts["retro"]
    waiting = {issue.number: when(issue.created_at) for issue in closed.values()
               if WORK_LABEL in issue.labels and not is_retro(issue)
               and (since is None or not issue.closed_at or when(issue.closed_at) > since)}
    pulls = door.pulls_until(landings_read(since, waiting, tracker, branch))
    return list(closed.values()), [pull_of(item) for item in pulls]


def countdown_reads(door, tracker: str, branch: str, root: Path,
                    now: datetime) -> tuple[list[Issue], list[Issue], list[Pull]] | None:
    """What the countdowns read through `door`: the open issues whole; the closed issues and the
    pull requests only as far back as `recent_reads` says, where the door has the cut-off reads
    (CUT_OFF_READS: GhDoor, ToolDoor), else whole (FileDoor), with the same countdowns; each
    closed issue's close time read one by one where the list names none (the host's
    `list_issues`), only for the runs and the work issues updated since a countdown's start;
    None where the door is still missing answers."""
    opened = [issue_of(item) for item in door.open_issues()]
    if all(hasattr(door, name) for name in CUT_OFF_READS):
        closed, pulls = recent_reads(door, opened, sibling("overhaul").countdown_on(root), tracker,
                                     branch, root, now)
    else:
        closed = [issue_of(item) for item in door.closed_issues()]
        pulls = [pull_of(item) for item in door.pulls()]
    if door.missing:
        return None
    for issue in closed:
        if not issue.closed_at and run_kind_of(issue):
            complete_closes(door, [issue])
    if door.missing:
        return None
    starts = [moment for moment in run_starts([issue for issue in closed if run_kind_of(issue)],
                                              opened, root, now).values() if moment]
    oldest = min(starts, default=None)
    complete_closes(door, [issue for issue in closed if not issue.closed_at
                           and WORK_LABEL in issue.labels
                           and (oldest is None or not issue.updated_at
                                or when(issue.updated_at) > oldest)])
    if door.missing:
        return None
    return closed, opened, pulls


def countdowns(door, tracker: str, branch: str, root: Path,
               now: datetime) -> dict[str, Countdown] | None:
    """The retro and the overhaul countdowns over what `door` reads (`countdown_reads`), as SE's
    one review trigger answers them (`ask_due`); None where the door is still missing answers."""
    read = countdown_reads(door, tracker, branch, root, now)
    if read is None:
        return None
    return ask_due(due_request(*read, tracker, branch, root, now))


def window_countdown(door, read: Read, number: int, tracker: str, branch: str, root: Path,
                     now: datetime) -> Countdown | None:
    """The retro countdown at retro `number`'s start (0: now) over its window's reads, the open
    issues among them, by the review trigger: collect counts what `due` and the greeting counted,
    from the same start; None where the door is still missing answers."""
    if door.missing:
        return None
    return ask_due(due_request(read.issues, read.opened, read.pulls, tracker, branch, root, now,
                               number if read.until else 0))["retro"]


def collect(root: Path, number: int, door, tracker: str, branch: str, ref: str,
            now: datetime, since: str | None = None, retro: int | None = None,
            refusals: bool = False, signals: list[Path] | None = None,
            sessions: list[dict] | None = None,
            transcripts: list[Path] | None = None) -> Collected | None:
    """The window of retro `number` read through `door`, starting at `since` or where retro
    `retro` closed where given (`read_window`); None where the door is still missing answers
    (`door.missing`). With `refusals`, the refused deliveries and declined reviews
    (`refusal_records`); with `signals`, the session signals of those files
    (`session_signals`). The window's transcripts are read from `transcripts`, the host's session
    store of `root` where None (`session_store`, `window_transcripts`)."""
    read = read_window(door, number, root, now, since, retro, tracker, branch)
    if read is None:
        return None
    countdown = window_countdown(door, read, number, tracker, branch, root, now)
    if countdown is None:
        return None
    issues, pulls, last, window, in_window = read.issues, read.pulls, read.last, read.window, read.in_window
    by_number = {issue.number: issue for issue in issues}
    pull_numbers = {pull.number: pull for pull in pulls}
    merged = [pull for pull in pulls if pull.merged_at]
    landings = [pull for pull in merged if pull.base == branch and in_window(pull.merged_at)]
    cut = windowed(door)
    if cut:
        # Read server-side, the window holds no item from before it: the work pull request a
        # landing's field report marker names is read one by one.
        named = sorted({int(marker[1]) for pull in landings
                        if (marker := REPORT_IN.search(pull.body))} - set(pull_numbers))
        for number, item in zip(named, reads(door, "the landings' work pull requests", named,
                                             door.pull)):
            pull_numbers[number] = pull_of(item)
        if door.missing:
            return None

    def work_pull(pull: Pull) -> Pull | None:
        """The work pull request `pull`'s field report marker names, where it is a landing."""
        marker = REPORT_IN.search(pull.body)
        return pull_numbers.get(int(marker[1])) if marker else None

    def names(pull: Pull) -> list[int]:
        """What `pull` names (`closing`), and for a landing what its work pull request names
        too: a landing that names none of its own lands its work pull request's issues."""
        found = closing(pull, tracker)
        work = work_pull(pull)
        return found + [number for number in (closing(work, tracker) if work else [])
                        if number not in found]

    def authorized_fix(pull: Pull) -> bool:
        """Whether `pull`, or the work pull request it lands, is an authorized fix with no work
        issue: its field report says `Work issue: none, authorized fix`."""
        return any(report is not None and work_tickets.AUTHORIZED_FIX_PATTERN.search(report)
                   for carrier in (pull, work_pull(pull)) if carrier is not None
                   for report in (report_of(carrier.body),))

    references = {pull.number: names(pull) for pull in pulls}
    if cut:
        # What a landing names from before the window is read one by one, only where the
        # work-issue check needs it: its first issue.
        firsts = sorted({named for pull in landings
                         if (named := (references[pull.number] or [None])[0]) is not None
                         and named not in by_number and named not in pull_numbers})

        def named_item(number: int) -> tuple[dict, dict | None]:
            item = door.issue(number)
            return item, door.pull(number) if "pull_request" in item else None

        for named, (item, as_pull) in zip(firsts, reads(door, "the issues the landings name",
                                                         firsts, named_item)):
            if as_pull is not None:
                pull_numbers[named] = pull_of(as_pull)
            elif str(item.get("state") or "").lower() == "closed":
                by_number[named] = issue_of(item)
        if door.missing:
            return None

    closed: list[Closed] = []
    # What collect reads of each work issue, for the earlier classes' patterns, and its comments,
    # for the refusals.
    issue_texts: dict[int, list[str]] = {}
    read_comments = dict(zip((issue.number for issue in window), reads(
        door, "the comments of the window's work issues", window,
        lambda issue: door.comments(issue.number))))
    landing_runs = dict(zip((pull.number for pull in landings), reads(
        door, "the check runs of the landings", landings, door.checks)))
    for issue in window:
        comments = [str(item.get("body") or "") for item in read_comments[issue.number]]
        refused = sum(body.lstrip().startswith(REFUSED) for body in comments)
        escalations = refused or int(ESCALATED_LABEL in issue.labels)
        suite = None
        for body in comments:
            found = SUITE_TIME.search(body) if body.lstrip().startswith(INTEGRATED) else None
            suite = float(found[1]) if found else suite
        naming = [pull for pull in pulls if issue.number in references[pull.number]]
        landing = landing_of(issue, naming, branch)
        report_pull = None
        if landing is not None:
            marker = REPORT_IN.search(landing.body)
            carrier = pull_numbers.get(int(marker[1])) if marker else landing
            report_pull = carrier if carrier and report_of(carrier.body) else None
        if report_pull is None:
            report_pull = next((pull for pull in sorted(naming, key=lambda p: -p.number)
                                if report_of(pull.body)), None)
        report = report_of(report_pull.body) if report_pull else None
        result = work_tickets.FIELD_REPORT_RESULT_PATTERN.search(report or "")
        if result is not None and result[1] == "partial":
            escalations = max(escalations, 1)  # a partial landing is a failure the retro counts
        issue_texts[issue.number] = [issue.title, issue.body, *comments, report or ""]
        duplicate = is_duplicate(issue)
        closed.append(Closed(
            number=issue.number, title=issue.title, state_reason=issue.state_reason or "completed",
            duplicate=duplicate,
            landed=landed(issue, landing),
            refused=refused, escalations=escalations, suite_seconds=suite,
            landing_pull=landing.number if landing else None,
            report_pull=report_pull.number if report_pull else None,
            retro=retro_entries(report) if report else {},
            none=none_entries(report) if report else [],
            not_delivered=not_delivered(report) if report else [],
            at=(landing.merged_at if landing is not None and landing.merged_at
                else issue.closed_at)))

    checks = {name: RuleCheck(name, rule, 0) for name, rule in RULE_CHECKS.items()}
    for pull in landings:
        named = (references[pull.number] or [None])[0]
        target = by_number.get(named) if named is not None else None
        problem = None
        if named is None:
            problem = "names no work issue (Fixes|Refs <issue url>)"
        elif named in pull_numbers:
            problem = f"names #{named}, a pull request"
        elif target is not None and WORK_LABEL not in target.labels:
            problem = f"names #{named}, which is not labelled {WORK_LABEL}"
        elif target is not None and when(target.closed_at) < when(pull.merged_at):
            problem = f"names #{named}, closed before the pull request merged"
        if not is_release(pull) and not (named is None and authorized_fix(pull)):
            checks["work-issue"].checked += 1
            if problem:
                checks["work-issue"].broken.append({"item": f"#{pull.number}", "what": problem})
        runs = landing_runs[pull.number]
        if isinstance(runs, Unread):
            checks["check"].unknown.append({
                "item": f"#{pull.number}",
                "what": f"its {work_tickets.CHECK_NAME} runs were not read whole ({runs.reason})"})
            continue
        checks["check"].checked += 1
        gate = gating_run(runs, pull.merged_at)
        conclusion = str(gate.get("conclusion") or gate.get("status") or "") if gate else ""
        if conclusion != "success":
            checks["check"].broken.append({
                "item": f"#{pull.number}",
                "what": f"{work_tickets.CHECK_NAME} {conclusion}" if gate
                else f"no {work_tickets.CHECK_NAME} run on {pull.head_sha[:12]} completed before "
                     f"it merged at {pull.merged_at}"})
    merge_shas = {pull.merge_sha for pull in merged if pull.merge_sha}
    # The host's tools name no merge commit: a squash merge's commit carries the pull request's
    # title as its subject (or GitHub's ` (#<n>)`) and its merge time as its committer time.
    squashes = {(when(pull.merged_at), pull.title) for pull in merged} | {
        (when(pull.merged_at), f"{pull.title} (#{pull.number})") for pull in merged}
    for sha, date, subject in first_parent_commits(root, ref):
        if not in_window(date):
            continue
        checks["outside-pr"].checked += 1
        if sha not in merge_shas and (when(date), subject) not in squashes:
            checks["outside-pr"].broken.append({"item": sha[:12], "what": subject})
    for item in closed:
        if item.duplicate or item.state_reason == "not_planned":
            continue
        checks["field-report"].checked += 1
        if item.report_pull is None:
            checks["field-report"].broken.append({
                "item": f"#{item.number}",
                "what": "no pull request naming it carries a field report"})
    if door.missing:
        return None

    previous = None
    outcomes: dict[int, tuple[str, str]] = {}
    if last is not None:
        comments = door.comments(last.number)
        texts = [last.body, *(str(item.get("body") or "") for item in comments)]
        if door.missing:
            return None
        previous = posted_block(texts, last.number, git_show(root))
        if previous is not None:
            outcomes = filing_state(comments).outcomes
    # An issue that takes one of the previous findings and is still open makes it too early to
    # score, where the overhaul countdown is on (overhaul.py countdown_on): only then, and only with
    # findings to score, are the open issues read.
    opened = ([issue_of(item) for item in door.open_issues()]
              if (previous or {}).get("findings") and sibling("overhaul").countdown_on(root) else [])
    if door.missing:
        return None
    # The window's metrics: the local file's lines that started in it, and the line each landing
    # pull request's description ends in, which outlives a cloud integrator's container; a run in
    # both counts once, by its local line (docs/running.md "Metrics").
    local = [line for line in metrics.read(metrics.path())[0] if in_window(str(line["start"]))]
    landed_runs = [line for pull in landings if (line := metrics.of_text(pull.body)) is not None]
    runs = metrics.merged(local, landed_runs)
    records = (refusal_records(read_comments, door, tracker, remote_of(door, tracker))
               if refusals else None)
    if door.missing:
        return None
    scored = scored_findings(previous, last.number if last else 0, window, checks, opened,
                             outcomes)
    patterns = class_patterns(previous, issue_texts, root)
    sizes = {"closed": len(closed), "landed": sum(item.landed for item in closed),
             "duplicates": sum(item.duplicate for item in closed),
             "escalated": sum(item.escalations > 0 for item in closed)}
    # The ad hoc components to promote: those the use log (se_usage) shows used in enough sessions
    # in this window, by the window's own `in_window` on each use's time.
    uses = se_usage.read(root)
    adhoc = se_usage.candidates(uses, read.in_window)
    scripts = se_usage.script_candidates(uses, read.in_window)
    read_transcripts = window_transcripts(
        transcripts if transcripts is not None else [session_store(root)], read.since,
        read.in_window)
    return Collected(
        Window(number, read.since, read.since_retro,
               read.until or now.astimezone(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"), read.start,
               countdown),
        sizes, closed, list(checks.values()),
        {"retro": last.number, "sizes": previous.get("sizes"), "findings": scored,
         **({"classes": patterns} if patterns else {})}
        if previous else None, runs, {"landings": len(landed_runs), "local": len(local)}, adhoc,
        scripts, session_signals(signals, root) if signals is not None else None, records,
        cloud_costs(sessions, closed) if sessions is not None else None,
        transcripts=read_transcripts)


def breaking_releases(root: Path) -> dict:
    """The breaking-release check over the project's component tree, as se_modules.py `breaking`
    prints it (docs/components.md "Breaking releases beyond a pin"): its `lines`, and its `error`
    where the listing failed. A project without se.toml pins nothing."""
    if not (root / "se.toml").is_file():
        return {"lines": ["no breaking release beyond a pin: the project has no se.toml"], "error": None}
    se_modules = sibling("se_modules")
    try:
        found = se_modules.breaking(root, se_modules.load_local(se_modules.default_local_config()))
    except se_modules.ModuleError as error:
        return {"lines": [], "error": str(error)}
    return {"lines": found.lines(), "error": found.error()}


def breaking_lines(breaking: dict | None) -> list[str]:
    """The breaking-release check's section; none where it did not run."""
    if breaking is None:
        return []
    lines = ["", "### Breaking releases beyond a pin", "",
             "`se_modules.py breaking` over the project's component tree, as collect ran it; what "
             "to do about a finding is the person's decision."]
    if breaking["lines"]:
        lines += ["", "```text", *breaking["lines"], "```"]
    if breaking["error"]:
        lines += ["", f"The check failed: {breaking['error']}"]
    return lines


def remote_of(door, tracker: str) -> str:
    """The repository of the pull requests `door` reads, for their links; the tracker's where the
    door names none."""
    return str(getattr(door, "remote", "") or tracker)


def first_lines(text: str, count: int = FIRST_LINES) -> str:
    """The first `count` lines of `text` that hold anything once its HTML comments are gone."""
    shown = [line.rstrip() for line in work_tickets.HTML_COMMENT_PATTERN.sub("", text).splitlines()
             if line.strip()]
    return "\n".join(shown[:count])


def refusal(kind: str, issue: int, pull: int | None, comment: dict, link: str,
            text: str) -> dict:
    """One refused delivery or declined review: where it is, who wrote it, inside or outside the
    fleet (outside_text.inside over INSIDE), and its first lines in outside_text's envelope."""
    outside_text = sibling("outside_text")
    association = str(first(comment, "author_association", "authorAssociation") or "")
    quoted, _ = outside_text.envelope(first_lines(text), link, association or None)
    return {"kind": kind, "issue": issue, "pull": pull, "link": link,
            "association": association or outside_text.UNKNOWN,
            "inside": outside_text.inside(association or None, INSIDE), "text": quoted}


def verdict_of(body: str) -> dict | None:
    """The verdict block review.py writes in its review comment: the last JSON object fenced in
    `body` after review.VERDICT_MARKER that names a verdict; None where it has none."""
    at = body.find(review.VERDICT_MARKER)
    if at < 0:
        return None
    found = None
    for match in re.finditer(r"^(`{3,})[^\n]*\n(.*?)^\1[ \t]*$", body[at:],
                             re.MULTILINE | re.DOTALL):
        try:
            data = json.loads(match[2])
        except json.JSONDecodeError:
            continue
        if isinstance(data, dict) and "verdict" in data:
            found = data
    return found


def refusal_records(comments: dict[int, list[dict]], door, tracker: str,
                    remote: str) -> list[dict]:
    """Each refused delivery and each declined review of the window's work issues, by issue: a
    refused delivery is an `Integration stopped:` comment among `comments` (read already, so no
    further read); a declined review is the review comment with a `decline` verdict block on the
    pull request a `Declined by the review of pull request #<n>` comment names, read through
    `door` (its escalation comment stands in where that pull request holds none)."""
    records: list[dict] = []
    for number, items in sorted(comments.items()):
        for item in items:
            body = str(item.get("body") or "")
            link = str(first(item, "html_url", "url") or work_tickets.issue_url(tracker, number))
            if body.lstrip().startswith(REFUSED):
                records.append(refusal(REFUSED_DELIVERY, number, None, item, link, body))
                continue
            declined = DECLINED.match(body.lstrip())
            if declined is None:
                continue
            pull = int(declined[1])
            reviews = [comment for comment in door.pull_comments(pull)
                       if (verdict_of(str(comment.get("body") or "")) or {}).get(
                           "verdict") == review.DECLINE]
            if reviews:
                comment = reviews[-1]
                records.append(refusal(
                    DECLINED_REVIEW, number, pull, comment,
                    str(first(comment, "html_url", "url") or work_tickets.pull_url(remote, pull)),
                    str(comment.get("body") or "")))
            else:
                records.append(refusal(DECLINED_REVIEW, number, pull, item, link, body))
    return records


def rate(count: int, closed: object) -> float | None:
    """`count` per closed work issue, to two places; None where nothing closed."""
    return round(count / closed, 2) if isinstance(closed, int) and closed > 0 else None


def tree_state(root: Path, given: dict, matches: int | None = None) -> str:
    """A class checked against the tree at `root`: FIXED where its home holds its mark, PAST
    where it is not but nothing of the window matched its pattern (`matches` 0), else OPEN."""
    home = str(given.get("home") or "").strip().lstrip("./")
    mark = str(given.get("mark") or "").strip()
    path = root / home if home else None
    if mark and path is not None and path.is_file() and mark in path.read_text(
            encoding="utf-8", errors="replace"):
        return FIXED
    return PAST if matches == 0 else OPEN


def class_patterns(previous: dict | None, texts: dict[int, list[str]],
                   root: Path | None = None) -> list[dict]:
    """Each class of the previous retro's block, measured again (step 4): its rate before (its
    findings per work issue the previous retro closed) and, where it carries a `pattern`, its rate
    now (the work issues of `texts`, what collect read of each issue of the window, it matched
    in, per issue), its matches in all and those issues; with its home, its `status` and `limits`
    where given, and its state against the tree at `root` (`tree_state`)."""
    found: list[dict] = []
    findings = [item for item in (previous or {}).get("findings") or [] if isinstance(item, dict)]
    closed = ((previous or {}).get("sizes") or {}).get("closed")
    for given in (previous or {}).get("classes") or []:
        if not isinstance(given, dict):
            continue
        name = str(given.get("name") or "")
        before = rate(sum(str(item.get("class") or "").strip() == name.strip()
                          for item in findings), closed)
        row = {"name": name, "status": given.get("status"), "home": given.get("home"),
               "home_kind": given.get("home_kind"), "limits": given.get("limits"),
               "before": before}
        matches = None
        if isinstance(given.get("pattern"), str):
            pattern = re.compile(given["pattern"])
            counts = {number: sum(len(pattern.findall(text)) for text in read)
                      for number, read in texts.items()}
            issues = sorted(number for number, count in counts.items() if count)
            matches = sum(counts.values())
            row.update({"pattern": given["pattern"], "matches": matches, "issues": issues,
                        "now": rate(len(issues), len(texts))})
        row["tree"] = tree_state(root, given, matches) if root is not None else OPEN
        found.append(row)
    return found


def session_store(root: Path) -> Path:
    """The host's session store of the checkout `root`: the folder of Claude Code's transcripts
    of the sessions that ran in it, `<config>/projects/<root's path, each character but a letter
    or digit a dash>`, `<config>` $CLAUDE_CONFIG_DIR or `~/.claude`."""
    config = Path(os.environ.get("CLAUDE_CONFIG_DIR") or "~/.claude").expanduser()
    return config / "projects" / re.sub(r"[^A-Za-z0-9]", "-", str(root.resolve()))


def window_transcripts(paths: list[Path], since: str | None, in_window) -> dict:
    """The transcripts at `paths` (files or folders of them) read for the window: each file
    written to since `since` whose events fall in it (`in_window`), by its label, their events'
    count and the script runs they hold (transcript_signals.py `script_runs`)."""
    signals = sibling("transcript_signals")
    start = when(since)
    events: list = []
    files: list[str] = []
    for path, label in signals.transcripts([path for path in paths if path.exists()]):
        if not path.is_file() or (start and path.stat().st_mtime < start.timestamp()):
            continue
        with path.open(encoding="utf-8", errors="replace") as handle:
            found = [event for event in signals.read_events(handle, label)
                     if event.time and in_window(event.time.isoformat())]
        if found:
            files.append(label)
            events += found
    return {"files": files, "events": len(events), "script_runs": signals.script_runs(events)}


def session_signals(paths: list[Path], root: Path) -> dict:
    """The transcript reader's counts (transcript_signals.py, its more signals among them) over
    the session records at `paths` (files or directories of them): how many were given and read,
    a line per source (its events and hits, `nothing read`, or `not found`) and the total per
    signal; with no file read, no signal is counted."""
    signals = sibling("transcript_signals")
    events: list = []
    files: list[str] = []
    missing: list[str] = []
    for path, label in signals.transcripts(list(paths)):
        if not path.is_file():
            missing.append(label)
            continue
        files.append(label)
        with path.open(encoding="utf-8", errors="replace") as handle:
            events.extend(signals.read_events(handle, label, more=True))
    keep_path = signals.repository_paths(root)
    options = {"repeated-commands": {"keep_path": keep_path},
               "repeated-failures": {"keep_path": keep_path}, "lacked": {"keep_path": keep_path}}
    result = signals.tally(events, files, options, more=True)
    per_file = {file: sum(signal["sessions"].get(file, 0) for signal in result["signals"].values())
                for file in files}
    counted = {file: sum(event.file == file for event in events) for file in files}
    sources = [{"source": file, "events": counted[file], "hits": per_file[file],
                "read": file not in result.get("unread", [])} for file in files]
    sources += [{"source": label, "events": 0, "hits": 0, "read": False, "missing": True}
                for label in missing]
    return {"given": len(files) + len(missing),
            "read": sum(source["read"] for source in sources),
            "sources": sources,
            "signals": {name: signal["total"] for name, signal in result["signals"].items()}}


#: The usage fields of a result event, summed per session as its tokens.
COST_TOKENS = ("input_tokens", "cache_creation_input_tokens", "cache_read_input_tokens",
               "output_tokens")
#: Includes historical titles so a retro can cost sessions started before numbered titles.
SESSION_TITLE = re.compile(r"SE/(?P<repo>[A-Za-z0-9._-]+)/(?P<role>[a-z]+)"
                           r"(?:/(?:(?P<number>[1-9][0-9]*)/)?(?P<topic>.+))?")


def result_records(event: object) -> list[dict]:
    """The result records an event of `list_events` carries: the dicts with `total_cost_usd` or
    `usage` at the event itself, its `data` or its `data`'s `result`."""
    found = []
    for item in (event, *((event.get("data"),) if isinstance(event, dict) else ())):
        if not isinstance(item, dict):
            continue
        result = item.get("result")
        for candidate in (item, result):
            if isinstance(candidate, dict) and (candidate.get("type") in (None, "result")) and (
                    "total_cost_usd" in candidate or isinstance(candidate.get("usage"), dict)) \
                    and candidate not in found:
                found.append(candidate)
    return found


def cloud_cost(session: dict) -> dict:
    """One session's tokens and cost: its result events' usage and `total_cost_usd`, summed, one
    record per turn; `cost` None where no event names one."""
    tokens = dict.fromkeys(COST_TOKENS, 0)
    cost: float | None = None
    turns = 0
    for event in session.get("events") or []:
        for record in result_records(event):
            turns += 1
            usage = record.get("usage") if isinstance(record.get("usage"), dict) else {}
            for key in COST_TOKENS:
                value = usage.get(key)
                tokens[key] += value if isinstance(value, int) else 0
            value = record.get("total_cost_usd")
            if isinstance(value, (int, float)):
                cost = (cost or 0.0) + float(value)
    return {"turns": turns, "tokens": tokens, "cost": cost}


def cloud_costs(sessions: list[dict], window: list[Closed]) -> dict:
    """The cloud sessions' costs by their titles: each session SE's roles started (SE/<repo>/
    <role>[/<number>][/<topic>]) with its tokens and cost (`cloud_cost`), and the sums per issue, role and
    repository. A worker's number names its issue; a reviewer's names the pull request that
    delivered or landed one. Historical titles use the issue title or PR number as topic. An
    integrator's names none. A
    session of another title is counted as `other`, never guessed."""
    by_title = {item.title: item.number for item in window}
    by_pull = {pull: item.number for item in window
               for pull in (item.report_pull, item.landing_pull) if pull is not None}
    rows: list[dict] = []
    other = 0
    for session in sessions:
        title = str(session.get("title") or "")
        match = SESSION_TITLE.fullmatch(title)
        if match is None:
            other += 1
            continue
        topic = match["topic"]
        number = match["number"]
        if number is not None:
            issue = (by_pull.get(int(number)) if match["role"] == "reviewer"
                     else int(number) if int(number) in by_title.values() else None)
        else:
            issue = (by_pull.get(int(topic)) if match["role"] == "reviewer" and topic and topic.isdigit()
                     else by_title.get(topic) if topic else None)
        rows.append({"session": str(session.get("id") or ""), "title": title,
                     "repository": match["repo"], "role": match["role"], "issue": issue,
                     **cloud_cost(session)})

    def summed(key: str) -> dict[str, dict]:
        groups: dict[str, dict] = {}
        for row in rows:
            name = str(row[key]) if row[key] is not None else "none"
            group = groups.setdefault(name, {"sessions": 0, "tokens": dict.fromkeys(COST_TOKENS, 0),
                                             "cost": None})
            group["sessions"] += 1
            for kind in COST_TOKENS:
                group["tokens"][kind] += row["tokens"][kind]
            if row["cost"] is not None:
                group["cost"] = round((group["cost"] or 0.0) + row["cost"], 6)
        return dict(sorted(groups.items()))

    return {"given": len(sessions), "other": other, "sessions": rows,
            "per_issue": summed("issue"), "per_role": summed("role"),
            "per_repository": summed("repository")}


def cost_lines(costs: dict | None) -> list[str]:
    """The cloud sessions' costs block (--sessions); none where not asked for."""
    if costs is None:
        return []
    lines = ["", "## Session costs", "",
             f"{len(costs['sessions'])} sessions of {costs['given']} given carry an SE title"
             + (f"; {costs['other']} other sessions are not counted." if costs["other"] else ".")]
    for heading, key in (("issue", "per_issue"), ("role", "per_role"),
                         ("repository", "per_repository")):
        lines += ["", f"| {heading} | sessions | input | cache write | cache read | output | cost |",
                  "|---|---|---|---|---|---|---|"]
        for name, group in costs[key].items():
            label = f"#{name}" if key == "per_issue" and name != "none" else name
            tokens = group["tokens"]
            cost = "unknown" if group["cost"] is None else f"${group['cost']:.2f}"
            lines.append(f"| {label} | {group['sessions']} | {tokens['input_tokens']} | "
                         f"{tokens['cache_creation_input_tokens']} | "
                         f"{tokens['cache_read_input_tokens']} | {tokens['output_tokens']} | {cost} |")
    return lines


def scored_findings(previous: dict | None, retro: int, window: list[Issue],
                    checks: dict[str, RuleCheck], opened: list[Issue] = (),
                    outcomes: dict[int, tuple[str, str]] | None = None) -> list[dict]:
    """Each finding of the previous retro's block, scored against this window: the work issues
    closed in it or still open (`opened`) that name the finding (`retro #<retro> finding <k>`),
    its state (closed where one of them closed as completed, else TOO_EARLY where one is still
    open: filed after the previous retro's cut-off, it had no time to land; `opened` is empty
    where the overhaul countdown is off, so nothing is too early there; else the reason they
    closed with, else none), its recorded outcome, and whether the rule check it names broke again
    (recurred), which a finding too early to score never is."""
    found: list[dict] = []
    for index, finding in enumerate((previous or {}).get("findings") or [], 1):
        if not isinstance(finding, dict):
            continue
        number = int(finding.get("finding") or index)

        def names(issue: Issue) -> bool:
            return any(int(match[1]) == retro and int(match[2]) == number
                       for match in FINDING_REFERENCE.finditer(issue.body))

        naming = [issue for issue in window if names(issue)]
        still = [issue for issue in opened if names(issue)]
        reasons = [issue.state_reason or "completed" for issue in naming]
        state = ("closed" if "completed" in reasons else TOO_EARLY if still
                 else reasons[0] if reasons else "none")
        kind, value = (outcomes or {}).get(number, ("", ""))
        outcome = (f"issue #{value}" if kind == "issue" else
                   f"declined: {value}" if kind == "declined" else
                   f"merged into finding {value}" if kind == "merged" else "not recorded")
        check = str(finding.get("check") or "")
        found.append({"finding": number, "title": str(finding.get("title") or ""),
                      "class": str(finding.get("class") or ""), "kind": finding.get("kind"),
                      "check": check, "issues": sorted(issue.number for issue in naming + still),
                      "state": state, "outcome": outcome,
                      "recurred": state != TOO_EARLY and bool(check) and check in checks
                      and not checks[check].kept})
    return found


STARTED = re.compile(r"^Window: .*? up to (\d{4}-\d\d-\d\dT[\d:]+Z?)", re.MULTILINE)


def template_revision_at(when: str) -> str:
    """The commit of SE's history whose retro template stood at `when`; "" where the history does not
    tell."""
    found = sibling("git_door").run("log", "-1", "--first-parent", "--format=%H", f"--before={when}", "--",
                                    f"templates/{TEMPLATE_NAME}.md", root=template_door.ROOT)
    return found.stdout.strip() if found.returncode == 0 else ""


def retro_where(text: str = "") -> dict:
    """Where the Go engine reads the retro's document template, TEMPLATE_NAME, as `template_door`'s
    `where`: SE's checkout as it holds it; for a draft `text` collected before drafts recorded their
    inputs (no marker of the template, no inputs), SE's checkout as it stood at its window's end,
    when it was collected. A draft that records its inputs is read with them by the engine itself."""
    started = STARTED.search(text) if text else None
    if started and not template_door.marked_version(TEMPLATE_NAME, text) and not template_door.records_inputs(
            TEMPLATE_NAME, text):
        revision = template_revision_at(started[1])
        if revision:
            return {"root": template_door.ROOT, "at": revision}
    return template_door.OWN


def retro_fields(text: str = "") -> list[dict]:
    """The retro template's fields, as the Go engine describes them: for a draft `text`, those of
    the inputs it was started with (frozen inputs, `retro_where`)."""
    return template_door.show(TEMPLATE_NAME, inputs=text, **retro_where(text))["fields"]


def retro_field(name: str, text: str = "") -> dict:
    return next(item for item in retro_fields(text) if item["name"] == name)


def step(name: str, body: list[str]) -> list[str]:
    """The retro template's section `name`: its heading, its instruction, then `body`."""
    item = retro_field(name)
    return ["", f"## {item['heading']}", "", f"<!-- {item['name']}: {item['says']} -->", *(
        ["", *body] if body else [])]


def cell(text: str) -> str:
    return one_line(text).replace("|", "\\|")


def chapter_label(chapter: dict) -> str:
    if not chapter["start"]:
        return f"{chapter['chapter']} (no time)"
    return f"{chapter['chapter']} ({chapter['start'][:16].replace('T', ' ')})"


def timeline_lines(found: Collected) -> list[str]:
    """Step 2: the chapters, then per step (each work issue that came back) what went well, what
    it cost and whether a machine could do it, from its field report and its record; the judge
    fills what the record leaves open."""
    chapters = found.chapters()
    if not chapters:
        return ["No work issue came back in the window."]
    by_number = {item.number: item for item in found.issues}
    lines = [f"Chapters of up to {CHAPTER_HOURS} hours, by when each work issue came back (its "
             "landing, else its close).", "", "| chapter | from | to | steps |", "|---|---|---|---|"]
    lines += [f"| {chapter['chapter']} | {chapter['start'] or 'unknown'} | "
              f"{chapter['end'] or 'unknown'} | "
              + ", ".join(f"#{number}" for number in chapter["issues"]) + " |"
              for chapter in chapters]
    lines += ["", STEP_TABLE, "|---|---|---|---|---|"]
    for chapter in chapters:
        for number in chapter["issues"]:
            item = by_number[number]
            state = ("landed" if item.landed else "duplicate" if item.duplicate
                     else item.state_reason)
            suite = f", suite {item.suite_seconds:g} s" if item.suite_seconds is not None else ""
            cost = f"{state}; {item.refused} refused, {item.escalations} escalated{suite}"
            machine = "; ".join(item.retro[key] for key in MECHANIZE if key in item.retro)
            lines.append(f"| #{item.number} {cell(item.title)} | {chapter['chapter']} | "
                         f"{cell(item.retro.get('goes_well', ''))} | {cell(cost)} | {cell(machine)} |")
    return lines


def cell_text(item: dict) -> str:
    """A cell of the matrix as step 3's table shows it: where its answer comes from and the
    issues behind it."""
    answered = [entry.split(":", 1)[0] for entry in item["answered"]]
    answered += [f"#{number} none" for number in item["none"]]
    if item["source"] == NEEDS_READING:
        return ", ".join([*answered, "read " + ", ".join(
            f"#{entry['issue']}" for entry in item["read"])])
    if item["source"] == NO_SOURCE:
        return NO_SOURCE
    return ", ".join(answered)


def matrix_lines(found: Collected) -> list[str]:
    """Step 3's matrix: each standing question against each chapter, a cell naming the work
    issues whose field report answers it there and those the judge reads (`matrix_cells`), then
    the cells to read, each with its sources."""
    chapters = found.chapters()
    if not chapters:
        return ["No chapter: no work issue came back in the window."]
    cells = {(item["question"], item["chapter"]): item for item in found.matrix()}
    lines = ["| question | " + " | ".join(chapter_label(chapter) for chapter in chapters) + " |",
             "|---|" + "---|" * len(chapters)]
    for question in work_tickets.standing_fields():
        lines.append(f"| {cell(question['heading'])} | " + " | ".join(
            cell(cell_text(cells[question["name"], chapter["chapter"]])) for chapter in chapters)
            + " |")
    reading = [item for item in cells.values() if item["source"] == NEEDS_READING]
    counts = {source: sum(item["source"] == source for item in cells.values())
              for source in (FIELD_REPORT, NEEDS_READING, NO_SOURCE)}
    lines += ["", f"Cells: {counts[FIELD_REPORT]} {FIELD_REPORT}, {counts[NEEDS_READING]} "
              f"{NEEDS_READING}, {counts[NO_SOURCE]} {NO_SOURCE}. The judge writes each "
              f"{NEEDS_READING} cell's `answer` in the block's `matrix` from the pull requests, "
              "their comments and the window's transcripts; a field report's answer is taken as "
              "it stands."]
    if reading:
        lines += ["", "| cell | read |", "|---|---|"]
        lines += [f"| `{item['cell']}` | " + ", ".join(
            f"#{entry['issue']} (pull request #{entry['pull']})" for entry in item["read"]) + " |"
            for item in reading]
    return lines


def answer_lines(found: Collected) -> list[str]:
    """Step 1's part of the field reports: each standing question with each work issue's answer."""
    lines = [f"### {ANSWERS_SECTION}"]
    for question in work_tickets.standing_fields():
        entries = [(item.number, item.retro[question["name"]]) for item in found.issues
                   if question["name"] in item.retro]
        lines += ["", f"#### {question['heading']}", ""]
        lines += [f"- #{number}: {text}" for number, text in entries] or ["None."]
    return lines


def collect_lines(found: Collected) -> list[str]:
    """Step 1: what collect read, each part a `###` section."""
    window = found.window
    starts = {
        STARTED_RETRO: f"when retro #{window.since_retro} started",
        GIVEN: "as --since gives"}
    if window.since:
        lines = [f"Window: work issues closed after {window.since}, {starts[window.start]}, "
                 f"up to {window.until}."]
    else:
        lines = [f"Window: the whole history up to {window.until}; no retro has run."]
    counted = window.countdown
    if counted is not None:
        lines += ["", f"Count: {counted.count} came back ({counted.landed} landed, "
                      f"{counted.failed} failed) "
                      + (f"since #{counted.since_run} started {counted.since}" if counted.since_run
                         else "in the whole history")
                      + ", the retro countdown `retro.py due` and the greeting count."]
    previous = (found.previous or {}).get("sizes") or {}
    lines += ["", "### Sizes", ""]
    if previous:
        lines += [f"| size | this window | retro #{found.previous['retro']} |", "|---|---|---|"]
        lines += [f"| {name} | {value} | {previous.get(name, '')} |"
                  for name, value in found.sizes.items()]
    else:
        lines += ["| size | this window |", "|---|---|"]
        lines += [f"| {name} | {value} |" for name, value in found.sizes.items()]
    scored = (found.previous or {}).get("findings") or []
    if found.previous:
        lines += ["", f"### The findings of retro #{found.previous['retro']}", ""]
    if scored:
        lines += ["| finding | class | kind | outcome | issues | state | recurred |",
                  "|---|---|---|---|---|---|---|"]
        for item in scored:
            issues = ", ".join(f"#{number}" for number in item["issues"]) or "none"
            recurred = (("not scored" if item["state"] == TOO_EARLY
                         else "yes" if item["recurred"] else "no") + f" ({item['check']})"
                        if item["check"] else "no check named")
            lines.append(f"| {item['finding']}. {item['title']} | {item['class']} | "
                         f"{item['kind'] or ''} | {cell(item['outcome'])} | {issues} | "
                         f"{item['state']} | {recurred} |")
    elif found.previous:
        lines.append("None.")
    lines += class_lines(found)
    lines += ["", f"### {LANDED_SECTION}", ""]
    landed = [item for item in found.issues if item.landed]
    if landed:
        lines += ["| issue | refused deliveries | escalations | suite time | field report |",
                  "|---|---|---|---|---|"]
        for item in landed:
            suite = f"{item.suite_seconds:g} s" if item.suite_seconds is not None else "unknown"
            report = f"#{item.report_pull}" if item.report_pull else "none"
            lines.append(f"| #{item.number} {item.title} | {item.refused} | {item.escalations} | "
                         f"{suite} | {report} |")
    else:
        lines.append("None.")
    lines += ["", "### Rule checks", ""]
    for check in found.checks:
        state = (f"kept ({check.checked} checked)" if check.kept
                 else f"broken {len(check.broken)} of {check.checked}")
        if check.unknown:
            state += f"; unknown {len(check.unknown)}"
        lines.append(f"- **{check.name}**: {check.rule}: {state}")
        lines += [f"  - {item['item']}: {item['what']}" for item in check.broken]
        lines += [f"  - {item['item']} unknown: {item['what']}" for item in check.unknown]
    lines += ["", "### Metrics", "",
              f"{len(found.runs)} runs: {found.run_sources.get('landings', 0)} from the landing "
              f"pull requests, {found.run_sources.get('local', 0)} from {metrics.shown_path()}, each run "
              "once.", "", "```text", metrics.report(found.runs), "```"]
    lines += breaking_lines(found.breaking)
    lines += ["", "### Ad hoc components to promote", ""]
    if found.adhoc:
        lines += [f"Used in {se_usage.PROMOTE_SESSIONS} or more sessions since the last retro; "
                  "promote each to a tracked component (docs/go-core.md).", "",
                  "| component | sessions | uses | path |", "|---|---|---|---|"]
        lines += [f"| {c['component']} | {c['sessions']} | {c['uses']} | `{c['path']}` |"
                  for c in found.adhoc]
    else:
        lines.append("None.")
    lines += ["", "### Ad hoc scripts to promote", ""]
    if found.scripts:
        lines += [f"Run {se_usage.PROMOTE_RUNS} or more times in the window (since "
                  f"{found.window.since or 'the start of the history'}), the most-run "
                  "first; promote each that earns it to a tracked component (docs/go-core.md).", "",
                  "| script | runs | sessions | hash |", "|---|---|---|---|"]
        lines += [f"| `{s['script']}` | {s['runs']} | {s['sessions']} | `{s['hash'][:12]}` |"
                  for s in found.scripts]
    else:
        lines.append("None.")
    lines += transcript_lines(found.transcripts)
    lines += ["", *answer_lines(found)]
    lines += ["", "### Planning misses", "", "What the field reports did not deliver:", ""]
    entries = [(item.number, text) for item in found.issues for text in item.not_delivered]
    lines += [f"- #{number}: {text}" for number, text in entries] or ["None."]
    others = [item for item in found.issues if not item.landed]
    if others:
        lines += ["", "Closed without landing: " + ", ".join(
            f"#{item.number} ({'duplicate' if item.duplicate else item.state_reason})"
            for item in others) + "."]
    extra = signal_lines(found.signals) + refusal_lines(found.refusals) + cost_lines(found.costs)
    if extra:
        lines += sibling("review").demoted("\n".join(extra), 1).split("\n")
    return lines


def transcript_lines(transcripts: dict) -> list[str]:
    """The window's transcripts (`window_transcripts`): how many were read, then the script runs
    they hold, the most run first, at most se_usage's SCRIPTS_LISTED."""
    lines = ["", "### Transcripts of the window", ""]
    files = transcripts.get("files") or []
    if not files:
        return lines + ["No transcript of the window was read: the host's session store holds "
                        "none of it (`--transcripts` names others). The needs-reading cells are "
                        "read from the pull requests and their comments."]
    runs = transcripts.get("script_runs") or []
    lines += [f"{len(files)} transcripts read, {transcripts.get('events', 0)} events in the "
              f"window: {', '.join(f'`{label}`' for label in files)}.", ""]
    if not runs:
        return lines + ["No script run."]
    lines += [f"Script runs, the most run first (at most {se_usage.SCRIPTS_LISTED} of "
              f"{len(runs)}):", "", "| script | runs | sessions |", "|---|---|---|"]
    return lines + [f"| `{item['script']}` | {item['runs']} | {item['sessions']} |"
                    for item in runs[:se_usage.SCRIPTS_LISTED]]


def classes_lines(found: Collected) -> list[str]:
    """Step 4 as collect leaves it: the home order and the last retro's classes against the tree;
    the judge's classes go in the block."""
    lines = ["Home order, strongest first: " + ", ".join(HOMES) + ". A class's `home_kind` is the "
             "first of them that holds; its `home` is the file the fix changes, its `mark` a text "
             "the fix leaves there, which the tree check looks for."]
    earlier = (found.previous or {}).get("classes") or []
    if earlier:
        lines += ["", f"The classes of retro #{found.previous['retro']} against the tree:", "",
                  "| class | home | tree |", "|---|---|---|"]
        lines += [f"| {cell(item['name'])} | {item.get('home_kind') or ''} "
                  f"`{item.get('home') or ''}` | {item['tree']} |" for item in earlier]
    return lines


def draft(found: Collected) -> str:
    """The draft as the judging agent reads it: the retro template's five steps, what collect read
    filled in, then the block `read_block` parses."""
    window = found.window
    answers = template_door.show(work_tickets.STANDING_QUESTIONS, level=3,
                                 **questions())["sections"].rstrip("\n").split("\n")
    lines = [f"# Retro draft for #{window.retro}"]
    lines += step("collect", collect_lines(found))
    lines += step("timeline", timeline_lines(found))
    lines += step("matrix", matrix_lines(found))
    lines += step("answers", answers)
    lines += step("classes", classes_lines(found))
    lines += step("decisions", [])
    block = json.dumps(found.data(), indent=2, ensure_ascii=False)
    lines += ["", JUDGE_BEGIN, "## Judgment", "",
              "The judge fills what steps 2 and 3 leave open, answers every standing question, "
              "fills `findings`, `classes` and "
              f"`went_well` in the block below, then runs `retro.py file {window.retro} --draft "
              "<this file>`, which refuses a step or a question left open: a finding has `title` "
              "(five words or more), `body`, `class` (a class's `name`), `home` (the file it "
              "changes), `controversial` (true where it changes a rule, trades one metric for "
              "another, the judge is unsure, or it recurred after an earlier fix) with its `why`, "
              f"and optionally `check` (a rule check: {', '.join(RULE_CHECKS)}) and `source` "
              f"(\"{SE_SOURCE}\" where it comes from the top-level SE session's input), `cells` "
              "(the matrix cells it rests on, `<question>/<chapter>`), and for the "
              "deck `others` (how two or more outside tools or conventions solve the same problem, "
              "its decision note's What others do); every cell of `matrix` holds an `answer`: "
              f"collect fills the {FIELD_REPORT} and {NO_SOURCE} cells, the judge each "
              f"{NEEDS_READING} cell from what its `read` names (an answer, `{NONE_ANSWER}` or "
              f"`{NO_EVIDENCE} <source>`); a class has "
              f"`name`, `cause`, `fix`, `home` and `home_kind` (one of: {', '.join(HOMES)}), and "
              f"optionally {', '.join(f'`{key}`' for key in CLASS_KEYS)}; `went_well` lists what "
              "went well. Step 5 leaves the person's decisions open for the deck; the report and "
              "deck are prepared without waiting for them. This part is not posted.",
              JUDGE_END, "", BLOCK_MARKER, review.fenced(block, "yaml")]
    return template_door.stamp(TEMPLATE_NAME, "\n".join(lines) + "\n", **template_door.OWN)


def class_lines(found: Collected) -> list[str]:
    """The last retro's classes measured again: rate before against rate now, the window's
    matches of each pattern; none where it named none."""
    classes = (found.previous or {}).get("classes") or []
    if not classes:
        return []
    lines = ["", f"### The classes of retro #{found.previous['retro']}, measured again", "",
             "Rate before: the class's findings per work issue that retro closed; rate now: the "
             "work issues of this window its pattern matches (title, body, comments, field "
             "report), per issue.", "",
             "| class | status | rate before | rate now | pattern | matches | issues | limits |",
             "|---|---|---|---|---|---|---|---|"]
    for item in classes:
        issues = ", ".join(f"#{number}" for number in item.get("issues") or []) or "none"
        limits = item.get("limits")
        limits = "; ".join(limits) if isinstance(limits, list) else (limits or "")
        pattern = f"`{item['pattern'].replace('|', chr(92) + '|')}`" if "pattern" in item else "none"
        rates = [("unknown" if value is None else f"{value:g}")
                 for value in (item.get("before"), item.get("now"))]
        if "pattern" not in item:
            rates[1], issues = "no pattern", ""
        lines.append(f"| {item['name']} | {item.get('status') or ''} | {rates[0]} | {rates[1]} | "
                     f"{pattern} | {item.get('matches', '')} | {issues} | {one_line(limits)} |")
    return lines


def signal_lines(signals: dict | None) -> list[str]:
    """The session signals block (--signals); none where not asked for."""
    if signals is None:
        return []
    lines = ["", "## Session signals", ""]
    if not signals["read"]:
        lines.append(f"0 files read of {signals['given']} given: no signal was counted, which "
                     "is not zero findings.")
    else:
        lines.append(f"{signals['read']} files read of {signals['given']} given, counted by "
                     "transcript_signals.py.")
    lines.append("")
    for source in signals["sources"]:
        state = ("not found" if source.get("missing") else "nothing read" if not source["read"]
                 else f"{source['events']} events, {source['hits']} hits")
        lines.append(f"- {source['source']}: {state}")
    if signals["read"]:
        lines += ["", "| signal | total |", "|---|---|"]
        lines += [f"| {name} | {total} |" for name, total in signals["signals"].items()]
    return lines


def refusal_lines(refusals: list[dict] | None) -> list[str]:
    """The refused deliveries and declined reviews block (--refusals); none where not asked
    for."""
    if refusals is None:
        return []
    lines = ["", "## Refused deliveries and declined reviews", ""]
    if not refusals:
        return lines + ["None."]
    for item in refusals:
        pull = f" (pull request #{item['pull']})" if item["pull"] else ""
        where = "inside" if item["inside"] else "outside"
        lines.append(f"- #{item['issue']} {item['kind']}{pull}: {item['link']}; author "
                     f"association {item['association']}, {where} the fleet")
        lines += [f"  {line}".rstrip() for line in item["text"].rstrip("\n").splitlines()]
    return lines


def finding_basics(given: dict, index: int, fields: tuple[str, ...]) -> tuple[str, list[str]]:
    """Finding `index`'s name and what keeps its shared parts from being complete: a field not
    in `fields`, a title of fewer than TITLE_WORDS words, no body."""
    title = review.words(given.get("title"))
    name = f'finding {index} ("{title}")' if title else f"finding {index}"
    problems = [f"{name} has the unknown field {extra}"
                for extra in sorted(set(given) - set(fields))[:1]]
    if len(title.split()) < TITLE_WORDS:
        problems.append(f"{name} needs a title of {TITLE_WORDS} words or more that names the fix")
    if not review.words(given.get("body")):
        problems.append(f"{name} has no body")
    return name, problems


def class_key_problems(given: dict, name: str) -> list[str]:
    """What is wrong with a class's optional keys (CLASS_KEYS): a status that is no text, a
    pattern that is no regular expression, limits that are neither a text nor a list of texts."""
    problems: list[str] = []
    if "status" in given and not (isinstance(given["status"], str) and given["status"].strip()):
        problems.append(f"{name}: status is a text")
    if "pattern" in given:
        pattern = given["pattern"]
        if not (isinstance(pattern, str) and pattern):
            problems.append(f"{name}: pattern is a regular expression, as a text")
        else:
            try:
                re.compile(pattern)
            except re.error as error:
                problems.append(f"{name}: pattern is no regular expression ({error})")
    if "mark" in given and not (isinstance(given["mark"], str) and given["mark"].strip()):
        problems.append(f"{name}: mark is a text the fix leaves in its home")
    if "limits" in given:
        limits = given["limits"]
        if not (isinstance(limits, str) or (isinstance(limits, list)
                                            and all(isinstance(entry, str) for entry in limits))):
            problems.append(f"{name}: limits is a text or a list of texts")
    return problems


def judgment_problems(block: dict) -> list[str]:
    """What keeps the judgment in `block` from being complete; none where it is."""
    problems: list[str] = []
    lists = {name: block.get(name) for name in JUDGMENT}
    for name, value in lists.items():
        if not isinstance(value, list):
            problems.append(f"`{name}` is not a list")
    if problems:
        return problems
    classes: dict[str, str] = {}
    for index, given in enumerate(lists["classes"], 1):
        if not isinstance(given, dict):
            problems.append(f"class {index} is not an object with {', '.join(CLASS_FIELDS)}")
            continue
        extra = sorted(set(given) - set(CLASS_FIELDS) - set(CLASS_KEYS))
        name = review.words(given.get("name"))
        if extra:
            problems.append(f"class {index} has the unknown field {extra[0]}")
        problems += class_key_problems(given, f'class "{name}"' if name else f"class {index}")
        if not name:
            problems.append(f"class {index} has no name")
        else:
            problems += [f'class "{name}" has no {key}' for key in ("cause", "fix", "home")
                         if not review.words(given.get(key))]
            if review.words(given.get("home_kind")) not in HOMES:
                problems.append(f'class "{name}": home_kind is the first of the home order that '
                                f"holds: {', '.join(HOMES)}")
        classes[name] = review.words(given.get("fix"))
    cells = {item.get("cell") for item in block.get("matrix") or [] if isinstance(item, dict)}
    recurred = {item.get("check") for item in ((block.get("previous") or {}).get("findings") or [])
                if isinstance(item, dict) and item.get("recurred")}
    for index, given in enumerate(lists["findings"], 1):
        if not isinstance(given, dict):
            problems.append(f"finding {index} is not an object with {', '.join(FINDING_FIELDS)}")
            continue
        name, found = finding_basics(given, index, FINDING_FIELDS)
        problems += found
        kind = review.words(given.get("class"))
        if not kind:
            problems.append(f"{name} has no class")
        elif kind not in classes:
            problems.append(f'{name} names the class "{kind}", which `classes` does not')
        home = review.words(given.get("home"))
        if not home:
            problems.append(f"{name} has no home: the file it changes")
        controversial = given.get("controversial", False)
        if not isinstance(controversial, bool):
            problems.append(f"{name}: controversial is true or false")
        if given.get("source") not in (None, SE_SOURCE):
            problems.append(f'{name}: source is "{SE_SOURCE}" (SE\'s input) or left out')
        named = given.get("cells")
        if not isinstance(named, list) or not named:
            problems.append(f"{name} names no cells: `cells` lists the matrix cells it rests on "
                            "(`<question>/<chapter>`)")
        else:
            problems += [f"{name} names the cell {entry}, which `matrix` does not hold"
                         for entry in named if entry not in cells][:1]
        check = review.words(given.get("check"))
        if check and check not in RULE_CHECKS:
            problems.append(f'{name} names the check "{check}", which is no rule check '
                            f"({', '.join(RULE_CHECKS)})")
        if home == RULE_BOOK and controversial is not True:
            problems.append(f"{name} changes a rule (its home is the rule book), so it is "
                            "controversial, with its why")
        elif check and check in recurred and controversial is not True:
            problems.append(f'{name} names the check "{check}", which recurred after the '
                            "previous retro's fix, so it is controversial, with its why")
        elif controversial is True and not review.words(given.get("why")):
            problems.append(f"{name} is controversial without a why")
    if not [entry for entry in lists["went_well"] if review.words(entry)]:
        problems.append("`went_well` is empty: record what went well")
    return problems + cell_problems(block)


def is_object(value: object) -> bool:
    """Whether a judged block's data is an object, the only data the judgment adapters check
    (templates/retro-judgment.md, templates/overhaul-judgment.md)."""
    return isinstance(value, dict)


def adapter_problems(name: str, text: str) -> list[str]:
    """What SE's adapter template `name` refuses in `text`, each without the `<name>: ` every
    adapter's finding opens with."""
    return [finding["fix"].removeprefix(f"{name}: ")
            for finding in template_door.refusals(template_door.check(text, template=name, **template_door.OWN))]


def judged(text: str, number: int, filed: bool = False) -> dict:
    """The block of the draft `text`, its judgment checked, unless `filed` (a retro doc already
    filed, whose judgment was checked when it was, read back by the next collect); every refusal
    is raised before anything is written."""
    block = read_block(text)
    if block is None:
        raise QueueError(f"The draft has no {BLOCK_MARKER} block: write it with retro.py collect "
                         f"{number} --out FILE")
    retro = (block.get("window") or {}).get("retro")
    if retro != number:
        raise QueueError(f"The draft is retro #{retro}'s, not #{number}'s")
    problems = [] if filed else adapter_problems(JUDGMENT_TEMPLATE, text)
    if problems:
        raise QueueError(f"The judgment of retro #{number} is not complete, so nothing was "
                         "written: " + "; ".join(problems))
    findings = []
    for index, given in enumerate(block.get("findings") or [], 1):
        if not isinstance(given, dict):
            continue
        controversial = given.get("controversial") is True
        findings.append({"finding": index, **{key: given[key] for key in FINDING_FIELDS
                                              if key in given},
                         "controversial": controversial,
                         "kind": DECISION if controversial else WORK})
    return {**block, "findings": findings}


def facts_of(text: str, marker: str = BLOCK_MARKER,
             judge: tuple[str, str] = (JUDGE_BEGIN, JUDGE_END)) -> str:
    """The draft's facts: its text between the title and the block under `marker`, without the
    judging note between `judge`'s markers, its headings two levels down, under the report's
    "The facts"."""
    head = text[:text.rfind(marker)]
    head = re.sub(rf"{re.escape(judge[0])}.*?{re.escape(judge[1])}", "", head,
                  flags=re.DOTALL)
    lines = head.strip().splitlines()
    if lines and lines[0].startswith("# "):
        lines = lines[1:]
    return review.demoted("\n".join(lines)).strip()


def steps_text(text: str) -> str:
    """The draft `text` without its block: the document of the retro template it is."""
    return text[:text.rfind(BLOCK_MARKER)] if BLOCK_MARKER in text else text


def steps_of(text: str) -> dict:
    """The draft `text` read as a document of the retro template: its five steps and the answers
    to the standing questions, by field (template_door.parse)."""
    return template_door.parse(TEMPLATE_NAME, steps_text(text), **retro_where(text))


def steps_problems(text: str) -> list[str]:
    """What keeps the draft `text` from holding every step the retro template requires, the
    steps and each answer to the standing questions among them; none where it does."""
    found = template_door.check(steps_text(text), template=TEMPLATE_NAME, **retro_where(text))
    return [finding["fix"] for finding in template_door.refusals(found)]


STEP_COMMENT = re.compile(r"\s*<!-- ([a-z_]+): [^\n]*?-->")
NUMBERED = re.compile(r"## \d+\.\s+(.+?)\s*$")


def current_form(text: str) -> str | None:
    """The draft `text` laid out as the retro template is now, where only its step headings differ:
    each `## ` section whose first line is a field's comment (`<!-- <field>: -->`) takes that
    field's heading, and a numbered step the template no longer has (an older template's field
    feedback) moves, under a `### ` heading of its title, to the top of the next step. None where
    nothing changes or a step it would move has no next step to go to."""
    cut = min((index for index in (text.find(JUDGE_BEGIN), text.find(BLOCK_MARKER)) if index >= 0),
              default=len(text))
    headings = {field["name"]: field["heading"] for field in retro_fields()}
    out, carry = [], ""
    for section in re.split(r"(?m)^(?=## )", text[:cut]):
        title, newline, rest = section.partition("\n")
        comment = STEP_COMMENT.match(rest) if section.startswith("## ") else None
        if comment is None:
            out.append(section)
        elif comment[1] in headings:
            end = comment.end()
            moved = f"\n\n{carry.rstrip()}\n" if carry else ""
            out.append(f"## {headings[comment[1]]}{newline}{rest[:end]}{moved}{rest[end:]}")
            carry = ""
        elif NUMBERED.match(title):
            carry += f"### {NUMBERED.match(title)[1]}\n\n{rest[comment.end():].strip()}\n\n"
        else:
            out.append(section)
    converted = "".join(out) + text[cut:]
    return None if carry or converted == text else converted


def draft_path(tracker: str, number: int, home: Path | None = None) -> Path:
    """Retro `number`'s draft at its one known path on this machine: DRAFTS under the home, the
    tracker's `<owner>/<repo>`, then `retro-<number>.md`."""
    names = work_tickets.owner_repo(tracker)
    return (home or Path.home()) / DRAFTS / names["owner"] / names["repo"] / f"retro-{number}.md"


def read_draft(path: Path | None, tracker: str, number: int, command: str) -> tuple[Path, str]:
    """The draft `command` reads: `path`, else its known path (`draft_path`), in the current
    template's form (`current_form`), saying so where it converted it; refused, naming the
    command that writes it, where there is none."""
    path = path or draft_path(tracker, number)
    if not path.is_file():
        raise QueueError(f"retro.py {command}: no draft of retro #{number} at {path}; write it "
                         f"with `retro.py collect {number}` (it writes there), or pass --draft")
    text = work_tickets.read_file(path, "the retro draft")
    if not template_door.INPUTS_PATTERN.search(text) and steps_problems(text):
        converted = current_form(text)
        if converted is not None and not steps_problems(converted):
            print(f"retro.py {command}: the draft {path} follows an older retro template; read "
                  f"it in the current form (templates/{TEMPLATE_NAME}.md)")
            return path, converted
    return path, text


def class_key_lines(keys: dict) -> list[str]:
    """A class's optional keys as the report shows them; none without."""
    lines = []
    if "status" in keys:
        lines.append(f"Status: {keys['status'].strip()}")
    if "pattern" in keys:
        lines.append(f"Pattern: `{keys['pattern']}`")
    if "limits" in keys:
        limits = keys["limits"]
        lines.append("Limits: " + ("; ".join(entry.strip() for entry in limits)
                                   if isinstance(limits, list) else limits.strip()))
    if "mark" in keys:
        lines.append(f"Mark: `{keys['mark'].strip()}`")
    return ["", *lines] if lines else []


def judged_classes(block: dict, root: Path | None) -> list[dict]:
    """The judged classes, strongest home first (HOMES), each with its findings and its state
    against the tree at `root` (`tree_state`), OPEN where no tree is given."""
    rows = []
    for entry in block["classes"]:
        name = entry["name"].strip()
        rows.append({**entry, "name": name,
                     "findings": [item for item in block["findings"]
                                  if item["class"].strip() == name],
                     "tree": tree_state(root, entry) if root is not None else OPEN})
    return sorted(rows, key=lambda row: HOMES.index(row["home_kind"].strip()))


def judged_class_lines(classes: list[dict], block: dict, named_only: bool = False) -> list[str]:
    """Step 4 as the report and the deck show it: each judged class (`judged_classes`) with its cause,
    fix, home and state against the tree and its findings, each with its kind; then what went well.
    `named_only` (the deck's, whose decision chapters hold each finding) names each finding by its
    number and title alone."""
    lines = []
    for row in classes:
        lines += ["", f"#### {row['name']} ({len(row['findings'])})", "",
                  f"Cause: {one_line(row['cause'])}", "", f"Fix: {row['fix'].strip()}", "",
                  f"Home: {row['home_kind'].strip()} (home {HOMES.index(row['home_kind'].strip()) + 1} "
                  f"of {len(HOMES)}), `{row['home'].strip()}`; tree: {row['tree']}",
                  *class_key_lines({key: row[key] for key in CLASS_KEYS if key in row}), ""]
        if named_only:
            lines += ["Findings, each a decision at the end: " + "; ".join(
                f"{item['finding']}. {item['title'].strip()}" for item in row["findings"]) + "."]
            continue
        for item in row["findings"]:
            kind = (f"{DECISION}, for the owner's decision list: {item['why'].strip()}"
                    if item["kind"] == DECISION else f"{WORK}, for SE to bundle")
            check = f"; check `{item['check']}`" if item.get("check") else ""
            lines += [f"- **{item['finding']}. {item['title'].strip()}** ({kind}; home "
                      f"`{item['home'].strip()}`{check})",
                      "  " + "\n  ".join(item["body"].strip().splitlines())]
    if not classes:
        lines += ["", "None."]
    lines += ["", "#### What went well", ""]
    lines += [f"- {entry.strip()}" for entry in block["went_well"] if review.words(entry)]
    return lines


def report(block: dict, number: int, doc: str | None, url: str, sha: str, text: str,
           root: Path | None = None, blessed: bool = False) -> str:
    """The retro's report proper: the five draft steps, each judged class and finding, and a link
    to the committed retro doc `doc` at commit `sha` (`url`), which holds the facts and block the
    next collect reads; where no commit holds the draft (`doc` None), the drafted facts
    themselves, the block following in its own comments (`block_parts`)."""
    drafted = steps_of(text)
    classes = judged_classes(block, root)
    lines = judged_class_lines(classes, block)
    work = [item["finding"] for item in block["findings"] if item["kind"] == WORK]
    decisions = [item["finding"] for item in block["findings"] if item["kind"] == DECISION]
    still = [row["name"] for row in classes if row["tree"] == OPEN]
    reference = finding_reference("retro", number)
    decided = [str(drafted.get("decisions") or "").strip(),
               "Open classes: " + (", ".join(still) or "none") + ".",
               ("The retro is blessed and closes with this report; the filing gate is open. "
                "Finding outcomes remain independently tracked. SE " if blessed else
                "The report is in; the retro stays open until every finding has an outcome. SE ") +
               f"files each accepted {WORK} finding with `work_tickets.py file --finding "
               f"{number}:<k>`, and records a declined or merged finding with `retro.py outcome "
               f"{number}:<k>`. Each filed work issue names `{reference}` so the next retro can "
               f"score it. The {WORK} findings are {', '.join(map(str, work)) or 'none'}; the "
               f"{DECISION} findings are "
               + (", ".join(map(str, decisions)) or "none") + "."]
    fields = {
        "collect": (f"The facts (sizes, landed issues, rule checks, metrics, the field reports' "
                    f"answers and what they did not deliver, the last retro's classes measured "
                    f"again) and the block the next retro reads are in the committed retro doc "
                    f"[{doc}]({url}), at {sha[:12]}." if doc
                    else (drafted.get("collect") or "None.")),
        "timeline": drafted.get("timeline") or "None.",
        "matrix": "\n".join([str(drafted.get("matrix") or "None."), *read_cell_lines(block)]),
        "answers": drafted.get("answers") or "None.",
        "classes": "\n".join(lines).strip(),
        "decisions": "\n\n".join(part for part in decided if part),
    }
    body = template_door.render(TEMPLATE_NAME, fields, inputs=text, **retro_where(text))
    return (f"{REPORT_MARKER}\n# Retro #{number}: the report\n\n{body.rstrip()}\n"
            + (f"\n{doc_marker(sha, doc)}\n" if doc else ""))


def read_cell_lines(block: dict) -> list[str]:
    """The answers the judge wrote into the matrix's needs-reading cells, one line each, as the
    report shows them below the drafted matrix; none where no cell needed reading."""
    read = [item for item in block.get("matrix") or []
            if isinstance(item, dict) and item.get("source") == NEEDS_READING]
    if not read:
        return []
    return ["", "The cells read, as the judge answered them:", ""] + [
        f"- `{item.get('cell')}`: {one_line(str(item.get('answer') or ''))}" for item in read]


def finding_reference(kind: str, number: int, finding: str = "<k>") -> str:
    """How a work issue names finding `finding` of retro or overhaul `number` (`kind`), the message
    FINDING_TEMPLATE; the reports give `<k>` for the finding SE fills in."""
    return sibling("interfaces").write(FINDING_TEMPLATE, {"kind": kind, "number": str(number),
                                                          "finding": str(finding)})


def doc_marker(sha: str, path: str) -> str:
    """The line that links the retro doc at `path` in commit `sha`, the message DOC_TEMPLATE."""
    return sibling("interfaces").write(DOC_TEMPLATE, {"sha": sha, "path": path})


def parts(text: str, number: int, limit: int = COMMENT_LIMIT) -> list[str]:
    """`text` as the comments that post it: itself where it fits in `limit` characters, else
    numbered parts, cut at line ends (a longer line within it), each labelled `Part k of n`;
    nothing is left out but the report's markers (REPORT_MARKER and the template's), so no part
    is taken for a whole report: `file` checked the whole before it cut it."""
    if len(text) <= limit:
        return [text]
    unmarked = {REPORT_MARKER, template_door.FLEET_MARKER}
    text = "".join(line for line in text.splitlines(keepends=True)
                   if line.strip() not in unmarked
                   and not template_door.TEMPLATE_MARKER_PATTERN.fullmatch(line.rstrip("\n")))
    size = limit - PART_ROOM
    chunks = [""]
    for line in text.splitlines(keepends=True):
        while line:
            if chunks[-1] and len(chunks[-1]) + len(line) > size:
                chunks.append("")
            room = size - len(chunks[-1])
            chunks[-1], line = chunks[-1] + line[:room], line[room:]
    total = len(chunks)
    labels = [sibling("interfaces").write(PART_TEMPLATE, {"index": str(index), "total": str(total),
                                                          "number": str(number)})
              for index in range(1, total + 1)]
    return [f"{chunk.rstrip(chr(10))}\n\n{label}\n" for chunk, label in zip(chunks, labels)]


def committed_doc(root: Path, draft: Path, text: str, ref: str) -> tuple[str, str] | None:
    """(the draft's path in the checkout, the commit of `ref`) where `ref` holds the draft as
    `text` reads; None otherwise, and the report then carries the facts and the block itself."""
    try:
        doc = draft.resolve().relative_to(root.resolve()).as_posix()
    except ValueError:
        return None
    sha = work_tickets.checked_git(root, "rev-parse", f"{ref}^{{commit}}").strip()
    shown = work_tickets.run_git(root, "show", f"{sha}:{doc}")
    if shown.returncode != 0 or shown.stdout.replace("\r\n", "\n") != text.replace("\r\n", "\n"):
        return None
    return doc, sha


def block_parts(text: str, limit: int | None = None) -> list[str]:
    """The draft's block as the comments that post it on the retro issue, where no commit holds
    the draft: its JSON on one line, cut into pieces that fit `limit` (COMMENT_LIMIT), each under
    its BLOCK_PART line in a fence longer than any backtick run it holds."""
    data = json.dumps(read_block(text), ensure_ascii=False, separators=(",", ":"))
    size = (limit or COMMENT_LIMIT) - PART_ROOM - 2 * 20
    pieces = [data[start:start + size] for start in range(0, len(data), size)] or [""]
    comments = []
    for index, piece in enumerate(pieces, 1):
        fence = "`" * max(3, 1 + max((len(run) for run in re.findall(r"`+", piece)), default=0))
        comments.append(f"{BLOCK_PART.format(index=index, total=len(pieces))}\n{fence}json\n"
                        f"{piece}\n{fence}\n")
    return comments


def embedded_block(texts: list[str]) -> dict | None:
    """The block the last complete run of BLOCK_PART comments in `texts` holds; None where none."""
    found, run = None, []
    for text in texts:
        for match in BLOCK_PART_PATTERN.finditer(text.replace("\r\n", "\n")):
            index, total = int(match[1]), int(match[2])
            run = [match[4]] if index == 1 else run + [match[4]] if len(run) == index - 1 else []
            if run and len(run) == total:
                found, run = "".join(run), []
    if found is None:
        return None
    try:
        data = json.loads(found)
    except json.JSONDecodeError as error:
        raise QueueError(f"The {BLOCK_PART.split(' {')[0]} comments do not join into JSON: "
                         f"{error}") from error
    return data if isinstance(data, dict) else None


def doc_url(repo: str, sha: str, doc: str) -> str:
    host = work_tickets.repo_host(repo) or "github.com"
    return "https://" + f"{host}/{work_tickets.api_repo(repo)}/blob/{sha}/{doc}"


def git_show(root: Path):
    """A reader of `<sha>:<path>` from the checkout at `root`: the text, None where it has none."""
    def show(sha: str, path: str) -> str | None:
        shown = work_tickets.run_git(root, "show", f"{sha}:{path}")
        return shown.stdout if shown.returncode == 0 else None
    return show


def posted_block(texts: list[str], number: int, show) -> dict | None:
    """The judged block of filed retro `number`: from the retro doc the last of `texts` (its
    body and comments) links (DOC_MARKER), read with `show(sha, path)`, else from the block
    comments posted on the issue (`embedded_block`); None where neither is there."""
    links = [match for text in texts for match in DOC_PATTERN.finditer(text)]
    if not links:
        data = embedded_block(texts)
        if data is None:
            return None
        fenced = json.dumps(data, ensure_ascii=False, indent=1)
        fence = "`" * max(3, 1 + max((len(run) for run in re.findall(r"`+", fenced)), default=0))
        return judged(f"{BLOCK_MARKER}\n{fence}json\n{fenced}\n{fence}\n", number, filed=True)
    sha, doc = links[-1][1], links[-1][2]
    text = show(sha, doc)
    if text is None:
        raise QueueError(f"Retro #{number}'s report links {doc} at {sha[:12]}, which the checkout "
                         "does not hold: run work_tickets.py sync and read again")
    return judged(text, number, filed=True)


def file_steps(tracker: str, number: int, comments: list[str], findings: int,
               what: str = "retro") -> Plan:
    """The writes for the report of run `number` of kind `what` (RUN_KINDS): its parts, then its
    state, which opens `file --finding` for its findings. The kind's filing rule is issue_kinds
    KINDS' `report_blesses`: a retro's report is in report state until
    its blessing (`bless`) or its last outcome; an overhaul's report is its blessing, so it holds
    no filing from then on, and it stays open for its findings until the last outcome closes it
    (`record_outcome`); a report with no finding is done at once and closes the run."""
    if what not in RUN_KINDS:
        raise ValueError(f"{what!r} is no run kind ({', '.join(RUN_KINDS)})")
    blesses = sibling("issue_kinds").KINDS[what].report_blesses
    issues = work_tickets.owner_repo(tracker)
    posts = tuple(Step("comment_issue", "add_issue_comment", {
        **issues, "issue_number": number, "body": comment},
        note=f"Part {index} of {len(comments)}: post the parts in order" if len(comments) > 1
        else "") for index, comment in enumerate(comments, 1))
    close = Step("close_issue", "issue_write", {
        **issues, "method": "update", "issue_number": number,
        "state": "closed", "state_reason": "completed"})
    if blesses and findings:
        posts += (Step("comment_issue", "add_issue_comment", {
            **issues, "issue_number": number,
            "body": (report_state_comment("blessed", findings) + "\n"
                     f"The report is in and blesses the overhaul; the filing gate is open. File "
                     f"each of its {findings} findings with `work_tickets.py file --finding "
                     f"{number}:<k>`, or record it with `retro.py outcome`; the last outcome "
                     "closes it.")}),)
        return Plan(f"the report of {what} #{number}", posts)
    posts += (Step("comment_issue", "add_issue_comment", {
        **issues, "issue_number": number,
        "body": (report_state_comment("report", findings) + "\n"
                 f"The report is in; record an outcome for each of its {findings} findings.")}),)
    if findings == 0:
        posts += (
            Step("comment_issue", "add_issue_comment", {
                **issues, "issue_number": number,
                "body": report_state_comment("done", findings)}), close)
    return Plan(f"the report of {what} #{number}", posts)


def issue_actions(root: Path, tracker: str, door) -> dict:
    """Run issue writes through the same GitHub door used to read the retro state."""
    if isinstance(door, ToolDoor):
        def relay(tool: str):
            return lambda arguments, _: door.door.ask(
                tool, {key: value for key, value in arguments.items()
                      if key not in ("owner", "repo")})
        return {"comment_issue": relay("add_issue_comment"), "close_issue": relay("issue_write")}
    return work_tickets.tracker_actions(root, tracker)


def record_outcome(root: Path, tracker: str, reference: FindingRef, outcome: str, value: str,
                   door=None) -> None:
    """Record one finding outcome on its report-in run, a retro or an overhaul (RUN_KINDS),
    closing it after the last outcome."""
    door = door if door is not None else work_tickets.filing_door(root, tracker)
    if door is None:
        print(f"Record the outcome on run #{reference.run}: post "
              f"`{outcome_comment(reference.finding, outcome, value)}`; when every finding has an "
              "outcome, post its done state marker and close it. Run `retro.py due` afterwards.")
        return
    comments = door.comments(reference.run)
    if getattr(door, "missing", []):
        raise QueueError(f"retro.py outcome: GitHub comments for run #{reference.run} are "
                         "missing; read them before recording an outcome")
    state = filing_state(comments)
    run_issue = door.issue(reference.run)
    if not run_issue:
        raise QueueError(f"retro.py outcome: run issue #{reference.run} does not exist")
    kind = run_kind_of(issue_of(run_issue))
    if kind is None:
        raise QueueError(f"retro.py outcome: #{reference.run} is no run of "
                         f"{' or '.join(RUN_KINDS)}")
    run = f"{kind.name} #{reference.run}"
    issue_open = str(run_issue.get("state") or "").lower() == "open"
    if state.findings is None:
        raise QueueError(f"retro.py outcome: {run} is still running; its report "
                         "must be in before recording outcomes")
    if reference.finding > state.findings:
        raise QueueError(f"retro.py outcome: finding {reference.finding} is not in "
                         f"{run}'s report (1..{state.findings})")
    if outcome == "issue":
        issue_number = int(value)
        work_issue = door.issue(issue_number)
        if not work_issue:
            raise QueueError(f"retro.py outcome: work issue #{issue_number} does not exist")
        labels = {label.lower() for label in label_names(work_issue)}
        if (str(work_issue.get("state") or "").lower() != "open" or "work" not in labels
                or not any(int(match[1]) == reference.run
                           and int(match[2]) == reference.finding
                           for match in kind.reference.finditer(str(work_issue.get("body") or "")))):
            raise QueueError(f"retro.py outcome: #{issue_number} must be an open work issue that "
                             f"names `{run} finding {reference.finding}`")
    if outcome == "merged":
        target = int(value)
        if target == reference.finding or target > state.findings:
            raise QueueError(f"retro.py outcome: finding {reference.finding} must merge into a "
                             f"different finding in 1..{state.findings}")
    desired = (outcome, value)
    previous = state.outcomes.get(reference.finding)
    if previous is not None and previous != desired:
        raise QueueError(f"retro.py outcome: finding {reference.finding} already has outcome "
                         f"{previous[0]} {previous[1]!r}")
    issues = work_tickets.owner_repo(tracker)
    steps = []
    outcomes = dict(state.outcomes)
    if previous is None:
        steps.append(Step("comment_issue", "add_issue_comment", {
            **issues, "issue_number": reference.run,
            "body": outcome_comment(reference.finding, outcome, value)}))
        outcomes[reference.finding] = desired
    complete = len(outcomes) == state.findings
    if complete:  # a blessed run still open (an overhaul) closes on its last outcome too
        if state.marker_phase not in ("done", "blessed"):
            steps.append(Step("comment_issue", "add_issue_comment", {
                **issues, "issue_number": reference.run,
                "body": report_state_comment("done", state.findings)}))
        if issue_open:
            steps.append(Step("close_issue", "issue_write", {
                **issues, "method": "update", "issue_number": reference.run,
                "state": "closed", "state_reason": "completed"}))
    if not steps:
        print(f"{run[0].upper()}{run[1:]} finding {reference.finding} already has this outcome")
        return
    plan = Plan(f"record {run} finding {reference.finding}'s outcome",
                tuple(steps), (f"{run} is done and closed" if complete and issue_open
                               else f"{run} stays blessed; filing gate open"
                               if state.marker_phase == "blessed" else
                               f"{run} is done and closed" if complete
                               else f"{run} remains open for its other findings"))
    if not isinstance(door, (ToolDoor, GhDoor)):
        print("gh is not signed in, so the session runs these GitHub steps with its GitHub tools:")
        print(plan.text())
        return
    work_tickets.run_plan(plan, issue_actions(root, tracker, door))
    print(plan.then)


PROFILE_PATH = "user-profile-path"  # the public list's label of a user's home folder


def masked(root: Path, text: str) -> str:
    """`text` as a draft may show it: the home folder and every user's home folder as `~`, and
    each term of the public check's
    lists (the public list, and the local list of `root` where it holds one) as `<label>`
    (public_check.py `redact`). A field report quotes the paths and addresses of the machine it ran
    on; the draft repeats none of them."""
    home = str(Path.home())
    if home.strip("/\\"):
        text = re.sub(rf"{re.escape(home)}(?![\w.-])", "~", text)
        text = re.sub(rf"{re.escape(json.dumps(home)[1:-1])}(?![\w.-])", "~", text)
    check = sibling("public_check")
    for pattern in check.GENERIC_PATTERNS:  # a generic one too, such as /home/user: still local
        if pattern.label == PROFILE_PATH:
            text = pattern.regex.sub("~", text)
    try:
        local = check.load_local(root)
    except check.SetupError as error:
        raise QueueError(f"retro.py: {error}") from error
    patterns = [pattern for pattern in check.GENERIC_PATTERNS
                if local is None or pattern.label not in local.off]
    return check.redact(text, patterns + list(local.terms if local is not None else []))


def public_draft(root: Path, text: str) -> None:
    found = template_door.private_findings(TEMPLATE_NAME, "", text, root, **template_door.OWN)
    if found:
        raise QueueError("The retro draft contains private material; nothing was written or posted. "
                         "Remove it from the draft and repeat the command: "
                         + "; ".join(f"{item['field']}: {item['fix']}" for item in found))


def prepared_report(args: argparse.Namespace, root: Path, tracker: str,
                    link_doc: bool = True) -> tuple[dict, str, list[str], str | None, str]:
    draft, text = read_draft(args.draft, tracker, args.retro, args.command)
    public_draft(root, text)
    block = judged(text, args.retro)
    open_steps = steps_problems(text)
    if open_steps:
        raise QueueError(f"The draft of retro #{args.retro} leaves a step of the retro template "
                         f"(templates/{TEMPLATE_NAME}.md) open, so nothing was written: "
                         + "; ".join(open_steps))
    linked = committed_doc(root, draft, text, work_tickets.integration_ref(root)) if link_doc else None
    doc, sha = linked if linked else (None, "")
    url = doc_url(work_tickets.remote_repo(root) or tracker, sha, doc) if doc else ""
    posted = report(block, args.retro, doc, url, sha, text, root, blessed=args.command == "bless")
    refused = [finding["fix"] for finding in template_door.refusals(
        template_door.check(posted, template=TEMPLATE_NAME, **retro_where(text)))]
    if refused:
        raise QueueError(f"The report of retro #{args.retro} breaks the retro template, so nothing "
                         "was written: " + "; ".join(refused))
    comments = parts(posted, args.retro) + ([] if doc else block_parts(text))
    for comment in comments:
        public_draft(root, comment)
    return block, text, comments, doc, sha


def run_file(args: argparse.Namespace) -> int:
    root = work_tickets.worktree_root(args.worktree)
    tracker = work_tickets.resolve_repo(root, args.repo)
    block, _, comments, doc, sha = prepared_report(args, root, tracker)
    steps = file_steps(tracker, args.retro, comments, len(block["findings"]))
    door = work_tickets.filing_door(root, tracker)
    if door is None:
        print("gh is not signed in, so the session runs these GitHub steps with its GitHub tools:")
        print(steps.text())
    else:
        checked(door, args.retro, "retro.py file")
        work_tickets.run_plan(steps, issue_actions(root, tracker, door))
        status = ("; no findings, so it is done and closed" if not block["findings"]
                  else "; the retro remains open for finding outcomes")
        print(f"Posted the report of retro #{args.retro}{status}")
    sizes = ", ".join(f"{len(comment)}" for comment in comments)
    print(f"Retro #{args.retro}: the report in {len(comments)} comment(s) of {sizes} characters "
          f"(limit {COMMENT_LIMIT}), "
          + (f"linking {doc} at {sha[:12]} for the facts and the block" if doc
             else "carrying the facts and the block itself, as no commit holds the draft"))
    kinds = [item["kind"] for item in block["findings"]]
    print(f"Retro #{args.retro}: {kinds.count(WORK)} {WORK} and {kinds.count(DECISION)} "
          f"{DECISION} finding(s); SE records an outcome for each after the report is in")
    return 0


def bless(args: argparse.Namespace, deadline: float) -> int:
    root = work_tickets.worktree_root(args.worktree)
    tracker = work_tickets.resolve_repo(root, args.repo)
    block, text, comments, _, _ = prepared_report(args, root, tracker, link_doc=False)
    door = work_tickets.filing_door(root, tracker)
    if door is None:
        raise QueueError("bless needs a signed-in GitHub door to finish in one call; "
                         "run `gh auth login`, then repeat this bless command")
    issue = door.issue(args.retro)
    if not issue:
        raise QueueError(f"bless: #{args.retro} does not exist; nothing was written")
    checked(door, args.retro, "retro.py bless")
    given = door.comments(args.retro)
    if getattr(door, "missing", []):
        raise QueueError(f"bless: retro #{args.retro}'s issue or comments are missing; "
                         "nothing was written")
    digest = hashlib.sha256(text.encode("utf-8")).hexdigest()
    marker = (report_state_comment("blessed", len(block["findings"])) + "\n"
              f"<!-- se:retro-blessed sha256={digest} -->\n"
              "Blessed: the filing gate is open. Finding outcomes are tracked separately.")
    approvals = [item for item in given if BLESSED_DRAFT.search(str(item.get("body") or ""))]
    if approvals and approvals[-1].get("body") != marker:
        raise QueueError(f"bless: retro #{args.retro} was blessed with a different draft; "
                         "restore that answered draft before retrying")
    closed = str(issue.get("state") or "").lower() == "closed"
    if closed and not approvals and filing_state(given).phase == "done":
        print(f"Retro #{args.retro}: its report closed it with no findings; it is done and the "
              "filing gate is open.")
        return 0
    if closed and not approvals:
        raise QueueError(f"bless: retro #{args.retro} is already closed without this blessing; "
                         "nothing was written")
    # Resume the same approved report after a partial write, including a lost API response.
    written = [str(item.get("body") or "") for item in given]
    pending = iter(written[written.index(marker) + 1:] if approvals else [])
    remaining = []
    for comment in comments:
        if not any(item == comment for item in pending):
            remaining.append(comment)
    report_steps = tuple(Step("comment_issue", "add_issue_comment", {
        **work_tickets.owner_repo(tracker), "issue_number": args.retro, "body": comment})
        for comment in remaining)
    approval_step = Step("comment_issue", "add_issue_comment", {
        **work_tickets.owner_repo(tracker), "issue_number": args.retro, "body": marker})
    close_step = Step("close_issue", "issue_write", {
        **work_tickets.owner_repo(tracker), "method": "update", "issue_number": args.retro,
        "state": "closed", "state_reason": "completed"})
    steps = (() if approvals else (approval_step,)) + report_steps + (() if closed else (close_step,))
    actions = issue_actions(root, tracker, door)
    for step in steps:
        if time.monotonic() >= deadline:
            raise QueueError("bless reached its one-minute budget; repeat the same command "
                             "to resume without reposting completed steps")
        work_tickets.run_plan(Plan(f"bless retro #{args.retro}", (step,)), actions)
    current = door.issue(args.retro)
    state = filing_state(door.comments(args.retro))
    if (str((current or {}).get("state") or "").lower() != "closed"
            or state.marker_phase != "blessed" or getattr(door, "missing", [])):
        raise QueueError(f"bless: retro #{args.retro}'s closure or blessing did not read back; "
                         "repeat this command to resume")
    print(f"Retro #{args.retro}: blessed and closed; filing gate open. "
          f"{len(block['findings'])} finding outcome(s) remain independently tracked.")
    return 0


def run_bless(args: argparse.Namespace) -> int:
    deadline = time.monotonic() + BLESS_SECONDS
    processes = work_tickets.process_door
    backend = processes.BACKEND

    class Budget:
        def run(self, argv, options):
            remaining = deadline - time.monotonic()
            if remaining <= 0:
                raise subprocess.TimeoutExpired(argv, BLESS_SECONDS)
            options = {**options, "timeout": min(options.get("timeout") or remaining, remaining)}
            return backend.run(argv, options)

    try:
        with processes.use(Budget()):
            return bless(args, deadline)
    except subprocess.TimeoutExpired:
        raise QueueError("bless reached its one-minute network budget; repeat the same command "
                         "to read back and resume safely; an existing blessing keeps the gate open") from None


def run_outcome(args: argparse.Namespace) -> int:
    root = work_tickets.worktree_root(args.worktree)
    tracker = work_tickets.resolve_repo(root, args.repo)
    if args.issue is not None:
        record_outcome(root, tracker, args.finding, "issue", str(args.issue))
    elif args.declined is not None:
        reason = " ".join(args.declined.split())
        if not reason:
            raise QueueError("retro.py outcome --declined needs a reason")
        record_outcome(root, tracker, args.finding, "declined", reason)
    else:
        record_outcome(root, tracker, args.finding, "merged", str(args.merged_into))
    return 0


def finding_chapter(item: dict, classes: list[dict]) -> tuple[str, str]:
    """A judged finding as its decision chapter of the deck, a note of the decision template that
    retro_deck.finding_note writes: the finding is its current situation, its class's cause and home
    the problem, the judge's `others` what others do, and the class's fix against keeping what we have
    the options; a decision's `why` is the change's cost, a work finding's one work issue."""
    named = " ".join(item["class"].split())
    row = next((row for row in classes if row["name"] == named), {})
    check = f"; check `{item['check']}`" if item.get("check") else ""
    problem = (f"Class: {named}. {str(row.get('cause') or '').strip()} "
               f"Home: `{item['home'].strip()}`{check}.")
    what = (f"{str(row.get('fix') or '').strip()} "
            + ("It is the person's decision." if item["kind"] == DECISION
               else "Bless sends it to SE, which bundles it into a work issue."))
    losses = item["why"].strip() if item["kind"] == DECISION else "One work issue."
    note = dict(item, body=("From SE: the top-level SE session's input. " if item.get("source") == SE_SOURCE
                            else "") + item["body"])
    suffix = " (from SE)" if item.get("source") == SE_SOURCE else ""
    return f"{item['finding']}. {item['title'].strip()}{suffix}", sibling("retro_deck").finding_note(
        note, problem, what, losses)


def without_sections(text: str, headings: tuple[str, ...]) -> str:
    """`text` without its `## <heading>` sections of `headings`, each up to the next heading of its
    level or higher."""
    kept, skipping = [], False
    for line in text.split("\n"):
        heading = re.match(r"(#{1,2}) (.*)$", line)
        if heading:
            skipping = len(heading[1]) == 2 and heading[2].strip() in headings
        if not skipping:
            kept.append(line)
    return re.sub(r"\n{3,}", "\n\n", "\n".join(kept)).strip()


def without_table(text: str, header: str) -> str:
    """`text` without the Markdown table whose header row is `header`."""
    lines = text.split("\n")
    if header not in lines:
        return text
    start = lines.index(header)
    end = start
    while end < len(lines) and lines[end].startswith("|"):
        end += 1
    return re.sub(r"\n{3,}", "\n\n", "\n".join(lines[:start] + lines[end:])).strip()


def deck_parts(block: dict, text: str, root: Path | None = None
               ) -> tuple[list[tuple[str, str]], list[tuple[str, str]]]:
    """The retro's deck from its judged draft `text` and its block: every step the retro ran as a
    chapter, each thing once, then one decision chapter per finding (retro_deck.text closes it with
    the question its run kind asks).

    - what was collected, without the per-issue table and the field reports' answers
      (LANDED_SECTION, ANSWERS_SECTION);
    - the table of what happened, its one table the chapters of the window (STEP_TABLE left out);
    - the standing questions: the one matrix, then the retro's answer to each question;
    - the classes with their causes, fixes and homes, each naming its findings, and what went well."""
    drafted = steps_of(text)
    classes = judged_classes(block, root)

    def body(name: str) -> str:
        return review.demoted(str(drafted.get(name) or "None."), -1).strip()

    heading = {name: re.sub(r"^\d+\.\s*", "", retro_field(name, text)["heading"]) for name in
               ("collect", "timeline", "matrix", "answers", "classes")}
    answers = re.sub(r"<!--.*?-->\s*", "", str(drafted.get("answers") or "None."), flags=re.DOTALL).strip()
    steps = [(heading["collect"], without_sections(body("collect"), (LANDED_SECTION, ANSWERS_SECTION))),
             (heading["timeline"], without_table(body("timeline"), STEP_TABLE)),
             (heading["matrix"], f"{body('matrix')}\n\n## {heading['answers']}\n\n{answers}"),
             (heading["classes"], review.demoted("\n".join(judged_class_lines(classes, block, named_only=True)),
                                                 -1).strip())]
    return steps, [finding_chapter(item, classes) for item in block["findings"]]


def run_deck(args: argparse.Namespace) -> int:
    root = work_tickets.worktree_root(args.worktree)
    tracker = "" if args.draft else work_tickets.resolve_repo(root, None)
    _, text = read_draft(args.draft, tracker, args.retro, "deck")
    block = judged(text, args.retro)
    open_steps = steps_problems(text)
    if open_steps:
        raise QueueError(f"The draft of retro #{args.retro} leaves a step of the retro template "
                         f"(templates/{TEMPLATE_NAME}.md) open, so no deck was built: "
                         + "; ".join(open_steps))
    deck = sibling("retro_deck")
    try:
        steps, decisions = deck_parts(block, text, root)
        kind = sibling("issue_kinds").RETRO
        written = deck.text(kind, f"{work_tickets.repository_name(root)}: Retro #{args.retro}", "", steps,
                            decisions)
    except deck.DeckError as error:
        raise QueueError(f"Retro #{args.retro}: {error}") from None
    code = deck.build(kind, written, args.destination, args.host, args.answers)
    if code == 0:
        print(f"Retro #{args.retro}: the report is the deck {args.destination}, its one file: a title "
              f"page, {len(steps)} steps and {len(decisions) + kind.anything_else} decision chapter(s)"
              + (", the person's answers recorded" if args.answers else ""))
    return code


def since_of(value: str | None) -> str | None:
    """`--since`, a date (YYYY-MM-DD, its midnight UTC) or an ISO time, as GitHub writes times."""
    if value is None:
        return None
    try:
        moment = when(value)
    except ValueError:
        raise QueueError(f"--since {value}: give a date (YYYY-MM-DD) or an ISO time") from None
    return moment.astimezone(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def read_door(root: Path, answers: Path | None, tracker: str, remote: str):
    """The door a command reads GitHub through: the answer files where `answers` names them, else
    the plan's placeholders where the session hands GitHub off (without gh), else gh."""
    if answers is not None:
        return FileDoor(answers, tracker, remote)
    if work_tickets.hand_off():
        return FileDoor(Path("<dir>"), tracker, remote)
    return GhDoor(root, tracker, remote)


def run_collect(args: argparse.Namespace) -> int:
    root = work_tickets.worktree_root(args.worktree)
    tracker = work_tickets.resolve_repo(root, args.repo)
    remote = work_tickets.remote_repo(root) or tracker
    branch = work_tickets.integration_branch(root)
    ref = work_tickets.integration_ref(root)
    door = read_door(root, args.answers, tracker, remote)
    checked(door, args.retro, "retro.py collect")
    sessions = None
    if args.sessions is not None:
        try:
            sessions = work_tickets.tool_items(json.loads(args.sessions.read_text(encoding="utf-8")),
                                               "data")
        except (OSError, json.JSONDecodeError) as error:
            print(f"error: {args.sessions} is not the JSON list of sessions: {error}",
                  file=sys.stderr)
            return 1
    found = collect(root, args.retro, door, tracker, branch, ref, datetime.now(timezone.utc),
                    since_of(args.since), args.since_retro, args.refusals, args.signals, sessions,
                    args.transcripts)
    if found is None:
        directory = args.answers or Path("<dir>")
        window = (f" --since {args.since}" if args.since else "") + (
            f" --retro {args.since_retro}" if args.since_retro is not None else "")
        flags = (" --refusals" if args.refusals else "") + (
            " --signals " + " ".join(str(path) for path in args.signals) if args.signals else "") + (
            f" --sessions {args.sessions}" if args.sessions else "")
        then = (f"retro.py collect {args.retro}{window} --answers {directory}"
                f"{f' --out {args.out}' if args.out else ''}{' --json' if args.json else ''}"
                f"{flags}"
                f"{f' --repo {args.repo}' if args.repo else ''} --worktree {root}")
        print("gh is not signed in, so the session runs these GitHub steps with its GitHub tools "
              f"and saves their answers into {directory}:")
        print(Plan(f"the window of retro #{args.retro}", tuple(door.missing), then).text())
        return 0
    found.breaking = breaking_releases(root)
    output = (json.dumps({**found.data(), **found.extras()}, indent=2, ensure_ascii=False) + "\n"
              if args.json else draft(found))
    output = masked(root, output)
    public_draft(root, output)
    out = args.out
    if out is None and not args.json:
        out = draft_path(tracker, args.retro)
        out.parent.mkdir(parents=True, exist_ok=True)
    if out is not None and str(out) != "-":
        out.write_text(output, encoding="utf-8", newline="\n")
        print(f"Wrote the retro draft of #{args.retro} to {out}: "
              + ", ".join(f"{value} {name}" for name, value in found.sizes.items()))
    else:
        sys.stdout.write(output)
    return 0


# The retro's issue template, which the filing check files a due retro from, its scope DUE_SCOPE:
# `retro-due-<yyyymmdd>`.
TEMPLATE = Path(__file__).resolve().parents[1] / ".github" / "ISSUE_TEMPLATE" / "retro.md"
DUE_SCOPE = "due"


def file_new(root: Path, repo: str | None) -> str:
    """File a retro issue from TEMPLATE, labelled RETRO_LABEL (overhaul.py file_run)."""
    return sibling("overhaul").file_run(root, repo, TEMPLATE, RETRO_LABEL, DUE_SCOPE)


# The snippet `retro due` prints, one line per countdown (templates/retro-due.md).
DUE_TEMPLATE = "retro-due"


def countdown_lines(found: dict[str, Countdown]) -> list[str]:
    """One line per countdown, the snippet DUE_TEMPLATE: what it counted since where it starts,
    and whether it is due or a run of its kind is open."""
    retro_item = found["retro"]
    values = {"retro_landed": str(retro_item.landed), "retro_failed": str(retro_item.failed)}
    for kind in ("retro", "overhaul"):
        item = found[kind]
        values |= {
            f"{kind}_count": str(item.count),
            f"{kind}_start": (f"since #{item.since_run} started {item.since}" if item.since_run
                              else "in the whole history"),
            f"{kind}_days": str(item.elapsed_days),
            f"{kind}_state": (f"open: {', '.join(f'#{n}' for n in item.open)}" if item.open
                              else f"due: {item.reason}" if item.due
                              else f"held: {item.held}" if item.held else "not due")}
    return sibling("interfaces").write(DUE_TEMPLATE, values).split("\n")


def run_due(args: argparse.Namespace) -> int:
    root = work_tickets.worktree_root(args.worktree)
    tracker = work_tickets.resolve_repo(root, args.repo)
    remote = work_tickets.remote_repo(root) or tracker
    door = read_door(root, args.answers, tracker, remote)
    found = countdowns(door, tracker, work_tickets.integration_branch(root), root,
                       datetime.now(timezone.utc))
    if found is None:
        directory = args.answers or Path("<dir>")
        then = (f"retro.py due --answers {directory}{' --json' if args.json else ''}"
                f"{' --file' if args.file else ''}"
                f"{f' --repo {args.repo}' if args.repo else ''} --worktree {root}")
        print("gh is not signed in, so the session runs these GitHub steps with its GitHub tools "
              f"and saves their answers into {directory}:")
        print(Plan("the retro and overhaul countdowns", tuple(door.missing), then).text())
        return 0
    if args.json:
        print(json.dumps({kind: asdict(item) for kind, item in found.items()}, indent=2))
    else:
        print("\n".join(countdown_lines(found)))
    if args.file:
        print(file_due(root, args.repo, found))
    return 0


def file_due(root: Path, repo: str | None, found: dict[str, Countdown]) -> str:
    """`due --file`: file the due run and nothing else, the retro first where both are, as the
    filing check would before any other issue; nothing while a run is open or none is due."""
    opened = [f"{kind} #{number}" for kind, item in found.items() for number in item.open]
    if opened:
        return f"Filed nothing: {', '.join(opened)} is open."
    for kind, filing in (("retro", file_new), ("overhaul", sibling("overhaul").file_new)):
        if found[kind].due:
            return filing(root, repo).strip()
    return "Filed nothing: no retro or overhaul is due."


#: retro.py's commands as one kern component (docs/start.md "Commands as components"), retro; each
#: command's usage and help come from make_parser.
COMPONENTS = (sibling("se_components").Group(
    "retro", "Retro",
    "A retro: collect writes its draft from the work since the last one, deck builds its one "
    "report, a deck, from the judged draft, bless opens filing and closes the retro in one call, "
    "file checks the judged draft and moves the retro "
    "issue to report state, outcome records each finding's disposition, and due says whether a "
    "retro or an overhaul is due or open.",
    ("collect", "deck", "bless", "file", "outcome", "due")),)
#: The commands that go through kern where it runs (se_components.routed): none, as collect reads
#: GitHub for minutes and writes the draft, and file writes.
INTERACTIVE_COMMANDS: frozenset[str] = frozenset()


def make_parser() -> argparse.ArgumentParser:
    top = se_script.parser(prog="retro.py", description=__doc__.split("\n\n")[0])
    commands = top.add_subparsers(dest="command", required=True)
    collect_command = commands.add_parser(
        "collect", help="read a retro's window from GitHub and write its draft",
        description="Read the window of a retro (every work issue closed since the last closed "
                    "retro issue closed, or the oldest open one was created where none has, or "
                    "since --since or --retro) with each issue's field report, and write the draft: "
                    "sizes, per-issue counts, the reports' Retro and Not delivered sections, the "
                    f"rule checks, ending in a {BLOCK_MARKER} block.")
    collect_command.add_argument("retro", type=int, help="the retro issue's number")
    start = collect_command.add_mutually_exclusive_group()
    start.add_argument("--since", metavar="DATE",
                       help="start the window at DATE (YYYY-MM-DD, or an ISO time)")
    start.add_argument("--retro", type=int, dest="since_retro", metavar="ISSUE",
                       help="start the window where the closed retro issue ISSUE closed, and "
                            "score its findings")
    collect_command.add_argument("--out", type=Path, metavar="FILE",
                                 help="write the draft to FILE, `-` to print it (default: the "
                                      "draft's known path, ~/.se/retros/<owner>/<repo>/"
                                      "retro-<n>.md, where deck and file read it; --json prints)")
    collect_command.add_argument("--json", action="store_true",
                                 help="the block's data as JSON instead of the draft")
    collect_command.add_argument("--signals", type=Path, nargs="+", metavar="FILE",
                                 help="add the counts of the transcript reader over these session "
                                      "records (files or directories), a line per source")
    collect_command.add_argument("--transcripts", type=Path, nargs="+", metavar="PATH",
                                 help="read the window's transcripts from these files or folders "
                                      "(default: the host's session store of the checkout, "
                                      "~/.claude/projects/<checkout>)")
    collect_command.add_argument("--refusals", action="store_true",
                                 help="add each refused delivery and declined review of the "
                                      "window with its link, its author's association and its "
                                      "first lines")
    collect_command.add_argument("--sessions", type=Path, metavar="FILE",
                                 help="add each cloud session's tokens and cost, found by its "
                                      "title (SE/<repo>/<role>/<topic>), per issue, role and "
                                      "repository: the session tools' answers, each session "
                                      "list_sessions lists with its list_events result events "
                                      "(kinds [\"result\"]) as \"events\"")
    collect_command.add_argument("--answers", type=Path, metavar="DIR",
                                 help="without gh: the directory the session saves the plan's "
                                      "answers into")
    collect_command.add_argument("--worktree", default=".",
                                 help="the checkout of the repository (default: .)")
    collect_command.add_argument("--repo", help="[HOST/]OWNER/REPO of the issues (default: the "
                                                "tracker or origin remote)")
    collect_command.set_defaults(run=run_collect)
    deck_command = commands.add_parser(
        "deck", help="build the retro's one report, a deck, from its judged draft",
        description="Check the judged draft as file does, then build the retro's one report: a "
                    "deck from the retro-deck template (templates/retro-deck.md) with a two-line "
                    "cover (`<repository name>: Retro #<n>` and its document type, `Retro report`, "
                    "rendered once), "
                    "every step the retro ran as a chapter (what was collected, "
                    "the table of what happened, the standing questions with their matrix, the "
                    "classes with their findings, causes, fixes and homes), one decision note "
                    "(templates/decision.md) per finding, then the final `Anything else?` decision with `Nothing else` as "
                    "its sole default answer. It writes the one HTML "
                    "file DESTINATION and nothing beside it, and never waits for the answers.")
    deck_command.add_argument("retro", type=int, help="the retro issue's number")
    deck_command.add_argument("--draft", type=Path, metavar="FILE",
                              help="the draft retro.py collect wrote, its block judged (default: "
                                   "its known path, where collect writes it)")
    sibling("deck").report_arguments(deck_command)
    deck_command.add_argument("--worktree", default=".",
                              help="the checkout of the repository (default: .)")
    deck_command.set_defaults(run=run_deck)
    file_command = commands.add_parser(
        "file", help="check a judged retro draft and move the retro issue to report state",
        description="Check the judgment the judge wrote into the draft's block, refusing an "
                    "incomplete one and writing nothing; post the report (each finding with its "
                    f"proposed fix and kind, {WORK} or {DECISION}, and the facts and the block: "
                    "a link to the draft where the integration branch holds it as it stands, "
                    "else the drafted facts and the block posted on the issue itself) "
                    f"as comments in numbered parts over {COMMENT_LIMIT} characters, then leave "
                    "the issue open while SE files, declines or merges each finding. A draft of "
                    "an older retro template is read in the current form.")
    file_command.add_argument("retro", type=int, help="the retro issue's number")
    file_command.add_argument("--draft", type=Path, metavar="FILE",
                              help="the draft retro.py collect wrote, its block judged (default: "
                                   "its known path, where collect writes it)")
    file_command.add_argument("--worktree", default=".",
                              help="the checkout of the repository (default: .)")
    file_command.add_argument("--repo", help="[HOST/]OWNER/REPO of the issues (default: the "
                                             "tracker or origin remote)")
    file_command.set_defaults(run=run_file)
    bless_command = commands.add_parser(
        "bless", help="bless an answered draft, open the filing gate and close the retro in one call",
        description="Record the person's blessing, immediately release this retro's filing gate, "
                    "post the report and its block on the issue, then close and read it back. "
                    "No landing, update, build or other session is needed. Older drafts migrate "
                    "automatically. Network calls share a one-minute budget; repeating the same "
                    "command resumes a partial write. Finding outcomes remain independently tracked.")
    bless_command.add_argument("retro", type=int, help="the retro issue's number")
    bless_command.add_argument("--draft", type=Path, metavar="FILE",
                               help="the answered draft (default: its known path)")
    bless_command.add_argument("--worktree", default=".", help="the checkout (default: .)")
    bless_command.add_argument("--repo", help="[HOST/]OWNER/REPO of the retro issue")
    bless_command.set_defaults(run=run_bless)
    outcome_command = commands.add_parser(
        "outcome", help="record a finding's issue, declined or merged outcome on its retro or overhaul",
        description="Record one outcome after the report of a run, a retro or an overhaul, is "
                    "in. The last outcome marks the run done and closes its issue.")
    outcome_command.add_argument("finding", type=FindingRef, metavar="RUN:FINDING",
                                 help="the run's issue and finding numbers")
    disposition = outcome_command.add_mutually_exclusive_group(required=True)
    disposition.add_argument("--issue", type=int, help="the work issue filed for this finding")
    disposition.add_argument("--declined", metavar="REASON",
                             help="decline the finding with a reason")
    disposition.add_argument("--merged-into", type=int, metavar="FINDING",
                             help="merge it into another finding of the same run")
    outcome_command.add_argument("--worktree", default=".",
                                 help="the checkout of the repository (default: .)")
    outcome_command.add_argument("--repo", help="[HOST/]OWNER/REPO of the issues (default: the "
                                                "tracker or origin remote)")
    outcome_command.set_defaults(run=run_outcome)
    due_command = commands.add_parser(
        "due", help="say whether a retro or an overhaul is due or open",
        description="Count what came back since the newest retro started (a landing 1, an "
                    "escalated work issue its failure_weight) and the retros closed since the "
                    "newest overhaul started, and say whether either is due by se.toml [retro] "
                    "and [overhaul], held by its min gap, or a run of its kind is open "
                    "(docs/fleet.md \"Retro due\"), as SE's one review trigger "
                    "(components/review-due) answers; work_tickets.py file runs the same check "
                    "first.")
    due_command.add_argument("--json", action="store_true", help="the countdowns as JSON")
    due_command.add_argument("--file", action="store_true",
                             help="file the due run and nothing else (the retro first where "
                                  "both are); nothing while a run is open or none is due")
    due_command.add_argument("--answers", type=Path, metavar="DIR",
                             help="without gh: the directory the session saves the plan's "
                                  "answers into")
    due_command.add_argument("--worktree", default=".",
                             help="the checkout of the repository (default: .)")
    due_command.add_argument("--repo", help="[HOST/]OWNER/REPO of the issues (default: the "
                                            "tracker or origin remote)")
    due_command.set_defaults(run=run_due)
    return top


def main(argv: list[str] | None = None) -> int:
    return se_script.dispatch(__file__, make_parser().parse_args(argv), argv, INTERACTIVE_COMMANDS,
                              refused=QueueError)


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
