# se:template se/python-module 1.0.0
"""The overhaul's run, the review's stages it shares with the retro (docs/work-commands.md "Work
commands"); its commands are retro.py's `overhaul-new`, `overhaul-read`, `overhaul-deck` and
`overhaul-file`, whose handlers are `run_new`, `run_read`, `run_deck` and `run_file` here.

`overhaul-new` files the overhaul issue, `overhaul-<yyyymmdd>` labelled `discovery`, with the body of
`.github/ISSUE_TEMPLATE/overhaul.md`, through `se issues file`'s filing path (retro.py
`file_overhaul`): once, an open overhaul answering a second.

`overhaul-read <issue> [--out FILE] [--json] [--answers DIR]` writes the draft the judge starts from:
every rule of the rule book with what checks it (a test, a check, or judgment); the retros closed
since the last closed overhaul, from their reports' blocks; the previous overhaul's findings and the
state of the issues that name them (`overhaul #<n> finding <k>`), too early to score where one is
still open and the countdown (`[overhaul]` `due_after` or `days`) is on; the pruning facts, which
the Go component answers (`se overhaul facts --draft`, components/overhaul, `overhaul_facts`); then
the questions the judge answers (its GitHub reads, as `retro.py collect`'s, scale with the window:
the runs by their labels, then the closed issues updated since the last overhaul closed), the
standing questions (templates/standing-questions.md, which the retro and every field report ask
too) and the overhaul's own (templates/overhaul-questions.md), each a section of the overhaul
template (TEMPLATE_NAME, QUESTION_FIELDS). It ends in a JSON block under BLOCK_MARKER whose
judgment the judge fills.

`overhaul-file <issue> --draft FILE` refuses an incomplete judgment, a question left open among it
(`question_problems`), writing nothing; it files no issue (wrk-007). It posts the report, a document
of the overhaul template (`report`): the verdicts, what was looked at, the answers to both question
blocks, each finding with its kind (`work`, which SE files, or `decision`, for the owner's decision
list; a rule change is always a decision), then the facts and the block, which `judgment_problems`
checks through the adapter template `templates/overhaul-judgment.md` (JUDGMENT_TEMPLATE), as a
comment on the overhaul issue, then its blessed state: the report is its blessing (retro.py
RUN_KINDS, file_steps), so it holds no filing, and SE files each finding with `work_tickets.py file
--finding <overhaul>:<k>` or records it with `retro.py outcome`; the last outcome closes the issue,
and a report with no finding closes it at once. `overhaul-deck` builds its one report, a deck, from
the judged draft.

GitHub is read and written through work_tickets.py's door (gh); without gh `overhaul-read` prints its
reads as a plan for the session's GitHub tools and takes their answers from `--answers DIR`, and
`overhaul-file` prints its comment and close as a plan, as the work model's "Without gh" says for
`integrate`.
"""

from __future__ import annotations

import argparse
import json
import re
import sys
from collections import Counter
from dataclasses import dataclass
from datetime import datetime, timezone
from pathlib import Path

import se_script
import template_door

sibling = se_script.loader(__file__)


# The overhaul's filing, which the retro's due and the filing check share too: its issue, its name
# and label, its countdown.
OVERHAUL_ISSUE_TEMPLATE = Path(__file__).resolve().parents[1] / ".github" / "ISSUE_TEMPLATE" / "overhaul.md"
OVERHAUL_TITLE = "overhaul-"
# An overhaul's name is `overhaul-<yyyymmdd>` (work model, Issues); one filed before the name rule
# is `docs/overhaul-<yyyymmdd>`, and both count.
OVERHAUL_NAME = sibling("issue_kinds").OVERHAUL.title
OVERHAUL_LABEL = sibling("issue_kinds").OVERHAUL.labels[0]


def template_body(template: Path = OVERHAUL_ISSUE_TEMPLATE) -> tuple[str, str]:
    """An issue template's title pattern and body without the front matter: the overhaul's, or
    `template`."""
    text = sibling("work_tickets").read_file(template, "the issue template")
    match = re.match(r"---\n(.*?)\n---\n", text, re.DOTALL)
    if match is None:
        raise ValueError(f"{template} has no front matter")
    title = re.search(r'^title:\s*"?([^"\n]+)"?\s*$', match[1], re.MULTILINE)
    return (title[1] if title else f"{OVERHAUL_TITLE}<yyyymmdd>"), text[match.end():]


def file_run(root: Path, repo: str | None, template: Path, label: str, scope: str = "") -> str:
    """File a run (an overhaul, a retro) from its issue template through `se issues file`'s filing
    path (components/delegation), once, labelled `label` and not ready, as its own agent runs it, not a worker
    (docs/fleet.md "Retro due"); its title the template's with today's date (and `scope`). The filing
    check does not hold it back: it is what that check files first. Returns file's line."""
    work_tickets = sibling("work_tickets")
    pattern, body = template_body(template)
    title = pattern.replace("<yyyymmdd>", work_tickets.today_stamp()).replace("<scope>", scope)
    with work_tickets.tempfile.TemporaryDirectory() as directory:
        file = Path(directory) / "run.md"
        file.write_text(body, encoding="utf-8", newline="\n")
        return work_tickets.file_run_issue(root, title, file, repo, label)


def file_overhaul(root: Path, repo: str | None) -> str:
    """File the overhaul issue (file_run)."""
    return file_run(root, repo, OVERHAUL_ISSUE_TEMPLATE, OVERHAUL_LABEL)


def is_overhaul(issue) -> bool:
    return OVERHAUL_NAME.fullmatch(issue.title.strip()) is not None


def countdown_on(root: Path) -> bool:
    """Whether the overhaul countdown is on: `[overhaul] due_after` or `days` above 0 (both
    built in on, by the review trigger, components/review-due). Only then does an overhaul fall due,
    and the retro and the overhaul list an earlier finding an open issue still takes as too early to
    score."""
    found = sibling("retro").settings(root, "overhaul")
    return bool(found["due_after"] or found["days"])


BOOK = Path("src") / "skills" / "work-model" / "references" / "rules.md"
BLOCK_MARKER = "<!-- se:overhaul-yaml -->"
REPORT_MARKER = "<!-- se:overhaul-report -->"
# The overhaul's document template, and its fields the draft asks the judge to answer: the
# standing questions, which the retro and every field report ask too, and the overhaul's own.
TEMPLATE_NAME = "overhaul"
# The adapter template the judged block is checked through (templates/overhaul-judgment.md),
# whose checker is judgment_problems.
JUDGMENT_TEMPLATE = "overhaul-judgment"
QUESTION_FIELDS = ("questions", "overhaul_questions")
JUDGE_BEGIN, JUDGE_END = "<!-- se:overhaul-judge -->", "<!-- se:overhaul-judge:end -->"
BLOCK_VERSION = 1
# A work issue names each overhaul finding it takes as `overhaul #<n> finding <k>`, the message
# retro.py's FINDING_TEMPLATE the report writes; finding one stays a search in free text.
FINDING_REFERENCE = re.compile(r"\boverhaul #(\d+) finding (\d+)\b", re.IGNORECASE)
# What checks a rule, read from its live implementations.
CHECKED_BY = ("test", "check", "judgment")
TESTED = re.compile(r"\btests/|\btest_\w+|\bthe suite\b", re.IGNORECASE)
SCRIPT_LINK = re.compile(r"\]\([^)]*scripts/[^)]*\)")
JUDGMENT = ("verdicts", "looked_at", "findings", "went_well")
VERDICT_FIELDS = ("rule", "strays", "how")
STRAYS = ("none", "slightly", "far")
# The parts of se the judge looks at besides the rules, each answered ("nothing to change" is an
# answer): the outside world, the consistency of the whole, the rule book itself, the retros'
# effect, speed, what to mechanize and what to remove.
LOOKED_AT = ("outside", "consistency", "rules", "retro", "speed", "mechanize", "removal")
FINDING_FIELDS = ("title", "body", "rule", "place", "controversial", "why", "sources", "others")
# A finding's `rule` for a rule the book lacks: a rule change.
NEW_RULE = "new"
WORK, DECISION = "work", "decision"
RULE_CHANGE = "it changes a rule"


def run_new(args: argparse.Namespace) -> int:
    print(file_overhaul(sibling("work_tickets").worktree_root(args.worktree), args.repo))
    return 0


def checked_by(rule) -> list[str]:
    """What checks `rule`, from its live implementations, each naming one kind or more: a test
    (it names the tests or the suite), judgment ("by judgment"), a check (it links a script, or
    names neither of the others)."""
    rule_book = sibling("rule_book")
    found = set()
    for item in rule.implementations:
        if rule_book.FROZEN.match(item):
            continue
        kinds = {kind for kind, pattern in (("test", TESTED), ("judgment", rule_book.JUDGMENT))
                 if pattern.search(item)}
        found |= kinds | ({"check"} if not kinds or SCRIPT_LINK.search(item) else set())
    return [kind for kind in CHECKED_BY if kind in found]


def book_rules(root: Path) -> list:
    """The live rules of the checkout's rule book, else se's."""
    rule_book = sibling("rule_book")
    path = root / BOOK if (root / BOOK).is_file() else rule_book.BOOK
    rules, _, _ = rule_book.parse(sibling("work_tickets").read_file(path, "the rule book"))
    return [rule for rule in rules if rule.retired is None]


def checked(door, number: int, command: str) -> None:
    """Refuse, before `command` writes anything, where overhaul issue `number` read through `door` is
    another kind of issue (issue_kinds.check); an answer the door does not hold yet is checked on the
    run that holds it."""
    issue = door.issue(number) if number else {}
    if issue:
        kinds = sibling("issue_kinds")
        kinds.check(issue, kinds.OVERHAUL, command, sibling("work_tickets").QueueError)


def door_for(retro, work_tickets, args: argparse.Namespace, root: Path):
    """The read door: the answer files where given, else gh, else the plan's placeholders."""
    tracker = work_tickets.resolve_repo(root, args.repo)
    return retro.read_door(root, args.answers, tracker, tracker)


def last_block(texts: list[str], marker: str, reader) -> dict | None:
    """The last block under `marker` among `texts`, read by `reader`."""
    blocks = [reader(text) for text in texts if marker in text]
    return blocks[-1] if blocks else None


def retro_row(issue, block: dict | None, too_early: bool = False) -> dict:
    """One retro of the window as the block of the retro doc its report links names it; with
    `too_early` (the countdown on), the previous findings it found too early to score are counted
    apart from those it scored."""
    if block is None:
        return {"retro": issue.number, "closed_at": issue.closed_at, "block": False}
    findings = [item for item in block.get("findings") or [] if isinstance(item, dict)]
    earlier = [item for item in ((block.get("previous") or {}).get("findings") or [])
               if isinstance(item, dict)]
    scored = [item for item in earlier
              if not too_early or item.get("state") != sibling("retro").TOO_EARLY]
    return {
        "retro": issue.number, "closed_at": issue.closed_at, "block": True,
        "sizes": block.get("sizes") or {},
        "broken": [str(check.get("name")) for check in block.get("rule_checks") or []
                   if isinstance(check, dict) and not check.get("kept", True)],
        "findings": {WORK: sum(item.get("kind") == WORK for item in findings),
                     DECISION: sum(item.get("kind") == DECISION for item in findings)},
        "classes": sorted({str(item.get("name")) for item in block.get("classes") or []
                           if isinstance(item, dict) and item.get("name")}),
        "previous": {"scored": len(scored),
                     "closed": sum(item.get("state") == "closed" for item in scored),
                     "recurred": sum(bool(item.get("recurred")) for item in scored),
                     **({"too_early": len(earlier) - len(scored)} if too_early else {})}}


def scored_findings(previous: dict | None, overhaul: int, closed: list, opened: list,
                    too_early: bool = False) -> list[dict]:
    """Each finding of the previous overhaul's block with the issues that name it
    (`overhaul #<overhaul> finding <k>`) and their state: closed where one closed as completed,
    open where one is still open, too early to score instead with `too_early` (the countdown on:
    it had no time to land, so it is no failure), else the reason they closed with, else none."""
    found: list[dict] = []
    for index, finding in enumerate((previous or {}).get("findings") or [], 1):
        if not isinstance(finding, dict):
            continue
        number = int(finding.get("finding") or index)

        def names(issue) -> bool:
            return any(int(match[1]) == overhaul and int(match[2]) == number
                       for match in FINDING_REFERENCE.finditer(issue.body))

        shut = [issue for issue in closed if names(issue)]
        still = [issue for issue in opened if names(issue)]
        reasons = [issue.state_reason or "completed" for issue in shut]
        waiting = sibling("retro").TOO_EARLY if too_early else "open"
        state = ("closed" if "completed" in reasons else waiting if still
                 else reasons[0] if reasons else "none")
        found.append({"finding": number, "title": str(finding.get("title") or ""),
                      "rule": str(finding.get("rule") or ""), "kind": finding.get("kind"),
                      "issues": sorted(issue.number for issue in shut + still), "state": state})
    return found


def overhaul_facts(root: Path) -> dict:
    """The pruning facts of the checkout `root` as an overhaul's draft takes them, from the Go
    component (`se overhaul facts --draft`, components/overhaul): `counts`, the facts' sizes the
    next overhaul compares, and `text`, their report with the questions they answer."""
    go_door = sibling("go_door")
    try:
        _, out = go_door.call(["overhaul", "facts", "--draft", "--repo", str(root), "--se", str(go_door.ROOT)])
        return json.loads(out)
    except (go_door.GoDoorError, ValueError) as error:
        raise sibling("work_tickets").QueueError(f"The overhaul's facts of {root} cannot be read: {error}") from None


@dataclass
class Gathered:
    number: int
    since: str | None
    since_overhaul: int | None
    until: str
    rules: list[dict]
    retros: list[dict]
    previous: dict | None
    facts: dict  # overhaul_facts: counts and text
    too_early: bool = False  # the countdown is on: earlier findings can be too early to score

    def data(self) -> dict:
        return {"version": BLOCK_VERSION, "overhaul": self.number, "since": self.since,
                "since_overhaul": self.since_overhaul, "until": self.until,
                "rules": [{key: rule[key] for key in ("id", "name", "checked_by")}
                          for rule in self.rules],
                "retros": self.retros, "previous": self.previous,
                "facts": self.facts["counts"],
                "verdicts": [], "looked_at": {part: "" for part in LOOKED_AT},
                "findings": [], "went_well": []}


def gather(number: int, door, rules: list, facts: dict, now: datetime,
           show, too_early: bool = False, root: Path | None = None) -> Gathered | None:
    """Overhaul `number`'s draft data, read through `door`: the retros its countdown counted, by
    the review trigger at its start (retro.previous_run and the overhaul countdown's `counted`),
    each retro's block from the retro doc its report links, read with `show(sha, path)`
    (retro.posted_block), earlier findings too early to score set apart with `too_early` (the
    countdown on, `countdown_on`); None while the door is still missing answers
    (`door.missing`). `root` is the checkout whose se.toml the trigger reads."""
    retro = sibling("retro")
    root = root or Path.cwd()
    opened = [retro.issue_of(item) for item in door.open_issues()]
    if retro.windowed(door):
        # Server-side: the overhauls and retros by their labels, then only the closed issues
        # updated since the previous overhaul started, as retro.read_window reads a retro's window.
        def start(runs: list) -> str | None:
            last = retro.previous_run("overhaul", runs, number, root, now, door, opened)
            return (last.created_at or last.closed_at) if last else None

        closed = retro.closed_since(door, (OVERHAUL_LABEL, retro.RETRO_LABEL), start)
        if closed is None:
            return None
    else:
        closed = [retro.issue_of(item) for item in door.closed_issues()]
    if door.missing:
        return None
    for issue in closed:
        if (is_overhaul(issue) or retro.is_retro(issue)) and not issue.closed_at:
            read = retro.issue_of(door.issue(issue.number))
            issue.closed_at, issue.state_reason = read.closed_at, read.state_reason
            issue.body = issue.body or read.body
    if door.missing:
        return None
    runs = [issue for issue in [*closed, *opened] if retro.run_kind_of(issue)]
    numbers = {issue.number for issue in runs if issue.created_at or issue.closed_at}
    countdown = retro.ask_due(retro.due_request(
        [issue for issue in closed if retro.run_kind_of(issue)],
        [issue for issue in opened if retro.run_kind_of(issue)], [], "", "", root, now,
        number if number in numbers else 0))["overhaul"]
    last = next((issue for issue in runs if issue.number == countdown.since_run), None)
    window = sorted((issue for issue in closed if issue.number in countdown.counted),
                    key=lambda issue: retro.when(issue.closed_at))

    def texts(issue) -> list[str]:
        return [issue.body, *(str(item.get("body") or "") for item in door.comments(issue.number))]

    posted = {issue.number: texts(issue) for issue in window}
    previous_block = last_block(texts(last), BLOCK_MARKER, read_block) if last else None
    if door.missing:
        return None
    rows = [retro_row(issue, retro.posted_block(posted[issue.number], issue.number, show), too_early)
            for issue in window]
    previous = None
    if last is not None:
        previous = {"overhaul": last.number, "found": previous_block is not None,
                    "facts": (previous_block or {}).get("facts"),
                    "findings": scored_findings(previous_block, last.number, closed, opened,
                                                too_early)}
    return Gathered(
        number, (last.created_at or last.closed_at) if last else None, last.number if last else None,
        now.astimezone(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        [{"id": rule.id, "name": rule.name, "statement": " ".join(rule.statement),
          "checked_by": checked_by(rule),
          "implementations": [item for item in rule.implementations
                              if not sibling("rule_book").FROZEN.match(item)]}
         for rule in rules],
        rows, previous, facts, too_early)


def read_block(text: str) -> dict | None:
    """The data of the last block under BLOCK_MARKER in `text`; None where it has none."""
    return sibling("retro").read_block(text, BLOCK_MARKER)


def draft(found: Gathered) -> str:
    """The draft as the judge reads it, ending in the block `read_block` parses."""
    review = sibling("review")
    lines = [f"# Overhaul draft for #{found.number}", ""]
    if found.since:
        lines.append(f"Since overhaul #{found.since_overhaul} started, {found.since}, up to "
                     f"{found.until}.")
    else:
        lines.append(f"The whole history up to {found.until}; no overhaul has run.")
    kinds = Counter(kind for rule in found.rules for kind in rule["checked_by"])
    lines += ["", f"## The rule book ({len(found.rules)} rules)", "",
              "What checks each rule, from its live implementations: "
              + ", ".join(f"{kinds[kind]} by a {kind}" if kind != "judgment"
                          else f"{kinds[kind]} by judgment" for kind in CHECKED_BY) + "."]
    for rule in found.rules:
        checks = ", ".join(rule["checked_by"]) or "nothing"
        lines += ["", f"- **{rule['id']} {rule['name']}** (checked by: {checks}): "
                      f"{rule['statement']}"]
        lines += [f"  - {item}" for item in rule["implementations"]]
    lines += ["", "## The retros since the last overhaul", ""]
    if found.retros:
        early = ", too early" if found.too_early else ""
        lines += ["| retro | closed | landed | escalated | broken checks | findings (work, "
                  f"decision) | previous findings closed, recurred{early} |",
                  "|---|---|---|---|---|---|---|"]
        for row in found.retros:
            if not row["block"]:
                lines.append(f"| #{row['retro']} | no report block found | | | | | |")
                continue
            sizes, previous = row["sizes"], row["previous"]
            lines.append(
                f"| #{row['retro']} | {sizes.get('closed', '')} | {sizes.get('landed', '')} | "
                f"{sizes.get('escalated', '')} | {', '.join(row['broken']) or 'none'} | "
                f"{row['findings'][WORK]}, {row['findings'][DECISION]} | "
                f"{previous['closed']} of {previous['scored']}, {previous['recurred']}"
                + (f", {previous['too_early']}" if found.too_early else "") + " |")
        named = Counter(name for row in found.retros if row["block"] for name in row["classes"])
        repeated = sorted(name for name, count in named.items() if count > 1)
        lines += ["", "Finding classes more than one retro named: "
                  + (", ".join(repeated) if repeated else "none") + "."]
    else:
        lines.append("None.")
    if found.previous:
        number = found.previous["overhaul"]
        lines += ["", f"## The findings of overhaul #{number}", ""]
        if not found.previous["found"]:
            lines.append(f"Overhaul #{number} carries no {BLOCK_MARKER} block.")
        elif found.previous["findings"]:
            lines += ["| finding | rule | kind | issues | state |", "|---|---|---|---|---|"]
            for item in found.previous["findings"]:
                issues = ", ".join(f"#{issue}" for issue in item["issues"]) or "none"
                lines.append(f"| {item['finding']}. {item['title']} | {item['rule']} | "
                             f"{item['kind'] or ''} | {issues} | {item['state']} |")
        else:
            lines.append("None.")
    facts = found.facts["text"].split("\n", 1)[1]
    lines += ["", "## Pruning facts", ""]
    counted = (found.previous or {}).get("facts")
    if counted:
        now = found.facts["counts"]
        lines += [f"Against overhaul #{found.previous['overhaul']}: " + ", ".join(
            f"{name} {counted.get(name, '?')} then, {value} now" for name, value in now.items())
            + ".", ""]
    lines.append(review.demoted(facts, 1).strip())
    for name in QUESTION_FIELDS:
        item = template_door.field(overhaul_template(), name)
        lines += ["", f"## {item['heading']}", "", f"<!-- {item['name']}: {item['says']} -->", "",
                  template_door.show(TEMPLATE_NAME, nested=[name], level=3, **template_door.OWN)["sections"].rstrip("\n")]
    block = json.dumps(found.data(), indent=2, ensure_ascii=False)
    lines += ["", JUDGE_BEGIN, "## Judgment", "",
              "The judge reads se itself (the README, the agents and skills, the rule book, the "
              "scripts), answers every standing question and every question of the overhaul's own "
              "above, then fills the block below and runs "
              f"`retro.py overhaul-file {found.number} --draft <this file>`: `verdicts`, one per rule "
              f"(`rule`, `strays`: {', '.join(STRAYS)}, `how`); `looked_at`, every part answered "
              f"({', '.join(LOOKED_AT)}; \"nothing to change\" is an answer); `findings`, each "
              f"with `title` (five words or more, the fix), `body`, `rule` (a rule's id, or "
              f"`{NEW_RULE}` for one the book lacks), `place` (the file it changes), "
              "`controversial` with its `why`, optionally `sources`, and for the deck `others` "
              "(how two or more outside tools or conventions solve the same problem, its decision "
              "note's What others do); `went_well`. A finding "
              "that changes a rule (its place is the rule book, or its rule is "
              f"`{NEW_RULE}`) is always a decision for the person. This part is not posted.",
              JUDGE_END, "", BLOCK_MARKER, review.fenced(block, "yaml")]
    return "\n".join(lines) + "\n"


_SHOWN: dict[str, dict] = {}


def overhaul_template() -> dict:
    """The overhaul's document template, TEMPLATE_NAME, as SE's checkout holds it: the Go engine's
    description of it (template_door.show), asked once per process."""
    if TEMPLATE_NAME not in _SHOWN:
        _SHOWN[TEMPLATE_NAME] = template_door.show(TEMPLATE_NAME, **template_door.OWN)
    return _SHOWN[TEMPLATE_NAME]


def question_sections(text: str) -> dict[str, str]:
    """The draft `text`'s sections of QUESTION_FIELDS, by field: each heading's text up to the
    next `## ` heading, comments kept for the check."""
    found = {}
    for name in QUESTION_FIELDS:
        heading = template_door.field(overhaul_template(), name)["heading"]
        match = re.search(rf"^## {re.escape(heading)}[ \t]*\n(.*?)(?=^## |^{re.escape(JUDGE_BEGIN)}|"
                          rf"^{re.escape(BLOCK_MARKER)}|\Z)", text, re.MULTILINE | re.DOTALL)
        found[name] = match[1].strip() if match else ""
    return found


def question_problems(text: str) -> list[str]:
    """What keeps the draft `text` from answering every standing question and every question of
    the overhaul's own, each block's own refusal; none where it does."""
    problems = []
    for name, section in question_sections(text).items():
        heading = template_door.field(overhaul_template(), name)["heading"]
        if not section:
            problems.append(f"the draft has no section `## {heading}`")
            continue
        problems += [f"{heading}: {finding['fix'].replace('`## ', '`### ')}"
                     for finding in template_door.refusals(
                         template_door.check(section, template=TEMPLATE_NAME, nested=[name], **template_door.OWN))]
    return problems


def changes_rule(finding: dict) -> bool:
    place = str(finding.get("place") or "").strip().lstrip("./")
    return place == BOOK.as_posix() or str(finding.get("rule") or "").strip() == NEW_RULE


def judgment_problems(block: dict) -> list[str]:
    """What keeps the judgment in `block` from being complete; none where it is."""
    words = sibling("review").words
    problems: list[str] = []
    if not all(isinstance(block.get(name), list) for name in ("verdicts", "findings", "went_well")):
        return [f"`{name}` is not a list" for name in ("verdicts", "findings", "went_well")
                if not isinstance(block.get(name), list)]
    rules = [str(rule.get("id")) for rule in block.get("rules") or [] if isinstance(rule, dict)]
    judged: set[str] = set()
    for index, given in enumerate(block["verdicts"], 1):
        if not isinstance(given, dict):
            problems.append(f"verdict {index} is not an object with {', '.join(VERDICT_FIELDS)}")
            continue
        rule = words(given.get("rule"))
        name = f"the verdict on {rule}" if rule else f"verdict {index}"
        extra = sorted(set(given) - set(VERDICT_FIELDS))
        if extra:
            problems.append(f"{name} has the unknown field {extra[0]}")
        if rule not in rules:
            problems.append(f"{name} names no rule of the book" if rule else f"{name} has no rule")
        elif rule in judged:
            problems.append(f"{rule} has two verdicts")
        judged.add(rule)
        if given.get("strays") not in STRAYS:
            problems.append(f"{name}: strays is one of {', '.join(STRAYS)}")
        if not words(given.get("how")):
            problems.append(f"{name} has no how")
    problems += [f"{rule} has no verdict" for rule in rules if rule not in judged]
    looked = block.get("looked_at")
    if not isinstance(looked, dict):
        problems.append(f"`looked_at` is not an object with {', '.join(LOOKED_AT)}")
    else:
        problems += [f"`looked_at` has the unknown part {part}"
                     for part in sorted(set(looked) - set(LOOKED_AT))]
        problems += [f"`looked_at.{part}` is empty (\"nothing to change\" is an answer)"
                     for part in LOOKED_AT if not words(looked.get(part))]
    for index, given in enumerate(block["findings"], 1):
        if not isinstance(given, dict):
            problems.append(f"finding {index} is not an object with {', '.join(FINDING_FIELDS)}")
            continue
        name, found = sibling("retro").finding_basics(given, index, FINDING_FIELDS)
        problems += found
        rule = words(given.get("rule"))
        if not rule:
            problems.append(f"{name} has no rule: a rule's id, or {NEW_RULE}")
        elif rule != NEW_RULE and rule not in rules:
            problems.append(f'{name} names the rule "{rule}", which is not in the book')
        if not words(given.get("place")):
            problems.append(f"{name} has no place: the file it changes")
        controversial = given.get("controversial", False)
        if not isinstance(controversial, bool):
            problems.append(f"{name}: controversial is true or false")
        elif controversial and not words(given.get("why")):
            problems.append(f"{name} is controversial without a why")
        sources = given.get("sources", [])
        if not isinstance(sources, list) or not all(words(item) for item in sources):
            problems.append(f"{name}: sources is a list of the places cited")
    if not [entry for entry in block["went_well"] if words(entry)]:
        problems.append("`went_well` is empty: record what went well")
    return problems


def judged(text: str, number: int) -> dict:
    """The block of the draft `text`, its judgment checked and each finding given its kind; every
    refusal is raised before anything is written."""
    work_tickets = sibling("work_tickets")
    block = read_block(text)
    if block is None:
        raise work_tickets.QueueError(f"The draft has no {BLOCK_MARKER} block: write it with "
                                      f"retro.py overhaul-read {number} --out FILE")
    if block.get("overhaul") != number:
        raise work_tickets.QueueError(f"The draft is overhaul #{block.get('overhaul')}'s, not "
                                      f"#{number}'s")
    problems = (sibling("retro").adapter_problems(JUDGMENT_TEMPLATE, text)
                + question_problems(text))
    if problems:
        raise work_tickets.QueueError(f"The judgment of overhaul #{number} is not complete, so "
                                      "nothing was written: " + "; ".join(problems))
    findings = []
    for index, given in enumerate(block["findings"], 1):
        rule_change = changes_rule(given)
        controversial = given.get("controversial") is True or rule_change
        why = sibling("review").words(given.get("why")) or RULE_CHANGE
        findings.append({"finding": index, **{key: given[key] for key in FINDING_FIELDS
                                              if key in given},
                         "controversial": controversial, "rule_change": rule_change,
                         **({"why": why} if controversial else {}),
                         "kind": DECISION if controversial else WORK})
    return {**block, "findings": findings}


def report(text: str, block: dict, number: int) -> str:
    """The overhaul's report, a comment on its issue, a document of the overhaul template: the
    verdicts, what was looked at, the draft's answers to the standing questions and to the
    overhaul's own, each finding with its kind and what follows, what went well, the facts, then
    the block the next overhaul reads."""
    review = sibling("review")
    one_line = sibling("retro").one_line
    verdicts = ["| rule | strays | how |", "|---|---|---|"]
    names = {rule["id"]: rule.get("name", "") for rule in block.get("rules") or []}
    order = {rule: index for index, rule in enumerate(names)}
    for verdict in sorted(block["verdicts"], key=lambda item: order.get(item["rule"].strip(), 0)):
        rule = verdict["rule"].strip()
        verdicts.append(f"| {rule} {names.get(rule, '')} | {verdict['strays']} | "
                        f"{one_line(verdict['how']).replace('|', '/')} |")
    findings = [] if block["findings"] else ["None."]  # then what follows
    for item in block["findings"]:
        kind = (f"{DECISION}, for the owner's decision list: {item['why'].strip()}"
                if item["kind"] == DECISION else f"{WORK}, for SE to file")
        change = "; a rule change" if item["rule_change"] else ""
        findings += [f"- **{item['finding']}. {item['title'].strip()}** ({kind}{change}; rule "
                     f"{item['rule'].strip()}; place `{item['place'].strip()}`)",
                     "  " + "\n  ".join(item["body"].strip().splitlines())]
        findings += [f"  - Source: {source.strip()}" for source in item.get("sources") or []]
    work = [item["finding"] for item in block["findings"] if item["kind"] == WORK]
    decisions = [item["finding"] for item in block["findings"] if item["kind"] == DECISION]
    answered = question_sections(text)
    headings = [template_door.field(overhaul_template(), name)["heading"] for name in QUESTION_FIELDS]
    facts_text = re.sub(
        r"^## (?:" + "|".join(map(re.escape, headings)) + r")[ \t]*\n.*?(?=^## |^"
        + re.escape(JUDGE_BEGIN) + "|^" + re.escape(BLOCK_MARKER) + r"|\Z)", "", text,
        flags=re.MULTILINE | re.DOTALL)
    reference = sibling("retro").finding_reference("overhaul", number)
    follows = (f"This overhaul filed no issue. SE files the {WORK} findings "
               f"({', '.join(map(str, work)) or 'none'}) with `work_tickets.py file --finding "
               f"{number}:<k>`, each work issue naming `{reference}`, so the next overhaul scores "
               f"it, and records a finding another one takes as merged into it; the {DECISION} "
               f"findings ({', '.join(map(str, decisions)) or 'none'}), every rule change among "
               "them, go on the owner's decision list, then are filed or declined the same way. "
               "This report blesses the overhaul, so it holds no filing; its last outcome closes it.")
    fields = {
        "verdicts": "\n".join(verdicts),
        "looked_at": "\n".join(f"- **{part}**: {one_line(block['looked_at'][part])}"
                               for part in LOOKED_AT),
        **{name: re.sub(r"<!--.*?-->\s*", "", answered[name], flags=re.DOTALL).strip()
           for name in QUESTION_FIELDS},
        "findings": "\n".join(findings) + "\n\n" + follows,
        "went_well": "\n".join(f"- {entry.strip()}" for entry in block["went_well"]
                               if review.words(entry)),
        "facts": sibling("retro").facts_of(facts_text, BLOCK_MARKER, (JUDGE_BEGIN, JUDGE_END))
                 + "\n\n" + BLOCK_MARKER + "\n"
                 + review.fenced(json.dumps(block, indent=2, ensure_ascii=False), "yaml"),
    }
    body = template_door.render(TEMPLATE_NAME, fields, **template_door.OWN)
    return f"{REPORT_MARKER}\n# Overhaul #{number}: the report\n\n{body.rstrip()}\n"


def finding_chapter(item: dict) -> tuple[str, str]:
    """A judged finding as its decision chapter of the deck, a note of the decision template that
    `se render finding-note` writes (scripts/go_door.py `finding_note`): the finding is its current situation, its rule, place and sources
    the problem, the judge's `others` what others do, and the change against keeping what we have the
    options; a decision's `why` (every rule change among them) is the change's cost."""
    change = " (a rule change)" if item["rule_change"] else ""
    sources = "; ".join(source.strip() for source in item.get("sources") or [])
    problem = (f"Rule: {item['rule'].strip()}{change}. Place: `{item['place'].strip()}`."
               + (f" Sources: {sources}." if sources else ""))
    what = ("It is the person's decision." if item["kind"] == DECISION
            else "Bless sends it to SE, which bundles it into a work issue.")
    losses = item["why"].strip() if item["kind"] == DECISION else "One work issue."
    return f"{item['finding']}. {item['title'].strip()}", sibling("go_door").finding_note(
        item, problem, what, losses)


def deck_parts(text: str, block: dict, number: int
               ) -> tuple[list[tuple[str, str]], list[tuple[str, str]]]:
    """The overhaul's deck from its judged draft `text` and its block: every step of its report as a
    chapter (the verdicts, what was looked at, both question blocks, the findings by name, what went
    well and the facts, without the block the next overhaul reads), then one decision chapter per
    finding, which holds it in full."""
    review = sibling("review")
    fields = template_door.parse(TEMPLATE_NAME, report(text, block, number), **template_door.OWN)
    fields["facts"] = str(fields["facts"]).split(BLOCK_MARKER)[0]
    # Each finding is a decision chapter at the end, so the findings step names them alone (SE#1826,
    # requirement 9: nothing twice).
    fields["findings"] = "\n".join(f"- {item['finding']}. {item['title'].strip()} ({item['kind']})"
                                   for item in block["findings"]) or "None."
    steps = [(item["heading"], review.demoted(str(fields.get(item["name"]) or "None.").strip(), -1).strip())
             for item in overhaul_template()["fields"]]
    return steps, [finding_chapter(item) for item in block["findings"]]


def run_deck(args: argparse.Namespace) -> int:
    work_tickets = sibling("work_tickets")
    text = work_tickets.read_file(args.draft, "the overhaul draft")
    block = judged(text, args.overhaul)
    go_door = sibling("go_door")
    count = len(block["findings"])
    try:
        steps, decisions = deck_parts(text, block, args.overhaul)
    except go_door.GoDoorError as error:
        raise work_tickets.QueueError(f"Overhaul #{args.overhaul}: {error}") from None
    kind = sibling("issue_kinds").OVERHAUL
    code, said = go_door.run_deck(kind, f"Overhaul #{args.overhaul}",
                                  f"{len(block['verdicts'])} rules judged: {count} finding{'' if count == 1 else 's'}",
                                  steps, decisions, args.destination, args.host, args.answers)
    if code:
        raise work_tickets.QueueError(f"Overhaul #{args.overhaul}: {said.removeprefix('render run-deck: ')}")
    print(f"Overhaul #{args.overhaul}: the report is the deck {args.destination}, its one file: a "
          f"title page, {len(steps)} steps and {len(decisions) + kind.anything_else} decision chapter(s)"
          + (", the person's answers recorded" if args.answers else ""))
    return 0


def run_file(args: argparse.Namespace) -> int:
    work_tickets, retro = sibling("work_tickets"), sibling("retro")
    root = work_tickets.worktree_root(args.worktree)
    tracker = work_tickets.resolve_repo(root, args.repo)
    text = work_tickets.read_file(args.draft, "the overhaul draft")
    block = judged(text, args.overhaul)
    findings = block["findings"]
    steps = retro.file_steps(tracker, args.overhaul, [report(text, block, args.overhaul)],
                             findings=len(findings), what="overhaul")
    status = (" and closed it, as it has no finding" if not findings
              else f"; blessed, the filing gate open, it stays open until each of its "
                   f"{len(findings)} findings has an outcome")
    if work_tickets.hand_off():
        print("gh is not signed in, so the session runs these GitHub steps with its GitHub tools:")
        print(steps.text())
    else:
        door = work_tickets.filing_door(root, tracker)
        if door is not None:
            checked(door, args.overhaul, "retro.py overhaul-file")
        work_tickets.run_plan(steps, work_tickets.tracker_actions(root, tracker))
        print(f"Posted the report of overhaul #{args.overhaul}{status}")
    kinds = [item["kind"] for item in findings]
    print(f"Overhaul #{args.overhaul}: {kinds.count(WORK)} {WORK} and {kinds.count(DECISION)} "
          f"{DECISION} finding(s), {sum(item['rule_change'] for item in findings)} of them rule "
          f"changes; no issue filed: SE files each with `work_tickets.py file --finding "
          f"{args.overhaul}:<k>` or records it declined or merged with `retro.py outcome`, and the "
          "last outcome closes the overhaul")
    return 0


def run_read(args: argparse.Namespace) -> int:
    work_tickets, retro = sibling("work_tickets"), sibling("retro")
    root = work_tickets.worktree_root(args.worktree)
    door = door_for(retro, work_tickets, args, root)
    checked(door, args.overhaul, "retro.py overhaul-read")
    found = gather(args.overhaul, door, book_rules(root), overhaul_facts(root),
                   datetime.now(timezone.utc), retro.git_show(root), countdown_on(root), root)
    if found is None:
        directory = args.answers or Path("<dir>")
        then = (f"retro.py overhaul-read {args.overhaul} --answers {directory}"
                f"{f' --out {args.out}' if args.out else ''}{' --json' if args.json else ''}"
                f"{f' --repo {args.repo}' if args.repo else ''} --worktree {root}")
        print("gh is not signed in, so the session runs these GitHub steps with its GitHub tools "
              f"and saves their answers into {directory}:")
        print(work_tickets.Plan(f"the draft of overhaul #{args.overhaul}", tuple(door.missing),
                                then).text())
        return 0
    output = (json.dumps(found.data(), indent=2, ensure_ascii=False) + "\n" if args.json
              else draft(found))
    if args.out:
        args.out.write_text(output, encoding="utf-8", newline="\n")
        print(f"Wrote the overhaul draft of #{args.overhaul} to {args.out}: {len(found.rules)} "
              f"rules, {len(found.retros)} retro(s) since the last overhaul")
    else:
        sys.stdout.write(output)
    return 0
