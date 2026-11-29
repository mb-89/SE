# se:template se/python-module 1.0.0
"""The one door to SE's review in Go (`components/review-due`), by its two verbs: `review-due`, when
a retro or an overhaul is due (TRIGGER), and `review-filing`, a run's filing stage (FILING): its
state, the writes of its report, an outcome and a blessing, and the filing check's verdict.
`retro.py`, `overhaul.py` and the filing check ask them here and keep no trigger and no filing
rule of their own (work issues "one-retro-trigger-logic", "review-stages-in-go").

Each call runs `se <verb>` (`components/cmd/se/review.go`) through the process door, the
request's JSON on its stdin and the answer's JSON on its stdout. The binary is the session's,
found as scripts/go_door.py finds it. Where that binary is older than the verb, or there is
none, the door runs the verb's own command from SE's `components/` with `go run`
(`components/cmd/<verb>`, the standard library only, so it builds in a moment).

Tests answer it through the process door's fake (`tests/fake_processes.py` `se_review`, by the fakes
tests/fake_review_due.py and tests/fake_review_filing.py); its
contract, tests/test_review_door.py, runs the real one.
"""

from __future__ import annotations

import json
from pathlib import Path

import process_door
import go_door

ROOT = Path(__file__).resolve().parents[1]
TRIGGER, FILING = "review-due", "review-filing"
#: What a binary older than a verb answers on stderr (kern's cli), with exit code 2.
NO_VERB = 'no command "{verb}"'


class ReviewDoorError(RuntimeError):
    """The trigger refused the request or could not answer it: its reason, as it said it."""


def ask(request: dict, verb: str = TRIGGER, needs: tuple[str, ...] = ()) -> dict:
    """The answer of `verb` to `request`: for TRIGGER both countdowns (components/review-due
    Request: `now`, `tracker`, `base`, `settings`, `issues`, `pulls`, and `run` for a run's
    window), for FILING the decision its `ask` names (filing.go FilingRequest);
    ReviewDoorError with its reason where it refuses or fails. An answer without a key of `needs`
    comes from a binary older than that field (a released `se` before it): the door asks the
    verb's own command from SE's components instead, as for a binary older than the verb."""
    data = json.dumps(request)
    try:
        done = process_door.run([go_door.binary(), verb], input=data,
                                capture_output=True, text=True, encoding="utf-8")
        older = done.returncode == 2 and NO_VERB.format(verb=verb) in (done.stderr or "")
        if needs and not done.returncode:
            older = any(key not in json.loads(done.stdout or "{}") for key in needs)
    except FileNotFoundError:
        older, done = True, None  # no se binary on this machine, as on a fresh CI runner
    if older and (ROOT / "components" / "go.mod").is_file():
        done = process_door.run(["go", "run", f"./cmd/{verb}"], input=data, capture_output=True,
                                text=True, encoding="utf-8", cwd=ROOT / "components")
    if done is None:
        raise ReviewDoorError(f"no se binary answers se {verb}, and {ROOT} holds no components/ to "
                              "build it from; install SE's binary (docs/install.md)")
    if done.returncode:
        raise ReviewDoorError((done.stderr or done.stdout or f"se {verb} failed").strip())
    return json.loads(done.stdout)


def filing(ask_: str, **request: object) -> object:
    """The filing stage's answer to `ask_` (state, report, outcome, bless, gate) with `request` as
    that decision's fields; ReviewDoorError with the stage's refusal."""
    return ask({"ask": ask_, **request}, FILING)
