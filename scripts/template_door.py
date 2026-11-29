# se:template se/python-module 1.0.0
"""The one door to SE's template engine, the Go one (`components/template`): a Python script asks it
`fill` or `check` here and keeps no engine of its own (work issue "go-template-engine-only").

Each call runs `se template <verb>` (`components/template/cli.go`) through SE's door to its Go
components, scripts/go_door.py, which owns which binary runs; the request's JSON and the answer's
are the shapes the component's verbs take on the bus (`template.fill`, `template.check`).

Tests answer it through the process door's fake (`tests/fake_processes.py` `se_template`).
"""

from __future__ import annotations

from pathlib import Path

import go_door

ROOT = go_door.ROOT


class TemplateDoorError(go_door.GoDoorError):
    """The engine refused the request or could not answer it: its reason, as it said it."""


def ask(verb: str, request: dict, *, root: Path = ROOT) -> dict:
    """The engine's answer to `verb` (fill or check) of `request`, for the templates of the checkout
    `root`; TemplateDoorError with the engine's reason where it refuses or fails."""
    try:
        return go_door.ask(["template", verb, "--root", str(root)], request, root=root)
    except go_door.GoDoorError as error:
        raise TemplateDoorError(str(error)) from None


def fill(template: str, fields: dict, raw: str = "", *, title: str | None = None, root: Path = ROOT) -> str:
    """The document the engine fills `template` with from `fields`, checked against the raw input
    `raw`; TemplateDoorError naming every finding where it refuses, and nothing made."""
    request: dict = {"template": template, "fields": fields, "raw": raw}
    if title is not None:
        request["title"] = title
    return ask("fill", request, root=root)["document"]


def check(body: str, *, template: str = "", action: str = "", title: str | None = None,
          labels: list[str] | None = None, root: Path = ROOT) -> dict:
    """The engine's check of `body` against `template`, or the one it selects for `action`: the
    template it checked against, whether something refuses, and every finding."""
    request: dict = {"template": template, "action": action, "body": body}
    if title is not None:
        request["title"] = title
    if labels:
        request["labels"] = labels
    return ask("check", request, root=root)
