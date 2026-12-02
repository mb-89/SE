# se:template se/python-module 1.0.0
"""Impact-based test selection: the tests a change can affect (docs/tests.md "Selected runs").

`work_tickets.py suite` reads what the checkout changed since the integration branch
(`changed_since_integration_branch`) and the tracked sources, and asks `select` which tests to run:

- **Python**, by its graph: a test file is selected where it, or a module it reaches through
  `import`, a sibling's name (`sibling("verdicts")`) or a file name (`"verdicts.py"`), is a
  changed file, or where one of them names a changed file in a string: its path, its file name or
  a folder that holds it (`ROOT / "templates"`).
- **Go**, by package: the package that holds a changed file, a package that reads SE's root
  (`".."`) and names a changed file as above, and, at the Go suite's run, every package
  that depends on one (`go_dependents`, over `go list -deps`).
- **se.toml `[tests.selection]`**: `everything` names the paths whose change selects everything,
  `map` what a changed path selects that no graph sees.

Where the selection cannot decide it selects everything (`Selection.everything` says why): the
change cannot be read, a `conftest.py` or a module it reaches changed, an `everything` path, the
`[tests]` settings or this selector changed, or a Python file does not parse. Pure: its callers
read the inputs."""

from __future__ import annotations

import ast
import re
from collections.abc import Iterable, Mapping
from dataclasses import dataclass

SELF = "scripts/impact_selection.py"
#: The Python test files pytest collects (pyproject.toml testpaths) and the suites beside it.
TEST_FILE = re.compile(r"^tests/(?:.*/)?(test_|beside_)[^/]*\.py$")
GO_STRING = re.compile(r'"((?:[^"\\\n]|\\.)*)"')


@dataclass(frozen=True)
class Source:
    """One Python file: the module names it reaches and the strings it holds."""

    path: str
    names: frozenset[str]  # imported when the file loads
    literals: frozenset[str]
    loads: frozenset[str] = frozenset()  # loaded when a function runs: sibling(), a "x.py" path
    arguments: frozenset[str] = frozenset()  # its functions' parameters: the fixtures a test uses


EMPTY = Source("", frozenset(), frozenset())


@dataclass(frozen=True)
class Rules:
    """se.toml `[tests.selection]`."""

    everything: tuple[str, ...] = ()
    map: Mapping[str, tuple[str, ...]] | None = None
    # a conftest fixture's name and the paths it reads: a test that uses it depends on them
    fixtures: Mapping[str, tuple[str, ...]] | None = None


@dataclass(frozen=True)
class Selection:
    """What a run selects: everything (and why), or the Python test files and Go packages."""

    base: str
    changed: tuple[str, ...]
    everything: str = ""  # why everything runs; "" for a selected run
    tests: tuple[str, ...] = ()  # tests/test_*.py and tests/beside_*.py files
    go: tuple[str, ...] = ()  # Go package folders, before their dependents are added

    def selects(self, test: str) -> bool:
        return bool(self.everything) or test in self.tests

    def record(self) -> dict:
        """The selection as the suite's verdict records it."""
        if self.everything:
            return {"base": self.base, "everything": self.everything}
        return {"base": self.base, "changed": list(self.changed), "tests": list(self.tests),
                "go": list(self.go)}

    def line(self, total: int) -> str:
        if self.everything:
            return f"Selection: everything ({self.everything})"
        return (f"Selection: {len([t for t in self.tests if '/test_' in t])} of {total} test files"
                f" and {len(self.go)} changed or named Go packages, with their dependents, for "
                f"{len(self.changed)} changed files since {self.base} (docs/tests.md \"Selected runs\")")


def python_source(path: str, text: str) -> Source | None:
    """`path`'s imported names and strings; None where it does not parse."""
    try:
        tree = ast.parse(text, filename=path)
    except (SyntaxError, ValueError):
        return None
    names, loads, literals, arguments = set(), set(), set(), set()
    for node in ast.walk(tree):
        if isinstance(node, ast.arg):
            arguments.add(node.arg)
        elif isinstance(node, ast.Import):
            names.update(alias.name.split(".")[0] for alias in node.names)
        elif isinstance(node, ast.ImportFrom) and node.module and not node.level:
            names.add(node.module.split(".")[0])
            names.update(alias.name for alias in node.names)
        elif isinstance(node, ast.Call) and call_name(node.func) in LOADERS and node.args:
            if isinstance(node.args[0], ast.Constant) and isinstance(node.args[0].value, str):
                loads.add(node.args[0].value.split(".")[0])
        elif isinstance(node, ast.Constant) and isinstance(node.value, str):
            literals.add(clean(node.value))
    loads.update(literal.rsplit("/", 1)[-1].removesuffix(".py") for literal in literals
                 if literal.endswith(".py"))
    return Source(path, frozenset(names), frozenset(literals), frozenset(loads),
                  frozenset(arguments) | frozenset(literals))


#: The calls that load a module by its name: SE's `sibling("verdicts")` and importlib's.
LOADERS = frozenset({"sibling", "import_module", "load_script", "script_module"})


def call_name(func: ast.expr) -> str:
    return func.attr if isinstance(func, ast.Attribute) else getattr(func, "id", "")


def go_literals(texts: Iterable[str]) -> frozenset[str]:
    """The double-quoted strings of a Go package's files."""
    return frozenset(clean(match) for text in texts for match in GO_STRING.findall(text))


def clean(literal: str) -> str:
    return literal.strip().replace("\\\\", "/").replace("\\", "/")


def names_path(literal: str, path: str, folders: bool = False) -> bool:
    """Whether a string names `path`: the path, its file name or a tail of it; with `folders`
    also a folder above it (`ROOT / "guidance"`, as a test's `rglob` reads it)."""
    if not literal or len(literal) > 200 or any(c.isspace() for c in literal):
        return False
    literal = literal.strip("/")
    if literal in ("", ".", ".."):
        return False
    if path == literal or path.rsplit("/", 1)[-1] == literal or path.endswith("/" + literal):
        return True
    folder = path.rsplit("/", 1)[0] if "/" in path else ""
    return folders and bool(folder) and f"/{literal}/" in f"/{folder}/"


def under(path: str, entry: str) -> bool:
    """Whether `path` is `entry` or lies in it, where `entry` is a folder ending with "/"."""
    return path == entry or (entry.endswith("/") and path.startswith(entry))


def select(base: str, changed: set[str] | None, sources: Mapping[str, Source | None],
           go_packages: Mapping[str, frozenset[str]], rules: Rules, settings_changed: bool = False,
           full: str = "") -> Selection:
    """The tests `changed` can affect. `sources` are the tracked Python files (None where one does
    not parse), `go_packages` each Go package folder's strings; `settings_changed` that se.toml's
    `[tests]` table differs from the base's; `full` why everything runs regardless."""
    if changed is None:
        return Selection(base, (), f"the change cannot be read: {base}")
    paths = tuple(sorted(changed))
    if full:
        return Selection(base, paths, full)
    if why := cannot_decide(paths, sources, rules, settings_changed):
        return Selection(base, paths, why)
    by_name: dict[str, set[str]] = {}
    for path in sources:
        stem = path.rsplit("/", 1)[-1].removesuffix(".py")
        by_name.setdefault(stem, set()).add(path)
    reach = Reach(sources, by_name)
    harness = {path for path in reach.closure(
        [path for path in sources if path.endswith("conftest.py")], lazy=False)
        if path.startswith("tests/")}
    if touched := sorted(set(paths) & harness):
        return Selection(base, paths, f"{touched[0]} changed, the harness every test loads "
                                      "through conftest.py")
    fixtures = {name for name, entries in (rules.fixtures or {}).items()
                if any(under(path, entry) for path in paths for entry in entries)}
    tests = {test for test in sources if TEST_FILE.match(test) and (
        reach.affected(test, paths) or fixtures & (sources[test] or EMPTY).arguments)}
    go = go_reached(go_packages, sources, by_name, paths)
    go.update(owner for path in paths if (owner := go_owner(path, go_packages)))
    for entry, selected in (rules.map or {}).items():
        if any(under(path, entry) for path in paths):
            tests.update(t for t in selected if t in sources)
            go.update(t for t in selected if t in go_packages)
    return Selection(base, paths, "", tuple(sorted(tests)), tuple(sorted(go)))


def cannot_decide(paths: tuple[str, ...], sources: Mapping[str, Source | None], rules: Rules,
                  settings_changed: bool) -> str:
    """Why the selection cannot decide, or ""."""
    if settings_changed:
        return "se.toml [tests] changed"
    for path in paths:
        if path == SELF:
            return f"{SELF}, the selector, changed"
        if path.rsplit("/", 1)[-1] == "conftest.py":
            return f"{path} changed, what every test reads"
        if any(under(path, entry) for entry in rules.everything):
            return f"{path} changed ([tests.selection] everything in se.toml)"
        if path in sources and sources[path] is None:
            return f"{path} does not parse"
    return ""


class Reach:
    """The Python files a file reaches, each closure computed once."""

    def __init__(self, sources: Mapping[str, Source | None], by_name: Mapping[str, set[str]]):
        self.sources, self.by_name, self.memo = sources, by_name, {}

    def edges(self, path: str, lazy: bool = True) -> set[str]:
        source = self.sources.get(path)
        if source is None:
            return set()
        named = source.names | source.loads if lazy else source.names
        return {target for name in named for target in self.by_name.get(name, ())} - {path}

    def closure(self, starts: Iterable[str], lazy: bool = True) -> set[str]:
        """The files `starts` reach; without `lazy`, through what they import as they load."""
        seen, todo = set(), list(starts)
        while todo:
            path = todo.pop()
            if path not in seen:
                seen.add(path)
                todo.extend(self.edges(path, lazy) - seen)
        return seen

    def affected(self, test: str, paths: tuple[str, ...], own: bool = True) -> bool:
        """Whether `test` reaches a changed file or names a changed data file: by its path or
        file name anywhere it reaches; by a folder above it (`own`) in the test file itself, as
        its `rglob` reads it (a script names most folders; se.toml [tests.selection] map covers
        what it reads by folder)."""
        if test not in self.memo:
            self.memo[test] = self.closure([test])
        files = self.memo[test]
        if files.intersection(paths):
            return True
        data = [path for path in paths if not path.endswith(".py")]
        return any(names_path(literal, path, own and file == test)
                   for file in files if (source := self.sources.get(file))
                   for literal in source.literals for path in data)


def go_owner(path: str, packages: Iterable[str]) -> str | None:
    """The Go package whose folder holds `path` most closely: its own files and its testdata."""
    holding = [package for package in packages if path.startswith(package + "/")]
    return max(holding, key=len) if holding else None


def go_reached(go_packages: Mapping[str, frozenset[str]], sources: Mapping[str, Source | None],
               by_name: Mapping[str, set[str]], paths: tuple[str, ...]) -> set[str]:
    """The Go packages that read SE's root (a `".."` string) and reach a changed file outside
    their module's top folder as a test does: a script they name (`"scripts/retro.py"`) and
    what it reaches, or a data file they or those scripts name by path or file name."""
    reached = set()
    for package, literals in go_packages.items():
        if ".." not in literals:
            continue
        module = package.split("/", 1)[0] + "/"
        outside = tuple(path for path in paths if not path.startswith(module))
        named = frozenset(literal.rsplit("/", 1)[-1].removesuffix(".py") for literal in literals
                          if literal.endswith(".py"))
        pseudo = {**sources, package: Source(package, frozenset(), literals, named)}
        if outside and Reach(pseudo, by_name).affected(package, outside, own=False):
            reached.add(package)
    return reached


def go_dependents(seeds: Iterable[str], rows: Iterable[tuple[str, str, str]]) -> list[str]:
    """The package folders of `go list -test -deps`'s rows (folder, import path, deps separated
    by spaces) that are a seed or depend on one."""
    seeds, rows = set(seeds), list(rows)
    folder_of = {import_path: folder for folder, import_path, _deps in rows}
    return sorted({folder for folder, _import_path, deps in rows
                   if folder in seeds or seeds & {folder_of.get(dep) for dep in deps.split()}})
