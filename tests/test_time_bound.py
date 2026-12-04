"""A crashed worker's report and scheduling (tests/time_bound.py)."""

from __future__ import annotations

import types

import pytest

import time_bound

class Scheduling:
    """pytest-xdist's `--dist loadfile` scheduling as `time_bound.crashed` sees it: the requeued work
    of each file, test to whether it is done."""

    def __init__(self, workqueue: dict[str, dict[str, bool]]) -> None:
        self.workqueue = workqueue


def test_a_test_that_ends_its_worker_fails_once_by_name_and_its_file_goes_on():
    """tests/conftest.py `pytest_handlecrashitem`: pytest-xdist requeues the file of a test whose
    worker ended, the test with it, so it would end worker after worker until the run stops; the
    crashed test is marked done, and its report names it without guessing the cause."""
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
    assert "Remedy: run the test alone" in text and time_bound.OWNER in text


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
