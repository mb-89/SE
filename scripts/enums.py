#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Enums: the allowed values of a front matter field, one note each, and the check that holds every field named like an enum to them.

Reader: whoever adds a front matter field or a value of one, and the hygiene check that runs this
(scripts/hygiene.py, its check `enums`). The person decided on 29 Nov (work issue enums-as-notes):
an enum is a note, each of its values a note of its own, and a field named like an enum takes only
those values; no list of them is kept by hand.

**The notes.** An enum lives in its folder, `templates/enums/<enum>/` (ENUMS): the enum's note
`<enum>.md` (the template `templates/enum.md`) and one entry note per value, `<value>.md` (the
template `templates/enum-entry.md`), each scaffolded with `templates.py scaffold`.

- An enum note's front matter holds `type: enum`, `name: <enum>`, its folder's name, and a
  `description`; its body holds a Bases query (core Obsidian, no Dataview) whose filter QUERY lists
  the entry notes that link the note itself (`this.file`), so it names none of them.
- An entry note's front matter holds `type: enum-entry`, `enum: "[[<enum>]]"`, `<enum>: <value>`,
  its own name, and a `description`. Carrying the enum's property with its own name, it is among
  the values Obsidian suggests for that property wherever it is filled (`suggested`).

**The check.** `findings(root)` (`enums.py check [--root DIR]`, exit code 1 on a finding):

- each enum folder holds its enum note in that shape, and at least one entry, each in its shape;
- each note under SCOPE whose front matter has a field named like an enum holds one of that enum's
  entries there, or the finding names the field, its value and the entries it may take.

**Use.** `entries(name, root)` gives an enum's values, the entry notes the query lists (`listed`),
sorted. A template's choice field names an enum as `choices: ["enums:<enum>"]`: the engine reads
the reference from this module (scripts/templates.py "Fields"), whose `__getattr__` answers an
enum of SE's own checkout by its entries; the Go engine holds the same list in its References,
which the shared cases hold to this one. `enums.py list <enum>` prints the entries, one a line.

Standard library only.
"""

from __future__ import annotations

import argparse
import logging
import re
import sys
from dataclasses import dataclass, field
from pathlib import Path

import se_script


def scaffold_call(template: str, path: str) -> str:
    """The Go engine's scaffold call of `template` at `path` (scripts/template_door.py)."""
    import template_door  # asked only where a refusal names it

    return template_door.scaffold_call(template, path)

LOG = logging.getLogger(__name__)
ROOT = Path(__file__).resolve().parents[1]
#: The folder of the enums, one folder per enum under it.
ENUMS = Path("templates") / "enums"
#: The folders whose notes' front matter fields named like an enum take its entries.
SCOPE = ("templates", "guidance", "src", "docs")
#: The filter of the Bases query an enum note lists its entries by, referring to the note itself
#: (templates/enum.md): Obsidian's core Bases, no plugin (the person, 29 Nov).
QUERY = "- file.hasLink(this.file)"
ENUM_TYPE, ENTRY_TYPE = "enum", "enum-entry"
FRONT_LINE = re.compile(r"^([A-Za-z_][\w.-]*):[ \t]*(.*?)[ \t]*$")
LINK = re.compile(r'^"?\[\[([^\]|#]+)\]\]"?$')


@dataclass
class Enum:
    """One enum: its name, its description and its entries, each a value and what it means."""

    name: str
    description: str = ""
    entries: dict[str, str] = field(default_factory=dict)


def front_matter(text: str) -> dict[str, str] | None:
    """The top-level `key: value` lines of `text`'s front matter, quotes dropped; None without one."""
    lines = text.splitlines()
    if not lines or lines[0].strip() != "---":
        return None
    found: dict[str, str] = {}
    for line in lines[1:]:
        if line.strip() == "---":
            return found
        match = FRONT_LINE.match(line)
        if match and not line[:1].isspace():
            value = match.group(2)
            found[match.group(1)] = value[1:-1] if len(value) > 1 and value[0] == value[-1] == '"' else value
    return None


def _notes(folder: Path) -> list[Path]:
    return sorted(path for path in folder.glob("*.md") if path.is_file())


def _read(path: Path) -> tuple[dict[str, str] | None, str]:
    text = path.read_text(encoding="utf-8")
    return front_matter(text), text


def enums(root: Path = ROOT) -> tuple[dict[str, Enum], list[str]]:
    """The enums of the checkout `root`, by name, and the findings their notes give."""
    found: dict[str, Enum] = {}
    problems: list[str] = []
    base = root / ENUMS
    for folder in sorted(path for path in base.iterdir() if path.is_dir()) if base.is_dir() else []:
        name, where = folder.name, f"{ENUMS.as_posix()}/{folder.name}"
        note = folder / f"{name}.md"
        if not note.is_file():
            problems.append(f"{where}: no enum note {name}.md; scaffold it with "
                            f"`{scaffold_call('enum', f'{where}/{name}.md')}`")
            continue
        meta, text = _read(note)
        meta = meta or {}
        if meta.get("type") != ENUM_TYPE or meta.get("name") != name or not meta.get("description"):
            problems.append(f"{where}/{name}.md: an enum note's front matter holds `type: enum`, `name: {name}` "
                            "and a `description` (templates/enum.md)")
        if QUERY not in text:
            problems.append(f"{where}/{name}.md: the enum lists its entries by the template's query, `{QUERY}`, "
                            "never by a list kept by hand (templates/enum.md)")
        enum = found[name] = Enum(name, meta.get("description", ""))
        for path in _notes(folder):
            if path == note:
                continue
            entry, _ = _read(path)
            entry = entry or {}
            link = LINK.match(entry.get("enum", ""))
            if (entry.get("type") != ENTRY_TYPE or link is None or link.group(1) != name
                    or entry.get(name) != path.stem or not entry.get("description")):
                problems.append(f"{where}/{path.name}: an entry note's front matter holds `type: enum-entry`, "
                                f'`enum: "[[{name}]]"`, `{name}: {path.stem}` and a `description` '
                                "(templates/enum-entry.md)")
                continue
            enum.entries[path.stem] = entry["description"]
        if not enum.entries:
            problems.append(f"{where}: the enum {name} has no entry; scaffold one with "
                            f"`{scaffold_call('enum-entry', f'{where}/<value>.md')}`")
    return found, problems


def entries(name: str, root: Path = ROOT) -> list[str]:
    """The values of enum `name` of the checkout `root`, sorted; KeyError where it is no enum."""
    return sorted(enums(root)[0][name].entries)


def listed(name: str, root: Path = ROOT) -> list[str]:
    """What enum `name`'s query lists: each note under ENUMS whose front matter says it is an entry
    linking the enum's note, by its name, as Obsidian's Bases run QUERY."""
    names = []
    for path in sorted((root / ENUMS).rglob("*.md")):
        meta, _ = _read(path)
        link = LINK.match((meta or {}).get("enum", ""))
        if (meta or {}).get("type") == ENTRY_TYPE and link is not None and link.group(1) == name:
            names.append(path.stem)
    return sorted(names)


def suggested(prop: str, root: Path = ROOT) -> list[str]:
    """The values Obsidian suggests for front matter property `prop`: each value a note under SCOPE
    holds for it, as its Properties editor collects them."""
    values = set()
    for top in SCOPE:
        for path in (root / top).rglob("*.md") if (root / top).is_dir() else []:
            meta, _ = _read(path)
            if meta and meta.get(prop):
                values.add(meta[prop])
    return sorted(values)


def findings(root: Path = ROOT) -> list[str]:
    """The check (the module docstring): the enums' own findings, then each field named like an enum
    whose value is none of its entries."""
    found, problems = enums(root)
    for top in SCOPE:
        for path in sorted((root / top).rglob("*.md")) if (root / top).is_dir() else []:
            meta, _ = _read(path)
            for key, value in (meta or {}).items():
                enum = found.get(key)
                if enum is not None and enum.entries and value not in enum.entries:
                    problems.append(f"{path.relative_to(root).as_posix()}: {key} is {value!r}, none of the "
                                    f"{key} enum's entries: {', '.join(sorted(enum.entries))} "
                                    f"({ENUMS.as_posix()}/{key}/); use one, or add an entry with "
                                    f"`{scaffold_call('enum-entry', f'{ENUMS.as_posix()}/{key}/<value>.md')}`")
    return problems


def __getattr__(name: str) -> list[str]:
    """An enum of SE's own checkout by its entries, so a template's `choices: ["enums:<enum>"]`
    resolves; any other name is no attribute."""
    if name.startswith("_"):
        raise AttributeError(name)
    try:
        return entries(name)
    except (KeyError, OSError) as error:
        raise AttributeError(f"enums: no enum {name} in {ROOT / ENUMS}") from error


def make_parser() -> argparse.ArgumentParser:
    """The script's parser: the library's, with `check` and `list`."""
    parser = se_script.parser(prog="enums.py", description=__doc__.split("\n\n")[0])
    parser.add_argument("--root", type=Path, default=ROOT, help="the checkout (default: SE's own)")
    commands = parser.add_subparsers(dest="command", required=True)
    commands.add_parser("check", help="check the enums and every front matter field named like one")
    listing = commands.add_parser("list", help="print an enum's entries, one a line")
    listing.add_argument("enum", help="the enum's name")
    return parser


def main(argv: list[str] | None = None) -> int:
    """Run the script on `argv`; its exit code."""
    options = make_parser().parse_args(argv)
    root = options.root.resolve()
    if options.command == "list":
        found = listed(options.enum, root)
        if not found:
            print(f"enums.py: no entry links the enum {options.enum} under {root / ENUMS}", file=sys.stderr)
            return 1
        print("\n".join(found))
        return 0
    problems = findings(root)
    LOG.info("enums: %d finding(s)", len(problems))
    print("\n".join(problems) if problems else "enums: every enum and every field named like one holds")
    return 1 if problems else 0


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
