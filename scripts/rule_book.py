#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Check se's rules: every rule note's id and shape.

Every rule is one guidance note under `guidance/rules/` (docs/guidance.md "Moving SE's guidance into
notes"); its note guidance/rules/rule-ids.md owns the id scheme and the shape of a rule ("Ids" and
"The shape of a rule"). There is no rule book file: `assemble` reads the notes into the book they
make, in memory, the header note first, then each section folder's note `rules-<prefix>.md` and its
rules in id order, the areas in AREAS order and the projects' sections after them. This script
refuses notes that break the scheme and lists, without failing, every rule followed only by
judgment.

Exit code 0: the rules passed; 1: they have problems (each printed as `<note>:<line>: <problem>`);
2: setup error (the tree is missing).

`documentation` makes the documentation's page of the rules from the same parse: one table of its
rules and one note per rule (docs/documentation.md "Documentation").
"""

from __future__ import annotations

import argparse
import json
import re
import sys
from dataclasses import dataclass, field
from pathlib import Path
import se_script

ROOT = Path(__file__).resolve().parents[1]
TREE = ROOT / "guidance" / "rules"
#: The note that opens the book: the id scheme and the shape of a rule.
HEAD = "rule-ids.md"

# The cross-cutting areas. A project's prefix is p-<project>, so no area may start with "p-".
AREAS = ("gen", "des", "tst", "doc", "wrk", "dec", "pub")
FIELDS = ("Why", "Without it", "Prevents", "Implementations", "Related")
ID = re.compile(r"^(?:(?P<area>[a-z]+)|p-(?P<project>[a-z0-9]+))-(?P<number>\d{3,})$")
SECTION = re.compile(r"^## (?P<prefix>[a-z0-9-]+): (?P<title>.+?)\s*$")
RULE = re.compile(r"^### (?P<id>\S+) (?P<name>.+?)\s*$")
FIELD = re.compile(r"^- \*\*(?P<name>[^*]+?):\*\*\s*(?P<value>.*)$")
SUB_ITEM = re.compile(r"^\s{2,}- (?P<value>.+)$")
SENTENCE_END = re.compile(r"[.!?](?=\s|$)")
MAPPING = re.compile(r"^\|\s*(?P<number>\d+)\s*\|\s*(?P<id>[^|\s]+)\s*\|")
LINK = re.compile(r"\]\([^)]+\)")
JUDGMENT = re.compile(r"\bby judgment\b", re.IGNORECASE)
FROZEN = re.compile(r"^[^:]*\(frozen\):")


@dataclass
class Rule:
    id: str
    name: str
    line: int
    statement: list[str] = field(default_factory=list)
    fields: dict[str, str] = field(default_factory=dict)
    implementations: list[str] = field(default_factory=list)
    retired: str | None = None

    @property
    def judgment_only(self) -> bool:
        """Every live implementation is "by judgment"; a frozen line's implementations are not live."""
        live = [item for item in self.implementations if not FROZEN.match(item)]
        return bool(live) and all(JUDGMENT.search(item) and not LINK.search(item) for item in live)


@dataclass
class Book:
    """The rules' notes as one text, and where each of its lines comes from."""

    text: str
    origin: list[tuple[str, int]]

    def where(self, line: int) -> str:
        """`<note>:<line>` of the book's line `line` (1-based); the tree itself for line 0."""
        if 1 <= line <= len(self.origin):
            path, number = self.origin[line - 1]
            return f"{path}:{number}"
        return "guidance/rules"


def _body(text: str) -> tuple[str, list[str], int]:
    """A note's name, its body's lines and the line the body starts at."""
    lines = text.replace("\r\n", "\n").split("\n")
    name, start = "", 0
    if lines and lines[0] == "---":
        end = next((n for n in range(1, len(lines)) if lines[n] == "---"), None)
        if end is not None:
            for line in lines[1:end]:
                key, _, value = line.partition(":")
                if key.strip() == "name":
                    name = value.strip().strip("'\"")
            start = end + 1
    while start < len(lines) and not lines[start].strip():
        start += 1
    return name, lines[start:], start + 1


def _section_key(prefix: str) -> tuple[int, str]:
    return (AREAS.index(prefix), "") if prefix in AREAS else (len(AREAS), prefix)


def read_tree(tree: Path) -> dict[str, str]:
    """The notes under `tree`, each its path relative to `tree` (posix) and its text."""
    return {path.relative_to(tree).as_posix(): path.read_text(encoding="utf-8")
            for path in sorted(tree.rglob("*.md")) if path.is_file()}


def assemble(notes: dict[str, str], where: str = "guidance/rules") -> tuple[Book, list[tuple[str, int, str]]]:
    """The book the rules' notes make (each its path relative to the tree and its text, as
    `read_tree` gives them), and the problems of their files (note, line, problem): a note whose
    name is not its file's, a section folder without its note, a rule note whose heading is not
    `# <id> <name>`, a note outside a section folder but the header. `where` names the tree."""
    out: list[str] = []
    origin: list[tuple[str, int]] = []
    problems: list[tuple[str, int, str]] = []

    def add(relative: str, lines: list[str], first: int) -> None:
        while lines and not lines[-1].strip():
            lines = lines[:-1]
        for offset, line in enumerate(lines):
            out.append(line)
            origin.append((f"{where}/{relative}", first + offset))
        out.append("")
        origin.append((f"{where}/{relative}", first + len(lines)))

    def read(relative: str) -> tuple[list[str], int]:
        name, lines, first = _body(notes[relative])
        stem = relative.rsplit("/", 1)[-1].removesuffix(".md")
        if name != stem:
            problems.append((f"{where}/{relative}", 1,
                             f"the note's name {name!r} is not its file's {stem!r}; name it {stem}"))
        return lines, first

    folders: dict[str, list[str]] = {}
    for relative in notes:
        parts = relative.split("/")
        if len(parts) == 2:
            folders.setdefault(parts[0], []).append(relative)
        elif relative != HEAD:
            problems.append((f"{where}/{relative}", 0, "a rule note stands in its section's folder, "
                             "guidance/rules/<prefix>/<id>.md"))
    if HEAD in notes:
        lines, first = read(HEAD)
        add(HEAD, lines, first)
    for prefix in sorted(folders, key=_section_key):
        section = f"{prefix}/rules-{prefix}.md"
        if section in notes:
            lines, first = read(section)
            if lines and lines[0].startswith("# "):
                lines = ["#" + lines[0], *lines[1:]]
            add(section, lines, first)
        else:
            problems.append((f"{where}/{prefix}", 0, f"the section {prefix!r} has no note "
                             f"rules-{prefix}.md opening with '# {prefix}: <title>'"))
            out.append(f"## {prefix}: (no title)")
            origin.append((f"{where}/{prefix}", 0))
        for relative in sorted(folders[prefix]):
            if relative == section:
                continue
            lines, first = read(relative)
            if lines and lines[0].startswith("# "):
                lines = ["###" + lines[0][1:], *lines[1:]]
            else:
                problems.append((f"{where}/{relative}", first,
                                 "a rule note opens with the heading '# <id> <name>'"))
            add(relative, lines, first)
    return Book("\n".join(out), origin), problems


def area_problems() -> list[str]:
    """The fixed areas themselves: lowercase letters, never a project prefix."""
    return [f"area prefix {area!r} must be lowercase letters and must not start with 'p-'"
            for area in AREAS if not re.fullmatch(r"[a-z]+", area) or area.startswith("p-")]


def id_problem(rule_id: str) -> str | None:
    """Why an id is malformed, or None: `<area>-<nnn>` or `p-<project>-<nnn>`, lowercase."""
    match = ID.match(rule_id)
    if not match:
        return (f"malformed id {rule_id!r}: write <area>-<number> or p-<project>-<number>, "
                "lowercase, the number with at least three digits (gen-001, p-se-001)")
    area = match["area"]
    if area is not None and area not in AREAS:
        return (f"malformed id {rule_id!r}: {area!r} is not an area ({', '.join(AREAS)}); "
                f"a project rule's id starts with 'p-' (p-{area}-{match['number']})")
    return None


def prefix_of(rule_id: str) -> str:
    return rule_id.rsplit("-", 1)[0]


def parse(text: str) -> tuple[list[Rule], list[tuple[int, str]], list[tuple[int, int, str]]]:
    """The book's rules, its problems so far, and its old-number mapping rows (line, number, id)."""
    rules: list[Rule] = []
    problems: list[tuple[int, str]] = []
    mapping: list[tuple[int, int, str]] = []
    section: str | None = None
    rule: Rule | None = None
    current: str | None = None
    for number, line in enumerate(text.splitlines(), start=1):
        if line.startswith("## "):
            rule = current = None
            match = SECTION.match(line)
            section = match["prefix"] if match else None
            if section is not None and section not in AREAS and not re.fullmatch(r"p-[a-z0-9]+", section):
                problems.append((number, f"section prefix {section!r} is neither an area "
                                 f"({', '.join(AREAS)}) nor a project's p-<project>"))
            continue
        if line.startswith("### ") and section is not None:
            match = RULE.match(line)
            if not match:
                problems.append((number, "a rule heading is '### <id> <name>'"))
                rule = None
                continue
            rule = Rule(match["id"], match["name"], number)
            rules.append(rule)
            current = None
            problem = id_problem(rule.id)
            if problem:
                problems.append((number, problem))
            elif prefix_of(rule.id) != section:
                problems.append((number, f"{rule.id} stands in section {section!r}; "
                                 f"move it to section {prefix_of(rule.id)!r}"))
            continue
        if section is None:
            row = MAPPING.match(line)
            if row:
                mapping.append((number, int(row["number"]), row["id"]))
            continue
        if rule is None:
            continue
        match = FIELD.match(line)
        if match:
            current = match["name"]
            value = match["value"].strip()
            if current == "Retired":
                rule.retired = value
            elif current in FIELDS:
                if current in rule.fields:
                    problems.append((number, f"{rule.id}: field {current} appears twice"))
                rule.fields[current] = value
            else:
                problems.append((number, f"{rule.id}: unknown field {current!r}; the fields are "
                                 f"{', '.join(FIELDS)} and Retired"))
            continue
        sub = SUB_ITEM.match(line)
        if sub and current == "Implementations":
            rule.implementations.append(sub["value"])
        elif not line.strip():
            continue
        elif current is None:
            rule.statement.append(line.strip())
        elif line.startswith(" "):
            if current == "Implementations" and rule.implementations:
                rule.implementations[-1] += " " + line.strip()
            elif current in rule.fields:
                rule.fields[current] = (rule.fields[current] + " " + line.strip()).strip()
        else:
            problems.append((number, f"{rule.id}: text after the fields; the rule's sentence "
                             "comes first, then its fields"))
    return rules, problems, mapping


def rule_problems(rule: Rule) -> list[tuple[int, str]]:
    problems: list[tuple[int, str]] = []
    statement = " ".join(rule.statement)
    if not statement:
        problems.append((rule.line, f"{rule.id}: missing the one sentence stating the rule"))
    elif len(SENTENCE_END.findall(statement)) != 1 or not SENTENCE_END.search(statement[-1]):
        problems.append((rule.line, f"{rule.id}: the rule is stated in exactly one sentence"))
    for name in FIELDS:
        value = rule.fields.get(name)
        if value is None or (name != "Implementations" and not value):
            problems.append((rule.line, f"{rule.id}: missing field {name}"))
    if "Implementations" in rule.fields and not rule.implementations:
        problems.append((rule.line, f"{rule.id}: Implementations lists no implementation; "
                         "name each as an item '  - <language or project>: <how>'"))
    if rule.retired is not None and not rule.retired:
        problems.append((rule.line, f"{rule.id}: a retired rule names the reason it was retired"))
    return problems


def check(text: str) -> tuple[list[tuple[int, str]], list[Rule]]:
    """The book's problems (line, problem) and its rules followed only by judgment."""
    rules, problems, mapping = parse(text)
    problems = [(0, problem) for problem in area_problems()] + problems
    seen: dict[str, Rule] = {}
    for rule in rules:
        problems += rule_problems(rule)
        earlier = seen.get(rule.id)
        if earlier is None:
            seen[rule.id] = rule
        elif earlier.retired is not None or rule.retired is not None:
            problems.append((rule.line, f"{rule.id} reuses a retired id (line {earlier.line}); "
                             "a retired id is never reused: give the rule a new id"))
        else:
            problems.append((rule.line, f"duplicate id {rule.id} (also line {earlier.line})"))
    for rule in rules:
        related = rule.fields.get("Related", "")
        if related.casefold().rstrip(".") == "none":
            continue
        for reference in filter(None, (part.strip().rstrip(".") for part in related.split(","))):
            if reference not in seen:
                problems.append((rule.line, f"{rule.id}: Related names {reference!r}, "
                                 "which is no rule in the book"))
    for line, number, rule_id in mapping:
        if rule_id not in seen:
            problems.append((line, f"principle {number} maps to {rule_id!r}, which is no rule in the book"))
    judgment = [rule for rule in rules if rule.retired is None and rule.judgment_only]
    return sorted(problems), judgment


def anchor(heading: str) -> str:
    """The anchor GitHub gives a heading's text: lowercase, every character but letters, digits,
    hyphens, underscores and spaces dropped, each space a hyphen."""
    return re.sub(r"[^\w\- ]", "", heading.strip().lower()).replace(" ", "-")


@dataclass
class Documentation:
    """The documentation's page of the book, its note per rule (``<id>.md`` to its text) and, for
    each rule, the anchor GitHub gives its heading (anchor to id)."""

    page: str
    notes: dict[str, str]
    anchors: dict[str, str]


def _quoted(value: str) -> str:
    """``value`` as a YAML double-quoted scalar (a JSON string is one)."""
    return json.dumps(value, ensure_ascii=False)


def _trimmed(lines: list[str]) -> list[str]:
    start, end = 0, len(lines)
    while start < end and not lines[start].strip():
        start += 1
    while end > start and not lines[end - 1].strip():
        end -= 1
    return lines[start:end]


def _table(sections: list[str]) -> list[str]:
    """The ``base`` fence of the rule notes, grouped by section in book order."""
    order = ", ".join(_quoted(section) for section in sections)
    return [
        "```base",
        "filters: 'kind == \"rule\"'",
        "properties:",
        "  file.name: {displayName: Rule}",
        "  name: {displayName: Name}",
        "  why: {displayName: Why}",
        "  section: {displayName: \"\"}",
        "views:",
        "  - type: table",
        "    name: Rules",
        "    order: [file.name, name]",
        "    groupBy: {property: section, direction: ASC}",
        "    sort:",
        "      - {property: file.name, direction: ASC}",
        "    obsHtml:",
        f"      groupOrder: [{order}]",
        "      pagination: false",
        "      detailFields: []",
        "```",
    ]


def documentation(text: str) -> Documentation:
    """The book ``text`` as the documentation shows it, from ``parse``.

    The page keeps what stands before the first section and after the last as written; between
    them it holds a heading ``Rules`` with one table of the rules, and a heading ``Sections`` with
    the prose a section has before its first rule, under that section's heading one level lower.
    Each rule becomes a note whose frontmatter holds its name, section and Why, and whose body is
    the rule's sentence and fields as the book has them.
    """
    rules = {rule.line: rule for rule in parse(text)[0]}
    lines = text.split("\n")
    headings = [n for n, line in enumerate(lines) if line.startswith("## ")]
    sections = [n for n in headings if SECTION.match(lines[n])]
    if not sections:
        return Documentation(text, {}, {})
    after = next((n for n in headings if n > sections[-1] and n not in sections), len(lines))
    names: list[str] = []
    prose: list[str] = []
    notes: dict[str, str] = {}
    anchors: dict[str, str] = {}
    for index, start in enumerate(sections):
        stop = sections[index + 1] if index + 1 < len(sections) else after
        title = lines[start][3:].strip()
        names.append(title)
        body = lines[start + 1:stop]
        first = next((n for n, line in enumerate(body) if line.startswith("### ")), len(body))
        intro = _trimmed(body[:first])
        if intro:
            prose += [f"### {title}", "", *intro, ""]
        marks = [n for n, line in enumerate(body) if line.startswith("### ")] + [len(body)]
        for here, there in zip(marks, marks[1:]):
            rule = rules.get(start + 2 + here)
            if rule is None:
                continue
            anchors[anchor(f"{rule.id} {rule.name}")] = rule.id
            notes[f"{rule.id}.md"] = "\n".join([
                "---",
                f"title: {_quoted(f'{rule.id} {rule.name}')}",
                "kind: rule",
                f"name: {_quoted(rule.name)}",
                f"section: {_quoted(title)}",
                f"why: {_quoted(rule.fields.get('Why', ''))}",
                "---",
                "",
                *_trimmed(body[here + 1:there]),
                "",
            ])
    page = [*lines[:sections[0]], "## Rules", "", *_table(names), ""]
    if prose:
        page += ["## Sections", "", *prose]
    page += lines[after:]
    return Documentation("\n".join(page), notes, anchors)


def main(argv: list[str] | None = None) -> int:
    parser = se_script.parser(description=__doc__.split("\n\n")[0])
    given = parser.add_mutually_exclusive_group()
    given.add_argument("--tree", type=Path, default=TREE,
                       help="the rules' folder of notes, guidance/rules (default: se's)")
    given.add_argument("--book", type=Path,
                       help="Deprecated: a rule book in its old form, one file; the rules are notes "
                            "now, so check their folder with --tree")
    args = parser.parse_args(argv)
    if args.book is not None:
        try:
            text = args.book.read_text(encoding="utf-8")
        except OSError as error:
            print(f"rule_book.py: cannot read the rule book {args.book}: {error}", file=sys.stderr)
            return 2
        print("rule_book.py: --book is deprecated: the rules are notes, check them with --tree",
              file=sys.stderr)
        problems, judgment = check(text)
        for line, problem in problems:
            print(f"{args.book}:{line}: {problem}")
        return report(problems, judgment)
    if not args.tree.is_dir():
        print(f"rule_book.py: there is no folder of rule notes at {args.tree}", file=sys.stderr)
        return 2
    book, files = assemble(read_tree(args.tree), args.tree.as_posix())
    problems, judgment = check(book.text)
    for path, line, problem in files:
        print(f"{path}:{line}: {problem}")
    for line, problem in problems:
        print(f"{book.where(line)}: {problem}")
    problems = [*files, *problems]
    return report(problems, judgment)


def report(problems: list, judgment: list[Rule]) -> int:
    """Print the rules followed by judgment only and the summary; the exit code."""
    for rule in judgment:
        print(f"by judgment only: {rule.id} {rule.name}")
    print(f"rule_book.py: {'failed, ' + str(len(problems)) + ' problem(s)' if problems else 'passed'}; "
          f"{len(judgment)} rule(s) followed by judgment only")
    return 1 if problems else 0


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
