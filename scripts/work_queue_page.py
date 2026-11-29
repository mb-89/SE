#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Build the person's one page of the work queue: the head item first, then the queue, then the read.

Usage: `uv run python scripts/work_queue_page.py --help`. It reads `{"queue": <the queue>, "role":
<role>}` on stdin, as `se work-queue` at a person's terminal hands it (components/README.md "The
work queue"); fills the template `work-queue` through SE's template engine (scripts/template_door.py)
and builds it with obs-html, as the Timeline builds its page (scripts/timeline.py `build`), into one
page under the system's temporary folder, never into a repository or worktree. It opens the page in
the default browser where one can open, never in a cloud session, and answers
`{"path": <page>, "opened": <bool>}` on stdout.
"""

from __future__ import annotations

import argparse
import json
import logging
import os
import re
import sys
import tempfile
import webbrowser
from datetime import datetime, timezone
from pathlib import Path

import se_script

LOG = logging.getLogger(__name__)
TEMPLATE = "work-queue"
#: Where the page goes: a folder of its own under the system's temporary folder.
FOLDER = "se-work-queue"

sibling = se_script.loader(__file__)


#: A time as GitHub and the queue write it, which a page shows as its day: obs refuses a time of
#: day in a page (its provenance check).
STAMP = re.compile(r"\b\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2})")


def dated(text: str) -> str:
    """`text` with each time in it written as its day, `29 Nov 2026`."""
    timeline = sibling("timeline")
    return STAMP.sub(lambda match: timeline.short_date(timeline.day(match[0])), text)


def line(item: dict) -> str:
    """One item as the page lists it: its place, its repository and number or its link, its title."""
    where = f"{item['repo']}#{item['number']}" if item.get("repo") and item.get("number") else ""
    return " ".join(part for part in (f"{item['place']}:", where, item["title"]) if part)


def fields(queue: dict, role: str) -> dict:
    """The template's fields for `role`'s items of `queue`: the head with its step, guidance and
    templates, the rest one a line, and the read."""
    items = [item for item in queue.get("entries") or [] if item.get("role") == role]
    head, rest = items[0], items[1:]
    parts = [line(head) + ".", f"Step: {head['step']}."]
    if head.get("link"):
        parts.append(f"Link: <{head['link']}>.")
    if head.get("guidance"):
        parts.append("Guidance: " + ", ".join(head["guidance"]) + ".")
    if head.get("templates"):
        parts.append("Templates: " + ", ".join(head["templates"]) + ".")
    parts.append(f"Why: {head['why']}.")
    read = ("Complete" if queue.get("complete") else "Partial") + (
        f": {queue.get('issues', 0)} issues and {queue.get('pulls', 0)} pull requests open in "
        f"{', '.join(queue.get('repositories') or []) or 'no repository'}, since {queue.get('since')}.")
    return {"head": dated(" ".join(parts)), "queue": [dated(line(item)) for item in rest] or ["None"],
            "read": dated(read)}


def page(queue: dict, role: str, folder: Path) -> Path:
    """Build the page of `role`'s queue into `folder`; the page's path. SystemExit where the fill
    or the build fails, naming why."""
    timeline = sibling("timeline")
    door = sibling("template_door")
    try:
        body = door.fill(TEMPLATE, fields(queue, role))
    except door.TemplateDoorError as error:
        raise SystemExit(f"work_queue_page: the template {TEMPLATE}: {error}") from error
    if body.startswith("---\n"):  # the fill's own front matter names its template, not the page
        body = body.split("\n---\n", 1)[1]
    manifest = timeline.frontmatter({"title": "Work queue"}) + "\n" + body
    destination = folder / "work-queue.html"
    read_at = str(queue.get("since") or datetime.now(timezone.utc).isoformat())
    if timeline.build({"manifest.md": manifest}, destination, read_at):
        raise SystemExit("work_queue_page: obs-html could not build the page")
    return destination


def opens() -> bool:
    """Whether a browser can open the page here: never in a cloud session or on CI, and on Linux only
    with a display."""
    if sibling("hosts").clouds(os.environ):
        return False
    if sys.platform.startswith("linux") and not (os.environ.get("DISPLAY") or os.environ.get("WAYLAND_DISPLAY")):
        return False
    return webbrowser.get() is not None


def make_parser() -> argparse.ArgumentParser:
    parser = se_script.parser(prog="work_queue_page.py", description=__doc__.split("\n\n")[0])
    parser.add_argument("--folder", type=Path, default=Path(tempfile.gettempdir()) / FOLDER,
                        help="where the page goes; default: se-work-queue under the system's temporary folder")
    return parser


def main(argv: list[str] | None = None) -> int:
    """Build the page from the queue on stdin and answer where it is and whether it opened."""
    options = make_parser().parse_args(argv)
    given = json.load(sys.stdin)
    path = page(given["queue"], given.get("role") or "person", options.folder)
    opened = False
    try:
        opened = opens() and webbrowser.open(path.as_uri())
    except webbrowser.Error:
        opened = False
    LOG.info("work_queue_page: %s (opened: %s)", path, opened)
    print(json.dumps({"path": str(path), "opened": bool(opened)}))
    return 0


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
