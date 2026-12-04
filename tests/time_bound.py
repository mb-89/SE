"""Keep a crashed xdist worker's file runnable without rerunning the crashed test."""

from __future__ import annotations

import pytest
from xdist.scheduler import LoadFileScheduling

OWNER = "tests/time_bound.py"

def crashed(crashitem: str, report: pytest.TestReport, sched) -> None:
    """Record a crashed worker's test as failed and let its file's remaining tests run."""
    for unit in getattr(sched, "workqueue", {}).values():
        if crashitem in unit:
            unit[crashitem] = True
    report.longrepr = (
        f"{report.longrepr}\n{OWNER}: {crashitem} ended its worker and failed; it is not run again, "
        f"and its file's other tests go on. Remedy: run the test alone.")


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
    One that holds the same tests is taken: each worker names its tests by its own collection."""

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
