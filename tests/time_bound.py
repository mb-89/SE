"""The time bound, a hang guard: a test that runs far longer than any real test fails, naming itself, its bound and the remedy.

Reader: whoever writes a slow test, measures the bound again, or changes the wiring in tests/conftest.py.

`mark` gives each collected test pytest-timeout's mark with BOUND seconds, which pytest-timeout
counts over setup, call and teardown, so a hanging fixture is caught too. A test whose fixtures
include `obs` (the tests of tests/test_deck.py count through `decks`) gets the obs fixture's wait for
its lock on top: on a fresh checkout its setup clones and builds obs over the network, which no
measurement on one host bounds. One that takes `se_binary` gets the wait of its build the same way:
a cold Go cache builds the se binary, toolchain and modules fetched, past any measured bound. A test that carries its own `timeout` mark keeps it. A test in
`tests/beside_*.py` gets none: those files run under their own `se.toml` `[tests.beside.*]` limit,
or only where the owner adds them (docs/applications.md "Host validators").

`explain` adds one section to the report of a test pytest-timeout stopped: the test, its bound,
this file as where the bound is set and measured, and the remedy.
"""

from __future__ import annotations

from collections.abc import Iterable
from pathlib import Path

import pytest

OWNER = "tests/time_bound.py"

# BOUND is a hang guard, not a time budget (rule tst-003, docs/tests.md "Test budget"): no test's time
# refuses work, and the slowest tests are recorded for the overhaul instead. It is set far above any
# real test on every platform: the slowest test measured on 23 Nov 2026 took 7.88 s on a 4-CPU Linux
# container and 45.36 s on a 28-CPU Windows 11 laptop (setup and call), so 600 s stops only a test
# that waits for something that never comes.
BOUND = 600


def beside(item: pytest.Item) -> bool:
    """Whether `item` is a test of a `tests/beside_*.py` file, which runs under its own limit."""
    path = Path(item.path)
    return path.parent.name == "tests" and path.name.startswith("beside_") and path.suffix == ".py"


def mark(items: Iterable[pytest.Item], obs_wait: float, bound: float = BOUND, build_wait: float = 0,
         cap: float | None = None) -> None:
    """Give each of `items` its timeout mark: `bound`, plus `obs_wait` for a test that takes `obs`
    and `build_wait` for one that takes `se_binary`, the se binary built once per tree
    (tests/conftest.py); none for a test that has its own or lives in a `tests/beside_*.py` file.
    `cap`, a `--timeout` on the command line, caps every bound, so a bounded sample stays bounded."""
    for item in items:
        if item.get_closest_marker("timeout") is not None or beside(item):
            continue
        names = getattr(item, "fixturenames", ())
        seconds = bound + (obs_wait if "obs" in names else 0) + (build_wait if "se_binary" in names else 0)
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
