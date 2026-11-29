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
import template_door
from fake_processes import Answer
import fake_review_due

ROOT = Path(__file__).resolve().parents[1]
REQUEST = {"now": "2026-11-12T00:00:00Z", "issues": [], "pulls": []}


@pytest.fixture
def binary(tmp_path: Path, monkeypatch: pytest.MonkeyPatch) -> Path:
    named = tmp_path / "se-9.9.9"
    named.write_text("", encoding="utf-8")
    monkeypatch.setattr(template_door, "binary", lambda root=template_door.ROOT: str(named))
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
