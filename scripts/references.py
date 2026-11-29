#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""Dangling references: text that names a file or a command that does not exist.

One function, `dangling`, finds the references in a Markdown text and checks them; both places that
refuse them call it: the repository check (`references.py check`, hygiene's check `references` in
`se hygiene`, over se's agents, skills, guidance notes (the rules among them), README.md and AGENTS.md,
`scanned_texts`) and
the issue-filing commands `work_tickets.py file`, `backlog file` and `route` (over the issue body's
commands). `references.py sections` is hygiene's check `sections`, over every tracked text file
outside SECTIONS_SKIPPED. Each prints its findings, by file: exit code 0 passed, 1 findings.

- Paths: a relative Markdown link, resolved from the text's own file, and a repository path in a
  code span or a fenced block (`scripts/…`, `src/…`, `tests/…`, `.github/…`, `guidance/…`, also
  after `<se>/`),
  resolved from the repository root. A path holding a placeholder (`<name>`, `*`, `…`, `{a,b}`) or
  a variable names no one file and is not checked.
- Commands: `<x>.py <subcommand> [<subcommand>]` in a code span or a fenced block, where
  `scripts/<x>.py` is one of the repository's scripts whose argument parser defines subcommands.
  That parser is the command registry while SE is Python: read in process, never run.
- Sections: `<page>.md "<section>"` and `README "<section>"`, in prose, code and comments alike
  (`dangling_sections`): the section a reference quotes is a heading of the Markdown page it names,
  or a bold label opening one of its paragraphs or list items (`**Pinning it.**`), resolved from the repository root and then from the text's own folder. `README` alone is the
  repository's README.md, except after another owner's name (`kern's README "Release"`); a page
  that is not in the repository is another's and is not checked.
- Options: `command_options` gives the option names of the parser a script's leading subcommand
  words reach, from the same capture as `command_tree`. `tests/test_remedy_strings.py` holds the
  messages in `scripts/*.py` (docstrings aside) to the same parsers, subcommands and options alike.
"""

from __future__ import annotations

import argparse
import importlib.util
import io
import re
import sys
from contextlib import contextmanager, redirect_stderr, redirect_stdout
from dataclasses import dataclass
from functools import cache
from pathlib import Path

import git_door
import se_script

ROOT = Path(__file__).resolve().parents[1]

PATH_ROOTS = ("scripts/", "src/", "tests/", ".github/", "guidance/")
PLACEHOLDER = re.compile(r"[<>*…{}$?\[\]|]")
FENCE = re.compile(r"^[ \t]*(`{3,}|~{3,})")
CODE_SPAN = re.compile(r"(?<!`)(`+)(?!`)(.+?)(?<!`)\1(?!`)", re.DOTALL)
LINK = re.compile(r"\[[^\]]*\]\(\s*<?([^)\s>]+)>?(?:\s+\"[^\"]*\")?\s*\)")
REFERENCE_DEFINITION = re.compile(r"^[ \t]{0,3}\[[^\]]+\]:[ \t]+<?(\S+?)>?(?:[ \t]+\"[^\"]*\")?[ \t]*$",
                                  re.MULTILINE)
SCHEME = re.compile(r"^[A-Za-z][A-Za-z0-9+.-]*:")
SUBCOMMAND = re.compile(r"[a-z][a-z0-9-]*")
TRAILING = ".,;:)'\""

# Tracked files the sections check reads no reference in, each with why. An entry that names no
# tracked file is refused.
SECTIONS_SKIPPED: dict[str, str] = {
    "docs/retro-2026-11-13-to-24.md": "a dated record: it quotes sections as they stood in its window",
    "docs/retro-2026-11-24-to-25.md": "a dated record: it quotes sections as they stood in its window",
    "tests/test_references.py": "plants dangling section references, the cases the check must find",
    "tests/test_repository.py": "plants dangling section references in fixture checkouts",
}


@dataclass(frozen=True)
class Finding:
    """One reference that names nothing: its line in the text, the item and why."""
    line: int
    item: str
    reason: str

    def __str__(self) -> str:
        return f"line {self.line}: `{self.item}` {self.reason}"


def dangling(text: str, root: Path = ROOT, source: Path | None = None, *,
             paths: bool = True, bare_scripts: bool = True,
             created: bool = False) -> list[Finding]:
    """The references in Markdown `text` that name something missing, in text order.

    `root` is the repository the paths and commands are resolved from (its `scripts/`), and
    `source` the file the text is read from, for its relative links (no links are checked without
    it). With `paths` false only commands are checked, and repository paths only where they name a
    script (`scripts/…`); with `bare_scripts` false too, a `scripts/…` path only after `<se>/`.
    With `created`, a reference passes where the text's Requirements say it creates it: one
    requirement names it and says "new", "add" or "create".
    """
    scripts = root / "scripts"
    prose, code = split_code(text)
    found: list[Finding] = []
    if source is not None and paths:
        for match in [*LINK.finditer(prose), *REFERENCE_DEFINITION.finditer(prose)]:
            finding = dead_link(match.group(1), source, root, line_of(text, match.start(1)))
            if finding:
                found.append(finding)
    for start, snippet in code:
        tokens = [(match.group(), line_of(text, start + match.start()))
                  for match in re.finditer(r"\S+", snippet)]
        found += dead_code(tokens, root, scripts, paths, bare_scripts)
    if created:
        made = requirements(text)
        found = [finding for finding in found if not creates(made, finding.item)]
    return sorted(found, key=lambda finding: finding.line)


# `<page>.md "<section>"` or `README "<section>"`: the name may wrap onto a comment's next line
# (`#`, `#:`, `//`) and sit in a Python string, its quotes escaped.
SECTION_REFERENCE = re.compile(
    r"(?<![\w/.<>-])((?:[\w.-]+/)*[\w.-]+\.md|README)(?:[ \t]+|[ \t]*\n[ \t]*(?:#:?|//)?[ \t]*)\\?\""
    r"([A-Za-z`][^\"\\\n]*(?:(?:\n[ \t]*(?:#:?|//)?|\"[ \t]*\n[ \t]*f?\")[ \t]*[^\"\\\n]+)?)\\?\"")
# The words before `README` that make it another's: kern's README, obs's README, its README.
OTHER_README = re.compile(r"(?:\b\w[\w-]*'s|\bits|\bgithub|\bkern|\bobs(?:-html)?)[ \t]*(?:\n[ \t]*(?:#:?|//)?[ \t]*)?$",
                          re.IGNORECASE)
WRAP = re.compile(r"[ \t]*(?:\"[ \t]*\n[ \t]*f?\"|\n[ \t]*(?:#:?|//)?)[ \t]*")
# A bold label that opens a paragraph or a list item names a section too: `**Pinning it.**`.
LABEL = re.compile(r"^[ \t]*(?:(?:[-*+]|\d+[.)])[ \t]+)?\*\*([^*]+?)[.:]?\*\*")


def section_anchor(heading: str) -> str:
    """GitHub's anchor of a heading: lower case, punctuation dropped, spaces become hyphens."""
    return re.sub(r"[^\w\- ]", "", heading.strip().casefold()).replace(" ", "-")


@cache
def page_headings(page: Path) -> frozenset[str]:
    """The anchors of the headings of the Markdown file `page`, fenced blocks left out."""
    anchors, fence = set(), None
    for line in page.read_text(encoding="utf-8").splitlines():
        if opened := FENCE.match(line):
            fence = None if fence and opened.group(1)[0] == fence else fence or opened.group(1)[0]
        elif fence is None and (match := HEADING.match(line)):
            anchors.add(section_anchor(match.group(2)))
        elif fence is None and (match := LABEL.match(line)):
            anchors.add(section_anchor(match.group(1)))
    return frozenset(anchors)


def dangling_sections(text: str, root: Path = ROOT, source: Path | None = None) -> list[Finding]:
    """The section references in `text` whose page is the repository's and holds no such heading."""
    found = []
    for match in SECTION_REFERENCE.finditer(text):
        page, name = match.group(1), WRAP.sub(" ", match.group(2)).strip()
        if page == "README":
            if OTHER_README.search(text[max(0, match.start() - 40):match.start()]):
                continue
            page = "README.md"
        targets = [root / page, *([source.parent / page] if source is not None else [])]
        target = next((path for path in targets if path.is_file()), None)
        if target is None or not name:
            continue
        if section_anchor(name) not in page_headings(target.resolve()):
            found.append(Finding(line_of(text, match.start()), f"{match.group(1)} \"{name}\"",
                                 f"names no section of {relative(target.resolve(), root)}"))
    return found


CREATING = re.compile(r"\b(new|adds?|added|creates?|created|introduces?)\b", re.IGNORECASE)
HEADING = re.compile(r"^(#{1,6})[ \t]+(.+?)[ \t]*#*[ \t]*$")
ITEM = re.compile(r"^[ \t]*(?:\d+[.)]|[-*+])[ \t]+")


def requirements(text: str) -> list[str]:
    """The items of the text's Requirements sections, each with its continuation lines."""
    items: list[str] = []
    level = None
    for line in text.splitlines():
        heading = HEADING.match(line)
        if heading:
            depth = len(heading.group(1))
            if level is not None and depth <= level:
                level = None
            if level is None and heading.group(2).strip().lower() == "requirements":
                level = depth
            continue
        if level is None:
            continue
        if ITEM.match(line) or not items:
            items.append(line)
        elif line.strip():
            items[-1] += " " + line.strip()
    return items


def creates(items: list[str], reference: str) -> bool:
    """Whether one requirement names `reference` (each of its words, a path by its file name) and
    says it is new, added or created."""
    words = [Path(word).name if "/" in word else word for word in reference.split()]
    return any(CREATING.search(item) and all(word in item for word in words) for item in items)


def split_code(text: str) -> tuple[str, list[tuple[int, str]]]:
    """`text` with its code blanked out (same length, so offsets keep their lines), and its code:
    each fenced block's lines and each code span, with the offset it starts at."""
    code: list[tuple[int, str]] = []
    prose = list(text)
    offset, fence = 0, None
    outside: list[tuple[int, int]] = []
    for line in text.splitlines(keepends=True):
        marker = FENCE.match(line)
        if fence is None and marker:
            fence = marker.group(1)
        elif fence is not None and marker and marker.group(1).startswith(fence):
            fence = None
        elif fence is not None:
            body = line.rstrip("\r\n")
            code.append((offset, body))
            prose[offset:offset + len(body)] = " " * len(body)
        else:
            outside.append((offset, offset + len(line)))
        offset += len(line)
    # Code spans may wrap across lines, so they are found in each run of prose lines.
    for begin, end in runs(outside):
        for match in CODE_SPAN.finditer(text, begin, end):
            code.append((match.start(2), match.group(2)))
            for index in range(match.start(), match.end()):
                if prose[index] != "\n":
                    prose[index] = " "
    return "".join(prose), sorted(code)


def runs(spans: list[tuple[int, int]]) -> list[tuple[int, int]]:
    """Adjacent spans merged."""
    merged: list[tuple[int, int]] = []
    for begin, end in spans:
        if merged and merged[-1][1] == begin:
            merged[-1] = (merged[-1][0], end)
        else:
            merged.append((begin, end))
    return merged


def line_of(text: str, offset: int) -> int:
    return text.count("\n", 0, offset) + 1


def dead_link(target: str, source: Path, root: Path, line: int) -> Finding | None:
    """A relative link whose file is missing; links to anchors, URLs and placeholders pass."""
    path = target.split("#", 1)[0]
    if not path or SCHEME.match(path) or PLACEHOLDER.search(path) or path.startswith("/"):
        return None
    if (source.parent / path).exists():
        return None
    return Finding(line, target, f"links to {relative(source.parent / path, root)}, which does "
                                 "not exist")


def dead_code(tokens: list[tuple[str, int]], root: Path, scripts: Path,
              paths: bool, bare_scripts: bool) -> list[Finding]:
    """The dead repository paths and unknown subcommands among one piece of code's `tokens`, each
    with its line: a code span's (which may wrap) or a fenced block line's."""
    found = []
    for index, (raw, line) in enumerate(tokens):
        token = raw.rstrip(TRAILING).lstrip("('\"")
        path = repository_path(token)
        script = path is not None and path.startswith("scripts/") and (
            bare_scripts or token.startswith("<se>/"))
        if path is not None and (paths or script):
            if not PLACEHOLDER.search(path) and not (root / path).exists():
                found.append(Finding(line, path, "names a file that does not exist"))
                continue
        if token.endswith(".py"):
            following = [word for word, _ in tokens[index + 1:]]
            finding = unknown_subcommand(Path(token).name, following, scripts, line)
            if finding:
                found.append(finding)
    return found


def repository_path(token: str) -> str | None:
    """The repository path a code token names, or None: `scripts/…`, `src/…`, `tests/…`,
    `.github/…` or `guidance/…`, also after `<se>/` or `./`, without an anchor or a line number."""
    for prefix in ("<se>/", "./"):
        token = token.removeprefix(prefix)
    if not token.startswith(PATH_ROOTS) or token in PATH_ROOTS:
        return None
    path = re.sub(r"(#.*|:\d+(:\d+)?)$", "", token)
    return path or None


def unknown_subcommand(script: str, rest: list[str], scripts: Path, line: int) -> Finding | None:
    """`script` followed by `rest` where the script's parser defines no such subcommand."""
    tree = command_tree(scripts / script)
    words = []
    for raw in rest:
        word = raw.rstrip(TRAILING)
        if not tree or not SUBCOMMAND.fullmatch(word):
            return None
        words.append(word)
        if word not in tree:
            return Finding(line, " ".join((script, *words)),
                           f"names a subcommand {script}'s parser does not define; it defines "
                           + ", ".join(sorted(tree)))
        tree = tree[word]
    return None


Tree = dict[str, "Tree"]


class _Captured(BaseException):
    def __init__(self, parser: argparse.ArgumentParser) -> None:
        super().__init__()
        self.parser = parser


@contextmanager
def capturing():
    """While active, a parser's first parse raises `_Captured` with the parser instead."""
    saved = argparse.ArgumentParser.parse_args, argparse.ArgumentParser.parse_known_args

    def capture(self, *arguments, **options):
        raise _Captured(self)
    argparse.ArgumentParser.parse_args = capture  # type: ignore[method-assign]
    argparse.ArgumentParser.parse_known_args = capture  # type: ignore[method-assign]
    try:
        yield
    finally:
        argparse.ArgumentParser.parse_args, argparse.ArgumentParser.parse_known_args = saved


@cache
def command_tree(script: Path) -> Tree:
    """The subcommands `script`'s argument parser defines, nested; empty where it defines none or
    is no script with a `main` (its parser as `captured_parser` reads it)."""
    parser = captured_parser(script)
    return parser_tree(parser) if parser is not None else {}


def command_options(script: Path, words: list[str] | tuple[str, ...] = ()) -> frozenset[str]:
    """The option names (`--name`, `-n`) of the parser `script`'s leading `words` reach, empty
    for a script without argparse: each word that is a subcommand of the parser reached so far
    leads into it, one that is a choice of a positional (`se_plugin.py build`) leaves it where it
    is, and the first word that is neither stops the walk."""
    parser = captured_parser(script)
    if parser is None:
        return frozenset()
    for word in words:
        reached = subcommand(parser, word)
        if reached is not None:
            parser = reached
        elif not any(not action.option_strings and action.choices and word in map(str, action.choices)
                     for action in parser._actions):
            break
    return frozenset(option for action in parser._actions for option in action.option_strings)


def subcommand(parser: argparse.ArgumentParser, word: str) -> argparse.ArgumentParser | None:
    """The subparser `word` names under `parser`, or None."""
    for action in parser._actions:  # argparse has no public accessor for them
        if isinstance(action, argparse._SubParsersAction):
            return action.choices.get(word)
    return None


@cache
def captured_parser(script: Path) -> argparse.ArgumentParser | None:
    """`script`'s argument parser, captured once per process: its `main` runs only until it parses
    its arguments, its output swallowed, and never in a script that names neither argparse nor
    se_script, which Go's reading (components/template ScriptTree) skips too (git_door.py's main
    runs git); None where there is no script with a `main` that parses."""
    text = script.read_text(encoding="utf-8") if script.is_file() else ""
    if script.suffix != ".py" or ("argparse" not in text and "se_script" not in text):
        return None
    module = load(script)
    main = getattr(module, "main", None)
    if main is None:
        return None
    sink = io.TextIOWrapper(io.BytesIO())
    with capturing(), redirect_stdout(sink), redirect_stderr(sink):
        try:
            main([])
        except _Captured as captured:
            return captured.parser
        except (Exception, SystemExit):
            return None
    return None


def load(script: Path):
    """The script as a module: the one already loaded under its name where it is this file, else
    loaded once under its name, so its siblings share it."""
    name = script.stem
    module = sys.modules.get(name)
    if module is not None and Path(getattr(module, "__file__", "")).resolve() == script.resolve():
        return module
    if script.resolve().parent == Path(__file__).resolve().parent and module is None:
        key = name
    else:
        key = f"_references_{abs(hash(script.resolve()))}_{name}"
    spec = importlib.util.spec_from_file_location(key, script)
    module = importlib.util.module_from_spec(spec)
    sys.modules[key] = module
    spec.loader.exec_module(module)
    return module


def parser_tree(parser: argparse.ArgumentParser) -> Tree:
    """A parser's subcommands: its subparsers, nested, or its first positional's choices."""
    for action in parser._actions:  # argparse has no public accessor for them
        if isinstance(action, argparse._SubParsersAction):
            return {name: parser_tree(sub) for name, sub in action.choices.items()}
    for action in parser._actions:
        if not action.option_strings and action.choices:
            return {str(choice): {} for choice in action.choices}
    return {}


def relative(path: Path, root: Path) -> str:
    try:
        return path.resolve().relative_to(root.resolve()).as_posix()
    except ValueError:
        return path.as_posix()


# The repository checks


def scanned_texts(root: Path) -> list[Path]:
    """The texts the references check scans: agents, skills, guidance notes (the rules among
    them), README.md and AGENTS.md, those `root` has."""
    sources = [path for folder in ("src/agents", "src/skills", "guidance")
               for path in sorted((root / folder).rglob("*.md"))]
    return [*sources, *(path for path in (root / "README.md", root / "AGENTS.md") if path.is_file())]


def reference_findings(root: Path) -> list[str]:
    """Each dangling reference of the scanned texts, named by its file."""
    return [f"{path.relative_to(root).as_posix()} {finding}"
            for path in scanned_texts(root)
            for finding in dangling(path.read_text(encoding="utf-8"), root, path)]


def tracked(root: Path) -> list[str]:
    """The files git tracks in `root` that exist in its working tree."""
    listed = git_door.run("ls-files", "-z", root=root)
    if listed.returncode != 0:
        raise OSError(f"git ls-files in {root}: {listed.stderr.strip()}")
    return [name for name in listed.stdout.split("\0") if name and (root / name).is_file()]


def section_findings(root: Path, skipped: dict[str, str] | None = None) -> list[str]:
    """Each section reference of a tracked text file that names no section of its page."""
    skipped = SECTIONS_SKIPPED if skipped is None else skipped
    files = tracked(root)
    found = [f"SECTIONS_SKIPPED {name}: no such tracked file" for name in skipped if name not in files]
    for name in files:
        if name in skipped:
            continue
        try:
            text = (root / name).read_text(encoding="utf-8")
        except (UnicodeDecodeError, OSError):
            continue
        found += [f"{name} {finding}" for finding in dangling_sections(text, root, root / name)]
    return found


def main(argv: list[str] | None = None) -> int:
    parser = se_script.parser(prog="references.py", description="Dangling references: text that "
                              "names a file, a command or a section that does not exist.")
    commands = parser.add_subparsers(dest="command", required=True)
    check = commands.add_parser("check", help="the agents, the skills, README.md and AGENTS.md name no "
                                "missing file and no undefined subcommand")
    sections = commands.add_parser("sections", help="every tracked text file's section references name a "
                                   "section of their page")
    for command in (check, sections):
        command.add_argument("--root", type=Path, default=Path.cwd(), help="the checkout (default: here)")
    args = parser.parse_args(argv)
    root = args.root.resolve()
    try:
        found = reference_findings(root) if args.command == "check" else section_findings(root)
    except OSError as error:
        print(f"references.py {args.command}: {error}", file=sys.stderr)
        return 2
    for finding in found:
        print(finding)
    return 1 if found else 0


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
