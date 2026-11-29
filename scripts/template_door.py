# se:template se/python-module 1.0.0
"""The one door to SE's template engine, the Go one (`components/template`): a Python script asks it
`fill`, `check`, `parse`, `render` or `show` here and keeps no engine of its own (work issue "go-template-engine-only").

Each call runs `se template <verb>` (`components/template/cli.go`) through SE's door to its Go
components, scripts/go_door.py, which owns which binary runs; the request's JSON and the answer's
are the shapes the component's verbs take on the bus (`template.fill`, `template.check`).

Tests answer it through the process door's fake (`tests/fake_processes.py` `se_template`).
"""

from __future__ import annotations

from pathlib import Path

import go_door

ROOT = go_door.ROOT
#: The severity of a finding that refuses.
REFUSE = "refuse"


class TemplateDoorError(go_door.GoDoorError):
    """The engine refused the request or could not answer it: its reason, as it said it."""


def ask(verb: str, request: dict, *, root: Path = ROOT) -> dict:
    """The engine's answer to `verb` (fill, check, parse, render or show) of `request`, for the templates of the checkout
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
          labels: list[str] | None = None, nested: list[str] | None = None, root: Path = ROOT) -> dict:
    """The engine's check of `body` against `template`, or the one it selects for `action`: the
    template it checked against, whether something refuses, and every finding."""
    request: dict = {"template": template, "action": action, "body": body}
    if title is not None:
        request["title"] = title
    if labels:
        request["labels"] = labels
    if nested:
        request["nested"] = nested
    return ask("check", request, root=root)


def refusals(answer: dict) -> list[dict]:
    """The findings of a check's `answer` that refuse."""
    return [finding for finding in answer["findings"] if finding["severity"] == REFUSE]


def _addressed(template: str, nested: list[str] | None) -> dict:
    return {"template": template, **({"nested": list(nested)} if nested else {})}


def parse(template: str, body: str, *, title: str | None = None, nested: list[str] | None = None,
          root: Path = ROOT) -> dict:
    """The fields the engine reads from `body` (and `title`) with `template`, or with the nested
    template its fields `nested` lead to, by name."""
    request = {**_addressed(template, nested), "body": body}
    if title is not None:
        request["title"] = title
    return ask("parse", request, root=root)["fields"]


def render(template: str, fields: dict, *, nested: list[str] | None = None, root: Path = ROOT) -> str:
    """The document `fields` fill in `template` (or its nested template), unchecked."""
    return ask("render", {**_addressed(template, nested), "fields": fields}, root=root)["document"]


def show(template: str, *, nested: list[str] | None = None, level: int = 2, root: Path = ROOT) -> dict:
    """The engine's description of `template` (or its nested template): its name, version, marker,
    says, actions, fields (each `name`, `kind`, `heading`, `says`, `required`, `in_body`, `nested`)
    and its `sections` as a document nests them at `level`."""
    return ask("show", {**_addressed(template, nested), "level": level}, root=root)


def field(shown: dict, name: str) -> dict:
    """The field `name` of a `show` answer."""
    for item in shown["fields"]:
        if item["name"] == name:
            return item
    raise TemplateDoorError(f"templates: {shown['template']} has no field {name}")
