"""The door to SE's one review trigger (scripts/review_door.py): each call runs `se review-due`
through the process door, the session's binary first, and the trigger's own command from SE's
components with `go run` where that binary is older than the verb or missing. Its contract holds
the door's fake (tests/fake_review_due.py) to the real trigger (components/review-due), answer for
answer."""

from __future__ import annotations

import json
from pathlib import Path

import pytest

import process_door
import review_door
import go_door
from fake_processes import Answer
import fake_review_due
import fake_review_filing

ROOT = Path(__file__).resolve().parents[1]
REQUEST = {"now": "2026-11-12T00:00:00Z", "issues": [], "pulls": []}


@pytest.fixture
def binary(tmp_path: Path, monkeypatch: pytest.MonkeyPatch) -> Path:
    named = tmp_path / "se-9.9.9"
    named.write_text("", encoding="utf-8")
    monkeypatch.setattr(go_door, "binary", lambda root=go_door.ROOT: str(named))
    return named


def test_the_door_runs_the_sessions_binary_with_the_request_on_stdin(binary, fake_processes):
    fake_processes.on(lambda call: call.words[:2] == [str(binary), "review-due"],
                      lambda call: Answer(0, json.dumps({"asked": json.loads(call.stdin)})))
    assert review_door.ask(REQUEST) == {"asked": REQUEST}


def test_a_binary_older_than_the_verb_hands_the_call_to_go_run_in_ses_components(binary, fake_processes):
    fake_processes.on(lambda call: call.words[:2] == [str(binary), "review-due"],
                      lambda call: Answer(2, "", 'se: no command "review-due"\n'))
    answer = review_door.ask(REQUEST)
    ran = fake_processes.calls[-1]
    assert ran.words == ["go", "run", "./cmd/review-due"]
    assert Path(ran.cwd) == ROOT / "components"
    assert answer["retro"]["settings"]["budget"] == 7 and answer["overhaul"]["settings"]["budget"] == 3


def test_an_answer_without_a_needed_field_hands_the_call_to_go_run(binary, fake_processes):
    """A released binary older than a field (`failure_marks`, SE#1747) answers without it: the door
    asks SE's components, as the real `work_tickets.py mark` needed on its first run."""
    fake_processes.on(lambda call: call.words[:2] == [str(binary), "review-due"],
                      lambda call: Answer(0, json.dumps({"retro": {}, "overhaul": {}})))
    answer = review_door.ask(REQUEST, needs=("failure_marks",))
    assert fake_processes.calls[-1].words == ["go", "run", "./cmd/review-due"]
    assert answer["failure_marks"] == ["red-main", "limit-stop"]


def test_a_refusal_names_the_triggers_reason(binary, fake_processes):
    fake_processes.on(lambda call: call.words[:2] == [str(binary), "review-due"],
                      lambda call: Answer(1, "", "se review-due: retro.budget and overhaul.budget take 11% "
                                                 "together; reviews may take at most 10% of the time\n"))
    with pytest.raises(review_door.ReviewDoorError, match="take 11% together"):
        review_door.ask(REQUEST)


def issue(number: int, title: str, state: str = "closed", created: str = "", closed: str = "",
          updated: str = "", labels: tuple[str, ...] = ("work",), reason: str = "") -> dict:
    return {"number": number, "title": title, "state": state,
            "state_reason": reason or ("completed" if state == "closed" else ""), "labels": list(labels),
            "created_at": created, "closed_at": closed, "updated_at": updated or closed or created}


def landing(number: int, merged: str) -> dict:
    return {"number": 1000 + number, "base": "main", "body": f"Fixes #{number}", "merged_at": merged}


def cases() -> dict[str, dict]:
    """The requests the contract sends: what counts, the min gap and its control loop, a run's
    window, runs started together, and the settings' refusals."""
    runs = [issue(1, "retro-due-1", created="2026-10-01T00:00:00Z", closed="2026-10-01T02:00:00Z", labels=("retro",)),
            issue(2, "retro-due-2", created="2026-10-11T00:00:00Z", closed="2026-10-11T14:00:00Z", labels=("retro",)),
            issue(3, "overhaul-20261012", created="2026-10-12T00:00:00Z", closed="2026-10-13T00:00:00Z",
                  labels=("discovery",)),
            issue(4, "docs/retro-20261020", created="2026-10-20T00:00:00Z", closed="2026-10-21T00:00:00Z",
                  labels=()),
            issue(5, "retro-due-5", created="2026-10-20T00:00:00Z", closed="2026-10-20T00:30:00Z",
                  labels=("retro",), reason="not_planned")]
    work = [issue(10 + n, f"feat/n{n}", closed=f"2026-10-2{n}T00:00:00Z") for n in range(1, 6)]
    work += [issue(20, "feat/x", state="open", updated="2026-10-24T00:00:00Z", labels=("work", "escalated")),
             issue(21, "feat/y", closed="2026-10-25T00:00:00Z", labels=("work", "escalated")),
             issue(22, "feat/z", closed="2026-10-26T00:00:00Z", reason="duplicate"),
             issue(23, "feat/red", closed="2026-10-27T00:00:00Z", labels=("work", "red-main")),
             issue(24, "feat/stop", state="open", updated="2026-10-27T00:00:00Z",
                   labels=("work", "limit-stop", "escalated"))]
    pulls = [landing(10 + n, f"2026-10-2{n}T00:00:00Z") for n in range(1, 6)] + [
        landing(21, "2026-10-24T00:00:00Z"), landing(22, "2026-10-26T00:00:00Z"),
        landing(23, "2026-10-27T00:00:00Z"),
        {"number": 2000, "base": "main", "body": "Closes https://example.com/owner/repo/issues/20",
         "merged_at": ""}]
    history = {"tracker": "owner/repo", "base": "main", "issues": runs + work, "pulls": pulls}
    return {
        "history": {**history, "now": "2026-10-30T00:00:00Z"},
        "held": {**history, "now": "2026-10-21T12:00:00Z",
                 "settings": {"retro": {"due_after": 1}, "overhaul": {"subset_tests": "warn"}}},
        "other budgets": {**history, "now": "2026-11-30T00:00:00Z",
                            "settings": {"retro": {"budget": 5}, "overhaul": {"budget": 5}}},
        "a run's window": {**history, "now": "2026-12-01T00:00:00Z", "run": 4},
        "an open run": {**history, "now": "2026-10-30T00:00:00Z",
                        "issues": history["issues"] + [issue(30, "retro-due-30", state="open",
                                                             created="2026-10-28T00:00:00Z", labels=("retro",))]},
        "nothing read": {"now": "2026-10-30T00:00:00Z"},
        "a budget over the total": {**history, "settings": {"retro": {"budget": 8}}},
        "a fraction": {**history, "settings": {"overhaul": {"days": 1.5}}},
        "a run not read": {**history, "run": 99},
    }


@pytest.mark.spawns("contract: review-due, the fake answers every case as the Go trigger does")
def test_the_fake_answers_as_the_go_trigger():
    for name, request in cases().items():
        stdin = json.dumps(request)
        done = process_door.run(["go", "run", "./cmd/review-due"], input=stdin, capture_output=True, text=True,
                                encoding="utf-8", cwd=ROOT / "components")
        code, out, err = fake_review_due.answer_text(stdin)
        assert done.returncode == code, f"{name}: {done.stderr}"
        if code:
            # go run adds its own "exit status 1" line after the trigger's reason.
            reason = done.stderr.splitlines()[0].replace("review-due: ", "", 1)
            assert reason == err.strip().replace("se review-due: ", "", 1), name
        else:
            assert json.loads(done.stdout) == json.loads(out), name


def filing_cases() -> dict[str, dict]:
    """The filing requests the contract sends: each decision of the filing stage, passing and
    refused."""
    report = "<!-- se:retro-state report findings=3 -->\nThe report is in."
    declined = "<!-- se:retro-outcome finding=1 kind=declined value=no%20time%20%E2%80%94%20later -->\nFinding 1"
    blessed = "<!-- se:retro-state blessed findings=2 -->\n<!-- se:retro-blessed sha256=" + "a" * 64 + " -->\nBlessed"
    work = {"state": "open", "labels": ["work"], "body": "Takes retro #7 finding 2."}
    outcome = {"run": 7, "kind": "retro", "open": True, "comments": [report, declined], "finding": 2,
               "outcome": "issue", "value": "40", "issue": work}
    gate = {"command": "file", "runs": [], "due": {}, "post_report": "`retro.py file {run}` (draft retro-{run}.md)"}
    bless = {"run": 7, "comments": [], "closed": False, "parts": ["part 1", "part 2"], "findings": 2,
             "digest": "a" * 64}
    return {
        "a running run": {"ask": "state", "comments": ["hello"]},
        "a report with an outcome": {"ask": "state", "comments": [report, declined]},
        "a blessed run": {"ask": "state", "comments": [blessed]},
        "conflicting outcomes": {"ask": "state", "comments": [report, declined, declined.replace("no%20", "yes%20")]},
        "an outcome outside": {"ask": "state", "comments": [report, declined.replace("finding=1", "finding=4")]},
        "outcomes without a state": {"ask": "state", "comments": [declined]},
        "done too early": {"ask": "state", "comments": [report.replace("report", "done", 1)]},
        "a retro's report": {"ask": "report", "report": {"number": 7, "findings": 3, "blesses": False}},
        "an overhaul's report": {"ask": "report", "report": {"number": 8, "findings": 3, "blesses": True}},
        "an empty report": {"ask": "report", "report": {"number": 9, "findings": 0, "blesses": True}},
        "an issue outcome": {"ask": "outcome", "outcome": outcome},
        "the last outcomes": {"ask": "outcome", "outcome": {**outcome, "comments": [report, declined, declined.replace("finding=1", "finding=3")]}},
        "the same outcome again": {"ask": "outcome", "outcome": {**outcome, "outcome": "declined", "finding": 1, "value": "no time — later"}},
        "another outcome": {"ask": "outcome", "outcome": {**outcome, "outcome": "declined", "finding": 1, "value": "x"}},
        "a merge into itself": {"ask": "outcome", "outcome": {**outcome, "outcome": "merged", "value": "2"}},
        "an issue naming another finding": {"ask": "outcome", "outcome": {**outcome, "issue": {**work, "body": "retro #7 finding 3"}}},
        "a ride-along in another repository, named in a comment": {"ask": "outcome", "outcome": {
            **outcome, "value": "owner/other#12", "issue": {**work, "body": "Another goal.",
                                                             "comments": ["Also takes retro #7 finding 2."]}}},
        "a ride-along named nowhere": {"ask": "outcome", "outcome": {
            **outcome, "value": "owner/other#12", "issue": {**work, "body": "Another goal.", "comments": ["no"]}}},
        "a missing issue": {"ask": "outcome", "outcome": {**outcome, "issue": None}},
        "a running run's outcome": {"ask": "outcome", "outcome": {**outcome, "comments": []}},
        "a blessed overhaul's last outcome": {"ask": "outcome", "outcome": {**outcome, "kind": "overhaul", "comments": [blessed, declined], "issue": {**work, "body": "overhaul #7 finding 2"}}},
        "a blessing": {"ask": "bless", "bless": bless},
        "a resumed blessing": {"ask": "bless", "bless": {**bless, "comments": [
            "<!-- se:retro-state blessed findings=2 -->\n<!-- se:retro-blessed sha256=" + "a" * 64
            + " -->\nBlessed: the filing gate is open. Finding outcomes are tracked separately.", "part 1"]}},
        "another draft's blessing": {"ask": "bless", "bless": {**bless, "comments": [blessed]}},
        "a closed empty report": {"ask": "bless", "bless": {**bless, "closed": True, "comments": [
            "<!-- se:retro-state done findings=0 -->"], "findings": 0}},
        "closed without it": {"ask": "bless", "bless": {**bless, "closed": True}},
        "nothing open": {"ask": "gate", "gate": gate},
        "a retro due": {"ask": "gate", "gate": {**gate, "due": {"retro": {"due": True, "reason": "20 came back"}}}},
        "an overhaul due": {"ask": "gate", "gate": {**gate, "due": {"overhaul": {"due": True, "reason": "3 retros"}}}},
        "a retro running": {"ask": "gate", "gate": {**gate, "runs": [{"number": 7, "kind": "retro", "comments": []}]}},
        "an overhaul running": {"ask": "gate", "gate": {**gate, "runs": [{"number": 8, "kind": "overhaul", "comments": []}]}},
        "two open": {"ask": "gate", "gate": {**gate, "runs": [{"number": 7, "kind": "retro", "comments": [report]},
                                                              {"number": 8, "kind": "overhaul", "comments": []}]}},
        "a report in": {"ask": "gate", "gate": {**gate, "runs": [{"number": 7, "kind": "retro", "comments": [report]}]}},
        "a blessed run holds nothing": {"ask": "gate", "gate": {**gate, "runs": [{"number": 7, "kind": "retro", "comments": [blessed]}]}},
        "its finding": {"ask": "gate", "gate": {**gate, "runs": [{"number": 7, "kind": "retro", "comments": [report]}],
                                                "finding": {"run": 7, "finding": 2, "kind": "retro", "comments": [report], "body": "retro #7 finding 2"}}},
        "a finding with an outcome": {"ask": "gate", "gate": {**gate, "runs": [{"number": 7, "kind": "retro", "comments": [report, declined]}],
                                                              "finding": {"run": 7, "finding": 1, "kind": "retro", "comments": [report, declined], "body": "retro #7 finding 1"}}},
        "a finding out of range": {"ask": "gate", "gate": {**gate, "runs": [{"number": 7, "kind": "retro", "comments": [report]}],
                                                           "finding": {"run": 7, "finding": 4, "kind": "retro", "comments": [report], "body": None}}},
        "a finding the body misses": {"ask": "gate", "gate": {**gate, "runs": [{"number": 7, "kind": "retro", "comments": [report]}],
                                                              "finding": {"run": 7, "finding": 2, "kind": "retro", "comments": [report], "body": "retro #7"}}},
        "a finding of no run": {"ask": "gate", "gate": {**gate, "finding": {"run": 7, "finding": 2, "kind": "", "comments": [], "body": ""}}},
        "a finding beside another run": {"ask": "gate", "gate": {**gate, "runs": [{"number": 7, "kind": "retro", "comments": [report]},
                                                                                {"number": 8, "kind": "overhaul", "comments": []}],
                                                                 "finding": {"run": 7, "finding": 2, "kind": "retro", "comments": [report], "body": "retro #7 finding 2"}}},
        "a running run's finding": {"ask": "gate", "gate": {**gate, "runs": [{"number": 7, "kind": "retro", "comments": []}],
                                                            "finding": {"run": 7, "finding": 2, "kind": "retro", "comments": [], "body": "retro #7 finding 2"}}},
        "a blessed run's finding": {"ask": "gate", "gate": {**gate, "runs": [{"number": 7, "kind": "retro", "comments": [blessed]}, {"number": 8, "kind": "overhaul", "comments": []}],
                                                            "finding": {"run": 7, "finding": 2, "kind": "retro", "comments": [blessed], "body": "Retro #7 Finding 2"}}},
        "a finding from another command": {"ask": "gate", "gate": {**gate, "command": "backlog file", "finding": {"run": 7, "finding": 2, "kind": "retro", "comments": [], "body": ""}}},
        "an ask of nothing": {"ask": "nothing"},
        "an overhaul's finding named": {"ask": "names", "names": {"text": "Takes Overhaul #8 finding 3.", "run": 8, "finding": 3}},
        "no finding named": {"ask": "names", "names": {"text": "retro #8 finding 31", "run": 8, "finding": 3}},
    }


@pytest.mark.spawns("contract: review-filing, the fake answers every case as the Go filing stage does")
def test_the_filing_fake_answers_as_the_go_filing_stage():
    for name, request in filing_cases().items():
        stdin = json.dumps(request)
        done = process_door.run(["go", "run", "./cmd/review-filing"], input=stdin, capture_output=True,
                                text=True, encoding="utf-8", cwd=ROOT / "components")
        code, out, err = fake_review_filing.answer_text(stdin)
        assert done.returncode == code, f"{name}: {done.stderr or done.stdout}"
        if code:
            reason = done.stderr.splitlines()[0].replace("review-filing: ", "", 1)
            assert reason == err.strip().replace("se review-filing: ", "", 1), name
        else:
            assert json.loads(done.stdout) == json.loads(out), name
