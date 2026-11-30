# se:template se/python-module 1.0.0
"""The one door to SE's template engine, the Go one (`components/template`): a Python script asks it
`fill`, `check`, `parse`, `render`, `show`, `stamp`, `answers`, `scaffold`, `front`, `notes`,
`report`, `enforcement` or `refusals` here and keeps no engine of its own (work issue
"go-template-engine-only").

Each call runs `se template <verb>` (`components/template/cli.go`) through SE's door to its Go
components, scripts/go_door.py, which owns which binary runs; the request's JSON and the answer's
are the shapes the component's verbs take on the bus (`template.fill`, `template.check`).

Tests answer it through the process door's fake (`tests/fake_processes.py` `se_template`).
"""

from __future__ import annotations

import json
import re
from pathlib import Path

import go_door

ROOT = go_door.ROOT
#: The severities of a finding and the values of se.toml `[templates] enforce` and `gate`: refuse,
#: warn, and off (the rule, or the check, does not run).
REFUSE, WARN, OFF = "refuse", "warn", "off"
#: The lines the engine writes into a document (components/template, load.go and inputs.go): the
#: fleet marker, a template's marker line, and the record of its inputs.
FLEET_MARKER = "<!-- se:fleet -->"
TEMPLATE_MARKER_PATTERN = re.compile(r"^[ \t]*<!-- se:template [\w.-]+(?:/[\w.-]+)*/([\w-]+) [\w.+-]+ "
                                     r"sha256:[0-9a-f]+ -->[ \t]*$", re.MULTILINE)
INPUTS_PATTERN = re.compile(r"^(?:<!-- se:inputs |se_inputs_)([\w-]+)(?: |: )(\{[^\n]*\})(?: -->)?\r?$(?:\n)?",
                            re.MULTILINE)


#: Where SE's commands read SE's own templates: the se checkout they run from, its working tree;
#: pass as `**OWN`.
OWN = {"root": ROOT, "tree": True}


class TemplateDoorError(go_door.GoDoorError):
    """The engine refused the request or could not answer it: its reason, as it said it."""


def ask(verb: str, request: dict, *, root: Path = ROOT, tree: bool = False, at: str | None = None,
        project: bool = False) -> dict:
    """The engine's answer to `verb` (one of `se template`'s, components/template/cli.go) of
    `request`, for the templates of the checkout `root`: by default its own as origin's integration
    branch holds them, with `tree` as its working tree holds them (SE's commands read SE's own so,
    the templates of the se checkout they run from), with `at` as they stood at that commit; with
    `project`, `root` is a project of SE's, its own templates marked `project`, then each template
    repository its se.toml lists, then those of the se checkout this door runs from;
    TemplateDoorError with the engine's reason where it refuses or fails."""
    words = ["template", verb, "--root", str(root), *(["--tree"] if tree else []), *(["--at", at] if at else []),
             *(["--repository", "project", "--se", str(ROOT)] if project else [])]
    try:
        return go_door.ask(words, request, root=root)
    except go_door.GoDoorError as error:
        raise TemplateDoorError(str(error)) from None


def fill(template: str, fields: dict, raw: str = "", *, title: str | None = None, **where) -> str:
    """The document the engine fills `template` with from `fields`, checked against the raw input
    `raw`; TemplateDoorError naming every finding where it refuses, and nothing made."""
    request: dict = {"template": template, "fields": fields, "raw": raw}
    if title is not None:
        request["title"] = title
    return ask("fill", request, **where)["document"]


def check(body: str, *, template: str = "", action: str = "", title: str | None = None,
          labels: list[str] | None = None, nested: list[str] | None = None, recorded: str | None = None,
          bare_scripts: bool = True, **where) -> dict:
    """The engine's check of `body` against `template`, or the one it selects for `action`: the
    template it checked against, whether something refuses, and every finding. With `recorded`, the
    text as the filer gave it where it is another, the version it records is checked first; with
    `bare_scripts` false a bare `scripts/…` path is the repository's own, not SE's (rule dangling)."""
    request: dict = {"template": template, "action": action, "body": body}
    if title is not None:
        request["title"] = title
    if labels:
        request["labels"] = labels
    if nested:
        request["nested"] = nested
    if recorded is not None:
        request["recorded"] = recorded
    if not bare_scripts:
        request["bare_scripts"] = False
    return ask("check", request, **where)


def report(template: str, command: str, findings: list[dict], *, refused: bool, hold: str = "",
           gate: bool = False, **where) -> str:
    """The text a filing command prints for `findings` against `template` (the engine's verb
    report): every refused finding with its fix, the warnings after it, the `draft` command and,
    with `hold` (the label `--hold` files with), the way out; `gate` writes the template gate's tail."""
    request = {"template": template, "command": command, "findings": findings, "refused": refused,
               **({"hold": hold} if hold else {}), **({"gate": True} if gate else {})}
    return ask("report", request, **where)["text"]


def enforcement(root: Path) -> dict:
    """se.toml `[templates]` of the checkout `root` as origin's integration branch holds it, so a
    branch cannot switch its own check off: `enforce` and `gate` (each REFUSE, WARN or OFF),
    `refusals` (the count that opens `--hold`) and `where` it was read."""
    return ask("enforcement", {}, root=root)


def refusal_count(template: str, repo: str, action: str, *, number: int | None = None, title: str = "",
                  count: bool = False, root: Path = ROOT) -> int:
    """How many times this session's filing of `template` to `repo` by `action` (an edit of issue
    `number`, else the new issue titled `title`) was refused; with `count`, one more is counted
    first (the engine's verb refusals, its file under the home, never in a checkout)."""
    request = {"template": template, "repo": repo, "action": action, "title": title,
               **({"number": number} if number is not None else {}), **({"count": True} if count else {})}
    return ask("refusals", request, root=root)["count"]


def fields_file(path: Path, command: str) -> dict:
    """The field values a `--fields` file of `command` holds: a JSON object of them, or a draft's
    answer, whose `fields` it takes; TemplateDoorError naming the file where it is neither."""
    try:
        data = json.loads(path.read_text(encoding="utf-8"))
    except OSError as error:
        raise TemplateDoorError(f"{command}: --fields {path} is no JSON file ({error})") from error
    except ValueError as error:
        raise TemplateDoorError(f"{command}: --fields {path} is no JSON ({error})") from error
    held = data.get("fields") if isinstance(data, dict) else None
    values = held if isinstance(held, dict) else data
    if not isinstance(values, dict):
        raise TemplateDoorError(f"{command}: --fields {path} must hold an object of field values")
    return values


def refusals(answer: dict) -> list[dict]:
    """The findings of a check's `answer` that refuse."""
    return [finding for finding in answer["findings"] if finding["severity"] == REFUSE]


def _addressed(template: str, nested: list[str] | None, inputs: str = "") -> dict:
    """A request's address: `template`, read with the inputs the body `inputs` records where given,
    then the nested template its fields `nested` lead to."""
    return {"template": template, **({"inputs": inputs} if inputs else {}),
            **({"nested": list(nested)} if nested else {})}


def parsed(template: str, body: str, *, title: str | None = None, nested: list[str] | None = None,
           **where) -> dict:
    """The engine's reading of `body` (and `title`) with `template`, or with the nested template its
    fields `nested` lead to: its `fields` by name and its sections by line (`spans`, each `field`,
    `first` and `lines`)."""
    request = {**_addressed(template, nested), "body": body}
    if title is not None:
        request["title"] = title
    return ask("parse", request, **where)


def parse(template: str, body: str, *, title: str | None = None, nested: list[str] | None = None,
           **where) -> dict:
    """The fields the engine reads from `body` (and `title`) with `template`, or with the nested
    template its fields `nested` lead to, by name."""
    return parsed(template, body, title=title, nested=nested, **where)["fields"]


def stamp(template: str, body: str, *, nested: list[str] | None = None, **where) -> str:
    """`body` recording that it derives from `template`: its marker line and its inputs where the
    engine writes them, every other byte kept."""
    return ask("stamp", {**_addressed(template, nested), "body": body}, **where)["document"]


def answers(template: str, body: str, *, nested: list[str] | None = None, **where) -> dict:
    """The fields of `body`, a document of a fielded template such as the standing questions, each
    answered one as its text without comments; a field left out, empty or `None` is not in it."""
    return ask("answers", {**_addressed(template, nested), "body": body}, **where)["fields"]


def private_findings(template: str, title: str, body: str, lists: Path, **where) -> list[dict]:
    """The public check's refused findings of a private term in `title` or `body`, a text of
    `template`, each naming the field that holds it (scripts/public_check_door.py `private_findings`), by
    the lists of the checkout `lists`; `where` names the catalog `template` is read from (`ask`)."""
    import public_check_door

    spans = parsed(template, body, title=title or None, **where).get("spans") or []
    return public_check_door.private_findings(title, body, lists, spans)


def render(template: str, fields: dict, *, nested: list[str] | None = None, inputs: str = "", **where) -> str:
    """The document `fields` fill in `template` (or its nested template), unchecked; with `inputs`,
    written with the inputs that body records (the template it was started from)."""
    request = {**_addressed(template, nested, inputs), "fields": fields}
    return ask("render", request, **where)["document"]


def render_body(template: str, body: str, **where) -> str:
    """`body` read with `template` and written again through it, its unknown sections kept, as a
    filing renders the text it was given (an adapter's text as it stands)."""
    return ask("render", {"template": template, "body": body}, **where)["document"]


def marked_version(template: str, body: str) -> str:
    """The version the template marker naming `template` in `body` records, else ""."""
    for match in TEMPLATE_MARKER_PATTERN.finditer(body):
        if match[1] == template:
            return match[0].split()[3]
    return ""


def records_inputs(template: str, body: str) -> bool:
    """Whether `body` records the inputs of `template` it was started with."""
    return any(match[1] == template for match in INPUTS_PATTERN.finditer(body))


def show(template: str, *, nested: list[str] | None = None, level: int = 2, inputs: str = "", **where) -> dict:
    """The engine's description of `template` (or its nested template): its name, version, marker,
    says, actions, fields (with `inputs`, as the inputs that body records; each `name`, `kind`, `heading`, `says`, `required`, `none_ok`, `in_body`, `nested`)
    its `sections` as a document nests them at `level`, and its `example`."""
    return ask("show", {**_addressed(template, nested, inputs), "level": level}, **where)


def field(shown: dict, name: str) -> dict:
    """The field `name` of a `show` answer."""
    for item in shown["fields"]:
        if item["name"] == name:
            return item
    raise TemplateDoorError(f"templates: {shown['template']} has no field {name}")


def scaffolded(template: str, path: str, says: str, *, name: str | None = None, **where) -> dict[str, str]:
    """The files the code template `template` scaffolds at `path` (relative, `/`-separated),
    opening with the line `says`, by path, each checked against the template that claims it: the
    engine's dry run of `se template scaffold`, which writes nothing."""
    request = {"template": template, "path": path, "says": says, "dry_run": True, **({"name": name} if name else {})}
    return ask("scaffold", request, **where)["texts"]


def scaffold(template: str, path: str, says: str, *, into: Path, name: str | None = None, **where) -> list[Path]:
    """Write the files the code template `template` scaffolds at `path`, relative to the folder
    `into`, opening with the line `says` (the engine's `se template scaffold`, its dry run: the
    engine fills and checks the files against the templates that claim them, the door writes them);
    the files written. Refused, writing nothing, where one exists."""
    made = {into / relative: text for relative, text in scaffolded(template, path, says, name=name, **where).items()}
    for file in made:
        if file.exists():
            raise TemplateDoorError(f"se template scaffold: {file} exists; a scaffold writes new files only, so "
                                    "edit the one there")
    for file, text in made.items():
        file.parent.mkdir(parents=True, exist_ok=True)
        file.write_text(text, encoding="utf-8", newline="\n")
    return list(made)


def scaffold_call(template: str, path: object, root: Path | None = None) -> str:
    """The command that scaffolds `path` (relative to the checkout `root`, where given) from the
    code template `template`, as a refusal names it."""
    flag = f" --root {root}" if root is not None else ""
    return f'se template scaffold{flag} < {{"template": "{template}", "path": "{path}", "says": "<one line>"}}'


def front_data(text: str, where: str, first: int = 1, *, root: Path = ROOT) -> dict:
    """`text`, in the YAML subset SE's templates and data files are written in, read as data by the
    engine; `where` names it in a refusal, `first` is its first line's number there."""
    return ask("front", {"text": text, "where": where, "first": first}, root=root)["data"]