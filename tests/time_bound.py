"""The time bound, a hang guard: a test that runs far longer than any real test fails, naming itself, its bound and the remedy.

Reader: whoever writes a slow test, measures the bound again, or changes the wiring in tests/conftest.py.

`mark` gives each collected test pytest-timeout's mark with BOUND seconds, which pytest-timeout
counts over setup, call and teardown, so a hanging fixture is caught too. A test whose fixtures
include `obs` (the tests of tests/test_deck.py count through `decks`) gets the obs fixture's wait for
its lock and build on top, but only in a run that has to build obs (tests/conftest.py `obs_ready`):
on a fresh checkout its setup clones and builds obs over the network, which no measurement on one
host bounds. The se binary needs no wait: the controller builds it before any test is collected
(tests/conftest.py `place_tree_builds`). A test that carries its own `timeout` mark keeps it. A test in
`tests/beside_*.py` gets none: those files run under their own `se.toml` `[tests.beside.*]` limit,
or only where the owner adds them (docs/applications.md "Host validators").

`explain` adds one section to the report of a test pytest-timeout stopped: the test, its bound,
this file as where the bound is set and measured, and the remedy.
"""

from __future__ import annotations

import hashlib
from collections.abc import Iterable
from pathlib import Path

import pytest
from xdist.scheduler import LoadFileScheduling

OWNER = "tests/time_bound.py"

# BOUND is a hang guard, not a time budget (rule tst-003, docs/tests.md "Test budget"): no test's time
# refuses work, and the slowest tests are recorded for the overhaul instead. A hang fails in two
# minutes, not half an hour, with its stack: the bound is twice the slowest test measured in the
# complete battery (SLOWEST, setup and call, on a 28-CPU Windows 11 laptop under the full parallel
# load, 3 Dec 2026, where a test takes three to eight times its time alone: tests/test_guidance.py's
# 5.9 s took 48.8 s, tests/test_docs.py's build 28.8 s took 78.3 s) and stops only a test that waits
# for something that never comes. Measure again where a real test comes near it, and make that test
# faster before raising the bound; a test's own subprocess timeouts end a hung child sooner.
SLOWEST = 60.0
BOUND = 120


def beside(item: pytest.Item) -> bool:
    """Whether `item` is a test of a `tests/beside_*.py` file, which runs under its own limit."""
    path = Path(item.path)
    return path.parent.name == "tests" and path.name.startswith("beside_") and path.suffix == ".py"


def mark(items: Iterable[pytest.Item], obs_wait: float, bound: float = BOUND, cap: float | None = None) -> None:
    """Give each of `items` its timeout mark: `bound`, plus `obs_wait` for a test that takes `obs`
    (tests/conftest.py); none for a test that has its own or lives in a `tests/beside_*.py` file.
    `cap`, a `--timeout` on the command line, caps every bound, so a bounded sample stays bounded."""
    for item in items:
        if item.get_closest_marker("timeout") is not None or beside(item):
            continue
        names = getattr(item, "fixturenames", ())
        seconds = bound + (obs_wait if "obs" in names else 0)
        item.add_marker(pytest.mark.timeout(min(seconds, cap) if cap else seconds))


def timed_out(report: pytest.TestReport) -> bool:
    """Whether `report` is of a test phase pytest-timeout stopped."""
    text = str(report.longrepr) if report.failed else ""
    return "Timeout" in text and "pytest-timeout" in text


def explain(item: pytest.Item, report: pytest.TestReport) -> None:
    """Add the bound's section to the report of a test past its bound."""
    if not timed_out(report):
        return
    marker = item.get_closest_marker("timeout")
    if marker is None:  # a bound given on the command line (`--timeout`), not by `mark`
        seconds = item.config.getoption("timeout", None)
    else:
        seconds = marker.args[0] if marker.args else marker.kwargs.get("timeout")
    report.sections.append((OWNER, (
        f"{OWNER}: {item.nodeid} ran past its time bound of {seconds} s and failed; the bound is set "
        f"and measured in {OWNER}. Remedy: run the test alone to find what it waits for; where it "
        f"rightly takes longer, raise the guard as the comment beside BOUND in {OWNER} says.")))


def crashed(crashitem: str, report: pytest.TestReport, sched) -> None:
    """pytest-xdist's report of a test whose worker ended while it ran: names the test and the
    likely cause, and keeps the test from running again. pytest-timeout's thread method, the only
    one on Windows, ends the worker of a test past its bound; pytest-xdist would requeue the whole
    file with it, so the test ends worker after worker until the run stops at its maximum of
    crashed workers, the file's other tests never run and the summary names only crashes. Marking
    it done in the requeued file's work (`--dist loadfile`) runs the file's other tests on a new
    worker instead."""
    for unit in getattr(sched, "workqueue", {}).values():
        if crashitem in unit:
            unit[crashitem] = True
    report.longrepr = (
        f"{report.longrepr}\n{OWNER}: {crashitem} ended its worker and failed; it is not run again, "
        f"and its file's other tests go on. Where pytest-timeout stops a test past its time bound with "
        f"its thread method, the only one on Windows, it ends the worker; the bound is set and measured "
        f"in {OWNER}. Otherwise the test ended the process itself. Remedy: run the test alone.")


class FileScheduling(LoadFileScheduling):
    """pytest-xdist's `--dist loadfile` scheduling, safe while a crashed worker is replaced.

    pytest-xdist adds a replacement worker to the scheduler as soon as it starts, before its
    collection arrives; a crash of another worker in that time reschedules every worker, the
    replacement too, and its missing collection ends the whole run in an INTERNALERROR
    (`KeyError: <WorkerController gw15>`). A worker without its collection gets no work until it
    arrives, when pytest-xdist schedules again (`DSession.worker_collectionfinish`).

    A replacement collects in the order of the file seconds the controller hands it, which this
    run's times have moved (tests/conftest.py `FileSeconds`); pytest-xdist refuses a collection in
    another order, so the replacement never ran the crashed file's rest and the run waited forever.
    One that holds the same tests is taken: each worker names its tests by its own collection.
    A file whose first line is `# se:parallel-tests` opts its independent tests into eight groups."""

    def __init__(self, config, log=None) -> None:
        super().__init__(config, log)
        self._parallel_files: dict[str, bool] = {}

    def _parallel_file(self, name: str) -> bool:
        if name in self._parallel_files:
            return self._parallel_files[name]
        path = Path(getattr(self.config, "rootpath", None) or Path.cwd()) / name
        try:
            with path.open(encoding="utf-8") as source:
                marked = source.readline().strip() == "# se:parallel-tests"
        except FileNotFoundError:
            marked = False
        self._parallel_files[name] = marked
        return marked

    def _split_scope(self, nodeid: str) -> str:
        file = super()._split_scope(nodeid)
        if self._parallel_file(file):
            shard = hashlib.sha256(nodeid.encode()).digest()[0] % 8
            return f"{file}::shard-{shard}"
        return file

    def add_node_collection(self, node, collection) -> None:
        if self.collection_is_completed and self.collection and sorted(collection) == sorted(self.collection):
            self.registered_collections[node] = list(collection)
            return
        super().add_node_collection(node, collection)

    def _reschedule(self, node) -> None:
        if self.workqueue and not node.shutting_down and node not in self.registered_collections:
            return
        super()._reschedule(node)

    def _assign_work_unit(self, node) -> None:
        if node in self.registered_collections:
            super()._assign_work_unit(node)


def scheduler(config: pytest.Config, log):
    """The scheduler of a `--dist loadfile` run (FileScheduling), None for pytest-xdist's own."""
    return FileScheduling(config, log) if config.getvalue("dist") == "loadfile" else None
