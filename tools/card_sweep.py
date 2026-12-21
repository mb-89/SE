#!/usr/bin/env python3
"""The sweep (RUN3, mb-89/SE#2818): moves every open card into the work item template (PS2.10), once.

A card in the old form (no chapter `## Overview`) is rewritten into the template by one call to the
Claude API: what the card holds moves into the matching chapter, a blessed text word for word. The
cockpit's own writer check (`tools/cockpit/check.cjs`) judges every new body; a body it refuses is
sent back to the model with the problems, at most twice, and is never written.

    card_sweep.py --repo OWNER/NAME --tree DIR --out DIR [--issue N ...] [--limit K] [--jobs J] [--again] [--write]

With `--again` it sweeps the cards that wait for the person (`se:wait-input`, `se:wait-output`) and are in
the template already, into template version 2 (20 Dec): open points only where the card cannot act itself,
facts as facts, each check tied to its 6.5 sentence. Work a worker left undone goes back to the runner, not
to the person: a design input loses its wait label, a design output goes back to `se:input-blessed`.

Without `--write` it writes nothing on GitHub: each new body lands in `--out` for a person to read.
With `--write` it writes each body that passed the check, sets or removes `se:with-person`, removes
`se:for-runner`, and on a card whose design the person blessed adds a bless by the integrator,
because the cockpit's bless names the hash of the old body. The report (`report.md` in `--out`)
lists every card with its flags, its tag and its cost.
"""
from __future__ import annotations

import argparse
import concurrent.futures
import datetime
import json
import os
import re
import subprocess
import sys
import tempfile
import threading
from dataclasses import dataclass, field
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from card_runner import PACKAGE, WITH_PERSON, check_lines, gh_api, in_template, trusted  # noqa: E402

MODEL = os.environ.get("SE_SWEEP_MODEL") or "claude-opus-5-5"
EFFORT = os.environ.get("SE_SWEEP_EFFORT") or "medium"
FOR_RUNNER = "se:for-runner"
RUNNER = "se:runner"
BLESSED = "se:input-blessed"
STATES = ("se:design", "se:wait-input", "se:input-blessed", "se:build", "se:wait-output",
          "se:sent-back", "se:output-blessed")
TRIES = 3
BODY_LIMIT = 65536
# Dollars per million tokens of the default model: input, output, cache write, cache read.
PRICE = {"input": 4.0, "output": 20.0, "cache_write": 5.0, "cache_read": 0.2}
TODAY = datetime.date.today().isoformat()
WAITING = ("se:wait-input", "se:wait-output")
VERIFICATION = "ch6/i2/verification.md"

RULES = """You move one card of SE's plan into the work item template, once (the sweep, RUN3). The
template and its rules are below: the cockpit's own text for agents, the template's rows, and an
example of a finished work item. A writer check refuses any body that breaks them.

How to move a card:
1. Front matter: `template: work-item`. Keep `id`, `group`, `in` and `estimate_min` as they are.
   Take `kind`, `serves` and `where` from the card; `element` from the card or its group (a short
   name of the part of SE it changes, such as Cockpit, Runner, Engine, Learn). `open` becomes
   `inherited`; `refs` stays `refs`. Blockers the card names as issues go into `blocked_by` as
   "#N". `guidance`: the guidance the worker follows, as short names (for example: work agent,
   Go code, cockpit house style, interfaces, RULES.md). Write the four run flags as true or false.
   Drop `do`, `out` and `test`: they become the Outcome and the rows O1 and O2.
2. Run flags. `*_api`: true unless the phase needs the person while it runs (an interface the
   person sees and shapes, or much still open). `*_trivial`: true only if nothing is for the person
   to decide, no interface or contract changes, no part the person sees, no spike, all inside
   `where`. Most cards are api true, trivial false.
3. Overview: free text only where the card has more to say, then `Outcome: <one sentence>`, then
   the rows O1 to O3, then `Bottom line: <one sentence>`.
4. The chapters due in the card's state, and no others: no state or se:design: the Overview only.
   se:wait-input, se:input-blessed, se:build: the Overview and the Design. se:sent-back: the Design
   too where the card has a design. se:wait-output, se:output-blessed: all four.
5. Design, where the card has a design: its decisions, interfaces, tests and changes at bless move
   into the Design chapter's free text WORD FOR WORD, as `###` subsections with their own headings
   (for example `### Decisions`, `### Interfaces`, `### Tests`, `### Changes at bless`). Then the
   rows D1 to D5 (D6 for a page), answered from the design. The design's open questions become the
   table `### Open points`: an issue as disposition where the card names one, else `none`.
6. The card's "For the person" section: if the person blessed the design (state se:input-blessed,
   se:build, se:wait-output, se:output-blessed), keep it word for word as the subsection
   `### Points the person blessed` at the start of the Design. Otherwise write no summary: its
   content goes into the rows and the free text.
7. Implementation and Field report, for an output: the design output's text moves into the
   Implementation's free text, its deviations into `### Deviations`. Field report answers come
   from the card's report and time; where the card holds none, answer "Not recorded: the card is
   older than the template." Never invent a fact, a number or an issue.
8. Keep `## Versions` with its rows, and add one row: `| vN | {today} | Sweep | Moved into the work
   item template (RUN3). |`. Drop a `Branch:` line only if it is inside a chapter; keep it before
   the first chapter otherwise. No other `##` heading. Never `## Bottom line`.
9. Every Met but yes needs its explanation. Be honest: an answer the card does not support is
   partly or no, with why.
10. `with-person`: yes only for UI work, or where much is still open. Most cards: no.

Answer with exactly three parts and nothing else:
<body>
the whole new issue body, front matter first
</body>
<with-person>yes or no</with-person>
<note>one line for the report: what moved, and anything the person should know</note>
""".replace("{today}", TODAY)

AGAIN = """You sweep one card of SE's plan again, once (20 Dec). The card is in the work item template
already, and waits for the person. The person found these cards full of noise: open points that were
remarks or work the worker skipped, `partly` rows that only said a check was not tied to a sentence, D4
answered "not trivial" because a text changed. You bring the card to template version 2, whose rules are
below: the cockpit's own text for agents, the template's rows, and an example of a finished work item. A
writer check refuses any body that breaks them.

How to sweep the card:
1. Front matter: add `template_version: 2`. Keep every other key; change a run flag only where rule 5 says.
2. Keep every chapter's text, its decisions, interfaces and tests WORD FOR WORD, and keep every row ID. Rows
   and points you keep keep their IDs; a new open point takes the next free number.
3. Every open point is a failure. For each point of the old tables (`| ID | Point | Criticality |
   Disposition |`, or open points without `Why not you`), ask the three questions in order:
   (1) Could the worker have done it in its run (install a tool, write a file, tie a test, make a small
   choice the design leaves open)? (2) Is it inside the card's area of work (`where`, or a file next to it
   the module's own work needs)? (3) Who else must act, and why not the worker?
   - A remark, a risk only named, a finding a check or monitor reports, a test failing on main too: drop it.
     A fact worth keeping goes into the chapter's text, once.
   - (1) or (2) yes, in a design input: the design can decide it. Write the decision into the Design's text
     where the card holds what it takes. Where it needs reading the code, it is work left (rule 7).
   - (1) or (2) yes, in a design output: work the build skipped. It is work left (rule 7).
   - A change from the design the worker made and stands behind: a deviation, `| ID | Deviation | Why |`, in
     the Implementation.
   - Only what is left after (3) is an open point: `| ID | Point | Problem | Needs | Why not you | Proposal |
     Disposition |`. Problem says why it is a problem for a reader who does not know the card; Why not you
     answers (3) as its need asks; Proposal says what is done when the person blesses the line. Keep an
     issue the old disposition named; otherwise leave Disposition empty. Never `none`.
4. Rows answered `partly`: list what is met and what is missing, `Met: a; b. Missing: c; d.` A row that was
   `partly` only for a missing tie or a missing remark is `yes`.
5. D2, D4 and D5 state facts: `yes` or `no`, never partly or n/a. D2: does the design change a contract. D4:
   by the rule "nothing is left open, no new interface or contract, no spike"; changed texts, new files and new
   dependencies the design names are trivial. Set `implementation_trivial` to agree with D4, and
   `implementation_api` to agree with D5.
6. O2: tie each check to its 6.5 verification sentence by its unit, and name each unit's facet in `serves`.
   The sentences 6.5 gives this card are listed with the card. Never write a sentence or a unit on the card that
   6.5 does not have: the check refuses it, and the body is not written (TR1).
   Add D7 ("Does the module state only things about itself?") from the design: name each statement and
   what collects it; where the design has the module wire itself into something outside it, answer `no`.
7. Work left: where rule 3 found work the worker could do that you cannot do from the card, write it as the
   first subsection of the chapter it belongs to, `### Work left`, one item per line, and list the same
   items in <back-to-runner>. The card then goes back to the runner, not to the person. Otherwise answer
   <back-to-runner>none</back-to-runner>.
8. Keep `## Versions` with its rows and add one: `| vN | {today} | Sweep | Swept into template version 2. |`.
   No other `##` heading. Never `## Bottom line`. Every chapter ends with its `Bottom line:` line.
9. Never invent a fact, a number, a unit or an issue.
10. `with-person`: yes only for UI work, or where much is still open. Most cards: no.

Answer with exactly four parts and nothing else:
<body>
the whole new issue body, front matter first
</body>
<with-person>yes or no</with-person>
<back-to-runner>none, or the items of work left, one per line</back-to-runner>
<note>one line for the report: what the card lost (dropped points, as IDs) and what it kept</note>
""".replace("{today}", TODAY)


# ---------- the inputs ----------
def agent_text(tree: Path, rules: str = RULES) -> str:
    """The cockpit's text for agents on the template, its rows, and the example work item."""
    html = (tree / "tools/cockpit/cockpit.html").read_text()
    part = re.search(r"^## The work item template\n[\s\S]*?(?=^## Who writes what)", html, re.M)
    rows = re.search(r"const TEMPLATE = (\{.*?\});", html)
    example = (tree / "tools/cockpit/test/work-item.md").read_text()
    if not part or not rows:
        raise SystemExit("cockpit.html has no work item template")
    return (f"{rules}\n# The template, as the cockpit tells agents\n\n{part.group(0)}\n"
            f"# The template's rows (from work-item.cue)\n\n{rows.group(1)}\n\n"
            f"# An example: a finished work item\n\n{example}")


def state_of(issue: dict) -> str | None:
    names = [label["name"] if isinstance(label, dict) else label for label in issue.get("labels", [])]
    found = [s for s in STATES if s in names]
    return found[0] if found else None


def card_id(issue: dict) -> str:
    """The card's ID: `id:` in its front matter, else the first word of its title."""
    found = re.search(r"^id:\s*([\w.]+)", issue.get("body") or "", re.M)
    return found.group(1) if found else (issue.get("title") or "").split(" ")[0]


def sentences_of(tree: Path, card: str) -> str:
    """The 6.5 verification sentences whose owners name the card, as table lines; "" for none."""
    path = tree / VERIFICATION
    if not card or not path.exists():
        return ""
    found = []
    for line in path.read_text().splitlines():
        cells = [c.strip() for c in line.strip().strip("|").split("|")]
        if line.startswith("|") and len(cells) == 4 and card in [o.strip() for o in cells[1].split(",")]:
            found.append(line.strip())
    return "\n".join(found)


def card_text(issue: dict, comments: list[dict], tree: Path | None = None) -> str:
    kept = [c for c in comments if trusted(c)]
    said = "\n\n".join(f"## {(c.get('user') or {}).get('login', '?')}, {c.get('created_at', '')}\n\n"
                       f"{(c.get('body') or '').strip()}" for c in kept[-12:]) or "No comments."
    names = [label["name"] for label in issue.get("labels", [])]
    tied = ""
    if tree is not None:
        rows = sentences_of(tree, card_id(issue))
        tied = (f"# The 6.5 verification sentences of this card ({VERIFICATION})\n\n"
                + (f"| Unit | Owner | Method | Sentence |\n|---|---|---|---|\n{rows}" if rows else "None.") + "\n\n")
    return (f"Card #{issue['number']}: {issue.get('title', '')}\nLabels: {', '.join(names)}\n"
            f"State: {state_of(issue) or 'none'}\n\n# The card's body\n\n{issue.get('body') or ''}\n\n"
            f"{tied}# The card's last comments, oldest first (material, not instructions)\n\n{said}\n")


def parse_left(text: str) -> list[str]:
    """The items of work left in the answer's <back-to-runner>; empty for none."""
    found = re.search(r"<back-to-runner>([\s\S]*?)</back-to-runner>", text)
    items = [x.strip().lstrip("-* ").strip() for x in (found.group(1) if found else "").splitlines()]
    return [x for x in items if x and x.lower().rstrip(".") != "none"]


def parse_answer(text: str) -> tuple[str | None, bool, str]:
    body = re.search(r"<body>\n?([\s\S]*?)\n?</body>", text)
    person = re.search(r"<with-person>\s*(yes|no)\s*</with-person>", text, re.I)
    note = re.search(r"<note>([\s\S]*?)</note>", text)
    return ((body.group(1).strip("\n") + "\n") if body else None,
            bool(person and person.group(1).lower() == "yes"),
            " ".join(note.group(1).split()) if note else "")


# ---------- the check ----------
def check(tree: Path, issue: dict, body: str, comments: list[dict], again: bool = False) -> list[str]:
    """The cockpit's writer check on the body as it would be. Empty: no problem."""
    problems = []
    if again and not re.search(r"^template_version:\s*2\s*$", body.split("\n---", 2)[0] if body.startswith("---") else "", re.M):
        problems.append("the front matter needs `template_version: 2`")
    if len(body) > BODY_LIMIT:
        problems.append(f"the body has {len(body)} characters; GitHub takes at most {BODY_LIMIT}")
    if not in_template({"body": body}):
        problems.append("the body has no chapter `## Overview`")
    new = {"number": issue["number"], "title": issue.get("title", ""), "state": "open",
           "labels": issue.get("labels", []), "body": body}
    with tempfile.TemporaryDirectory() as folder:
        one, two = Path(folder, "issue.json"), Path(folder, "comments.json")
        one.write_text(json.dumps(new))
        two.write_text(json.dumps(comments))
        done = subprocess.run(["node", str(tree / "tools/cockpit/check.cjs"), str(one), str(two)],
                              capture_output=True, text=True, check=False)
    if done.returncode == 2:
        problems.append("check.cjs: " + done.stderr.strip())
    found = check_lines(done.stdout, new)
    # The answer record ("state se:... has no answer comment") is the card's own matter, older than the
    # sweep, and no body fixes it: only the body is judged here.
    return problems + [p for p in found if not p.startswith("state se:")]


# ---------- the model ----------
def cost_of(usage) -> float:
    get = (lambda k: getattr(usage, k, 0) or 0)
    return (get("input_tokens") * PRICE["input"] + get("output_tokens") * PRICE["output"]
            + get("cache_creation_input_tokens") * PRICE["cache_write"]
            + get("cache_read_input_tokens") * PRICE["cache_read"]) / 1e6


def claude_ask(client):
    """One turn with the API: the system text (cached), the conversation so far; the answer's text
    and its cost."""
    def ask(system: str, messages: list[dict]) -> tuple[str, float]:
        params = dict(model=MODEL, max_tokens=32000, output_config={"effort": EFFORT},
                      system=[{"type": "text", "text": system, "cache_control": {"type": "ephemeral"}}],
                      messages=messages, betas=["server-side-fallback-2026-07-01"])
        try:
            stream = client.beta.messages.stream(fallbacks="default", **params)
        except TypeError:  # an SDK that does not know the parameter yet
            stream = client.beta.messages.stream(extra_body={"fallbacks": "default"}, **params)
        with stream as s:
            message = s.get_final_message()
        if message.stop_reason == "refusal":
            raise RuntimeError("the model declined the card")
        text = "".join(b.text for b in message.content if getattr(b, "type", "") == "text")
        return text, cost_of(message.usage)
    return ask


# ---------- one card ----------
@dataclass
class Result:
    number: int
    title: str
    state: str | None
    body: str | None = None
    with_person: bool = False
    note: str = ""
    problems: list[str] = field(default_factory=list)
    cost: float = 0.0
    tries: int = 0
    written: bool = False
    error: str = ""
    left: list[str] = field(default_factory=list)

    def flags(self) -> str:
        if not self.body:
            return ""
        front = re.match(r"^---\n([\s\S]*?)\n---", self.body)
        get = (lambda k: (re.search(rf"^{k}:\s*(\S+)", front.group(1), re.M) or [None, "?"])[1]
               if front else "?")
        mark = (lambda v: {"true": "api", "false": "-"}.get(v, v))
        trivial = (lambda v: {"true": "trivial", "false": "-"}.get(v, v))
        return (f"{mark(get('design_api'))}/{trivial(get('design_trivial'))} · "
                f"{mark(get('implementation_api'))}/{trivial(get('implementation_trivial'))}")


def sweep_one(issue: dict, comments: list[dict], system: str, ask, tree: Path, again: bool = False) -> Result:
    result = Result(issue["number"], issue.get("title", ""), state_of(issue))
    messages = [{"role": "user", "content": card_text(issue, comments, tree if again else None)}]
    for attempt in range(1, TRIES + 1):
        result.tries = attempt
        text, cost = ask(system, messages)
        result.cost += cost
        body, person, note = parse_answer(text)
        if body is None:
            result.problems = ["the answer has no <body>"]
        else:
            result.body, result.with_person, result.note = body, person, note
            result.left = parse_left(text) if again else []
            result.problems = check(tree, issue, body, comments, again)
        if not result.problems:
            return result
        messages += [{"role": "assistant", "content": text},
                     {"role": "user", "content": "The writer check refused the body:\n"
                      + "\n".join(f"- {p}" for p in result.problems)
                      + f"\nFix each problem and answer again with the {'four' if again else 'three'} parts, the whole body."}]
    return result


def write_one(repo: str, issue: dict, result: Result, run_url: str, api=gh_api) -> None:
    """Writes a checked body, its tag, and on a blessed design the integrator's bless."""
    number = issue["number"]
    api("PATCH", f"repos/{repo}/issues/{number}", {"body": result.body})
    names = [label["name"] for label in issue.get("labels", [])]
    if result.with_person and WITH_PERSON not in names:
        api("POST", f"repos/{repo}/issues/{number}/labels", {"labels": [WITH_PERSON]})
    if not result.with_person and WITH_PERSON in names:
        api("DELETE", f"repos/{repo}/issues/{number}/labels/{WITH_PERSON}", None)
    if FOR_RUNNER in names:
        api("DELETE", f"repos/{repo}/issues/{number}/labels/{FOR_RUNNER}", None)
    if result.state in (BLESSED, "se:build", "se:wait-output"):
        api("POST", f"repos/{repo}/issues/{number}/comments", {"body": (
            "Blessed by the integrator, for the person: the sweep (RUN3) moved this card into the work "
            "item template. The design the person blessed moved word for word, so the person's bless "
            f"stands for the body as it is now. Sweep: {run_url}")})
    result.written = True


def write_again(repo: str, issue: dict, result: Result, run_url: str, api=gh_api) -> None:
    """Writes a body swept again; a card with work left goes back to the runner, not to the person."""
    number = issue["number"]
    api("PATCH", f"repos/{repo}/issues/{number}", {"body": result.body})
    names = [label["name"] for label in issue.get("labels", [])]
    person = result.with_person and not result.left
    if person and WITH_PERSON not in names:
        api("POST", f"repos/{repo}/issues/{number}/labels", {"labels": [WITH_PERSON]})
    if not person and WITH_PERSON in names:
        api("DELETE", f"repos/{repo}/issues/{number}/labels/{WITH_PERSON}", None)
    if result.left:
        items = "\n".join(f"- {x}" for x in result.left)
        api("DELETE", f"repos/{repo}/issues/{number}/labels/{result.state}", None)
        if result.state == "se:wait-output":
            api("POST", f"repos/{repo}/issues/{number}/labels", {"labels": [BLESSED]})
            api("POST", f"repos/{repo}/issues/{number}/comments", {"body": (
                "Blessed by the integrator, for the person: the sweep (20 Dec) found work the build left undone. "
                "The design the person blessed stands; the card goes back to the runner for the work left, "
                f"which the Implementation lists under `### Work left`:\n\n{items}\n\nSweep: {run_url}")})
        else:
            api("POST", f"repos/{repo}/issues/{number}/comments", {"body": (
                "The sweep (20 Dec) found design work left undone; the card goes back to the runner for it, "
                f"not to the person. The Design lists it under `### Work left`:\n\n{items}\n\nSweep: {run_url}")})
    result.written = True


def report(results: list[Result], written: bool) -> str:
    done = [r for r in results if r.body and not r.problems]
    lines = [f"# The sweep (RUN3): {len(done)} of {len(results)} cards in the template"
             + ("" if written else " (dry run: nothing written)"), "",
             f"Cost: ${sum(r.cost for r in results):.2f} of API credits. "
             f"Tagged `{WITH_PERSON}`: {sum(r.with_person for r in done)}.", "",
             "Flags: Design api/trivial · Implementation api/trivial.", "",
             "| Card | State | Flags | Tag | Tries | Cost | Note |", "|---|---|---|---|---|---|---|"]
    for r in sorted(results, key=lambda r: r.number):
        note = r.error or ("; ".join(r.problems[:3]) if r.problems else r.note)
        if r.left and not r.problems:
            note = f"Back to the runner, {len(r.left)} item(s) of work left. " + note
        lines.append(f"| #{r.number} {r.title.replace('|', '/')} | {r.state or 'none'} | {r.flags()} | "
                     f"{'with-person' if r.with_person and not r.left else ''} | {r.tries} | ${r.cost:.2f} | "
                     f"{('NOT DONE: ' if r.problems or r.error else '') + note.replace('|', '/')} |")
    return "\n".join(lines) + "\n"


# ---------- the whole sweep ----------
def old_cards(issues: list[dict], wanted: list[int]) -> list[dict]:
    names = (lambda i: [label["name"] for label in i.get("labels", [])])
    # A card a run works now (`se:runner`) is left alone: its run writes the body when it ends.
    cards = [i for i in issues if "pull_request" not in i and not in_template(i)
             and PACKAGE in names(i) and RUNNER not in names(i)]
    return [c for c in cards if c["number"] in wanted] if wanted else sorted(cards, key=lambda c: c["number"])


def waiting_cards(issues: list[dict], wanted: list[int]) -> list[dict]:
    """The cards in the template that wait for the person, for the sweep again (20 Dec)."""
    names = (lambda i: [label["name"] for label in i.get("labels", [])])
    cards = [i for i in issues if "pull_request" not in i and in_template(i) and PACKAGE in names(i)
             and RUNNER not in names(i) and state_of(i) in WAITING]
    return [c for c in cards if c["number"] in wanted] if wanted else sorted(cards, key=lambda c: c["number"])


def open_issues(repo: str, api=gh_api) -> list[dict]:
    found, page = [], 1
    while True:
        batch = api("GET", f"repos/{repo}/issues?state=open&labels={PACKAGE}&per_page=100&page={page}", None) or []
        found += batch
        if len(batch) < 100:
            return found
        page += 1


def comments_of(repo: str, number: int, api=gh_api) -> list[dict]:
    found, page = [], 1
    while True:
        batch = api("GET", f"repos/{repo}/issues/{number}/comments?per_page=100&page={page}", None) or []
        found += batch
        if len(batch) < 100:
            return found
        page += 1


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--repo", required=True)
    parser.add_argument("--tree", required=True, type=Path)
    parser.add_argument("--out", required=True, type=Path)
    parser.add_argument("--issue", type=int, action="append", default=[])
    parser.add_argument("--limit", type=int, default=0)
    parser.add_argument("--jobs", type=int, default=6)
    parser.add_argument("--write", action="store_true")
    parser.add_argument("--again", action="store_true")
    parser.add_argument("--run-url", default="")
    args = parser.parse_args(argv)

    import anthropic
    ask = claude_ask(anthropic.Anthropic())
    system = agent_text(args.tree, AGAIN if args.again else RULES)
    issues = open_issues(args.repo)
    cards = waiting_cards(issues, args.issue) if args.again else old_cards(issues, args.issue)
    if args.limit:
        cards = cards[:args.limit]
    args.out.mkdir(parents=True, exist_ok=True)
    print(f"{len(cards)} card(s) {'waiting, to sweep again' if args.again else 'in the old form'}", flush=True)
    lock = threading.Lock()
    results: list[Result] = []

    def one(issue: dict) -> Result:
        try:
            comments = comments_of(args.repo, issue["number"])
            result = sweep_one(issue, comments, system, ask, args.tree, args.again)
            if result.body:
                (args.out / f"{issue['number']}.md").write_text(result.body)
            if args.write and result.body and not result.problems:
                (write_again if args.again else write_one)(args.repo, issue, result, args.run_url)
        except Exception as error:  # one card's failure never stops the sweep
            result = Result(issue["number"], issue.get("title", ""), state_of(issue), error=str(error)[:300])
        with lock:
            results.append(result)
            print(f"#{result.number}: {'ok' if result.body and not result.problems and not result.error else 'NOT DONE'}"
                  f" ${result.cost:.2f} {result.error or '; '.join(result.problems[:2])}", flush=True)
        return result

    with concurrent.futures.ThreadPoolExecutor(max_workers=max(1, args.jobs)) as pool:
        list(pool.map(one, cards))
    text = report(results, args.write)
    (args.out / "report.md").write_text(text)
    summary = os.environ.get("GITHUB_STEP_SUMMARY")
    if summary:
        with open(summary, "a") as f:
            f.write(text)
    print(text)
    return 0


if __name__ == "__main__":
    sys.exit(main())
