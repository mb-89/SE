# se:template se/python-module 1.0.0
"""The record of the tip a delivery delivered, which a later push of its branch is named by.

`work_tickets.py deliver` (and, without gh, `stop-check --pull`) records the tip it delivered in
the checkout, `.se/work/delivered-tip.json`: the branch and its commit; `push --redeliver` records
the tip it pushes first. What a push of that branch at another commit does, the late push's
verdict, is the pre-push guard's, `se delivery verified` (components/delivery/latepush.go, which
reads this record), with se.toml `[deliver] late_push` (docs/fleet.md "Late push"). `load`,
`record` and `restore` read and write the record for the Python commands that still record it.
"""

from __future__ import annotations

import json
from pathlib import Path


RECORD = "delivered-tip.json"


def record_path(work: Path) -> Path:
    """The record in the checkout's ticket folder `work` (`.se/work`)."""
    return work / RECORD


def load(work: Path) -> dict[str, str] | None:
    """The delivered branch and tip recorded in `work`; None without a readable record."""
    try:
        data = json.loads(record_path(work).read_text(encoding="utf-8"))
    except (OSError, UnicodeError, ValueError):
        return None
    if not isinstance(data, dict) or not data.get("branch") or not data.get("tip"):
        return None
    return {"branch": str(data["branch"]), "tip": str(data["tip"])}


def record(work: Path, branch: str, tip: str) -> dict[str, str] | None:
    """Record `tip` as the delivered commit of `branch` in `work`; the record it replaced."""
    before = load(work)
    work.mkdir(parents=True, exist_ok=True)
    record_path(work).write_text(json.dumps({"branch": branch, "tip": tip}, indent=2) + "\n",
                                 encoding="utf-8", newline="\n")
    return before


def restore(work: Path, before: dict[str, str] | None) -> None:
    """Put back the record `record` replaced: none, or the one it returned."""
    if before is None:
        record_path(work).unlink(missing_ok=True)
    else:
        record(work, before["branch"], before["tip"])
