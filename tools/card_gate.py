#!/usr/bin/env python3
"""The template gate on issue bodies (RUN3, PS2.10): every card is checked when it is opened or edited.

Since the sweep, every open card is a work item of the template. When a person or a session opens or
edits a card (`se:package`), the workflow card-gate runs this on the event: the cockpit's writer check
(`tools/cockpit/check.cjs`, which carries the template's CUE export) judges the body. A body with
problems gets the label `se:bad-body` and one comment of the gate that lists them; a body without
problems loses the label, and the gate's comment says it passes. The runner and the sweep check their
own writes before they write, and GitHub starts no workflow for the writes of a workflow's token.

    card_gate.py --repo OWNER/NAME --event PATH
"""
from __future__ import annotations

import argparse
import json
import subprocess
import sys
import tempfile
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from card_runner import PACKAGE, gh_api, is_work_item, labels_of  # noqa: E402

BAD = "se:bad-body"
HEAD = "Template check"
CHECK = Path(__file__).resolve().parent / "cockpit" / "check.cjs"


def problems_of(issue: dict) -> list[str]:
    """What the gate finds in the body: not a work item, or what the writer check refuses. The answer
    record (a `state se:...` line) is the cockpit's matter, not the body's."""
    body = issue.get("body") or ""
    out = [] if is_work_item(body) else [
        "the card is not in the work item template (PS2.10): write `template: work-item` in its front matter "
        "and its chapters as `tools/cockpit/test/work-item.md` shows"]
    new = {"number": issue.get("number"), "title": issue.get("title", ""), "state": "open",
           "labels": [{"name": n} for n in labels_of(issue)], "body": body}
    with tempfile.TemporaryDirectory() as folder:
        path = Path(folder, "issue.json")
        path.write_text(json.dumps(new), encoding="utf-8")
        done = subprocess.run(["node", str(CHECK), str(path)], capture_output=True, text=True, check=False)
    if done.returncode == 2:
        out.append("the check could not read the body: " + done.stderr.strip()[:300])
    found = [line.split(": ", 1)[-1] for line in done.stdout.splitlines() if line.strip()]
    return out + [p for p in found if not p.startswith("state se:")]


def comment_text(problems: list[str]) -> str:
    if not problems:
        return f"{HEAD}: the body passes."
    return "\n".join([f"{HEAD}: the body breaks the work item template. Fix each line, then save the body "
                      "again; the check runs on each edit.", "", *[f"- {p}" for p in problems]])


def gate(repo: str, issue: dict, api=gh_api) -> list[str]:
    if issue.get("state") != "open" or PACKAGE not in labels_of(issue) or "pull_request" in issue:
        return []
    number = issue["number"]
    problems = problems_of(issue)
    labels = labels_of(issue)
    if problems and BAD not in labels:
        api("POST", f"repos/{repo}/issues/{number}/labels", {"labels": [BAD]})
    if not problems and BAD in labels:
        api("DELETE", f"repos/{repo}/issues/{number}/labels/{BAD}", None)
    mine = [c for c in api("GET", f"repos/{repo}/issues/{number}/comments?per_page=100", None) or []
            if (c.get("body") or "").startswith(HEAD + ":")]
    text = comment_text(problems)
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
    issue = json.loads(args.event.read_text(encoding="utf-8")).get("issue") or {}
    problems = gate(args.repo, issue)
    print("\n".join([comment_text(problems)]))
    return 0


if __name__ == "__main__":
    sys.exit(main())
