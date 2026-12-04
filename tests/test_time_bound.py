"""The time bound (tests/time_bound.py): which tests get it, and what a test past it reports."""

from __future__ import annotations

import sys
import types
from pathlib import Path

import pytest

import se_modules
import time_bound

TESTS = Path(__file__).resolve().parent


class Item:
    """The parts of a collected test `time_bound.mark` reads and writes."""

    def __init__(self, path: Path, fixturenames=(), own: float | None = None) -> None:
        self.path = path
        self.fixturenames = list(fixturenames)
        self.markers = [pytest.mark.timeout(own).mark] if own is not None else []

    def get_closest_marker(self, name: str):
        return next((marker for marker in reversed(self.markers) if marker.name == name), None)

    def add_marker(self, marker) -> None:
        self.markers.append(marker.mark)

    @property
    def bound(self):
        marker = self.get_closest_marker("timeout")
        return marker.args[0] if marker is not None else None


@pytest.mark.distinct("asserts each test's time bound")
def test_each_test_gets_the_bound_and_one_that_takes_obs_the_wait_on_top():
    plain = Item(TESTS / "test_example.py", ["tmp_path"])
    deck = Item(TESTS / "test_deck.py", ["decks", "obs", "tmp_path"])
    kern = Item(se_modules.kern_dir(TESTS.parent) / "python" / "tests" / "test_example.py")
    time_bound.mark([plain, deck, kern], obs_wait=600)
    assert plain.bound == time_bound.BOUND
    assert deck.bound == time_bound.BOUND + 600
    assert kern.bound == time_bound.BOUND


def test_a_test_that_takes_the_se_binary_gets_no_wait_as_the_binary_is_built_before_collection():
    setup = Item(TESTS / "test_public_check.py", ["se_bin", "se_binary", "tmp_path"])
    time_bound.mark([setup], obs_wait=0)
    assert setup.bound == time_bound.BOUND


def test_a_test_with_its_own_mark_keeps_it_and_one_beside_the_suite_gets_none():
    own = Item(TESTS / "test_example.py", own=5)
    beside = Item(TESTS / "beside_se_relay.py", ["obs"])
    time_bound.mark([own, beside], obs_wait=600)
    assert own.bound == 5 and len(own.markers) == 1
    assert beside.bound is None


def test_a_timeout_on_the_command_line_caps_every_bound():
    deck = Item(TESTS / "test_deck.py", ["obs", "se_binary"])
    quick = Item(TESTS / "test_example.py", ["tmp_path"])
    time_bound.mark([deck, quick], obs_wait=600, cap=30)
    assert deck.bound == 30 and quick.bound == 30


def test_the_bound_is_a_hang_guard_above_the_slowest_test_measured_that_fails_within_minutes():
    assert 2 * time_bound.SLOWEST <= time_bound.BOUND <= 120


PLANTED = """\
import time

import pytest


@pytest.mark.timeout(1)
def test_sleeps_past_its_bound():
    time.sleep(60)


def test_has_the_bound(request):
    assert request.node.get_closest_marker("timeout").args[0] == {bound}
"""


class Wiring:
    """What tests/conftest.py wires of the time bound, as a plugin of a planted run: its
    `pytest_collection_modifyitems` (the bound's mark) and its GuardReports (the bound's section)."""

    def __init__(self, conftest) -> None:
        self.conftest = conftest

    def pytest_collection_modifyitems(self, config, items) -> None:
        self.conftest.pytest_collection_modifyitems(config, items)

    def pytest_configure(self, config) -> None:
        config.pluginmanager.register(self.conftest.GuardReports(), "se-guard-reports")


@pytest.mark.skipif(sys.platform == "win32", reason="on Windows pytest-timeout ends the worker "
                    "instead (its timer thread), and the section is not added")
def test_a_test_past_its_bound_fails_naming_itself_its_bound_and_the_remedy(pytester, pytestconfig):
    pytester.makeini("[pytest]\n")
    pytester.makepyfile(test_planted=PLANTED.format(bound=time_bound.BOUND))
    conftest = pytestconfig.pluginmanager.get_plugin(str(TESTS / "conftest.py"))
    assert conftest is not None, "tests/conftest.py is this run's conftest"
    result = pytester.runpytest_inprocess("-q", "-p", "no:cacheprovider", "test_planted.py",
                                          plugins=[Wiring(conftest)])
    output = result.stdout.str() + result.stderr.str()
    assert result.ret == 1, output
    assert "1 failed, 1 passed" in output
    assert "Timeout (>1.0s) from pytest-timeout." in output
    assert ("tests/time_bound.py: test_planted.py::test_sleeps_past_its_bound ran past its time bound "
            "of 1 s") in output
    assert "Remedy: run the test alone to find what it waits for" in output


class Scheduling:
    """pytest-xdist's `--dist loadfile` scheduling as `time_bound.crashed` sees it: the requeued work
    of each file, test to whether it is done."""

    def __init__(self, workqueue: dict[str, dict[str, bool]]) -> None:
        self.workqueue = workqueue


def test_a_test_that_ends_its_worker_fails_once_by_name_and_its_file_goes_on():
    """tests/conftest.py `pytest_handlecrashitem`: pytest-xdist requeues the file of a test whose
    worker ended, the test with it, so it would end worker after worker until the run stops; the
    crashed test is marked done, and its report names it, the likely cause and where the bound is."""
    crashed = "tests/test_x.py::test_hangs"
    sched = Scheduling({"tests/test_x.py": {"tests/test_x.py::test_before": True, crashed: False,
                                            "tests/test_x.py::test_after": False}})
    report = pytest.TestReport(crashed, ("tests/test_x.py", None, "tests/test_x.py"), {}, "failed",
                               f"worker 'gw0' crashed while running '{crashed}'", "???")
    time_bound.crashed(crashed, report, sched)
    assert sched.workqueue["tests/test_x.py"] == {"tests/test_x.py::test_before": True, crashed: True,
                                                  "tests/test_x.py::test_after": False}
    text = str(report.longrepr)
    assert text.startswith(f"worker 'gw0' crashed while running '{crashed}'")
    assert f"{crashed} ended its worker and failed; it is not run again" in text
    assert "thread method, the only one on Windows" in text and time_bound.OWNER in text


class Worker:
    """The parts of pytest-xdist's WorkerController its scheduler reads and calls."""

    def __init__(self, name: str) -> None:
        self.gateway = types.SimpleNamespace(id=name)
        self.shutting_down, self.sent = False, []

    def send_runtest_some(self, indices) -> None:
        self.sent.append(list(indices))

    def shutdown(self) -> None:
        self.shutting_down = True


class Options:
    """The options of a two-worker `--dist loadfile` run, as its scheduler reads them."""

    def __init__(self) -> None:
        self.option = types.SimpleNamespace(tx=["2*popen"], dist="loadfile", loadscopereorder=False)

    def getvalue(self, name: str):
        return getattr(self.option, name)


def test_a_marked_file_schedules_independent_tests_in_shards(tmp_path):
    marked = tmp_path / "marked.py"
    marked.write_text("# se:parallel-tests\n", encoding="utf-8")
    ordinary = tmp_path / "ordinary.py"
    ordinary.write_text("# unmarked\n", encoding="utf-8")
    config = Options()
    config.rootpath = tmp_path
    sched = time_bound.FileScheduling(config)

    groups = {sched._split_scope(f"marked.py::test_{number}") for number in range(32)}
    assert 1 < len(groups) <= 8
    assert sched._split_scope("marked.py::test_0") == sched._split_scope("marked.py::test_0")
    assert sched._split_scope("ordinary.py::test_0") == sched._split_scope("ordinary.py::test_1") == "ordinary.py"


def test_a_crash_while_a_replacement_worker_collects_neither_ends_the_run_nor_loses_the_file():
    """pytest-xdist's own `--dist loadfile` raises KeyError for the replacement worker, whose
    collection has not arrived, when another worker crashes; FileScheduling keeps the crashed file
    for the replacement and hands it over once its collection arrives."""
    from xdist.scheduler import LoadFileScheduling

    collection = [f"tests/test_{name}.py::test_{n}" for name in "abcd" for n in range(3)]

    def crash(kind):
        sched = kind(Options())
        first, second = Worker("gw0"), Worker("gw1")
        for node in (first, second):
            sched.add_node(node)
            sched.add_node_collection(node, collection)
        sched.schedule()
        replacement = Worker("gw2")
        sched.add_node(replacement)  # started, its collection not yet arrived
        sched.remove_node(first)
        return sched, replacement

    with pytest.raises(KeyError):
        crash(LoadFileScheduling)
    sched, replacement = crash(time_bound.FileScheduling)
    assert replacement.sent == []
    sched.add_node_collection(replacement, collection)
    sched.schedule()
    assert replacement.sent, "the replacement takes the crashed worker's files once it collected"


def test_a_replacement_that_collects_the_same_tests_in_another_order_takes_the_crashed_files_rest():
    """A replacement orders its files by seconds this run has moved; pytest-xdist's own scheduling
    refuses its collection, so the crashed file's rest waits for it forever."""
    from xdist.scheduler import LoadFileScheduling

    collection = [f"tests/test_{name}.py::test_{n}" for name in "ab" for n in range(3)]

    def replace(kind):
        sched = kind(Options())
        first, second = Worker("gw0"), Worker("gw1")
        for node in (first, second):
            sched.add_node(node)
            sched.add_node_collection(node, collection)
        sched.schedule()
        sched.mark_test_complete(second, collection.index("tests/test_b.py::test_0"))
        sched.mark_test_complete(first, collection.index("tests/test_a.py::test_0"))
        sched.remove_node(first)  # crashed in tests/test_a.py::test_1
        replacement = Worker("gw2")
        sched.add_node(replacement)
        sched.add_node_collection(replacement, collection[3:] + collection[:3])
        sched.schedule()
        return replacement

    with pytest.raises(KeyError):  # pytest-xdist's own leaves the replacement unregistered
        replace(LoadFileScheduling)
    assert replace(time_bound.FileScheduling).sent == [[4, 5]]  # test_a's rest, in its own order
