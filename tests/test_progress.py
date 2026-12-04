"""Progress past a command's budget (scripts/feedback.py `Progress`, `ticking`, `parallel`): the
budgets declared once, silence within them, a line per step past them, a line while a blocking
call runs past them, and independent reads made at once with each one done counted; collect,
sync and the suite runner use it."""

import importlib.util
import sys
import threading
from pathlib import Path

import pytest

SCRIPTS = Path(__file__).resolve().parents[1] / "scripts"


def load(name: str):
    if name not in sys.modules:
        spec = importlib.util.spec_from_file_location(name, SCRIPTS / f"{name}.py")
        module = importlib.util.module_from_spec(spec)
        sys.modules[name] = module
        spec.loader.exec_module(module)
    return sys.modules[name]


work_tickets = load("work_tickets")
feedback = work_tickets.feedback


@pytest.fixture
def lines(monkeypatch) -> list[str]:
    found: list[str] = []
    monkeypatch.setattr(feedback, "progress", found.append)
    return found


@pytest.fixture
def clock(monkeypatch) -> list[float]:
    now = [100.0]
    monkeypatch.setattr(feedback, "clock", lambda: now[0])
    return now


def test_the_budgets_name_collect_sync_and_the_suite_and_an_undeclared_command_has_the_first_line():
    assert set(feedback.PROGRESS) >= {"retro.py collect", "work_tickets.py sync",
                                      "work_tickets.py suite"}
    assert feedback.progress_budget("retro.py collect") == feedback.PROGRESS["retro.py collect"]
    assert feedback.progress_budget("nothing.py here") == feedback.FIRST_LINE_SECONDS


def test_within_its_budget_a_run_prints_nothing_and_past_it_one_line_per_budget(lines, clock):
    budget = feedback.progress_budget("retro.py collect")
    shown = feedback.Progress("retro.py collect", "comments of the window's issues", 4)
    shown.advance()
    assert lines == []
    clock[0] += budget
    shown.advance()
    assert lines == [f"retro.py collect: comments of the window's issues: 2 of 4, {budget:.0f} s"]
    clock[0] += budget / 2
    shown.advance()
    assert len(lines) == 1, "at most one line per budget"
    shown.advance()
    assert lines[-1].endswith(f"4 of 4, {budget * 1.5:.0f} s"), "the last step is always shown"


def test_a_blocking_call_past_its_budget_says_it_still_runs(lines, monkeypatch):
    monkeypatch.setitem(feedback.PROGRESS, "work_tickets.py sync", 0.01)
    seen = threading.Event()
    monkeypatch.setattr(feedback, "progress", lambda text: (lines.append(text), seen.set()))
    with feedback.ticking("work_tickets.py sync", "fetching origin"):
        assert seen.wait(5)
    count = len(lines)
    assert lines[0].startswith("work_tickets.py sync: fetching origin, still running after ")
    assert len(lines) == count, "no line after the call returned"


def test_a_call_within_its_budget_prints_nothing(lines):
    with feedback.ticking("work_tickets.py suite", "the complete suite"):
        pass
    assert lines == []


def test_parallel_reads_keep_the_order_and_count_each_one_done(lines, clock, monkeypatch):
    monkeypatch.setitem(feedback.PROGRESS, "retro.py collect", 0)
    running, peak, guard = [0], [0], threading.Lock()
    release = threading.Barrier(3)

    def read(number: int) -> int:
        with guard:
            running[0] += 1
            peak[0] = max(peak[0], running[0])
        if number < 3:
            release.wait(5)  # the first three wait for each other: they run at once
        with guard:
            running[0] -= 1
        return number * 10

    assert feedback.parallel("retro.py collect", "reads", range(6), read, workers=3) == [
        0, 10, 20, 30, 40, 50]
    assert peak[0] == 3, "never more than the workers at once"
    assert lines[-1] == "retro.py collect: reads: 6 of 6, 0 s"


def test_one_worker_reads_in_order_and_an_error_is_raised(lines):
    order: list[int] = []
    assert feedback.parallel("retro.py collect", "reads", [3, 1, 2], order.append, workers=1) == [
        None, None, None]
    assert order == [3, 1, 2]

    def fail(number: int) -> int:
        raise ValueError(number)

    with pytest.raises(ValueError):
        feedback.parallel("retro.py collect", "reads", [1, 2], fail, workers=2)


def waits_for_a_line(monkeypatch, command: str) -> tuple[list[str], threading.Event]:
    """Progress lines recorded, `command`'s budget a hundredth of a second, and the event a line
    sets: a body that waits on it runs until progress was shown."""
    found: list[str] = []
    seen = threading.Event()
    monkeypatch.setitem(feedback.PROGRESS, command, 0.01)
    monkeypatch.setattr(feedback, "progress", lambda text: (found.append(text), seen.set()))
    return found, seen


def test_sync_past_its_budget_says_the_fetch_and_merge_still_run(monkeypatch, tmp_path):
    found, seen = waits_for_a_line(monkeypatch, work_tickets.SYNC_COMMAND)
    monkeypatch.setattr(work_tickets, "synced", lambda root, repair=None: seen.wait(5) and "abc1234")
    assert work_tickets.sync(tmp_path) == "abc1234"
    assert found[0].startswith("work_tickets.py sync: fetching and merging, still running after ")


class Ran:
    returncode, stdout, stderr = 0, "1 passed\n", ""


def test_the_suite_runner_past_its_budget_says_the_suite_still_runs(monkeypatch, tmp_path):
    found, seen = waits_for_a_line(monkeypatch, work_tickets.SUITE_COMMAND)
    monkeypatch.setattr(work_tickets.process_door, "run",
                        lambda *args, **kwargs: seen.wait(5) and Ran())
    assert work_tickets.time_suite(tmp_path, ["uv", "run", "pytest", "-q"]).returncode == 0
    assert found[0].startswith(
        "work_tickets.py suite: the suite uv run pytest -q, still running after ")
