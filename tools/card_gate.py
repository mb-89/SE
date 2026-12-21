#!/usr/bin/env python3
"""The gate on card writes from outside SE (TR1, RUN3, PS2.10): the backstop behind `card_write.py`.

SE writes a card only through `tools/card_write.py`, which refuses a card that fails a check. A person on the web,
or a tool SE does not guard, can still write. The workflow card-gate runs this on each such event of a card
(`se:package`), and the same checks judge it (`card_write.problems`: the template and the trace):

- a failing edit of the body goes back to the body before it, where that one passed;
- a failing new card (opened, or labelled `se:package` just now) is closed as not planned;
- in every case of a failure, one comment of the gate names the problems and the remedy. A card that passes again
  gets the same comment, saying it passes.

A card that failed before the edit too is already outside: the back-fill fixes it, and the gate only comments.
GitHub starts no workflow for the writes of a workflow's token, so the gate's own revert does not loop. The label
`se:bad-body` of the old gate goes: the gate removes it where it finds it.

    card_gate.py --repo OWNER/NAME --event PATH
"""
from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from card_runner import PACKAGE, gh_api, labels_of  # noqa: E402
from card_write import problems as card_problems  # noqa: E402

HEAD = "Template check"
OLD_LABEL = "se:bad-body"
REMEDY = ("Write a card only through `tools/card_write.py` (`python3 tools/card_write.py --repo OWNER/NAME "
          "--number N --body FILE`): it runs these checks and writes nothing while one fails.")


def problems_of(issue: dict) -> list[str]:
    """What the checks find in the card's body (the answer record is the cockpit's matter, not the body's)."""
    return card_problems(issue)


def comment_text(problems: list[str], did: str = "") -> str:
    if not problems:
        return f"{HEAD}: the body passes."
    return "\n".join([f"{HEAD}: the body breaks the work item template or its trace (TR1). {did}".rstrip(), "",
                      *[f"- {p}" for p in problems], "", REMEDY])


def gate(repo: str, issue: dict, api=gh_api, action: str = "edited", changes: dict | None = None,
         label: str | None = None) -> list[str]:
    """Judges the card of one event and blocks a failing write: (problems)."""
    if issue.get("state") != "open" or PACKAGE not in labels_of(issue) or "pull_request" in issue:
        return []
    number = issue["number"]
    if OLD_LABEL in labels_of(issue):
        api("DELETE", f"repos/{repo}/issues/{number}/labels/{OLD_LABEL}", None)
    problems = problems_of(issue)
    did = ""
    if problems and (action == "opened" or action == "labeled" and label == PACKAGE):
        api("PATCH", f"repos/{repo}/issues/{number}", {"state": "closed", "state_reason": "not_planned"})
        did = "The new card is closed as not planned: fix it and write it again."
    elif problems and action == "edited" and "body" in (changes or {}):
        before = changes["body"].get("from") or ""
        if not problems_of(dict(issue, body=before)):
            api("PATCH", f"repos/{repo}/issues/{number}", {"body": before})
            did = "The edit is undone: the body is back to the one before it, which passed."
        else:
            did = "The body before the edit failed too, so it stays; the back-fill fixes it."
    mine = [c for c in api("GET", f"repos/{repo}/issues/{number}/comments?per_page=100", None) or []
            if (c.get("body") or "").startswith(HEAD + ":")]
    text = comment_text(problems, did)
    if mine and mine[-1].get("body") != text:
        api("PATCH", f"repos/{repo}/issues/comments/{mine[-1]['id']}", {"body": text})
    elif not mine and problems:
        api("POST", f"repos/{repo}/issues/{number}/comments", {"body": text})
    return problems


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--repo", required=True)
    parser.add_argument("--event", required=True, type=Path)
    args = parser.parse_args(argv)
    event = json.loads(args.event.read_text(encoding="utf-8"))
    issue = event.get("issue") or {}
    problems = gate(args.repo, issue, action=event.get("action", ""), changes=event.get("changes"),
                    label=(event.get("label") or {}).get("name"))
    print(comment_text(problems))
    return 0


if __name__ == "__main__":
    sys.exit(main())
