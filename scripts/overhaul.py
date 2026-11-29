#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""An overhaul: is the design still right? (docs/work-commands.md "Work commands").

`overhaul.py new` files the overhaul issue, `overhaul-<yyyymmdd>` labelled `discovery`, with
the body of `.github/ISSUE_TEMPLATE/overhaul.md`, through `work_tickets.py file`'s filing path:
once, an open overhaul answering a second `new`.

`overhaul.py read <issue> [--out FILE] [--json] [--answers DIR]` writes the draft the judge starts
from: every rule of the rule book with what checks it (a test, a check, or judgment); the retros
closed since the last closed overhaul, from their reports' blocks; the previous overhaul's findings
and the state of the issues that name them (`overhaul #<n> finding <k>`), too early to score where
one is still open and the countdown (`[overhaul]` `due_after` or `days`) is on; the pruning facts;
then the questions the judge answers (its GitHub reads, as `retro.py collect`'s, scale with the
window: the runs by their labels, then the closed issues updated since the last overhaul closed), the standing questions (templates/standing-questions.md,
which the retro and every field report ask too) and the overhaul's own
(templates/overhaul-questions.md), each a section of the overhaul template (TEMPLATE_NAME,
QUESTION_FIELDS). It ends in a JSON block under BLOCK_MARKER whose judgment the judge fills.

`overhaul.py file <issue> --draft FILE` refuses an incomplete judgment, a question left open among
it (`question_problems`), writing nothing; it files no issue (wrk-007). It posts the report, a
document of the overhaul template (`report`): the verdicts, what was looked at, the answers to both
question blocks, each finding with its kind (`work`, which SE files, or `decision`, for the
owner's decision list; a rule change is always a decision), then the facts and the block, which
`judgment_problems` checks through the adapter template `templates/overhaul-judgment.md`
(JUDGMENT_TEMPLATE), as a comment on the overhaul issue, then its blessed state: the report is its
blessing (retro.py RUN_KINDS, file_steps), so it holds no filing, and SE files each finding with
`work_tickets.py file --finding <overhaul>:<k>` or records it with `retro.py outcome`; the last
outcome closes the issue, and a report with no finding closes it at once.

GitHub is read and written through work_tickets.py's door (gh); without gh `read` prints its reads
as a plan for the session's GitHub tools and takes their answers from `--answers DIR`, and `file`
prints its comment and close as a plan, as the work model's "Without gh" says for `integrate`.

`overhaul.py facts [--json] [--repo PATH]` lists what an overhaul's pruning judgment starts from:
the functions and classes in `scripts/` that nothing but tests reaches (one a later undecorated
definition of its name replaces among them), duplicate and
near-duplicate blocks, the lines of code and of tests per script, the longest functions, files and
parameter lists, the files untouched longest, each script command that no authored text names,
what is slow: each recorded run over a time budget (the metrics lines, docs/running.md
"Metrics") and the slowest test files (tests/file-seconds.json); no time budget refuses work, the
overhaul collects the slow and turns the slowest into work (rule tst-003). Then every file over
hygiene.py's LONG_LINES with its stated reason and its lines per job (`file_jobs`), and the
scrutiny facts of `scripts/overhaul_scrutiny.py`: the doors with their reaches outside and the
tests' spawn marks by kind; each question of `templates/overhaul-questions.md` names the facts it
is answered from, or why judgment alone answers it (its QUESTION_FACTS), and `facts` fails where
one names neither.
Where `overhaul.py coverage [--repo PATH] [--source DIR]` kept a run of the suite under coverage,
per test, in COVERAGE_DIR, it also lists the tests that add no line of their own, slowest first
(`repeats`): those that run the same lines as another, and those whose lines another test runs;
and the lines that 200 tests or more run, by file (overhaul_scrutiny's BROAD).
`coverage` fails where a class with cases is at level `error` ([overhaul] repeated_tests,
subset_tests in se.toml; REPEAT_LEVELS), naming the remedy: prune the test, or mark one that
asserts another answer `@pytest.mark.distinct("<the answer>")`.
It only reads and judges nothing: the facts are candidates, the overhaul decides.

Standard library only."""

from __future__ import annotations

import argparse
import ast
import bisect
import io
import json
import keyword
import os
import re
import sys
import time
import tokenize
import tomllib
from collections import Counter, defaultdict
from dataclasses import asdict, dataclass, field
from dataclasses import fields as dataclass_fields
from datetime import datetime, timezone
from pathlib import Path

import git_door
import overhaul_scrutiny as scrutiny
import se_script
# A duplicate block is at least WINDOW lines alike, MEANINGFUL of them with MIN_CHARS characters
# or more; a block written more than COMMON times is an idiom, not a copy. Near-duplicate
# functions have MIN_TOKENS tokens or more and share NEAR_ALIKE percent of their SHINGLE-token
# shingles, a shingle in more than COMMON functions being an idiom. Each list of the longest shows
# TOP entries.
WINDOW = 6
MEANINGFUL = 4
MIN_CHARS = 10
MIN_TOKENS = 40
SHINGLE = 8
NEAR_ALIKE = 75
COMMON = 8
TOP = 10
# The folder of SE's templates, read for the definitions they name.
TEMPLATES = "templates/"
# A definition a template names for a script beside it to resolve, `<script>:<name>`
# (templates.py `resolve`, such as `when: retro:is_object`).
SCRIPT_REFERENCE = re.compile(r"\b([a-z_][a-z0-9_]*):([A-Za-z_][A-Za-z0-9_]*)\b")
# An import statement, and the entry every script ends with (templates/python-script.md), which a
# duplicate block leaves out (`copied`).
IMPORT = re.compile(r"(?:import|from)\s+[\w.]+")
ENTRY = frozenset({'if __name__ == "__main__":', "raise SystemExit(se_script.run(main))"})
# The prefix of the hooks pytest's plugin manager calls by name on a plugin it is handed.
HOOK_PREFIX = "pytest_"

# The authored text where se.toml names none: every tracked Markdown file.
DEFAULT_AUTHORED = ["**/*.md"]

# The coverage measurement (`overhaul.py coverage`): where it is kept, the code it measures, and
# the share of the tests whose call runs a line that makes the line the harness's (a fixture's,
# a hook's), not any test's own. A test is a test function, its parametrized cases together.
COVERAGE_DIR = Path(".se") / "overhaul" / "coverage"
COVERAGE_DATA = ".coverage"
JUNIT = "junit.xml"
SOURCE = "scripts"
HARNESS = 0.5
# The mark a test keeps where it repeats another's lines yet asserts another answer.
DISTINCT = "distinct"
# The two classes of the rule, each with its built-in level; `[overhaul]` in se.toml sets them.
LEVELS = ("error", "warn")
REPEAT_LEVELS = {"repeated_tests": "error", "subset_tests": "warn"}
# The classes `check` holds the code to (a block written twice, a definition nothing reaches, not
# even a test), each with its built-in level and its remedy; `[overhaul]` in se.toml sets the levels.
CHECK_LEVELS = {"duplicate_blocks": "error", "dead_code": "error"}
CHECK_REMEDIES = {
    "duplicate_blocks": f"make one helper each place calls (des-005): no block of {WINDOW} lines or more "
                        "is written twice in scripts/, imports and the script entry aside",
    "dead_code": "delete each: nothing reaches it, not even a test (des-015)",
}

NOT_MEASURED = f"not measured: run `overhaul.py coverage`, which keeps its run in {COVERAGE_DIR.as_posix()}"


@dataclass
class Checkout:
    """What facts reads: the scripts and tests by path, the authored text, the git history."""

    scripts: dict[str, str]
    tests: dict[str, str]
    authored: dict[str, str]
    # The tracked files, and each one's last change as a Unix time where git has one.
    tracked: list[str]
    changed: dict[str, int]
    # Each recorded overrun of a time budget, newest first (metrics.overruns of this machine's
    # metrics lines), and each test file's seconds as CI ran it (tests/file-seconds.json).
    overruns: list[str] = field(default_factory=list)
    file_seconds: dict[str, float] = field(default_factory=dict)
    # The coverage measurement where one is kept (`measurement`), and the rule's levels.
    coverage: Measurement | None = None
    # SE's templates by path, whose `<script>:<name>` a script beside templates.py resolves.
    templates: dict[str, str] = field(default_factory=dict)
    levels: dict[str, str] = field(default_factory=lambda: dict(REPEAT_LEVELS))
    # The files over hygiene.py's LONG_LINES by path, with their text and se.toml's reasons; each
    # script's commands by component (components/*/component.toml); the doors with their reaches
    # outside.
    long: dict[str, str] = field(default_factory=dict)
    reasons: dict[str, str] = field(default_factory=dict)
    components: dict[str, dict[str, list[str]]] = field(default_factory=dict)
    doors: list[dict] = field(default_factory=list)


@dataclass
class Measurement:
    """One coverage run: each test's lines in its call, its seconds (setup, call and teardown),
    the tests that started a process, whose child's lines coverage does not see, and those whose
    every case was skipped, which ran none of their own."""

    lines: dict[str, frozenset]
    seconds: dict[str, float]
    spawning: set[str]
    skipped: set[str] = field(default_factory=set)
    # Coverage's file ids by path, where its data file names them.
    files: dict[int, str] = field(default_factory=dict)


@dataclass
class Facts:
    unreached: list[dict] = field(default_factory=list)
    duplicates: list[dict] = field(default_factory=list)
    # Each group of places the duplicate blocks join, one helper to make (`helpers`).
    helpers: list[list[str]] = field(default_factory=list)
    near: list[dict] = field(default_factory=list)
    sizes: list[dict] = field(default_factory=list)
    long_functions: list[dict] = field(default_factory=list)
    long_files: list[dict] = field(default_factory=list)
    long_parameters: list[dict] = field(default_factory=list)
    untouched: list[dict] = field(default_factory=list)
    unnamed: list[str] = field(default_factory=list)
    slow: list[str] = field(default_factory=list)
    # Tests that repeat another's lines (`repeats`); None where no measurement is kept.
    repeats: dict | None = None
    # Every file over hygiene.py's LONG_LINES (`file_jobs`), the doors (`door_rows`), the spawn
    # marks by kind, and the lines BROAD tests or more run by file (`broad_lines`; None where no
    # measurement is kept).
    long_file_jobs: list[dict] = field(default_factory=list)
    doors: list[dict] = field(default_factory=list)
    spawn_marks: list[dict] = field(default_factory=list)
    broad_lines: list[dict] | None = None


# Reading the checkout


def git(root: Path, *arguments: str) -> str:
    return git_door.output(*arguments, root=root, error=ValueError, binary=False)


def glob_pattern(pattern: str) -> re.Pattern[str]:
    """A tracked-path glob as se.toml writes it: `**/` any directories, `*` within one."""
    parts = re.split(r"(\*\*/|\*)", pattern)
    regex = "".join("(?:.*/)?" if part == "**/" else "[^/]*" if part == "*" else re.escape(part)
                    for part in parts)
    return re.compile(regex + r"\Z")


def authored_patterns(root: Path) -> list[str]:
    settings = root / "se.toml"
    if not settings.is_file():
        return DEFAULT_AUTHORED
    with settings.open("rb") as handle:
        return tomllib.load(handle).get("project", {}).get("authored_content", DEFAULT_AUTHORED)


def last_changes(root: Path) -> dict[str, int]:
    """Each path's newest change on HEAD, from one walk of the history."""
    changed: dict[str, int] = {}
    when = 0
    for line in git(root, "log", "--format=%x00%ct", "--name-only", "HEAD").splitlines():
        if line.startswith("\0"):
            when = int(line[1:])
        elif line and line not in changed:
            changed[line] = when
    return changed


def tracked_files(root: Path) -> list[str]:
    """The checkout's tracked files; a copy of a tree without git (a commit check's copy of the
    index, commit_checks.py) holds only those, so there they are every file under `root`."""
    if (root / ".git").exists():
        return [path for path in git(root, "ls-files", "-z").split("\0") if path]
    return sorted(path.relative_to(root).as_posix() for path in root.rglob("*") if path.is_file())


def read(root: Path, history: bool = True) -> Checkout:
    """The checkout as facts reads it; without `history`, as `check` does, no git history, no
    coverage measurement, no levels of the coverage rule, and no long files, components or doors."""
    tracked = tracked_files(root)
    patterns = [glob_pattern(pattern) for pattern in authored_patterns(root)]

    def text(path: str) -> str:
        return (root / path).read_text(encoding="utf-8", errors="replace")

    present = [path for path in tracked if (root / path).is_file()]
    hygiene = sibling("hygiene")
    try:
        long = hygiene.long_files(root) if history else {}
        reasons = hygiene.long_reasons(root) if history else {}
    except hygiene.HygieneError as error:
        raise ValueError(str(error)) from error
    seconds = json.loads(text(FILE_SECONDS)) if FILE_SECONDS in present else {}
    return Checkout(
        scripts={path: text(path) for path in present
                 if path.startswith("scripts/") and path.count("/") == 1 and path.endswith(".py")},
        tests={path: text(path) for path in present
               if path.startswith("tests/") and path.endswith(".py")},
        authored={path: text(path) for path in present
                  if any(pattern.match(path) for pattern in patterns)},
        tracked=present,
        changed=last_changes(root) if history else {},
        overruns=recorded_overruns() if history else [],
        file_seconds={path: float(value) for path, value in seconds.items()
                      if isinstance(value, (int, float)) and not isinstance(value, bool)},
        coverage=measurement(root / COVERAGE_DIR) if history else None,
        levels=repeat_levels(root) if history else dict(REPEAT_LEVELS),
        templates={path: text(path) for path in present if path.startswith(TEMPLATES)},
        long={path: text(path) for path in long},
        reasons=reasons,
        components=scrutiny.components_of(root) if history else {},
        doors=scrutiny.door_rows(root) if history else [],
    )


FILE_SECONDS = "tests/file-seconds.json"


def recorded_overruns() -> list[str]:
    """Each distinct overrun the metrics lines record, newest first: `<command> <start>: <what>`."""
    metrics = sibling("metrics")
    lines, _ = metrics.read(metrics.path())
    found: dict[str, None] = {}
    for line in sorted(lines, key=lambda line: str(line["start"]), reverse=True):
        for what in metrics.overruns(line):
            found.setdefault(f"{line['command']} {str(line['start'])[:10]}: {what}")
    return list(found)


def slow_facts(checkout: Checkout) -> list[str]:
    """What is slow: the TOP newest recorded overruns, then the TOP slowest test files."""
    files = sorted(checkout.file_seconds.items(), key=lambda item: (-item[1], item[0]))
    return [*checkout.overruns[:TOP],
            *(f"{path}: {seconds:g} s on CI ({FILE_SECONDS})" for path, seconds in files[:TOP]
              if seconds > 0)]


# The facts


@dataclass
class Definition:
    path: str
    name: str
    kind: str  # function, class or method
    owner: str  # the class of a method, "" otherwise
    node: ast.AST
    refs: set[str]
    external_base: bool = False
    shadowed: bool = False  # a later undecorated definition of its name in its scope replaces it


def names_in(*nodes: ast.AST) -> set[str]:
    found: set[str] = set()
    for node in nodes:
        for child in ast.walk(node):
            if isinstance(child, ast.Name):
                found.add(child.id)
            elif isinstance(child, ast.Attribute):
                found.add(child.attr)
    return found


def registers(node: ast.FunctionDef | ast.AsyncFunctionDef | ast.ClassDef) -> bool:
    """Whether a registry, not a caller, reaches the definition by name: a decorator that registers
    it, `@command("sync", ...)`, or pytest's plugin manager, which calls every `pytest_<hook>`
    function or method of a plugin it is handed (HOOK_PREFIX)."""
    return node.name.startswith(HOOK_PREFIX) or any(isinstance(decorator, ast.Call) and decorator.args
               and isinstance(decorator.args[0], ast.Constant) and isinstance(decorator.args[0].value, str)
               for decorator in node.decorator_list)


def definitions(path: str, tree: ast.Module) -> tuple[list[Definition], set[str]]:
    """The module's functions, classes and methods with the names each refers to, and the names its
    import-time code refers to."""
    found: list[Definition] = []
    roots: set[str] = set()
    functions = (ast.FunctionDef, ast.AsyncFunctionDef)
    for statement in tree.body:
        if isinstance(statement, functions):
            found.append(Definition(path, statement.name, "function", "", statement, names_in(statement)))
        elif isinstance(statement, ast.ClassDef):
            body = [child for child in statement.body if not isinstance(child, functions)]
            known_bases = all(isinstance(base, ast.Name) and base.id in ("object", "Exception", "ValueError",
                                                                         "RuntimeError")
                              for base in statement.bases) or not statement.bases
            found.append(Definition(path, statement.name, "class", "", statement,
                                    names_in(*statement.bases, *statement.decorator_list, *body),
                                    external_base=not known_bases))
            for child in statement.body:
                if isinstance(child, functions):
                    found.append(Definition(path, child.name, "method", statement.name, child,
                                            names_in(child)))
                    if registers(child):
                        roots.add(child.name)
        else:
            roots |= names_in(statement)
            continue
        if registers(statement):
            roots.add(statement.name)
    shadow(found)
    return found, roots


def shadow(found: list[Definition]) -> None:
    """Mark each definition a later undecorated one of the same name and scope replaces at import:
    nothing can reach it, whoever calls the name. A decorated one (`@x.setter`, `@overload`) keeps
    the earlier one alive, so it shadows nothing."""
    latest: dict[tuple[str, str], Definition] = {}
    for definition in found:
        key = (definition.owner, definition.name)
        if key in latest and not definition.node.decorator_list:
            latest[key].shadowed = True
        latest[key] = definition


def identifiers(text: str) -> set[str]:
    return set(re.findall(r"[A-Za-z_][A-Za-z0-9_]*", text))


def reached_from(every: list[Definition], roots: set[str]) -> set[int]:
    """The definitions the names in roots reach, by name, through what each reached one refers to."""
    by_name: dict[str, list[Definition]] = defaultdict(list)
    for definition in every:
        by_name[definition.name].append(definition)
    reached: set[int] = set()
    pending = list(roots)
    seen_names: set[str] = set()

    def reach(definition: Definition) -> None:
        if id(definition) not in reached:
            reached.add(id(definition))
            pending.extend(definition.refs)
            if definition.kind == "class":
                for method in every:
                    if method.owner == definition.name and method.path == definition.path and (
                            method.name.startswith("__") or definition.external_base):
                        reach(method)

    while pending:
        name = pending.pop()
        if name in seen_names:
            continue
        seen_names.add(name)
        for definition in by_name.get(name, []):
            reach(definition)
    return reached


def unreached(scripts: dict[str, ast.Module], tests: dict[str, str], authored: dict[str, str],
              templates: dict[str, str] | None = None) -> list[dict]:
    """The definitions in scripts that no import-time code, command, registry (`registers`),
    reached definition, authored code span (`name`, a documented interface) or template's
    `<script>:<name>` (SCRIPT_REFERENCE) refers to by name: what nothing but tests reaches,
    each marked with whether the tests reach it. Names are matched across scripts, so a name
    another script uses reaches every definition of it; the list errs towards missing dead code,
    never towards naming live code."""
    every: list[Definition] = []
    roots: set[str] = set()
    for path, tree in scripts.items():
        found, module_roots = definitions(path, tree)
        every += found
        roots |= module_roots
    for text in authored.values():
        roots |= set(re.findall(r"`([A-Za-z_][A-Za-z0-9_]*)(?:\(\))?`", text))
    stems = {Path(path).stem for path in scripts}
    for text in (templates or {}).values():
        roots |= {name for stem, name in SCRIPT_REFERENCE.findall(text) if stem in stems}
    reached = reached_from(every, roots)
    tested = reached_from(every, roots | set().union(*map(identifiers, tests.values())))
    return [{"at": f"{definition.path}:{definition.node.lineno}",
             "what": f"{definition.kind} {definition.owner + '.' if definition.owner else ''}{definition.name}",
             "tests": id(definition) in tested and not definition.shadowed}
            for definition in every if id(definition) not in reached or definition.shadowed]


def meaningful(line: str) -> str:
    stripped = line.strip()
    return "" if not stripped or stripped.startswith("#") else stripped


def copied(line: str) -> str:
    """The line as a copy is compared: `meaningful`, with an import and the python-script
    template's entry (ENTRY) left out, as no helper could share what every script must write."""
    text = meaningful(line)
    return "" if IMPORT.match(text) or text in ENTRY else text


def duplicate_blocks(scripts: dict[str, str]) -> list[dict]:
    """Runs of WINDOW or more lines written alike in two places, blank, comment and import lines
    aside (`copied`)."""
    lines: dict[str, list[tuple[int, str]]] = {
        path: [(number, text) for number, raw in enumerate(source.splitlines(), 1)
               if (text := copied(raw))]
        for path, source in scripts.items()}
    windows: dict[tuple[str, ...], list[tuple[str, int]]] = defaultdict(list)
    for path, kept in lines.items():
        for start in range(len(kept) - WINDOW + 1):
            texts = tuple(text for _, text in kept[start:start + WINDOW])
            if sum(len(text) >= MIN_CHARS for text in texts) >= MEANINGFUL:
                windows[texts].append((path, start))
    pairs: set[tuple[str, int, str, int]] = set()
    for places in windows.values():
        if 2 <= len(places) <= COMMON:
            for index, (path_a, start_a) in enumerate(places):
                for path_b, start_b in places[index + 1:]:
                    if path_a != path_b or start_b - start_a >= WINDOW:
                        pairs.add((path_a, start_a, path_b, start_b))
    found = []
    for path_a, start_a, path_b, start_b in sorted(pairs):
        if (path_a, start_a - 1, path_b, start_b - 1) in pairs:
            continue  # inside a longer run, reported from its start
        length = WINDOW
        while (path_a, start_a + length - WINDOW + 1, path_b, start_b + length - WINDOW + 1) in pairs:
            length += 1

        def span(path: str, start: int) -> str:
            return f"{path}:{lines[path][start][0]}-{lines[path][start + length - 1][0]}"

        found.append({"lines": length, "a": span(path_a, start_a), "b": span(path_b, start_b)})
    return sorted(found, key=lambda block: (-block["lines"], block["a"]))


def helpers(blocks: list[dict]) -> list[list[str]]:
    """The helpers the duplicate blocks ask for: each group of places that blocks join, a place
    joining every block whose span overlaps it in the same file, the most places first."""
    spans = sorted({span for block in blocks for span in (block["a"], block["b"])})
    parent = {span: span for span in spans}

    def root(span: str) -> str:
        while parent[span] != span:
            parent[span] = parent[parent[span]]
            span = parent[span]
        return span

    def lines(span: str) -> tuple[str, int, int]:
        path, _, numbers = span.rpartition(":")
        first, _, last = numbers.partition("-")
        return path, int(first), int(last)

    for block in blocks:
        parent[root(block["a"])] = root(block["b"])
    for index, one in enumerate(spans):
        for other in spans[index + 1:]:
            (path, start, end), (other_path, other_start, other_end) = lines(one), lines(other)
            if path == other_path and start <= other_end and other_start <= end:
                parent[root(one)] = root(other)
    groups: dict[str, list[str]] = defaultdict(list)
    for span in spans:
        groups[root(span)].append(span)
    return sorted(groups.values(), key=lambda group: (-len(group), group))


def functions(path: str, tree: ast.Module):
    """The module's top-level functions and methods, with their qualified names."""
    kinds = (ast.FunctionDef, ast.AsyncFunctionDef)
    for statement in tree.body:
        if isinstance(statement, kinds):
            yield statement.name, statement
        elif isinstance(statement, ast.ClassDef):
            for child in statement.body:
                if isinstance(child, kinds):
                    yield f"{statement.name}.{child.name}", child


def shape_tokens(source: str) -> list[tuple[int, str]]:
    """The source's tokens by line, names, strings and numbers reduced to their kind."""
    shaped = []
    try:
        for token in tokenize.generate_tokens(io.StringIO(source).readline):
            if token.type == tokenize.NAME:
                text = token.string if keyword.iskeyword(token.string) else "N"
            elif token.type == tokenize.STRING or token.type in getattr(tokenize, "FSTRING_TYPES", ()):
                text = "S"
            elif token.type == tokenize.NUMBER:
                text = "0"
            elif token.type in (tokenize.OP, tokenize.INDENT, tokenize.DEDENT):
                text = token.string if token.type == tokenize.OP else tokenize.tok_name[token.type]
            else:
                continue
            shaped.append((token.start[0], text))
    except (tokenize.TokenError, SyntaxError):
        return []
    return shaped


def near_duplicates(scripts: dict[str, str], trees: dict[str, ast.Module]) -> list[dict]:
    """Pairs of functions whose shapes (names and literals aside) share NEAR_ALIKE percent of their
    uncommon shingles."""
    shingles: dict[str, set[int]] = {}
    for path, source in scripts.items():
        tokens = shape_tokens(source)
        lines = [line for line, _ in tokens]
        for name, node in functions(path, trees[path]):
            body = [text for _, text in tokens[bisect.bisect_left(lines, node.lineno):
                                               bisect.bisect_right(lines, node.end_lineno)]]
            if len(body) >= MIN_TOKENS:
                shingles[f"{path}:{node.lineno} {name}"] = {
                    hash(tuple(body[start:start + SHINGLE])) for start in range(len(body) - SHINGLE + 1)}
    owners: dict[int, list[str]] = defaultdict(list)
    for place, hashes in shingles.items():
        for value in hashes:
            owners[value].append(place)
    uncommon = {place: {value for value in hashes if len(owners[value]) <= COMMON}
                for place, hashes in shingles.items()}
    shared: dict[tuple[str, str], int] = defaultdict(int)
    for value, places in owners.items():
        if len(places) <= COMMON:
            for index, first in enumerate(places):
                for second in places[index + 1:]:
                    shared[tuple(sorted((first, second)))] += 1
    found = []
    for (first, second), count in shared.items():
        union = len(uncommon[first] | uncommon[second])
        alike = 100 * count // union if union else 0
        if alike >= NEAR_ALIKE:
            found.append({"alike": alike, "a": first, "b": second})
    return sorted(found, key=lambda pair: (-pair["alike"], pair["a"], pair["b"]))


def code_lines(source: str) -> int:
    return sum(1 for line in source.splitlines() if meaningful(line))


def tested_script(test_path: str, source: str, stems: set[str]) -> str:
    """The script a test file tests: the one it imports or runs; of several, the one its name
    starts like."""
    used = set()
    try:
        tree = ast.parse(source)
    except SyntaxError:
        tree = ast.Module(body=[], type_ignores=[])
    for node in ast.walk(tree):
        if isinstance(node, ast.Import):
            used |= {alias.name for alias in node.names}
        elif isinstance(node, ast.ImportFrom) and node.module:
            used.add(node.module)
    used = (used | set(re.findall(r"\b(\w+)\.py\b", source))) & stems
    if not used:
        return ""
    name = Path(test_path).stem.removeprefix("test_")

    def common_prefix(stem: str) -> int:
        return next((index for index, (a, b) in enumerate(zip(stem, name)) if a != b), min(len(stem), len(name)))

    return max(sorted(used), key=common_prefix)


def sizes(scripts: dict[str, str], tests: dict[str, str]) -> list[dict]:
    stems = {Path(path).stem: path for path in scripts}
    test_lines: dict[str, int] = defaultdict(int)
    for path, source in tests.items():
        test_lines[stems.get(tested_script(path, source, set(stems)), "")] += code_lines(source)
    rows = [{"script": path, "lines": code_lines(source), "test_lines": test_lines.get(path, 0)}
            for path, source in scripts.items()]
    if test_lines.get(""):
        rows.append({"script": "(no script)", "lines": 0, "test_lines": test_lines[""]})
    return sorted(rows, key=lambda row: (-row["lines"], -row["test_lines"], row["script"]))


def parameters(node: ast.FunctionDef | ast.AsyncFunctionDef) -> int:
    arguments = node.args
    named = [argument.arg for argument in (*arguments.posonlyargs, *arguments.args, *arguments.kwonlyargs)]
    if named and named[0] in ("self", "cls"):
        named = named[1:]
    return len(named) + bool(arguments.vararg) + bool(arguments.kwarg)


def script_commands(path: str, tree: ast.Module) -> list[str]:
    """The commands a script offers, each as its words after the script's name: argparse
    `add_parser("name")`, and the registry's `command("name", ..., parent=GROUP)` under
    `GROUP = command_group("name", ...)`."""
    groups: dict[str, str] = {}
    for node in ast.walk(tree):
        if (isinstance(node, ast.Assign) and isinstance(node.value, ast.Call)
                and isinstance(node.value.func, ast.Name) and node.value.func.id == "command_group"
                and node.value.args and isinstance(node.value.args[0], ast.Constant)):
            for target in node.targets:
                if isinstance(target, ast.Name):
                    groups[target.id] = str(node.value.args[0].value)
    commands = []
    for node in ast.walk(tree):
        if not (isinstance(node, ast.Call) and node.args and isinstance(node.args[0], ast.Constant)
                and isinstance(node.args[0].value, str)):
            continue
        callee = node.func.attr if isinstance(node.func, ast.Attribute) else getattr(node.func, "id", "")
        if callee not in ("add_parser", "command"):
            continue
        words = [node.args[0].value]
        parent = next((keyword_.value for keyword_ in node.keywords if keyword_.arg == "parent"), None)
        if isinstance(parent, ast.Name) and parent.id in groups:
            words.insert(0, groups[parent.id])
        commands.append(" ".join(words))
    return sorted(set(commands))


def unnamed_commands(scripts: dict[str, str], trees: dict[str, ast.Module], authored: dict[str, str]
                     ) -> list[str]:
    """Each script command no authored line names: a line that names `<script>.py` with the
    command's words after it, in order. A script without commands is one command, its name."""
    lines = [line for text in authored.values() for line in text.splitlines() if ".py" in line]
    missing = []
    for path in sorted(scripts):
        script = Path(path).name
        commands = script_commands(path, trees[path])
        for command in commands or [""]:
            words = [re.escape(script), *(rf"\b{re.escape(word)}\b" for word in command.split())]
            pattern = re.compile(r"(?<![\w-])" + r".*?".join(words))
            if not any(pattern.search(line) for line in lines):
                missing.append(f"{script} {command}".strip())
    return missing


# Tests that repeat another's lines


def test_of(node_id: str) -> str:
    """The test function a pytest node id or coverage context names, its parametrized case and
    its phase dropped: `tests/test_x.py::test_y[a]|run` is `tests/test_x.py::test_y`."""
    return node_id.split("|", 1)[0].split("[", 1)[0]


def numbits_lines(numbits: bytes) -> list[int]:
    """The line numbers of coverage's numbits: bit `b` of byte `i` is line `8 * i + b`."""
    return [index * 8 + bit for index, byte in enumerate(numbits) for bit in range(8) if byte >> bit & 1]


def call_lines(data: Path) -> dict[str, frozenset]:
    """Each test's lines in its call phase (`<node id>|run`), read from coverage's data file,
    a SQLite database written with per-test contexts (`--cov-context=test`)."""
    import sqlite3
    found: dict[str, set] = defaultdict(set)
    database = sqlite3.connect(f"file:{data}?mode=ro", uri=True)
    try:
        contexts = dict(database.execute("select id, context from context"))
        rows = database.execute("select file_id, context_id, numbits from line_bits").fetchall()
    except sqlite3.Error as error:
        raise ValueError(f"{data} is no coverage data file with contexts: {error}") from error
    finally:
        database.close()
    for file_id, context_id, numbits in rows:
        context = contexts.get(context_id) or ""
        if context.endswith("|run"):
            found[test_of(context)].update((file_id, line) for line in numbits_lines(numbits))
    return {name: frozenset(lines) for name, lines in found.items()}


def junit_cases(report: Path) -> tuple[dict[str, float], set[str], set[str]]:
    """Each test's seconds (setup, call and teardown), the tests that started a process (the
    spawn guard's `spawns` property) and those whose every case was skipped, from a JUnit report
    of the xunit1 family, which names each case's file."""
    import xml.etree.ElementTree as ElementTree
    seconds: dict[str, float] = defaultdict(float)
    spawning: set[str] = set()
    ran: set[str] = set()
    try:
        cases = ElementTree.parse(report).getroot().iter("testcase")
    except ElementTree.ParseError as error:
        raise ValueError(f"{report} is no JUnit report: {error}") from error
    for case in cases:
        path = (case.get("file") or "").replace("\\", "/")
        module = path[:-3].replace("/", ".")
        owner = (case.get("classname") or "").removeprefix(module).strip(".")
        name = test_of("::".join(part for part in (path, owner.replace(".", "::"),
                                                       case.get("name") or "") if part))
        seconds[name] += float(case.get("time") or 0)
        properties = {item.get("name"): item.get("value") or "" for item in case.iter("property")}
        if properties.get("spawns", "0").split(":", 1)[0] not in ("", "0"):
            spawning.add(name)
        if case.find("skipped") is None:
            ran.add(name)
    return dict(seconds), spawning, set(seconds) - ran


def coverage_files(data: Path) -> dict[int, str]:
    """Coverage's file ids by the path each names, relative where it is under the data file's
    checkout; none where the data file has no such table."""
    import sqlite3
    database = sqlite3.connect(f"file:{data}?mode=ro", uri=True)
    try:
        rows = database.execute("select id, path from file").fetchall()
    except sqlite3.Error:
        return {}
    finally:
        database.close()
    root = data.resolve().parents[len(COVERAGE_DIR.parts)]
    found = {}
    for file_id, path in rows:
        try:
            found[file_id] = Path(path).resolve().relative_to(root).as_posix()
        except ValueError:
            found[file_id] = Path(path).as_posix()
    return found


def measurement(folder: Path) -> Measurement | None:
    """The coverage run `overhaul.py coverage` kept in `folder`, or None where none is kept."""
    if not (folder / COVERAGE_DATA).is_file() or not (folder / JUNIT).is_file():
        return None
    seconds, spawning, skipped = junit_cases(folder / JUNIT)
    return Measurement(call_lines(folder / COVERAGE_DATA), seconds, spawning, skipped,
                       coverage_files(folder / COVERAGE_DATA))


def repeat_levels(root: Path, defaults: dict[str, str] = REPEAT_LEVELS) -> dict[str, str]:
    """Each class's level, `[overhaul]` of se.toml over `defaults` (REPEAT_LEVELS, CHECK_LEVELS),
    each checked."""
    settings = root / "se.toml"
    try:
        given = tomllib.loads(settings.read_text(encoding="utf-8")).get("overhaul", {}) \
            if settings.is_file() else {}
    except (UnicodeError, tomllib.TOMLDecodeError) as error:
        raise ValueError(f"cannot read {settings}: {error}") from error
    given = given if isinstance(given, dict) else {}
    levels = {}
    for key, default in defaults.items():
        value = given.get(key, default)
        if value not in LEVELS:
            raise ValueError(f"overhaul.{key} in {root / 'se.toml'} must be one of {', '.join(LEVELS)}; "
                             f"fix it or remove it for the built-in {default}")
        levels[key] = value
    return levels


def marked_distinct(tests: dict[str, str]) -> set[str]:
    """The test functions marked `@pytest.mark.distinct("<the answer it adds>")`, by node id; a
    mark that names no answer marks nothing."""
    marked = set()
    for path, source in tests.items():
        try:
            tree = ast.parse(source, filename=path)
        except SyntaxError:
            continue
        nodes = [(node.name, node) for node in tree.body if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef))]
        nodes += [(f"{owner.name}::{node.name}", node) for owner in tree.body if isinstance(owner, ast.ClassDef)
                  for node in owner.body if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef))]
        for name, node in nodes:
            for decorator in node.decorator_list:
                if (isinstance(decorator, ast.Call) and isinstance(decorator.func, ast.Attribute)
                        and decorator.func.attr == DISTINCT and len(decorator.args) == 1
                        and isinstance(decorator.args[0], ast.Constant)
                        and str(decorator.args[0].value).strip()):
                    marked.add(f"{path}::{name}")
    return marked


def repeats(measured: Measurement, distinct: set[str]) -> dict:
    """The tests that add no line of their own: `groups`, each of tests whose calls run exactly
    the same lines, the first kept and the others to prune; `subsets`, each test whose lines
    another single test also runs, with that test. Lines HARNESS of the tests run are left out,
    and so are tests that run none else, tests that started a process or were skipped, and tests
    marked DISTINCT.
    Each entry carries the seconds pruning it saves; both lists come slowest first."""
    harness = Counter(line for lines in measured.lines.values() for line in lines)
    shared = {line for line, count in harness.items() if count >= HARNESS * len(measured.lines)}
    own = {name: lines - shared for name, lines in measured.lines.items()
           if not {name} & (measured.spawning | measured.skipped | distinct) and lines - shared}
    seconds = measured.seconds

    def took(names) -> float:
        return round(sum(seconds.get(name, 0.0) for name in names), 3)

    alike: dict[frozenset, list[str]] = defaultdict(list)
    for name in sorted(own):
        alike[own[name]].append(name)
    groups = [{"keep": names[0], "prune": names[1:], "seconds": took(names[1:])}
              for names in alike.values() if len(names) > 1]
    holders: dict[tuple, list[str]] = defaultdict(list)
    for name, lines in own.items():
        for line in lines:
            holders[line].append(name)
    subsets = []
    for name in sorted(own):
        rarest = min(own[name], key=lambda line: len(holders[line]))
        wider = sorted(other for other in holders[rarest] if own[name] < own[other])
        if wider:
            subsets.append({"test": name, "within": wider[0], "seconds": took([name])})
    return {"groups": sorted(groups, key=lambda group: (-group["seconds"], group["keep"])),
            "subsets": sorted(subsets, key=lambda item: (-item["seconds"], item["test"]))}


def subset_files(subsets: list[dict]) -> list[dict]:
    """The strict-subset tests by file, the slowest file first: where pruning starts."""
    files: dict[str, list[dict]] = defaultdict(list)
    for item in subsets:
        files[item["test"].split("::", 1)[0]].append(item)
    rows = [{"file": path, "tests": len(items), "seconds": round(sum(item["seconds"] for item in items), 3)}
            for path, items in files.items()]
    return sorted(rows, key=lambda row: (-row["seconds"], row["file"]))


def repeat_counts(found: dict) -> dict[str, int]:
    """How many tests each class of the rule holds: those to prune from the groups, the subsets."""
    return {"repeated_tests": sum(len(group["prune"]) for group in found["groups"]),
            "subset_tests": len(found["subsets"])}


# The files over the bound, the doors, the spawn marks and the slowest files


def script_jobs(path: str, tree: ast.Module, components: dict[str, list[str]]) -> list[dict]:
    """A script's top-level lines per job: per component where its commands attach as more than
    one, else per command, each the lines of the functions and classes only that job's handlers
    reach; then those more than one job reaches (`shared`) and those none reaches (`no command`)."""
    every, _ = definitions(path, tree)
    tops = [definition for definition in every if definition.kind != "method"]
    roots = scrutiny.command_roots(tree)
    jobs = (components if len(components) > 1
            else {command: [command] for commands in components.values() for command in commands})
    if not jobs:
        jobs = {command: [command] for command in roots}
    owners: dict[int, set[str]] = defaultdict(set)
    for job, commands in jobs.items():
        for reached in reached_from(every, set().union(*(roots.get(command, set()) for command in commands))):
            owners[reached].add(job)
    lines: Counter = Counter()
    for definition in tops:
        held = owners.get(id(definition), set())
        key = next(iter(held)) if len(held) == 1 else "shared" if held else "no command"
        lines[key] += definition.node.end_lineno - definition.node.lineno + 1
    rows = [{"job": job, "commands": len(jobs[job]), "lines": lines[job]} for job in jobs]
    rows += [{"job": key, "commands": 0, "lines": lines[key]} for key in ("shared", "no command") if lines[key]]
    return rows


def file_jobs(checkout: Checkout, trees: dict[str, ast.Module]) -> list[dict]:
    """Every file over hygiene.py's LONG_LINES, the longest first, with its line count, the reason
    se.toml `[long_files]` states, its commands by component and its lines per job: a script's by
    what its commands reach, a Markdown file's by section."""
    long_reason = sibling("hygiene").long_reason
    rows = []
    for path, text in checkout.long.items():
        components = checkout.components.get(path, {})
        if path in trees:
            jobs = script_jobs(path, trees[path], components)
        elif path.endswith(".md"):
            jobs = scrutiny.markdown_jobs(text, TOP)
        else:
            jobs = []
        rows.append({"at": path, "lines": len(text.splitlines()), "reason": long_reason(path, checkout.reasons),
                     "components": components, "jobs": jobs})
    return sorted(rows, key=lambda row: (-row["lines"], row["at"]))


def find(checkout: Checkout) -> Facts:
    trees = {}
    for path, source in checkout.scripts.items():
        try:
            trees[path] = ast.parse(source, filename=path)
        except SyntaxError:
            trees[path] = ast.Module(body=[], type_ignores=[])
    measured = [(f"{path}:{node.lineno}", name, node) for path, tree in trees.items()
                for name, node in functions(path, tree)]
    longest = sorted(measured, key=lambda item: (-(item[2].end_lineno - item[2].lineno + 1), item[0]))
    widest = sorted(measured, key=lambda item: (-parameters(item[2]), item[0]))
    files = sorted(checkout.scripts.items(), key=lambda item: (-len(item[1].splitlines()), item[0]))
    untouched = sorted((path for path in checkout.tracked if path in checkout.changed),
                       key=lambda path: (checkout.changed[path], path))
    return Facts(
        unreached=unreached(trees, checkout.tests, checkout.authored, checkout.templates),
        duplicates=(blocks := duplicate_blocks(checkout.scripts)),
        helpers=helpers(blocks),
        near=near_duplicates(checkout.scripts, trees),
        sizes=sizes(checkout.scripts, checkout.tests),
        long_functions=[{"at": at, "what": name, "lines": node.end_lineno - node.lineno + 1}
                        for at, name, node in longest[:TOP]],
        long_files=[{"at": path, "lines": len(source.splitlines())} for path, source in files[:TOP]],
        long_parameters=[{"at": at, "what": name, "parameters": parameters(node)}
                         for at, name, node in widest[:TOP]],
        untouched=[{"at": path, "last": time.strftime("%Y-%m-%d", time.gmtime(checkout.changed[path]))}
                   for path in untouched[:TOP]],
        unnamed=unnamed_commands(checkout.scripts, trees, checkout.authored),
        slow=slow_facts(checkout),
        repeats=(None if checkout.coverage is None else
                 {**repeats(checkout.coverage, marked_distinct(checkout.tests)), "levels": checkout.levels}),
        long_file_jobs=file_jobs(checkout, trees),
        doors=checkout.doors,
        spawn_marks=scrutiny.spawn_marks(checkout.tests),
        broad_lines=(None if checkout.coverage is None else
                     scrutiny.broad_lines(checkout.coverage.lines, checkout.coverage.files, TOP)),
    )


# The report


def code_findings(checkout: Checkout) -> dict[str, list[str]]:
    """What `check` refuses, by class (CHECK_LEVELS): each duplicate block, and each definition
    nothing reaches, not even a test."""
    trees = {path: ast.parse(source, filename=path) for path, source in checkout.scripts.items()}
    return {
        "duplicate_blocks": [f"{block['lines']} lines: {block['a']} and {block['b']}"
                             for block in duplicate_blocks(checkout.scripts)],
        "dead_code": [f"{item['at']} {item['what']}" for item in
                      unreached(trees, checkout.tests, checkout.authored, checkout.templates)
                      if not item["tests"]],
    }


def code_check(root: Path) -> tuple[list[str], list[str]]:
    """The code check of `root` (`check`): the lines to print and those that refuse, each class
    with findings at level `error` refusing, at `warn` printed while its cases are fixed."""
    levels = repeat_levels(root, CHECK_LEVELS)
    lines, refused = [], []
    for key, found in code_findings(read(root, history=False)).items():
        if not found:
            continue
        said = [f"{levels[key]}: {key}: {len(found)} found; {CHECK_REMEDIES[key]}",
                *(f"  {item}" for item in found)]
        lines += said
        if levels[key] == "error":
            refused += said
    return lines, refused


def question_fields() -> list[tuple[str, str]]:
    """The overhaul's own questions as SE's checkout holds them: each field with its heading."""
    return [(item.name, item.heading) for item in sibling("templates").own(scrutiny.QUESTIONS_TEMPLATE).fields]


def render(facts: Facts, questions: list[tuple[str, str]] | None = None) -> str:
    out = ["# Overhaul facts", ""]

    def section(title: str, rows: list[str], empty: str = "none") -> None:
        out.extend([f"## {title}", ""])
        out.extend(f"- {row}" for row in rows) if rows else out.append(empty)
        out.append("")

    section("Reached by nothing but tests",
            [f"{item['at']} {item['what']}{' (tests only)' if item['tests'] else ' (not even tests)'}"
             for item in facts.unreached])
    section(f"Duplicate blocks ({WINDOW} lines or more)",
            [f"{block['lines']} lines: {block['a']} and {block['b']}" for block in facts.duplicates])
    section("Helpers to make, one per group of duplicate blocks",
            [f"one helper for {', '.join(group)}" for group in facts.helpers])
    section(f"Near-duplicate functions ({NEAR_ALIKE}% alike or more)",
            [f"{pair['alike']}%: {pair['a']} and {pair['b']}" for pair in facts.near])
    total, tested = sum(row["lines"] for row in facts.sizes), sum(row["test_lines"] for row in facts.sizes)
    section(f"Lines of code and of tests ({total} and {tested})",
            [f"{row['script']}: {row['lines']} code, {row['test_lines']} tests" for row in facts.sizes])
    section("Longest functions", [f"{item['at']} {item['what']}: {item['lines']} lines"
                                  for item in facts.long_functions])
    section("Longest files", [f"{item['at']}: {item['lines']} lines" for item in facts.long_files])
    section("Longest parameter lists", [f"{item['at']} {item['what']}: {item['parameters']} parameters"
                                        for item in facts.long_parameters])
    section("Untouched longest", [f"{item['at']}: {item['last']}" for item in facts.untouched])
    section("Commands no authored text names", facts.unnamed)
    section("Slow: recorded overruns and the slowest test files", facts.slow)
    out.extend(repeat_sections(facts.repeats))
    out.extend(scrutiny.sections(
        facts.long_file_jobs, facts.doors, facts.spawn_marks, facts.broad_lines,
        sibling("hygiene").LONG_LINES, NOT_MEASURED))
    if questions:
        section("The questions and the facts behind them",
                [f"{heading} {scrutiny.facts_behind(name)}" for name, heading in questions])
    return "\n".join(out).rstrip() + "\n"


def repeat_sections(found: dict | None) -> list[str]:
    """The sections of the tests that repeat another's lines, or how to measure them."""
    if found is None:
        return ["## Tests that repeat another's lines", "", NOT_MEASURED, ""]
    counts = repeat_counts(found)
    out = [f"## Tests that run the same lines as another ({counts['repeated_tests']} in {len(found['groups'])} groups, "
           f"{sum(group['seconds'] for group in found['groups']):.1f} s; "
           f"repeated_tests: {found['levels']['repeated_tests']})", ""]
    out += [f"- {group['seconds']:.2f} s: keep {group['keep']}, prune {', '.join(group['prune'])}"
            for group in found["groups"]] or ["none"]
    out += ["", f"## Tests whose lines another test runs ({counts['subset_tests']}, "
                f"{sum(item['seconds'] for item in found['subsets']):.1f} s; "
                f"subset_tests: {found['levels']['subset_tests']})", ""]
    out += [f"- {row['file']}: {row['tests']} tests, {row['seconds']:.2f} s"
            for row in subset_files(found["subsets"])] or ["none"]
    return out + [""]


# The overhaul issue: new, read, file


sibling = se_script.loader(__file__)


SE_ROOT = Path(__file__).resolve().parents[1]
TEMPLATE = SE_ROOT / ".github" / "ISSUE_TEMPLATE" / "overhaul.md"
BOOK = Path("src") / "skills" / "work-model" / "references" / "rules.md"
OVERHAUL_TITLE = "overhaul-"
# An overhaul's name is `overhaul-<yyyymmdd>` (work model, Issues); one filed before the name rule
# is `docs/overhaul-<yyyymmdd>`, and both count.
OVERHAUL_NAME = sibling("issue_kinds").OVERHAUL.title
OVERHAUL_LABEL = sibling("issue_kinds").OVERHAUL.labels[0]
BLOCK_MARKER = "<!-- se:overhaul-yaml -->"
REPORT_MARKER = "<!-- se:overhaul-report -->"
# The overhaul's document template, and its fields the draft asks the judge to answer: the
# standing questions, which the retro and every field report ask too, and the overhaul's own.
TEMPLATE_NAME = "overhaul"
# The adapter template the judged block is checked through (templates/overhaul-judgment.md),
# whose checker is judgment_problems.
JUDGMENT_TEMPLATE = "overhaul-judgment"
QUESTION_FIELDS = ("questions", "overhaul_questions")
JUDGE_BEGIN, JUDGE_END = "<!-- se:overhaul-judge -->", "<!-- se:overhaul-judge:end -->"
BLOCK_VERSION = 1
# A work issue names each overhaul finding it takes as `overhaul #<n> finding <k>`, the message
# retro.py's FINDING_TEMPLATE the report writes; finding one stays a search in free text.
FINDING_REFERENCE = re.compile(r"\boverhaul #(\d+) finding (\d+)\b", re.IGNORECASE)
# What checks a rule, read from its live implementations.
CHECKED_BY = ("test", "check", "judgment")
TESTED = re.compile(r"\btests/|\btest_\w+|\bthe suite\b", re.IGNORECASE)
SCRIPT_LINK = re.compile(r"\]\([^)]*scripts/[^)]*\)")
JUDGMENT = ("verdicts", "looked_at", "findings", "went_well")
VERDICT_FIELDS = ("rule", "strays", "how")
STRAYS = ("none", "slightly", "far")
# The parts of se the judge looks at besides the rules, each answered ("nothing to change" is an
# answer): the outside world, the consistency of the whole, the rule book itself, the retros'
# effect, speed, what to mechanize and what to remove.
LOOKED_AT = ("outside", "consistency", "rules", "retro", "speed", "mechanize", "removal")
FINDING_FIELDS = ("title", "body", "rule", "place", "controversial", "why", "sources", "others")
# A finding's `rule` for a rule the book lacks: a rule change.
NEW_RULE = "new"
WORK, DECISION = "work", "decision"
RULE_CHANGE = "it changes a rule"


def template_body(template: Path = TEMPLATE) -> tuple[str, str]:
    """An issue template's title pattern and body without the front matter: the overhaul's, or
    `template`."""
    text = sibling("work_tickets").read_file(template, "the issue template")
    match = re.match(r"---\n(.*?)\n---\n", text, re.DOTALL)
    if match is None:
        raise ValueError(f"{template} has no front matter")
    title = re.search(r'^title:\s*"?([^"\n]+)"?\s*$', match[1], re.MULTILINE)
    return (title[1] if title else f"{OVERHAUL_TITLE}<yyyymmdd>"), text[match.end():]


def file_run(root: Path, repo: str | None, template: Path, label: str, scope: str = "") -> str:
    """File a run (an overhaul, a retro) from its issue template through `work_tickets.py file`'s
    filing path, once, labelled `label` and not ready, as its own agent runs it, not a worker
    (docs/fleet.md "Retro due"); its title the template's with today's date (and `scope`). The filing
    check does not hold it back: it is what that check files first. Returns file's line."""
    work_tickets = sibling("work_tickets")
    pattern, body = template_body(template)
    title = pattern.replace("<yyyymmdd>", work_tickets.today_stamp()).replace("<scope>", scope)
    with work_tickets.tempfile.TemporaryDirectory() as directory:
        file = Path(directory) / "run.md"
        file.write_text(body, encoding="utf-8", newline="\n")
        return work_tickets.file_work_issue(root, title, file, [], repo, (label,), gate=False,
                                            ready=False)


def file_new(root: Path, repo: str | None) -> str:
    """File the overhaul issue (file_run)."""
    return file_run(root, repo, TEMPLATE, OVERHAUL_LABEL)


def run_new(args: argparse.Namespace) -> int:
    print(file_new(sibling("work_tickets").worktree_root(args.worktree), args.repo))
    return 0


def checked_by(rule) -> list[str]:
    """What checks `rule`, from its live implementations, each naming one kind or more: a test
    (it names the tests or the suite), judgment ("by judgment"), a check (it links a script, or
    names neither of the others)."""
    rule_book = sibling("rule_book")
    found = set()
    for item in rule.implementations:
        if rule_book.FROZEN.match(item):
            continue
        kinds = {kind for kind, pattern in (("test", TESTED), ("judgment", rule_book.JUDGMENT))
                 if pattern.search(item)}
        found |= kinds | ({"check"} if not kinds or SCRIPT_LINK.search(item) else set())
    return [kind for kind in CHECKED_BY if kind in found]


def book_rules(root: Path) -> list:
    """The live rules of the checkout's rule book, else se's."""
    rule_book = sibling("rule_book")
    path = root / BOOK if (root / BOOK).is_file() else rule_book.BOOK
    rules, _, _ = rule_book.parse(sibling("work_tickets").read_file(path, "the rule book"))
    return [rule for rule in rules if rule.retired is None]


def checked(door, number: int, command: str) -> None:
    """Refuse, before `command` writes anything, where overhaul issue `number` read through `door` is
    another kind of issue (issue_kinds.check); an answer the door does not hold yet is checked on the
    run that holds it."""
    issue = door.issue(number) if number else {}
    if issue:
        kinds = sibling("issue_kinds")
        kinds.check(issue, kinds.OVERHAUL, command, sibling("work_tickets").QueueError)


def is_overhaul(issue) -> bool:
    return OVERHAUL_NAME.fullmatch(issue.title.strip()) is not None


def countdown_on(root: Path) -> bool:
    """Whether the overhaul countdown is on: `[overhaul] due_after` or `days` above 0 (both
    built in on, retro.py SETTINGS). Only then does an overhaul fall due, and the retro and the
    overhaul list an earlier finding an open issue still takes as too early to score."""
    found = sibling("retro").settings(root, "overhaul")
    return bool(found["due_after"] or found["days"])


def overhaul_countdown(closed: list, opened: list, settings: dict[str, int], now: datetime):
    """The overhaul countdown, a pure function of the runs it is given (retro.py Issues): the
    retros closed since the newest overhaul started (its creation: the counters reset when it
    starts), else in the whole history; a retro closed as a duplicate or as not planned does not
    count. Due at `due_after` retros, or `days` days after that start with a retro closed.
    components/retro-due counts the same."""
    retro = sibling("retro")
    runs = [issue for issue in [*closed, *opened] if is_overhaul(issue)
            and retro.counted_run(issue) and retro.run_start(issue)]
    newest = max(runs, key=retro.run_start, default=None)
    since = retro.run_start(newest) if newest else None
    moments = [retro.when(issue.closed_at) for issue in closed
               if retro.is_retro(issue) and retro.when(issue.closed_at)
               and (since is None or retro.when(issue.closed_at) > since)
               and retro.counted_run(issue)]
    start = since or min(moments, default=None)
    elapsed = (now - start).days if start else 0
    reason = retro.due_reason("overhaul", len(moments), "retros closed", settings["due_after"],
                              settings["days"], elapsed)
    return retro.Countdown("overhaul", newest.created_at or newest.closed_at if newest else None,
                           newest.number if newest else None, 0, 0, len(moments),
                           settings["due_after"], settings["days"], elapsed, bool(reason), reason,
                           sorted(issue.number for issue in opened if is_overhaul(issue)))


def door_for(retro, work_tickets, args: argparse.Namespace, root: Path):
    """The read door: the answer files where given, else gh, else the plan's placeholders."""
    tracker = work_tickets.resolve_repo(root, args.repo)
    return retro.read_door(root, args.answers, tracker, tracker)


def last_block(texts: list[str], marker: str, reader) -> dict | None:
    """The last block under `marker` among `texts`, read by `reader`."""
    blocks = [reader(text) for text in texts if marker in text]
    return blocks[-1] if blocks else None


def retro_row(issue, block: dict | None, too_early: bool = False) -> dict:
    """One retro of the window as the block of the retro doc its report links names it; with
    `too_early` (the countdown on), the previous findings it found too early to score are counted
    apart from those it scored."""
    if block is None:
        return {"retro": issue.number, "closed_at": issue.closed_at, "block": False}
    findings = [item for item in block.get("findings") or [] if isinstance(item, dict)]
    earlier = [item for item in ((block.get("previous") or {}).get("findings") or [])
               if isinstance(item, dict)]
    scored = [item for item in earlier
              if not too_early or item.get("state") != sibling("retro").TOO_EARLY]
    return {
        "retro": issue.number, "closed_at": issue.closed_at, "block": True,
        "sizes": block.get("sizes") or {},
        "broken": [str(check.get("name")) for check in block.get("rule_checks") or []
                   if isinstance(check, dict) and not check.get("kept", True)],
        "findings": {WORK: sum(item.get("kind") == WORK for item in findings),
                     DECISION: sum(item.get("kind") == DECISION for item in findings)},
        "classes": sorted({str(item.get("name")) for item in block.get("classes") or []
                           if isinstance(item, dict) and item.get("name")}),
        "previous": {"scored": len(scored),
                     "closed": sum(item.get("state") == "closed" for item in scored),
                     "recurred": sum(bool(item.get("recurred")) for item in scored),
                     **({"too_early": len(earlier) - len(scored)} if too_early else {})}}


def scored_findings(previous: dict | None, overhaul: int, closed: list, opened: list,
                    too_early: bool = False) -> list[dict]:
    """Each finding of the previous overhaul's block with the issues that name it
    (`overhaul #<overhaul> finding <k>`) and their state: closed where one closed as completed,
    open where one is still open, too early to score instead with `too_early` (the countdown on:
    it had no time to land, so it is no failure), else the reason they closed with, else none."""
    found: list[dict] = []
    for index, finding in enumerate((previous or {}).get("findings") or [], 1):
        if not isinstance(finding, dict):
            continue
        number = int(finding.get("finding") or index)

        def names(issue) -> bool:
            return any(int(match[1]) == overhaul and int(match[2]) == number
                       for match in FINDING_REFERENCE.finditer(issue.body))

        shut = [issue for issue in closed if names(issue)]
        still = [issue for issue in opened if names(issue)]
        reasons = [issue.state_reason or "completed" for issue in shut]
        waiting = sibling("retro").TOO_EARLY if too_early else "open"
        state = ("closed" if "completed" in reasons else waiting if still
                 else reasons[0] if reasons else "none")
        found.append({"finding": number, "title": str(finding.get("title") or ""),
                      "rule": str(finding.get("rule") or ""), "kind": finding.get("kind"),
                      "issues": sorted(issue.number for issue in shut + still), "state": state})
    return found


def fact_counts(facts: Facts) -> dict:
    """The facts' sizes, which the next overhaul compares."""
    return {"unreached": len(facts.unreached), "duplicates": len(facts.duplicates),
            "near": len(facts.near), "lines": sum(row["lines"] for row in facts.sizes),
            "test_lines": sum(row["test_lines"] for row in facts.sizes),
            "unnamed": len(facts.unnamed), "slow": len(facts.slow),
            **({} if facts.repeats is None else repeat_counts(facts.repeats))}


@dataclass
class Gathered:
    number: int
    since: str | None
    since_overhaul: int | None
    until: str
    rules: list[dict]
    retros: list[dict]
    previous: dict | None
    facts: Facts
    too_early: bool = False  # the countdown is on: earlier findings can be too early to score

    def data(self) -> dict:
        return {"version": BLOCK_VERSION, "overhaul": self.number, "since": self.since,
                "since_overhaul": self.since_overhaul, "until": self.until,
                "rules": [{key: rule[key] for key in ("id", "name", "checked_by")}
                          for rule in self.rules],
                "retros": self.retros, "previous": self.previous,
                "facts": fact_counts(self.facts),
                "verdicts": [], "looked_at": {part: "" for part in LOOKED_AT},
                "findings": [], "went_well": []}


def last_overhaul(issues: list, number: int):
    """The last closed overhaul among `issues` other than `number`; None where none closed."""
    when = sibling("retro").when
    overhauls = [issue for issue in issues if is_overhaul(issue) and issue.number != number
                 and when(issue.closed_at)]
    return max(overhauls, key=lambda issue: when(issue.closed_at), default=None)


def gather(number: int, door, rules: list, facts: Facts, now: datetime,
           show, too_early: bool = False) -> Gathered | None:
    """Overhaul `number`'s draft data, read through `door`, each retro's block from the retro doc
    its report links, read with `show(sha, path)` (retro.posted_block), earlier findings too early
    to score set apart with `too_early` (the countdown on, `countdown_on`); None while the door is
    still missing answers (`door.missing`)."""
    retro = sibling("retro")
    if retro.windowed(door):
        # Server-side: the overhauls and retros by their labels, then only the closed issues
        # updated since the last overhaul closed, as retro.read_window reads a retro's window.
        def start(runs: list) -> str | None:
            last = last_overhaul(runs, number)
            return last.closed_at if last else None

        closed = retro.closed_since(door, (OVERHAUL_LABEL, retro.RETRO_LABEL), start)
        if closed is None:
            return None
    else:
        closed = [retro.issue_of(item) for item in door.closed_issues()]
    opened = [retro.issue_of(item) for item in door.open_issues()]
    if door.missing:
        return None
    for issue in closed:
        if (is_overhaul(issue) or retro.is_retro(issue)) and not issue.closed_at:
            read = retro.issue_of(door.issue(issue.number))
            issue.closed_at, issue.state_reason = read.closed_at, read.state_reason
            issue.body = issue.body or read.body
    if door.missing:
        return None
    last = last_overhaul(closed, number)
    since = retro.when(last.closed_at) if last else None
    window = sorted((issue for issue in closed if retro.is_retro(issue)
                     and retro.when(issue.closed_at)
                     and (since is None or retro.when(issue.closed_at) > since)),
                    key=lambda issue: retro.when(issue.closed_at))

    def texts(issue) -> list[str]:
        return [issue.body, *(str(item.get("body") or "") for item in door.comments(issue.number))]

    posted = {issue.number: texts(issue) for issue in window}
    previous_block = last_block(texts(last), BLOCK_MARKER, read_block) if last else None
    if door.missing:
        return None
    rows = [retro_row(issue, retro.posted_block(posted[issue.number], issue.number, show), too_early)
            for issue in window]
    previous = None
    if last is not None:
        previous = {"overhaul": last.number, "found": previous_block is not None,
                    "facts": (previous_block or {}).get("facts"),
                    "findings": scored_findings(previous_block, last.number, closed, opened,
                                                too_early)}
    return Gathered(
        number, last.closed_at if last else None, last.number if last else None,
        now.astimezone(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        [{"id": rule.id, "name": rule.name, "statement": " ".join(rule.statement),
          "checked_by": checked_by(rule),
          "implementations": [item for item in rule.implementations
                              if not sibling("rule_book").FROZEN.match(item)]}
         for rule in rules],
        rows, previous, facts, too_early)


def read_block(text: str) -> dict | None:
    """The data of the last block under BLOCK_MARKER in `text`; None where it has none."""
    return sibling("retro").read_block(text, BLOCK_MARKER)


def draft(found: Gathered) -> str:
    """The draft as the judge reads it, ending in the block `read_block` parses."""
    review = sibling("review")
    lines = [f"# Overhaul draft for #{found.number}", ""]
    if found.since:
        lines.append(f"Since overhaul #{found.since_overhaul} closed, {found.since}, up to "
                     f"{found.until}.")
    else:
        lines.append(f"The whole history up to {found.until}; no overhaul issue has closed.")
    kinds = Counter(kind for rule in found.rules for kind in rule["checked_by"])
    lines += ["", f"## The rule book ({len(found.rules)} rules)", "",
              "What checks each rule, from its live implementations: "
              + ", ".join(f"{kinds[kind]} by a {kind}" if kind != "judgment"
                          else f"{kinds[kind]} by judgment" for kind in CHECKED_BY) + "."]
    for rule in found.rules:
        checks = ", ".join(rule["checked_by"]) or "nothing"
        lines += ["", f"- **{rule['id']} {rule['name']}** (checked by: {checks}): "
                      f"{rule['statement']}"]
        lines += [f"  - {item}" for item in rule["implementations"]]
    lines += ["", "## The retros since the last overhaul", ""]
    if found.retros:
        early = ", too early" if found.too_early else ""
        lines += ["| retro | closed | landed | escalated | broken checks | findings (work, "
                  f"decision) | previous findings closed, recurred{early} |",
                  "|---|---|---|---|---|---|---|"]
        for row in found.retros:
            if not row["block"]:
                lines.append(f"| #{row['retro']} | no report block found | | | | | |")
                continue
            sizes, previous = row["sizes"], row["previous"]
            lines.append(
                f"| #{row['retro']} | {sizes.get('closed', '')} | {sizes.get('landed', '')} | "
                f"{sizes.get('escalated', '')} | {', '.join(row['broken']) or 'none'} | "
                f"{row['findings'][WORK]}, {row['findings'][DECISION]} | "
                f"{previous['closed']} of {previous['scored']}, {previous['recurred']}"
                + (f", {previous['too_early']}" if found.too_early else "") + " |")
        named = Counter(name for row in found.retros if row["block"] for name in row["classes"])
        repeated = sorted(name for name, count in named.items() if count > 1)
        lines += ["", "Finding classes more than one retro named: "
                  + (", ".join(repeated) if repeated else "none") + "."]
    else:
        lines.append("None.")
    if found.previous:
        number = found.previous["overhaul"]
        lines += ["", f"## The findings of overhaul #{number}", ""]
        if not found.previous["found"]:
            lines.append(f"Overhaul #{number} carries no {BLOCK_MARKER} block.")
        elif found.previous["findings"]:
            lines += ["| finding | rule | kind | issues | state |", "|---|---|---|---|---|"]
            for item in found.previous["findings"]:
                issues = ", ".join(f"#{issue}" for issue in item["issues"]) or "none"
                lines.append(f"| {item['finding']}. {item['title']} | {item['rule']} | "
                             f"{item['kind'] or ''} | {issues} | {item['state']} |")
        else:
            lines.append("None.")
    facts = render(found.facts, question_fields()).split("\n", 1)[1]
    lines += ["", "## Pruning facts", ""]
    counted = (found.previous or {}).get("facts")
    if counted:
        now = fact_counts(found.facts)
        lines += [f"Against overhaul #{found.previous['overhaul']}: " + ", ".join(
            f"{name} {counted.get(name, '?')} then, {value} now" for name, value in now.items())
            + ".", ""]
    lines.append(review.demoted(facts, 1).strip())
    templates = sibling("templates")
    for name in QUESTION_FIELDS:
        item = overhaul_template().field(name)
        lines += ["", f"## {item.heading}", "", f"<!-- {item.name}: {item.says} -->", "",
                  templates.sections(item.nested, 3).rstrip("\n")]
    block = json.dumps(found.data(), indent=2, ensure_ascii=False)
    lines += ["", JUDGE_BEGIN, "## Judgment", "",
              "The judge reads se itself (the README, the agents and skills, the rule book, the "
              "scripts), answers every standing question and every question of the overhaul's own "
              "above, then fills the block below and runs "
              f"`overhaul.py file {found.number} --draft <this file>`: `verdicts`, one per rule "
              f"(`rule`, `strays`: {', '.join(STRAYS)}, `how`); `looked_at`, every part answered "
              f"({', '.join(LOOKED_AT)}; \"nothing to change\" is an answer); `findings`, each "
              f"with `title` (five words or more, the fix), `body`, `rule` (a rule's id, or "
              f"`{NEW_RULE}` for one the book lacks), `place` (the file it changes), "
              "`controversial` with its `why`, optionally `sources`, and for the deck `others` "
              "(how two or more outside tools or conventions solve the same problem, its decision "
              "note's What others do); `went_well`. A finding "
              "that changes a rule (its place is the rule book, or its rule is "
              f"`{NEW_RULE}`) is always a decision for the person. This part is not posted.",
              JUDGE_END, "", BLOCK_MARKER, review.fenced(block, "yaml")]
    return "\n".join(lines) + "\n"


def overhaul_template():
    """The overhaul's document template, TEMPLATE_NAME, as SE's checkout holds it."""
    return sibling("templates").own(TEMPLATE_NAME)


def question_sections(text: str) -> dict[str, str]:
    """The draft `text`'s sections of QUESTION_FIELDS, by field: each heading's text up to the
    next `## ` heading, comments kept for the check."""
    found = {}
    for name in QUESTION_FIELDS:
        heading = overhaul_template().field(name).heading
        match = re.search(rf"^## {re.escape(heading)}[ \t]*\n(.*?)(?=^## |^{re.escape(JUDGE_BEGIN)}|"
                          rf"^{re.escape(BLOCK_MARKER)}|\Z)", text, re.MULTILINE | re.DOTALL)
        found[name] = match[1].strip() if match else ""
    return found


def question_problems(text: str) -> list[str]:
    """What keeps the draft `text` from answering every standing question and every question of
    the overhaul's own, each block's own refusal; none where it does."""
    templates = sibling("templates")
    problems = []
    for name, section in question_sections(text).items():
        item = overhaul_template().field(name)
        if not section:
            problems.append(f"the draft has no section `## {item.heading}`")
            continue
        problems += [f"{item.heading}: {finding.fix.replace('`## ', '`### ')}"
                     for finding in templates.check(item.nested, templates.parse(item.nested, section))
                     if finding.severity == templates.REFUSE]
    return problems


def changes_rule(finding: dict) -> bool:
    place = str(finding.get("place") or "").strip().lstrip("./")
    return place == BOOK.as_posix() or str(finding.get("rule") or "").strip() == NEW_RULE


def judgment_problems(block: dict) -> list[str]:
    """What keeps the judgment in `block` from being complete; none where it is."""
    words = sibling("review").words
    problems: list[str] = []
    if not all(isinstance(block.get(name), list) for name in ("verdicts", "findings", "went_well")):
        return [f"`{name}` is not a list" for name in ("verdicts", "findings", "went_well")
                if not isinstance(block.get(name), list)]
    rules = [str(rule.get("id")) for rule in block.get("rules") or [] if isinstance(rule, dict)]
    judged: set[str] = set()
    for index, given in enumerate(block["verdicts"], 1):
        if not isinstance(given, dict):
            problems.append(f"verdict {index} is not an object with {', '.join(VERDICT_FIELDS)}")
            continue
        rule = words(given.get("rule"))
        name = f"the verdict on {rule}" if rule else f"verdict {index}"
        extra = sorted(set(given) - set(VERDICT_FIELDS))
        if extra:
            problems.append(f"{name} has the unknown field {extra[0]}")
        if rule not in rules:
            problems.append(f"{name} names no rule of the book" if rule else f"{name} has no rule")
        elif rule in judged:
            problems.append(f"{rule} has two verdicts")
        judged.add(rule)
        if given.get("strays") not in STRAYS:
            problems.append(f"{name}: strays is one of {', '.join(STRAYS)}")
        if not words(given.get("how")):
            problems.append(f"{name} has no how")
    problems += [f"{rule} has no verdict" for rule in rules if rule not in judged]
    looked = block.get("looked_at")
    if not isinstance(looked, dict):
        problems.append(f"`looked_at` is not an object with {', '.join(LOOKED_AT)}")
    else:
        problems += [f"`looked_at` has the unknown part {part}"
                     for part in sorted(set(looked) - set(LOOKED_AT))]
        problems += [f"`looked_at.{part}` is empty (\"nothing to change\" is an answer)"
                     for part in LOOKED_AT if not words(looked.get(part))]
    for index, given in enumerate(block["findings"], 1):
        if not isinstance(given, dict):
            problems.append(f"finding {index} is not an object with {', '.join(FINDING_FIELDS)}")
            continue
        name, found = sibling("retro").finding_basics(given, index, FINDING_FIELDS)
        problems += found
        rule = words(given.get("rule"))
        if not rule:
            problems.append(f"{name} has no rule: a rule's id, or {NEW_RULE}")
        elif rule != NEW_RULE and rule not in rules:
            problems.append(f'{name} names the rule "{rule}", which is not in the book')
        if not words(given.get("place")):
            problems.append(f"{name} has no place: the file it changes")
        controversial = given.get("controversial", False)
        if not isinstance(controversial, bool):
            problems.append(f"{name}: controversial is true or false")
        elif controversial and not words(given.get("why")):
            problems.append(f"{name} is controversial without a why")
        sources = given.get("sources", [])
        if not isinstance(sources, list) or not all(words(item) for item in sources):
            problems.append(f"{name}: sources is a list of the places cited")
    if not [entry for entry in block["went_well"] if words(entry)]:
        problems.append("`went_well` is empty: record what went well")
    return problems


def judged(text: str, number: int) -> dict:
    """The block of the draft `text`, its judgment checked and each finding given its kind; every
    refusal is raised before anything is written."""
    work_tickets = sibling("work_tickets")
    block = read_block(text)
    if block is None:
        raise work_tickets.QueueError(f"The draft has no {BLOCK_MARKER} block: write it with "
                                      f"overhaul.py read {number} --out FILE")
    if block.get("overhaul") != number:
        raise work_tickets.QueueError(f"The draft is overhaul #{block.get('overhaul')}'s, not "
                                      f"#{number}'s")
    problems = (sibling("retro").adapter_problems(JUDGMENT_TEMPLATE, text)
                + question_problems(text))
    if problems:
        raise work_tickets.QueueError(f"The judgment of overhaul #{number} is not complete, so "
                                      "nothing was written: " + "; ".join(problems))
    findings = []
    for index, given in enumerate(block["findings"], 1):
        rule_change = changes_rule(given)
        controversial = given.get("controversial") is True or rule_change
        why = sibling("review").words(given.get("why")) or RULE_CHANGE
        findings.append({"finding": index, **{key: given[key] for key in FINDING_FIELDS
                                              if key in given},
                         "controversial": controversial, "rule_change": rule_change,
                         **({"why": why} if controversial else {}),
                         "kind": DECISION if controversial else WORK})
    return {**block, "findings": findings}


def report(text: str, block: dict, number: int) -> str:
    """The overhaul's report, a comment on its issue, a document of the overhaul template: the
    verdicts, what was looked at, the draft's answers to the standing questions and to the
    overhaul's own, each finding with its kind and what follows, what went well, the facts, then
    the block the next overhaul reads."""
    review = sibling("review")
    templates = sibling("templates")
    one_line = sibling("retro").one_line
    verdicts = ["| rule | strays | how |", "|---|---|---|"]
    names = {rule["id"]: rule.get("name", "") for rule in block.get("rules") or []}
    order = {rule: index for index, rule in enumerate(names)}
    for verdict in sorted(block["verdicts"], key=lambda item: order.get(item["rule"].strip(), 0)):
        rule = verdict["rule"].strip()
        verdicts.append(f"| {rule} {names.get(rule, '')} | {verdict['strays']} | "
                        f"{one_line(verdict['how']).replace('|', '/')} |")
    findings = [] if block["findings"] else ["None."]  # then what follows
    for item in block["findings"]:
        kind = (f"{DECISION}, for the owner's decision list: {item['why'].strip()}"
                if item["kind"] == DECISION else f"{WORK}, for SE to file")
        change = "; a rule change" if item["rule_change"] else ""
        findings += [f"- **{item['finding']}. {item['title'].strip()}** ({kind}{change}; rule "
                     f"{item['rule'].strip()}; place `{item['place'].strip()}`)",
                     "  " + "\n  ".join(item["body"].strip().splitlines())]
        findings += [f"  - Source: {source.strip()}" for source in item.get("sources") or []]
    work = [item["finding"] for item in block["findings"] if item["kind"] == WORK]
    decisions = [item["finding"] for item in block["findings"] if item["kind"] == DECISION]
    answered = question_sections(text)
    headings = [overhaul_template().field(name).heading for name in QUESTION_FIELDS]
    facts_text = re.sub(
        r"^## (?:" + "|".join(map(re.escape, headings)) + r")[ \t]*\n.*?(?=^## |^"
        + re.escape(JUDGE_BEGIN) + "|^" + re.escape(BLOCK_MARKER) + r"|\Z)", "", text,
        flags=re.MULTILINE | re.DOTALL)
    reference = sibling("retro").finding_reference("overhaul", number)
    follows = (f"This overhaul filed no issue. SE files the {WORK} findings "
               f"({', '.join(map(str, work)) or 'none'}) with `work_tickets.py file --finding "
               f"{number}:<k>`, each work issue naming `{reference}`, so the next overhaul scores "
               f"it, and records a finding another one takes as merged into it; the {DECISION} "
               f"findings ({', '.join(map(str, decisions)) or 'none'}), every rule change among "
               "them, go on the owner's decision list, then are filed or declined the same way. "
               "This report blesses the overhaul, so it holds no filing; its last outcome closes it.")
    fields = {
        "verdicts": "\n".join(verdicts),
        "looked_at": "\n".join(f"- **{part}**: {one_line(block['looked_at'][part])}"
                               for part in LOOKED_AT),
        **{name: re.sub(r"<!--.*?-->\s*", "", answered[name], flags=re.DOTALL).strip()
           for name in QUESTION_FIELDS},
        "findings": "\n".join(findings) + "\n\n" + follows,
        "went_well": "\n".join(f"- {entry.strip()}" for entry in block["went_well"]
                               if review.words(entry)),
        "facts": sibling("retro").facts_of(facts_text, BLOCK_MARKER, (JUDGE_BEGIN, JUDGE_END))
                 + "\n\n" + BLOCK_MARKER + "\n"
                 + review.fenced(json.dumps(block, indent=2, ensure_ascii=False), "yaml"),
    }
    body = templates.render(overhaul_template(), fields)
    return f"{REPORT_MARKER}\n# Overhaul #{number}: the report\n\n{body.rstrip()}\n"


def finding_chapter(item: dict) -> tuple[str, str]:
    """A judged finding as its decision chapter of the deck, a note of the decision template that
    retro_deck.finding_note writes: the finding is its current situation, its rule, place and sources
    the problem, the judge's `others` what others do, and the change against keeping what we have the
    options; a decision's `why` (every rule change among them) is the change's cost."""
    change = " (a rule change)" if item["rule_change"] else ""
    sources = "; ".join(source.strip() for source in item.get("sources") or [])
    problem = (f"Rule: {item['rule'].strip()}{change}. Place: `{item['place'].strip()}`."
               + (f" Sources: {sources}." if sources else ""))
    what = ("It is the person's decision." if item["kind"] == DECISION
            else "Bless sends it to SE, which bundles it into a work issue.")
    losses = item["why"].strip() if item["kind"] == DECISION else "One work issue."
    return f"{item['finding']}. {item['title'].strip()}", sibling("retro_deck").finding_note(
        item, problem, what, losses)


def deck_parts(text: str, block: dict, number: int
               ) -> tuple[list[tuple[str, str]], list[tuple[str, str]]]:
    """The overhaul's deck from its judged draft `text` and its block: every step of its report as a
    chapter (the verdicts, what was looked at, both question blocks, the findings by name, what went
    well and the facts, without the block the next overhaul reads), then one decision chapter per
    finding, which holds it in full."""
    review, templates = sibling("review"), sibling("templates")
    fields = templates.parse(overhaul_template(), report(text, block, number)).fields
    fields["facts"] = str(fields["facts"]).split(BLOCK_MARKER)[0]
    # Each finding is a decision chapter at the end, so the findings step names them alone (SE#1826,
    # requirement 9: nothing twice).
    fields["findings"] = "\n".join(f"- {item['finding']}. {item['title'].strip()} ({item['kind']})"
                                   for item in block["findings"]) or "None."
    steps = [(item.heading, review.demoted(str(fields.get(item.name) or "None.").strip(), -1).strip())
             for item in overhaul_template().fields]
    return steps, [finding_chapter(item) for item in block["findings"]]


def run_deck(args: argparse.Namespace) -> int:
    work_tickets = sibling("work_tickets")
    text = work_tickets.read_file(args.draft, "the overhaul draft")
    block = judged(text, args.overhaul)
    deck = sibling("retro_deck")
    count = len(block["findings"])
    try:
        steps, decisions = deck_parts(text, block, args.overhaul)
        kind = sibling("issue_kinds").OVERHAUL
        written = deck.text(kind, f"Overhaul #{args.overhaul}",
                            f"{len(block['verdicts'])} rules judged: {count} finding{'' if count == 1 else 's'}",
                            steps, decisions)
    except deck.DeckError as error:
        raise work_tickets.QueueError(f"Overhaul #{args.overhaul}: {error}") from None
    code = deck.build(kind, written, args.destination, args.host, args.answers)
    if code == 0:
        print(f"Overhaul #{args.overhaul}: the report is the deck {args.destination}, its one file: a "
              f"title page, {len(steps)} steps and {len(decisions) + kind.anything_else} decision chapter(s)"
              + (", the person's answers recorded" if args.answers else ""))
    return code


def run_file(args: argparse.Namespace) -> int:
    work_tickets, retro = sibling("work_tickets"), sibling("retro")
    root = work_tickets.worktree_root(args.worktree)
    tracker = work_tickets.resolve_repo(root, args.repo)
    text = work_tickets.read_file(args.draft, "the overhaul draft")
    block = judged(text, args.overhaul)
    findings = block["findings"]
    steps = retro.file_steps(tracker, args.overhaul, [report(text, block, args.overhaul)],
                             findings=len(findings), what="overhaul")
    status = (" and closed it, as it has no finding" if not findings
              else f"; blessed, the filing gate open, it stays open until each of its "
                   f"{len(findings)} findings has an outcome")
    if work_tickets.hand_off():
        print("gh is not signed in, so the session runs these GitHub steps with its GitHub tools:")
        print(steps.text())
    else:
        door = work_tickets.filing_door(root, tracker)
        if door is not None:
            checked(door, args.overhaul, "overhaul.py file")
        work_tickets.run_plan(steps, work_tickets.tracker_actions(root, tracker))
        print(f"Posted the report of overhaul #{args.overhaul}{status}")
    kinds = [item["kind"] for item in findings]
    print(f"Overhaul #{args.overhaul}: {kinds.count(WORK)} {WORK} and {kinds.count(DECISION)} "
          f"{DECISION} finding(s), {sum(item['rule_change'] for item in findings)} of them rule "
          f"changes; no issue filed: SE files each with `work_tickets.py file --finding "
          f"{args.overhaul}:<k>` or records it declined or merged with `retro.py outcome`, and the "
          "last outcome closes the overhaul")
    return 0


def run_read(args: argparse.Namespace) -> int:
    work_tickets, retro = sibling("work_tickets"), sibling("retro")
    root = work_tickets.worktree_root(args.worktree)
    door = door_for(retro, work_tickets, args, root)
    checked(door, args.overhaul, "overhaul.py read")
    found = gather(args.overhaul, door, book_rules(root), find(read(root)),
                   datetime.now(timezone.utc), retro.git_show(root), countdown_on(root))
    if found is None:
        directory = args.answers or Path("<dir>")
        then = (f"overhaul.py read {args.overhaul} --answers {directory}"
                f"{f' --out {args.out}' if args.out else ''}{' --json' if args.json else ''}"
                f"{f' --repo {args.repo}' if args.repo else ''} --worktree {root}")
        print("gh is not signed in, so the session runs these GitHub steps with its GitHub tools "
              f"and saves their answers into {directory}:")
        print(work_tickets.Plan(f"the draft of overhaul #{args.overhaul}", tuple(door.missing),
                                then).text())
        return 0
    output = (json.dumps(found.data(), indent=2, ensure_ascii=False) + "\n" if args.json
              else draft(found))
    if args.out:
        args.out.write_text(output, encoding="utf-8", newline="\n")
        print(f"Wrote the overhaul draft of #{args.overhaul} to {args.out}: {len(found.rules)} "
              f"rules, {len(found.retros)} retro(s) since the last overhaul")
    else:
        sys.stdout.write(output)
    return 0


def run_facts(args: argparse.Namespace) -> int:
    try:
        facts = find(read(args.repo.resolve()))
        questions = question_fields()
    except (OSError, ValueError) as error:
        print(f"error: overhaul.py facts: {error}", file=sys.stderr)
        return 2
    if problems := scrutiny.question_fact_problems([name for name, _ in questions],
                                                    {item.name for item in dataclass_fields(Facts)}):
        for problem in problems:
            print(f"error: overhaul.py facts: {problem}", file=sys.stderr)
        return 2
    print(json.dumps(asdict(facts), indent=2) if args.json else render(facts, questions),
          end="" if not args.json else "\n")
    return 0


def run_check(args: argparse.Namespace) -> int:
    root = args.repo.resolve()
    try:
        lines, refused = code_check(root)
    except (OSError, ValueError, SyntaxError) as error:
        print(f"error: overhaul.py check: {error}", file=sys.stderr)
        return 2
    for line in lines:
        print(line, file=sys.stderr if refused else sys.stdout)
    if not lines:
        print(f"overhaul.py check: passed: no duplicate block and no dead code in {root / 'scripts'}")
    return 1 if refused else 0


def coverage_command(folder: Path, source: str) -> list[str]:
    """The suite under coverage with per-test contexts and a JUnit report that names each case's
    file and its whole time, both into `folder`; pytest-cov comes for this run only."""
    return ["uv", "run", "--with", "pytest-cov", "pytest", "-q", f"--cov={source}",
            "--cov-context=test", "--cov-report=", f"--junitxml={folder / JUNIT}",
            "-o", "junit_family=xunit1", "-o", "junit_duration_report=total"]


def run_coverage(args: argparse.Namespace) -> int:
    root = args.repo.resolve()
    folder = root / COVERAGE_DIR
    try:
        levels = repeat_levels(root)
        folder.mkdir(parents=True, exist_ok=True)
        for name in (COVERAGE_DATA, JUNIT):
            (folder / name).unlink(missing_ok=True)
        print(f"Measuring the suite's coverage per test into {folder} (the suite, under coverage)", flush=True)
        result = sibling("process_door").run(
            coverage_command(folder, args.source), cwd=root,
            env={**os.environ, "COVERAGE_FILE": str(folder / COVERAGE_DATA)})
        measured = measurement(folder)
        if result.returncode != 0 or measured is None:
            print(f"error: overhaul.py coverage: the suite under coverage exited {result.returncode}"
                  f"{'' if measured else ' and kept no measurement'}; make it pass, then measure again",
                  file=sys.stderr)
            return 2
        found = repeats(measured, marked_distinct(read(root).tests))
    except (OSError, ValueError) as error:
        print(f"error: overhaul.py coverage: {error}", file=sys.stderr)
        return 2
    print("\n".join(repeat_sections({**found, "levels": levels})).rstrip())
    failed = False
    for key, count in repeat_counts(found).items():
        if count:
            failed |= levels[key] == "error"
            print(f"{levels[key]}: {key}: {count} tests add no line of their own; prune each, or "
                  f"mark one that asserts another answer @pytest.mark.{DISTINCT}(\"<the answer>\")",
                  file=sys.stderr)
    return 1 if failed else 0


#: overhaul.py's commands as one kern component (docs/start.md "Commands as components"); each command's
#: usage and help come from make_parser.
COMPONENTS = (sibling("se_components").Group(
    "overhaul", "Overhaul",
    "An overhaul: new files its issue, read writes its draft, deck builds its one report, a deck, "
    "from the judged draft, file checks the judged draft and posts its report, which blesses the "
    "overhaul until its last finding outcome closes it, facts lists a checkout's pruning facts, "
    "check refuses copies and dead code, and coverage measures the suite per test.",
    ("new", "read", "deck", "file", "facts", "check", "coverage")),)
#: The commands that go through kern where it runs (se_components.routed): facts, which only reads
#: the checkout while a person waits; new, read and file write or read GitHub at length.
INTERACTIVE_COMMANDS = frozenset({"facts"})
#: The commands that change nothing, each with when an agent uses it: kern's MCP door offers them.
READ_ONLY_COMMANDS = {
    "facts": "Lists the pruning facts of a checkout, what an overhaul weighs. Use it when drafting "
             "or judging an overhaul.",
    "check": "Refuses a block written twice or a definition nothing reaches in a checkout's scripts. "
             "Use it before committing a change to scripts/, as the commit hook does.",
}


def make_parser() -> argparse.ArgumentParser:
    top = se_script.parser(prog="overhaul.py", description=__doc__.splitlines()[0])
    commands = top.add_subparsers(dest="command", required=True)

    def github(command: argparse.ArgumentParser) -> None:
        command.add_argument("--worktree", default=".",
                             help="the checkout of the repository (default: .)")
        command.add_argument("--repo", help="[HOST/]OWNER/REPO of the issues (default: the "
                                            "tracker or origin remote)")

    new_command = commands.add_parser(
        "new", help="file the overhaul issue through work_tickets.py file",
        description=f"File the overhaul issue, {OVERHAUL_TITLE}<yyyymmdd> labelled "
                    f"{OVERHAUL_LABEL}, with the body of .github/ISSUE_TEMPLATE/overhaul.md, "
                    "through work_tickets.py file: once, an open overhaul answering a second.")
    github(new_command)
    new_command.set_defaults(run=run_new)
    read_command = commands.add_parser(
        "read", help="write an overhaul's draft",
        description="Write the draft: every rule with what checks it, the retros since the last "
                    "overhaul, the previous overhaul's findings with their issues' state, and the "
                    f"pruning facts, ending in a {BLOCK_MARKER} block for the judgment.")
    read_command.add_argument("overhaul", type=int, help="the overhaul issue's number")
    read_command.add_argument("--out", type=Path, metavar="FILE",
                              help="write the draft to FILE (default: print it)")
    read_command.add_argument("--json", action="store_true",
                              help="the block's data as JSON instead of the draft")
    read_command.add_argument("--answers", type=Path, metavar="DIR",
                              help="without gh: the directory the session saves the plan's "
                                   "answers into")
    github(read_command)
    read_command.set_defaults(run=run_read)
    deck_command = commands.add_parser(
        "deck", help="build the overhaul's one report, a deck, from its judged draft",
        description="Check the judged draft as file does, then build the overhaul's one report: a "
                    "deck from the retro-deck template (templates/retro-deck.md) with a title page, "
                    "every step of its report as a chapter and one decision chapter per finding, "
                    "last, each asking the person for a bless. It writes the one HTML file "
                    "DESTINATION and nothing beside it, and never waits for the answers.")
    deck_command.add_argument("overhaul", type=int, help="the overhaul issue's number")
    deck_command.add_argument("--draft", type=Path, required=True, metavar="FILE",
                              help="the draft overhaul.py read wrote, its block judged")
    sibling("deck").report_arguments(deck_command)
    deck_command.set_defaults(run=run_deck)
    file_command = commands.add_parser(
        "file", help="check a judged overhaul draft and post its report on the overhaul issue",
        description="Check the judgment in the draft's block, refusing an incomplete one and "
                    "writing nothing; post the report (the verdicts, what was looked at, each "
                    f"finding with its kind, {WORK} or {DECISION}, a rule change always a "
                    f"{DECISION}, then the facts and the block) on the overhaul issue, then its "
                    "blessed state: the report is its blessing, the filing gate open. It files no "
                    "issue: SE files each finding with work_tickets.py file --finding "
                    "<overhaul>:<k> or records it with retro.py outcome; the last outcome closes "
                    "the overhaul, and a report with no finding closes it at once.")
    file_command.add_argument("overhaul", type=int, help="the overhaul issue's number")
    file_command.add_argument("--draft", type=Path, required=True, metavar="FILE",
                              help="the draft overhaul.py read wrote, its block judged")
    github(file_command)
    file_command.set_defaults(run=run_file)
    facts_command = commands.add_parser("facts", help="list the pruning facts of a checkout")
    facts_command.add_argument("--repo", type=Path, default=Path("."), help="the checkout (default: .)")
    facts_command.add_argument("--json", action="store_true", help="print the facts as JSON")
    facts_command.set_defaults(run=run_facts)
    check_command = commands.add_parser(
        "check", help="refuse a duplicate block or dead code in a checkout's scripts",
        description="Check the checkout's scripts/ as the commit hook and hygiene.py do: each block "
                    f"of {WINDOW} lines or more written twice (duplicate_blocks; imports and the "
                    "script entry aside) and each definition nothing reaches, not even a test "
                    "(dead_code), as facts lists them. Each class fails the check at its level "
                    "error, built in, and warns at warn ([overhaul] in se.toml); there is no "
                    "baseline. It reads the files, not git, so it runs on a commit check's copy "
                    "of the index.")
    check_command.add_argument("--repo", type=Path, default=Path("."), help="the checkout (default: .)")
    check_command.set_defaults(run=run_check)
    coverage_command_parser = commands.add_parser(
        "coverage", help="measure the suite's coverage per test for the facts",
        description=f"Run the suite once under coverage with per-test contexts and keep the run in "
                    f"{COVERAGE_DIR.as_posix()}, which facts and read then list: the tests that run "
                    "the same lines as another (repeated_tests) and those whose lines another "
                    "test runs (subset_tests). Each class fails the run at its level error, "
                    "warns at warn ([overhaul] in se.toml).")
    coverage_command_parser.add_argument("--repo", type=Path, default=Path("."),
                                         help="the checkout (default: .)")
    coverage_command_parser.add_argument("--source", default=SOURCE,
                                         help=f"the code coverage measures (default: {SOURCE})")
    coverage_command_parser.set_defaults(run=run_coverage)
    return top


def main(argv: list[str] | None = None) -> int:
    return se_script.dispatch(__file__, make_parser().parse_args(argv), argv, INTERACTIVE_COMMANDS,
                              refused=lambda: sibling("work_tickets").QueueError)


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
