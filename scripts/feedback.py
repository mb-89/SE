# se:template se/python-module 1.0.0
"""Feedback within a second: the time budgets of the `work_tickets.py` and `se_start.py` commands,
declared once here, and what keeps a slow command from reading as hung (docs/running.md "Feedback budgets").

- Every subcommand prints its first line within `FIRST_LINE_SECONDS`: `watched` prints one for a
  run that has shown nothing by half of it.
- The interactive commands (`INTERACTIVE`) finish within their budget; `metrics.recorded` notes it
  as the run's `budget_seconds`, so `work_tickets.py metrics` flags each overrun.
- The long commands (`PHASED`) announce each phase as it starts (`phase`).
- A call to GitHub or to a remote prints what it reads before it is made (`reading`), so a slow
  reply is never silent.
- A command past its progress budget (`PROGRESS`) prints progress: a step-by-step run its count
  done (`Progress`), a blocking call that it still runs (`ticking`); within the budget it prints
  nothing more. Independent reads run at once, at most `READ_WORKERS` (`parallel`), each one done
  counted.

Progress goes to stderr, flushed, so what a command prints on stdout (JSON, a description) stays
as it was.
"""

from __future__ import annotations

import sys
import threading
import time
from collections.abc import Callable, Iterable, Iterator
from concurrent.futures import ThreadPoolExecutor, as_completed
from contextlib import contextmanager

FIRST_LINE_SECONDS = 1.0  # every subcommand prints its first line within it
INTERACTIVE_SECONDS = 5.0  # an interactive command finishes within it
INTERACTIVE = {  # command -> the seconds it may take
    "work_tickets.py status": INTERACTIVE_SECONDS,
    "work_tickets.py queue": INTERACTIVE_SECONDS,
    "work_tickets.py intake": INTERACTIVE_SECONDS,
    "work_tickets.py metrics": INTERACTIVE_SECONDS,
    "work_tickets.py paused": INTERACTIVE_SECONDS,
    "se_start.py status": 10.0,  # the session's greeting: answers from disk and its cache
}
PROGRESS = {  # command -> the seconds it runs silently; past them, a progress line each as long
    "retro.py collect": 10.0,
    "work_tickets.py sync": 10.0,
    "work_tickets.py suite": 30.0,
}
READ_WORKERS = 8  # the most independent reads a long command makes at once
clock: Callable[[], float] = time.monotonic
PHASED = ("work_tickets.py integrate", "work_tickets.py suite", "work_tickets.py refresh")
SHOWN_ARGUMENTS = 10  # a door line names at most this many words of the call
VALUE_OPTIONS = {"--json", "--jq", "--body-file", "--limit", "--template", "-q"}  # not shown


def budget(command: str) -> float | None:
    """The seconds `command` (`<script>.py <subcommand>`) may take, where it is interactive."""
    return INTERACTIVE.get(command)


def progress_budget(command: str) -> float:
    """The seconds `command` runs before it prints progress (PROGRESS); one not declared there
    prints it from the first second."""
    return PROGRESS.get(command, FIRST_LINE_SECONDS)


def progress(text: str) -> None:
    """Print one progress line on stderr, at once."""
    print(text, file=sys.stderr, flush=True)


def phase(text: str) -> None:
    """Announce a phase of a long command as it starts."""
    progress(f"Phase: {text}")


def reading(what: str, arguments: list[str] | tuple[str, ...]) -> None:
    """Announce a call to `what` (`GitHub`, a remote) before it is made: the call's words, without
    the options that only shape its output or carry a body."""
    shown: list[str] = []
    hide = False
    for argument in arguments:
        if hide or argument in VALUE_OPTIONS:
            hide = not hide
            continue
        shown.append(argument)
    more = " ..." if len(shown) > SHOWN_ARGUMENTS else ""
    progress(f"Reading {what}: {' '.join(shown[:SHOWN_ARGUMENTS])}{more}")


class _Seen:
    """A stream that records that something was written to it."""

    def __init__(self, stream, seen: threading.Event) -> None:
        self._stream, self._seen = stream, seen

    def write(self, text: str) -> int:
        if text:
            self._seen.set()
        return self._stream.write(text)

    def __getattr__(self, name: str):
        return getattr(self._stream, name)


@contextmanager
def watched(command: str) -> Iterator[None]:
    """Run the body with its first line due within `FIRST_LINE_SECONDS`: where it has written
    nothing to stdout or stderr by half of it, print that `command` is working."""
    seen = threading.Event()
    out, err = sys.stdout, sys.stderr
    for stream in (out, err):  # a line printed is a line shown, also through a pipe
        if hasattr(stream, "reconfigure"):
            stream.reconfigure(line_buffering=True)
    sys.stdout, sys.stderr = _Seen(out, seen), _Seen(err, seen)

    def first_line() -> None:
        if not seen.wait(FIRST_LINE_SECONDS / 2):
            print(f"{command}: working, nothing to show yet", file=err, flush=True)

    watcher = threading.Thread(target=first_line, daemon=True)
    watcher.start()
    try:
        yield
    finally:
        seen.set()
        watcher.join()
        sys.stdout, sys.stderr = out, err


class Progress:
    """The progress of `command`'s step-by-step work `what`, `total` steps where known: once the
    run is past its budget (`progress_budget`), `advance` prints `<command>: <what>: <done> of
    <total>, <seconds> s`, at most once per budget, and the last step always."""

    def __init__(self, command: str, what: str, total: int | None = None) -> None:
        self.command, self.what, self.total = command, what, total
        self.budget = progress_budget(command)
        self.started = self.shown = clock()
        self.done = 0
        self.lock = threading.Lock()

    def line(self) -> str:
        count = f"{self.done} of {self.total}" if self.total is not None else f"{self.done} done"
        return f"{self.command}: {self.what}: {count}, {clock() - self.started:.0f} s"

    def advance(self, steps: int = 1) -> None:
        with self.lock:
            self.done += steps
            now = clock()
            last = self.total is not None and self.done >= self.total
            if now - self.started < self.budget or (now - self.shown < self.budget and not last):
                return
            self.shown = now
            progress(self.line())


@contextmanager
def ticking(command: str, what: str) -> Iterator[None]:
    """Run the body, a call that blocks (a fetch, a suite): once it runs past `command`'s budget
    (`progress_budget`), print `<command>: <what>, still running after <seconds> s` once per
    budget until it returns."""
    budget = progress_budget(command)
    started, done = clock(), threading.Event()

    def tick() -> None:
        while not done.wait(budget):
            progress(f"{command}: {what}, still running after {clock() - started:.0f} s")

    ticker = threading.Thread(target=tick, daemon=True)
    ticker.start()
    try:
        yield
    finally:
        done.set()
        ticker.join()


def parallel(command: str, what: str, items: Iterable, call: Callable,
             workers: int = READ_WORKERS) -> list:
    """`call(item)` for each of `items`, at most `workers` at once, the results in the items'
    order, each one done counted on a `Progress`; `workers` 1 calls them one by one, in order.
    The first exception raised is raised."""
    items = list(items)
    shown = Progress(command, what, len(items))
    if workers <= 1 or len(items) < 2:
        results = []
        for item in items:
            results.append(call(item))
            shown.advance()
        return results
    with ThreadPoolExecutor(max_workers=min(workers, len(items))) as pool:
        futures = {pool.submit(call, item): index for index, item in enumerate(items)}
        results: list = [None] * len(items)
        for future in as_completed(futures):
            results[futures[future]] = future.result()
            shown.advance()
    return results
