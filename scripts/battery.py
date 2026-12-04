# se:template se/python-module 1.0.0
"""The battery's progress log, its resume keys and Go's test events (docs/tests.md "Progress log"
and "Resuming the battery").

**The log.** `work_tickets.py suite` opens `suite.log` in the battery's folder (`folder`: `.se/battery/`
where git ignores it, as in SE's checkout), names it in `SE_BATTERY_LOG` to pytest
(tests/battery_log.py writes each file's lines there) and to the suites beside, and writes its own
steps: each check, each suite beside and each Go package's start and end (`GoRun`), each line
appended at once, so the log reads while the battery runs.

**The keys.** A key is the SHA-256 of the paths and contents of the inputs a test reaches, as impact
selection (scripts/impact_selection.py) sees them: for a Python test file the files it and the harness
(every `conftest.py`) reach, the data files their strings name, its own folders' files, the paths
of se.toml `[tests.selection]` `fixtures` it takes and `map` entries that select it, and the paths
whose change selects everything; for a Go package its own files, its module's local dependencies'
files, its module's go.mod and go.sum and, where it reads SE's root (a `".."` string), every tracked
file outside its module. A file or package whose key is unchanged since it passed need not run
again (`verdicts.json` beside the log)."""

from __future__ import annotations

import hashlib
import json
import os
import re
from collections.abc import Callable, Iterable, Mapping
from pathlib import Path

import checkout_lock

#: Inputs of every test whatever it reaches: the settings, the lock of its Python dependencies and
#: se.lock, the commit each component such as kern is placed at.
COMMON = ("se.toml", "pyproject.toml", "uv.lock", "se.lock")
FOLDER = Path(".se") / "battery"
LOG, KEYS, VERDICTS = "suite.log", "keys.json", "verdicts.json"
LOG_VARIABLE = "SE_BATTERY_LOG"  # tests/battery_log.py reads both
KEYS_VARIABLE = "SE_BATTERY_KEYS"  # the verdicts lie beside the keys
GO_PREFIX = "go:"  # a Go package's entry in the verdicts, beside the test files'


class Log:
    """The suite's side of the progress log: each line appended and closed at once, stamped with
    the seconds since `started` on the caller's clock."""

    def __init__(self, path: Path, clock: Callable[[], float]) -> None:
        self.path, self.clock, self.started = path, clock, clock()

    def line(self, text: str) -> None:
        with open(self.path, "a", encoding="utf-8") as file:
            file.write(f"suite +{self.clock() - self.started:8.1f}s {text}\n")


#: A progress log line the caller sees: a piece that ended (a step, a check, a test file, a Go
#: package, a suite beside), or the run's start and end.
ENDED = re.compile(r"\b(?:END|SUITE START)\b")
#: An xdist worker's own setup step, which is no piece of the suite.
WORKER_STEP = re.compile(r"\bgw\d+ STEP\b")


class Follower:
    """The caller's view of the progress log while the suite runs: each line `ENDED` matches,
    passed to `emit` with the run's elapsed seconds and a running count of the pieces that ended.
    pytest and the suites beside write the log from their own processes, so `read` takes what was
    appended since its last call."""

    def __init__(self, path: Path, emit: Callable[[str], None], clock: Callable[[], float]) -> None:
        self.path, self.emit, self.clock, self.started = path, emit, clock, clock()
        self.offset, self.partial, self.ended = 0, b"", 0
        self.read_failed = False

    def read(self) -> None:
        try:
            with open(self.path, "rb") as file:
                file.seek(self.offset)
                data = file.read()
        except OSError as error:
            if not self.read_failed:
                self.emit(f"warning: cannot read suite progress log {self.path}: {error}")
                self.read_failed = True
            return
        self.read_failed = False
        self.offset += len(data)
        *lines, self.partial = (self.partial + data).split(b"\n")
        elapsed = None
        for raw in lines:
            line = raw.decode("utf-8", errors="replace").rstrip()
            if not ENDED.search(line) or WORKER_STEP.search(line):
                continue
            if " END" in line and "SUITE END" not in line:
                self.ended += 1
            if elapsed is None:
                elapsed = self.clock() - self.started
            self.emit(f"suite: {elapsed:.0f} s, {self.ended} done | {line}")


def folder(root: Path, ignored: bool) -> Path:
    """The battery's folder, made: `.se/battery/` where git ignores it (`ignored`), else beside the
    checkout's lock in its git directory (checkout_lock.lock_path), so its files are never a change
    of the checkout."""
    found = root / FOLDER if ignored else checkout_lock.lock_path(root).parent / "se-battery"
    found.mkdir(parents=True, exist_ok=True)
    return found


def read_json(path: Path) -> dict:
    try:
        return json.loads(path.read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return {}


def write_json(path: Path, data: dict) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    temporary = path.with_suffix(".tmp")
    temporary.write_text(json.dumps(data, indent=1, sort_keys=True), encoding="utf-8")
    os.replace(temporary, path)


def passed_before(keys: Mapping[str, str], verdicts: Mapping) -> set[str]:
    """The entries whose recorded verdict passed on the key they have now."""
    return {name for name, key in keys.items()
            if verdicts.get(name, {}).get("key") == key and verdicts[name].get("verdict") == "passed"}


class GoRun:
    """`go test -json`'s events, line by line: each package's start and end in the log, its
    verdict, and the text plain `go test` prints (a passing package's `ok` line, a failing one's
    whole output, a line that is no event as it is)."""

    def __init__(self, log: Log | None) -> None:
        self.log, self.verdicts, self.seconds = log, {}, {}
        self.output: dict[str, list[str]] = {}
        self.text: list[str] = []

    def feed(self, line: str) -> None:
        try:
            event = json.loads(line)
        except ValueError:
            event = None
        if not isinstance(event, dict) or "Action" not in event:
            self.text.append(line.rstrip("\n"))
            return
        package, action = event.get("Package", ""), event["Action"]
        if event.get("Test"):
            if action == "output":
                self.output.setdefault(package, []).append(event.get("Output", ""))
            return
        if action == "start" and self.log:
            self.log.line(f"GO START {package}")
        elif action == "output":
            self.output.setdefault(package, []).append(event.get("Output", ""))
        elif action in ("pass", "fail", "skip"):
            self.verdicts[package] = action
            self.seconds[package] = float(event.get("Elapsed") or 0.0)
            lines = self.output.pop(package, [])
            if action == "pass":
                lines = [text for text in lines if text.startswith("ok")]
            self.text.extend(text.rstrip("\n") for text in lines)
            if self.log:
                self.log.line(f"GO END   {package} {self.seconds[package]:.1f}s {action}")

    def durations(self) -> list[str]:
        return [f"  {seconds:8.1f} {package}" for package, seconds in
                sorted(self.seconds.items(), key=lambda item: -item[1])]


class Contents:
    """Each file's digest, read once."""

    def __init__(self, root: Path) -> None:
        self.root, self.memo = root, {}

    def digest(self, path: str) -> str:
        if path not in self.memo:
            try:
                self.memo[path] = hashlib.sha256((self.root / path).read_bytes()).hexdigest()
            except OSError:
                self.memo[path] = "missing"
        return self.memo[path]

    def key(self, paths: Iterable[str]) -> str:
        lines = "\n".join(f"{path}\0{self.digest(path)}" for path in sorted(set(paths)))
        return hashlib.sha256(lines.encode("utf-8")).hexdigest()


def tails(parts: list[str]) -> Iterable[str]:
    return ("/".join(parts[index:]) for index in range(len(parts)))


def runs(parts: list[str]) -> Iterable[str]:
    return ("/".join(parts[start:end]) for start in range(len(parts))
            for end in range(start + 1, len(parts) + 1))


class DataIndex:
    """The tracked data files (not Python) by each tail of their path and each run of their
    folders, so a string's lookup costs one probe (impact_selection.names_path)."""

    def __init__(self, data: Iterable[str]) -> None:
        self.by_tail: dict[str, set[str]] = {}
        self.by_folder: dict[str, set[str]] = {}
        for path in data:
            parts = path.split("/")
            for tail in tails(parts):
                self.by_tail.setdefault(tail, set()).add(path)
            for run in runs(parts[:-1]):
                self.by_folder.setdefault(run, set()).add(path)

    def named(self, literal: str, folders: bool) -> set[str]:
        if not literal or len(literal) > 200 or any(c.isspace() for c in literal):
            return set()
        literal = literal.strip("/")
        if literal in ("", ".", ".."):
            return set()
        found = set(self.by_tail.get(literal, ()))
        return found | self.by_folder.get(literal, set()) if folders else found


def under(path: str, entry: str) -> bool:
    return path == entry or (entry.endswith("/") and path.startswith(entry))


def python_keys(root: Path, tracked: Iterable[str], sources: Mapping, rules, selector) -> dict[str, str]:
    """Each tracked test file's key; `sources` and `rules` as impact selection reads them, and
    `selector` the impact_selection module."""
    tracked = sorted(tracked)
    contents = Contents(root)
    by_name: dict[str, set[str]] = {}
    for path in sources:
        by_name.setdefault(path.rsplit("/", 1)[-1].removesuffix(".py"), set()).add(path)
    reach = selector.Reach(sources, by_name)
    index = DataIndex(path for path in tracked if not path.endswith(".py"))
    named_by: dict[str, set[str]] = {}

    def named(path: str) -> set[str]:
        if path not in named_by:
            source = sources.get(path)
            named_by[path] = set().union(*(index.named(literal, False) for literal in source.literals)) \
                if source else set()
        return named_by[path]

    harness = reach.closure([path for path in sources if path.endswith("conftest.py")])
    common = {*COMMON, *(path for path in tracked for entry in rules.everything if under(path, entry))}
    common |= harness | set().union(*(named(path) for path in harness))
    keys = {}
    for test in (path for path in sources if selector.TEST_FILE.match(path)):
        source = sources[test] or selector.EMPTY
        files = reach.closure([test])
        inputs = common | files | set().union(*(named(path) for path in files))
        inputs |= set().union(*(index.named(literal, True) for literal in source.literals))
        for name, entries in (rules.fixtures or {}).items():
            if name in source.arguments:
                inputs |= {path for path in tracked for entry in entries if under(path, entry)}
        for entry, selected in (rules.map or {}).items():
            if test in selected:
                inputs |= {path for path in tracked if under(path, entry)}
        keys[test] = contents.key(inputs)
    return keys


def go_keys(root: Path, tracked: Iterable[str], rows: Iterable[tuple[str, str, str]],
            literals: Mapping[str, frozenset[str]], selector) -> dict[str, str]:
    """Each Go package folder's key; `rows` are `go list -test -deps`'s (folder, import path,
    dependencies separated by spaces) and `literals` each package folder's strings."""
    tracked, rows = sorted(tracked), list(rows)
    contents = Contents(root)
    folders = [folder for folder, _path, _deps in rows]
    own: dict[str, list[str]] = {}
    for path in tracked:
        if owner := selector.go_owner(path, folders):
            own.setdefault(owner, []).append(path)
    folder_of = {import_path: folder for folder, import_path, _deps in rows}
    keys = {}
    for folder, _import_path, deps in rows:
        module = folder.split("/", 1)[0]
        inputs = set(own.get(folder, ())) | set(COMMON)
        for dep in deps.split():
            inputs.update(own.get(folder_of.get(dep, ""), ()))
        inputs.update(path for path in (f"{module}/go.mod", f"{module}/go.sum") if path in tracked)
        if ".." in literals.get(folder, frozenset()):
            inputs.update(path for path in tracked if not path.startswith(module + "/"))
        keys[folder] = contents.key(inputs)
    return keys
