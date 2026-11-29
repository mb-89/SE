"""The review door's fake for the verb `se review-filing` (components/review-due filing.go): each
decision of the review's filing stage answered in-process as the Go stage answers it, word for
word. The door's contract (tests/test_review_door.py) holds it to the real one."""

from __future__ import annotations

import json
import re
from urllib.parse import quote, unquote

STATE = re.compile(r"<!-- se:retro-state (report|done|blessed) findings=(\d+) -->")
OUTCOME = re.compile(r"<!-- se:retro-outcome finding=(\d+) kind=(issue|declined|merged) value=([A-Za-z0-9._~%-]+) -->")
BLESSED = re.compile(r"<!-- se:retro-blessed sha256=([a-f0-9]{64}) -->")
HELP = 'docs/fleet.md "Retro due"'
FILED = "{filed}"


class Refused(ValueError):
    """What the stage refuses, as it says it."""


def names(text: str, kind: str, run: int, finding: int) -> bool:
    return any((int(m[1]), int(m[2])) == (run, finding)
               for m in re.finditer(rf"(?i)\b{re.escape(kind)} #(\d+) finding (\d+)\b", text or ""))


def run_state(comments: list[str]) -> dict:
    states = [m for body in comments if (m := STATE.search(body))]
    outcomes: dict[int, dict] = {}
    for body in comments:
        for m in OUTCOME.finditer(body):
            got = {"kind": m[2], "value": unquote(m[3])}
            if int(m[1]) in outcomes and outcomes[int(m[1])] != got:
                raise Refused(f"Retro finding {m[1]} has conflicting recorded outcomes")
            outcomes[int(m[1])] = got
    if not states:
        if outcomes:
            raise Refused("Retro finding outcomes exist without a recorded report state")
        return {"phase": "running", "findings": None, "outcomes": {}, "marker_phase": ""}
    phase, total = states[-1][1], int(states[-1][2])
    outside = sorted(k for k in outcomes if k < 1 or k > total)
    if outside:
        raise Refused(f"Retro finding outcome(s) {', '.join(map(str, outside))} are outside the "
                      f"report's 1..{total} findings")
    if phase == "done" and len(outcomes) != total:
        raise Refused(f"The retro is marked done with {len(outcomes)} of {total} finding outcomes")
    return {"phase": "blessed" if phase == "blessed" else
            "done" if phase == "done" or len(outcomes) == total else "report",
            "findings": total, "outcomes": {str(k): outcomes[k] for k in sorted(outcomes)},
            "marker_phase": phase}


def ref(value: str) -> str:
    return value if "#" in value else f"#{value}"


def state_marker(phase: str, findings: int) -> str:
    return f"<!-- se:retro-state {phase} findings={findings} -->"


def outcome_marker(finding: int, kind: str, value: str) -> str:
    detail = (f"Finding {finding}: filed as {ref(value)}." if kind == "issue" else
              f"Finding {finding}: declined — {value}." if kind == "declined" else
              f"Finding {finding}: merged into finding {value}.")
    return f"<!-- se:retro-outcome finding={finding} kind={kind} value={quote(value, safe='')} -->\n{detail}"


def report(number: int, findings: int, blesses: bool) -> list[dict]:
    if blesses and findings:
        return [{"comment": state_marker("blessed", findings) + "\n" + (
            f"The report is in and blesses the overhaul; the filing gate is open. File each of its "
            f"{findings} findings with `work_tickets.py file --finding {number}:<k>`, or record it "
            "with `retro.py outcome`; the last outcome closes it.")}]
    steps = [{"comment": state_marker("report", findings) + "\n"
              f"The report is in; record an outcome for each of its {findings} findings."}]
    if findings == 0:
        steps += [{"comment": state_marker("done", 0)}, {"close": True}]
    return steps


def outcome(req: dict) -> dict:
    state = run_state(req.get("comments") or [])
    run = f"{req['kind']} #{req['run']}"
    if state["findings"] is None:
        raise Refused(f"retro.py outcome: {run} is still running; its report must be in before "
                      "recording outcomes")
    total, finding, kind, value = state["findings"], req["finding"], req["outcome"], req["value"]
    if finding > total:
        raise Refused(f"retro.py outcome: finding {finding} is not in {run}'s report (1..{total})")
    if kind == "issue":
        issue = req.get("issue")
        if issue is None:
            raise Refused(f"retro.py outcome: work issue {ref(value)} does not exist")
        texts = [issue.get("body") or "", *(issue.get("comments") or [])]
        if (str(issue.get("state")).lower() != "open"
                or "work" not in {label.lower() for label in issue.get("labels") or []}
                or not any(names(text, req["kind"], req["run"], finding) for text in texts)):
            raise Refused(f"retro.py outcome: {ref(value)} must be an open work issue whose body or "
                          f"a comment names `{run} finding {finding}`")
    elif kind == "merged":
        if int(value) == finding or int(value) > total:
            raise Refused(f"retro.py outcome: finding {finding} must merge into a different finding "
                          f"in 1..{total}")
    elif kind != "declined":
        raise Refused(f'retro.py outcome: "{kind}" is no outcome (issue, declined, merged)')
    previous = state["outcomes"].get(str(finding))
    if previous is not None and previous != {"kind": kind, "value": value}:
        raise Refused(f"retro.py outcome: finding {finding} already has outcome {previous['kind']} "
                      f"{previous['value']!r}")
    steps, count = [], len(state["outcomes"])
    if previous is None:
        steps.append({"comment": outcome_marker(finding, kind, value)})
        count += 1
    complete = count == total
    if complete:
        if state["marker_phase"] not in ("done", "blessed"):
            steps.append({"comment": state_marker("done", total)})
        if req.get("open"):
            steps.append({"close": True})
    if not steps:
        return {"steps": [], "then": f"{run[0].upper()}{run[1:]} finding {finding} already has this outcome"}
    then = (f"{run} is done and closed" if complete and req.get("open") else
            f"{run} stays blessed; filing gate open" if state["marker_phase"] == "blessed" else
            f"{run} is done and closed" if complete else f"{run} remains open for its other findings")
    return {"steps": steps, "then": then}


def bless(req: dict) -> dict:
    given = req.get("comments") or []
    marker = (state_marker("blessed", req["findings"]) + "\n"
              f"<!-- se:retro-blessed sha256={req['digest']} -->\n"
              "Blessed: the filing gate is open. Finding outcomes are tracked separately.")
    approvals = [body for body in given if BLESSED.search(body)]
    if approvals and approvals[-1] != marker:
        raise Refused(f"bless: retro #{req['run']} was blessed with a different draft; restore that "
                      "answered draft before retrying")
    if req.get("closed") and not approvals:
        try:
            done = run_state(given)["phase"] == "done"
        except Refused:
            done = False
        if done:
            return {"marker": marker, "steps": [], "done": True}
        raise Refused(f"bless: retro #{req['run']} is already closed without this blessing; "
                      "nothing was written")
    pending = iter(given[given.index(marker) + 1:] if approvals and marker in given else [])
    steps = [] if approvals else [{"comment": marker}]
    steps += [{"comment": part} for part in req.get("parts") or []
              if not any(item == part for item in pending)]
    if not req.get("closed"):
        steps.append({"close": True})
    return {"marker": marker, "steps": steps, "done": False}


def gate(req: dict) -> dict:
    command = req["command"]
    held = (f"{command} files no other issue until every finding has an outcome and the run is "
            f"done; running work goes on ({HELP})")
    holding = []
    for run in req.get("runs") or []:
        state = run_state(run.get("comments") or [])
        if state["marker_phase"] != "blessed":
            holding.append((run, state))
    named = ", ".join(f"{run['kind']} #{run['number']}" for run, _ in holding) or "none"

    def refuse(text: str) -> dict:
        return {"refusal": text, "kind": "", "file_first": ""}

    finding = req.get("finding")
    if finding is not None:
        ref = f"{finding['run']}:{finding['finding']}"
        if command != "file":
            return refuse(f"work_tickets.py {command}: --finding is supported only by file")
        state = run_state(finding.get("comments") or [])
        kind = finding.get("kind") or ""
        if not kind:
            return refuse(f"work_tickets.py file --finding {ref}: #{finding['run']} is no run of retro or overhaul")
        if state["marker_phase"] != "blessed" and [run["number"] for run, _ in holding] != [finding["run"]]:
            return refuse(f"work_tickets.py file --finding {ref}: {kind} #{finding['run']} is not the "
                          f"only open run ({named})")
        if state["phase"] not in ("report", "blessed") or state["findings"] is None:
            return refuse(f"work_tickets.py file --finding {ref}: {kind} #{finding['run']} is "
                          f"{state['phase']}, not in report state")
        if finding["finding"] > state["findings"]:
            return refuse(f"work_tickets.py file --finding {ref}: finding {finding['finding']} is not "
                          f"in the report (1..{state['findings']})")
        recorded = state["outcomes"].get(str(finding["finding"]))
        if recorded is not None:
            return refuse(f"work_tickets.py file --finding {ref}: already recorded as "
                          f"{recorded['kind']} {recorded['value']!r}")
        if finding.get("body") is not None and not names(finding["body"], kind, finding["run"],
                                                         finding["finding"]):
            return refuse(f"file --finding {ref}: the work issue body must name exactly "
                          f"`{kind} #{finding['run']} finding {finding['finding']}`")
        return {"refusal": "", "kind": kind, "file_first": ""}
    if holding:
        if len(holding) == 1:
            run, state = holding[0]
            if state["phase"] == "report":
                return refuse(f"work_tickets.py {command}: {named} is in report state; file only its "
                              f"findings with `work_tickets.py file --finding {run['number']}:<k>`, or "
                              f"record declined/merged outcomes with `retro.py outcome`; {held}")
            if run["kind"] == "retro":
                post = str(req.get("post_report") or "").replace("{run}", str(run["number"]))
                return refuse(f"work_tickets.py {command}: the retro #{run['number']} is open and its "
                              f"report is not in; post it with {post}, then file its findings with "
                              f"`--finding {run['number']}:<k>`; {held}")
        return refuse(f"work_tickets.py {command}: the {named} {'is' if len(holding) == 1 else 'are'} "
                      f"open; {held}")
    for kind in ("retro", "overhaul"):
        countdown = (req.get("due") or {}).get(kind) or {}
        if countdown.get("due"):
            article = "an" if kind == "overhaul" else "a"
            return {"refusal": f"work_tickets.py {command}: {article} {kind} is due "
                               f"({countdown.get('reason', '')}), filed first: {FILED}; {held}",
                    "kind": "", "file_first": kind}
    return {"refusal": "", "kind": "", "file_first": ""}


def answer(request: dict) -> object:
    ask = request.get("ask")
    if ask == "state":
        return run_state(request.get("comments") or [])
    if ask == "report" and request.get("report") is not None:
        given = request["report"]
        return report(given.get("number", 0), given.get("findings", 0), bool(given.get("blesses")))
    if ask == "outcome" and request.get("outcome") is not None:
        return outcome(request["outcome"])
    if ask == "bless" and request.get("bless") is not None:
        return bless(request["bless"])
    if ask == "gate" and request.get("gate") is not None:
        return gate(request["gate"])
    if ask == "names" and request.get("names") is not None:
        given = request["names"]
        return {"kind": next((kind for kind in ("retro", "overhaul") if names(
            given.get("text") or "", kind, given.get("run", 0), given.get("finding", 0))), "")}
    raise Refused(f'the request asks "{ask or ""}" with no request of that name; ask state, report, '
                  "outcome, bless, gate or names")


def answer_text(stdin: str) -> tuple[int, str, str]:
    """The verb's exit code, stdout and stderr for the request `stdin`."""
    try:
        return 0, json.dumps(answer(json.loads(stdin)), ensure_ascii=False) + "\n", ""
    except Refused as error:
        return 1, "", f"se review-filing: {error}\n"
