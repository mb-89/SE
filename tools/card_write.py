#!/usr/bin/env python3
"""The one write path of a card (TR1): creates or edits a work item from a local file, and writes it to GitHub
only when every check passes.

A draft stays local and may be wrong. What goes to GitHub must pass: the cockpit's writer check
(`tools/cockpit/check.cjs`, the template and the trace of `ch6/i2/trace65.json`) judges the card as it will be,
with the labels it will have. On a problem the script prints each one and writes nothing (exit 1). SE's shell
guard refuses any other write of a card's body (`card.direct-write`); the gate (`card_gate.py`) is the backstop
for writes from outside SE.

    card_write.py --repo OWNER/NAME --number N --body FILE [--add-label L ...] [--remove-label L ...] [--dry-run]
    card_write.py --repo OWNER/NAME --title TITLE --body FILE [--add-label L ...] [--dry-run]

A new card gets the label `se:package`. Exit 0: written (or, with --dry-run, it would be). Exit 1: refused.
"""
from __future__ import annotations

import argparse
import json
import subprocess
import sys
import tempfile
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from card_runner import PACKAGE, check_lines, gh_api, is_work_item, labels_of  # noqa: E402

CHECK = Path(__file__).resolve().parent / "cockpit" / "check.cjs"
NOT_A_WORK_ITEM = ("the card is not in the work item template (PS2.10): write `template: work-item` in its front "
                   "matter and its chapters as `tools/cockpit/test/work-item.md` shows")
# The states whose answer record the check judges from the comments.
ANSWERED = ("se:input-blessed", "se:sent-back", "se:output-blessed", "se:accepted")


def problems(issue: dict, comments: list[dict] | None = None) -> list[str]:
    """What the checks find in the card as it will be: not a work item, or what the writer check refuses (its
    template and its trace). With comments None, the answer record (a `state se:...` line) is not judged."""
    body = issue.get("body") or ""
    out = [] if is_work_item(body) else [NOT_A_WORK_ITEM]
    new = {"number": issue.get("number"), "title": issue.get("title", ""), "state": "open",
           "labels": [{"name": n} for n in labels_of(issue)], "body": body}
    with tempfile.TemporaryDirectory() as folder:
        path = Path(folder, "issue.json")
        path.write_text(json.dumps(new), encoding="utf-8")
        argv = ["node", str(CHECK), str(path)]
        if comments is not None:
            Path(folder, "comments.json").write_text(json.dumps(comments), encoding="utf-8")
            argv.append(str(Path(folder, "comments.json")))
        done = subprocess.run(argv, capture_output=True, text=True, check=False)
    if done.returncode == 2:
        out.append("the check could not read the card: " + done.stderr.strip()[:300])
    found = check_lines(done.stdout, new)
    if comments is None:
        found = [p for p in found if not p.startswith("state se:")]
    return out + found


def write(repo: str, body: str, number: int | None = None, title: str | None = None,
          add: list[str] = (), remove: list[str] = (), dry: bool = False, api=gh_api) -> tuple[list[str], int | None]:
    """Checks the card as it will be and writes it when it passes: (problems, number). Nothing is written on a
    problem."""
    if number is None:
        labels = list(dict.fromkeys([PACKAGE, *add]))
        issue = {"number": None, "title": title or "", "labels": labels, "body": body}
        comments = None
    else:
        old = api("GET", f"repos/{repo}/issues/{number}", None)
        labels = [n for n in dict.fromkeys([*labels_of(old), *add]) if n not in remove]
        issue = {"number": number, "title": title or old.get("title", ""), "labels": labels, "body": body}
        answered = any(n in ANSWERED for n in labels)
        comments = comments_of(repo, number, api) if answered else None
    found = problems(issue, comments)
    if found or dry:
        return found, number
    if number is None:
        made = api("POST", f"repos/{repo}/issues", {"title": title, "body": body, "labels": labels})
        return [], made.get("number")
    api("PATCH", f"repos/{repo}/issues/{number}", {"body": body, **({"title": title} if title else {})})
    if added := [n for n in add if n not in labels_of(old)]:
        api("POST", f"repos/{repo}/issues/{number}/labels", {"labels": added})
    for n in remove:
        if n in labels_of(old):
            api("DELETE", f"repos/{repo}/issues/{number}/labels/{n}", None)
    return [], number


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
    which = parser.add_mutually_exclusive_group(required=True)
    which.add_argument("--number", type=int, help="the card to edit")
    which.add_argument("--title", help="the title of a new card")
    parser.add_argument("--body", required=True, type=Path, help="the local file of the whole body")
    parser.add_argument("--add-label", action="append", default=[])
    parser.add_argument("--remove-label", action="append", default=[])
    parser.add_argument("--dry-run", action="store_true", help="check only; write nothing")
    args = parser.parse_args(argv)
    body = args.body.read_text(encoding="utf-8")
    found, number = write(args.repo, body, args.number, args.title, args.add_label, args.remove_label, args.dry_run)
    if found:
        print(f"Refused: the card fails {len(found)} check(s); nothing was written. Fix each line, then run again.")
        print("\n".join(f"- {p}" for p in found))
        return 1
    print(("Passes; not written (--dry-run)." if args.dry_run else f"Written: #{number}."))
    return 0


if __name__ == "__main__":
    sys.exit(main())
