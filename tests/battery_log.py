# se:template se/python-module 1.0.0
"""The battery's live progress log and its verdict per test file (docs/tests.md "Progress log").

On pytest's controller, always on: each line is flushed as it is written, so the log reads while
the run goes on. It names each test file's start and end with its elapsed seconds, its outcome and
a running count, the setup steps (`step`; a worker appends its own, tagged with its id), and at the
end a durations table, slowest first. `work_tickets.py suite` names the log in `SE_BATTERY_LOG` and
the suites beside append to it; a plain `pytest` writes `.se/battery/pytest.log`.

Resuming (docs/tests.md "Resuming the battery"): where `SE_BATTERY_KEYS` names a JSON file of
`{"keys": {test file: key of its inputs}, "resume": bool}`, a file whose last verdict in
`verdicts.json` beside that file passed on the same key is deselected (with `resume`), and every file
that runs to its end records its verdict there at once, so an aborted run keeps what passed."""

from __future__ import annotations

import os
import time
from contextlib import contextmanager
from pathlib import Path

import pytest

import battery

SKIP_INPUT = "se_battery_skip"
LOG_INPUT = "se_battery_log"  # the log a worker appends to
NO_TESTS_COLLECTED = 5


class Log:
    """One append-only log, a line flushed at once, each stamped with the wall clock and the
    seconds since the log opened."""

    def __init__(self, path: Path, fresh: bool, tag: str = "") -> None:
        self.path, self.started, self.tag = path, time.monotonic(), f"{tag} " if tag else ""
        self.file = open(path, "w" if fresh else "a", encoding="utf-8", buffering=1)

    def line(self, text: str) -> None:
        elapsed = time.monotonic() - self.started
        self.file.write(f"{time.strftime('%H:%M:%S')} +{elapsed:8.1f}s {self.tag}{text}\n")
        self.file.flush()


log: Log | None = None


@contextmanager
def step(name: str):
    """A controller setup step's start and end in the log; nothing where no log is open."""
    if log is None:
        yield
        return
    started = time.monotonic()
    log.line(f"STEP START {name}")
    try:
        yield
    finally:
        log.line(f"STEP END   {name} {time.monotonic() - started:.1f}s")


def file_of(nodeid: str) -> str:
    return nodeid.split("::", 1)[0]


class FileRun:
    def __init__(self, started: float, worker: str) -> None:
        self.started, self.workers = started, {worker} if worker else set()
        self.ended: float | None = None
        self.done = 0
        self.failed = False
        self.test_seconds = 0.0
        self.slowest = ("", 0.0)


class Progress:
    """The controller's plugin: the per-file lines, the verdicts and the closing table."""

    def __init__(self, root: Path, opened: Log) -> None:
        self.root, self.log = root, opened
        variable = os.environ.get(battery.KEYS_VARIABLE)
        settings = battery.read_json(Path(variable)) if variable else {}
        self.keys: dict[str, str] = settings.get("keys", {})
        self.verdicts_path = Path(variable).parent / battery.VERDICTS if variable else None
        self.verdicts = battery.read_json(self.verdicts_path) if self.keys else {}
        self.skip = battery.passed_before(self.keys, self.verdicts) if settings.get("resume") else set()
        self.counts: dict[str, int] | None = None
        self.files: dict[str, FileRun] = {}
        self.ended = 0
        if self.skip:
            self.log.line(f"RESUME skips {len(self.skip)} test files that passed on unchanged "
                          f"inputs ({self.verdicts_path})")

    def count(self, nodeids) -> None:
        if self.counts is not None:
            return
        self.counts = {}
        for nodeid in nodeids:
            self.counts[file_of(nodeid)] = self.counts.get(file_of(nodeid), 0) + 1
        self.log.line(f"COLLECTED {sum(self.counts.values())} tests in {len(self.counts)} files")

    @pytest.hookimpl(optionalhook=True)
    def pytest_configure_node(self, node) -> None:
        node.workerinput[SKIP_INPUT] = sorted(self.skip)
        node.workerinput[LOG_INPUT] = str(self.log.path)

    @pytest.hookimpl(optionalhook=True)
    def pytest_xdist_node_collection_finished(self, node, ids) -> None:
        self.count(ids)

    def pytest_collection_finish(self, session: pytest.Session) -> None:
        if not hasattr(session.config, "workerinput") and not session.config.pluginmanager.has_plugin("dsession"):
            self.count(item.nodeid for item in session.items)

    def pytest_runtest_logstart(self, nodeid: str, location) -> None:
        file = file_of(nodeid)
        if file not in self.files:
            self.files[file] = FileRun(time.monotonic(), "")
            self.log.line(f"START {file} ({(self.counts or {}).get(file, '?')} tests)")

    def pytest_runtest_logreport(self, report: pytest.TestReport) -> None:
        file = file_of(report.nodeid)
        run = self.files.setdefault(file, FileRun(time.monotonic(), ""))
        node = getattr(report, "node", None)
        run.workers.add(node.gateway.id if node is not None else "main")
        run.test_seconds += report.duration
        run.failed = run.failed or report.failed
        if report.duration > run.slowest[1]:
            run.slowest = (report.nodeid.split("::", 1)[-1], report.duration)
        if report.when == "teardown":
            run.done += 1
            if run.done == (self.counts or {}).get(file):
                self.end(file, run)

    def end(self, file: str, run: FileRun) -> None:
        run.ended = time.monotonic()
        self.ended += 1
        verdict = "failed" if run.failed else "passed"
        self.log.line(
            f"END   {file} {run.ended - run.started:.1f}s {verdict} on {','.join(sorted(run.workers))}; slowest "
            f"{run.slowest[0]} {run.slowest[1]:.1f}s | {self.ended}/{len(self.counts or {})} files")
        if file in self.keys and self.verdicts_path:
            self.verdicts[file] = {"key": self.keys[file], "verdict": verdict,
                                   "seconds": round(run.ended - run.started, 1)}
            battery.write_json(self.verdicts_path, self.verdicts)

    @pytest.hookimpl(trylast=True)
    def pytest_sessionfinish(self, session: pytest.Session, exitstatus) -> None:
        now = time.monotonic()
        for file, run in self.files.items():
            if run.ended is None:
                self.log.line(f"UNFINISHED {file} after {now - run.started:.1f}s, "
                              f"{run.done}/{(self.counts or {}).get(file, '?')} tests")
        rows = sorted(((run.ended or now) - run.started, file, run) for file, run in self.files.items())
        self.log.line(f"DURATIONS pytest, {len(rows)} files, slowest first (wall s, test s, worker):")
        for seconds, file, run in reversed(rows):
            workers = ",".join(sorted(run.workers))
            self.log.file.write(f"  {seconds:8.1f} {run.test_seconds:8.1f} {workers:>5} {file}\n")
        self.log.line(f"PYTEST END exit {int(exitstatus)}")
        if self.skip and exitstatus == NO_TESTS_COLLECTED:
            session.exitstatus = 0  # every selected file passed before on unchanged inputs


def open_log(config: pytest.Config, root: Path) -> None:
    """Open the controller's log and register the plugin; a worker appends its steps to it, named in
    its input. The controller takes the battery's variables out of its environment once read, so no
    pytest a test starts writes into this run's log or records its own tests' verdicts."""
    global log
    if hasattr(config, "workerinput"):
        named = config.workerinput.get(LOG_INPUT) or os.environ.get(battery.LOG_VARIABLE)
        path = Path(named) if named else root / battery.FOLDER / "pytest.log"
        log = Log(path, fresh=False, tag=config.workerinput.get("workerid", "worker"))
        return
    named = os.environ.get(battery.LOG_VARIABLE)
    path = Path(named) if named else root / battery.FOLDER / "pytest.log"  # SE's checkout ignores .se/
    path.parent.mkdir(parents=True, exist_ok=True)
    log = Log(path, fresh=not named)
    log.line(f"PYTEST START pid {os.getpid()} in {root}")
    config.pluginmanager.register(Progress(root, log), "se-battery-log")
    for variable in (battery.LOG_VARIABLE, battery.KEYS_VARIABLE):
        os.environ.pop(variable, None)


def deselect(config: pytest.Config, items: list[pytest.Item]) -> None:
    """Drop the items of the files that passed before on unchanged inputs: the controller's set,
    handed to each worker, so every worker collects the same."""
    if hasattr(config, "workerinput"):
        skip = set(config.workerinput.get(SKIP_INPUT, ()))
    else:
        plugin = config.pluginmanager.get_plugin("se-battery-log")
        skip = plugin.skip if plugin else set()
    if not skip:
        return
    dropped = [item for item in items if file_of(item.nodeid) in skip]
    if dropped:
        items[:] = [item for item in items if file_of(item.nodeid) not in skip]
        config.hook.pytest_deselected(items=dropped)
