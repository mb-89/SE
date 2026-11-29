# se:template se/python-module 1.0.0
"""The one door to SE's review trigger, the Go one (`components/review-due`): when a retro or an
overhaul is due. `retro.py due`, `retro.py collect` and the filing check ask it here and keep no
trigger of their own (work issue "one-retro-trigger-logic").

Each call runs `se review-due` (`components/cmd/se/review.go`) through the process door, the
request's JSON on its stdin and both countdowns' JSON on its stdout. The binary is the session's,
found as scripts/template_door.py finds it. Where that binary is older than the verb, or there is
none, the door runs the trigger's own command from SE's `components/` with `go run`
(`components/cmd/review-due`, the standard library only, so it builds in a moment).

Tests answer it through the process door's fake (`tests/fake_processes.py` `se_review_due`); its
contract, tests/test_review_door.py, runs the real one.
"""

from __future__ import annotations

import json
from pathlib import Path

import process_door
import template_door

ROOT = Path(__file__).resolve().parents[1]
VERB = "review-due"
#: What a binary older than the verb answers on stderr (kern's cli), with exit code 2.
NO_VERB = f'no command "{VERB}"'


class ReviewDoorError(RuntimeError):
    """The trigger refused the request or could not answer it: its reason, as it said it."""


def ask(request: dict) -> dict:
    """Both countdowns the trigger answers `request` with (components/review-due Request: `now`,
    `tracker`, `base`, `settings`, `issues`, `pulls`, and `run` for a run's window);
    ReviewDoorError with its reason where it refuses or fails."""
    data = json.dumps(request)
    try:
        done = process_door.run([template_door.binary(), VERB], input=data,
                                capture_output=True, text=True, encoding="utf-8")
        older = done.returncode == 2 and NO_VERB in (done.stderr or "")
    except FileNotFoundError:
        older, done = True, None  # no se binary on this machine, as on a fresh CI runner
    if older and (ROOT / "components" / "go.mod").is_file():
        done = process_door.run(["go", "run", "./cmd/review-due"], input=data, capture_output=True,
                                text=True, encoding="utf-8", cwd=ROOT / "components")
    if done is None:
        raise ReviewDoorError(f"no se binary answers se {VERB}, and {ROOT} holds no components/ to "
                              "build it from; install SE's binary (docs/install.md)")
    if done.returncode:
        raise ReviewDoorError((done.stderr or done.stdout or f"se {VERB} failed").strip())
    return json.loads(done.stdout)
