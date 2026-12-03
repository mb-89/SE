"""The template engine's host of this test process (components/cmd/engine-host): one long-lived
process that answers every `se template` call a test makes through the process door's fake
(tests/fake_processes.py `se_template`), so no test starts a process per call and nothing needs
a C compiler. tests/conftest.py names the host's build (`PATH`, tests/se_binary.py) and starts it
in `pytest_configure`, before any test, so no test's spawn count holds its start; it is started
again only where it ended, and its input is closed at the end of this process, which ends it.

The conversation is one JSON object per line: the call, then each git command or program the
engine asks back (`{"git": ...}`, `{"program": ...}`), each answered by the caller's `answer`,
until the host's `{"answer": {"code", "stdout", "stderr"}}`.
"""

from __future__ import annotations

import atexit
import contextlib
import json
import subprocess
import threading
from collections.abc import Callable
from pathlib import Path

#: The host's build of this tree, which tests/conftest.py names before any test collects.
PATH: Path | None = None
_host: subprocess.Popen | None = None
_lock = threading.Lock()
_inside = threading.local()


def start() -> subprocess.Popen:
    """The host of this process, started where it is not running. It starts outside the process
    door, whose fake is what calls it."""
    global _host
    if _host is None or _host.poll() is not None:
        if PATH is None:
            raise RuntimeError("se template: the template engine's host is not built; tests/conftest.py "
                               "`place_tree_builds` builds it before the tests collect")
        _host = subprocess.Popen([str(PATH)], stdin=subprocess.PIPE, stdout=subprocess.PIPE)
        atexit.register(_stop, _host)
    return _host


def _stop(host: subprocess.Popen) -> None:
    with contextlib.suppress(OSError):
        host.stdin.close()
    with contextlib.suppress(subprocess.TimeoutExpired):
        host.wait(timeout=10)


def ask(call: dict, answer: Callable[[str, dict], dict]) -> dict:
    """The host's answer to `call`, `answer(kind, asked)` answering each git command (`git`) and
    program (`program`) it asks on the way. Calls run one at a time; a call made while this thread
    is inside one (a program the engine started asking the engine) is refused, as it would
    interleave the two conversations."""
    if getattr(_inside, "active", False):
        raise RuntimeError("se template: a program the engine started asked the engine again; the host "
                           "answers one call at a time, so give the test a handler for that program")
    with _lock:
        _inside.active = True
        try:
            return _converse(start(), call, answer)
        finally:
            _inside.active = False


def _converse(host: subprocess.Popen, call: dict, answer: Callable[[str, dict], dict]) -> dict:
    def send(message: dict) -> None:
        host.stdin.write(json.dumps(message).encode("utf-8") + b"\n")
        host.stdin.flush()

    send(call)
    while True:
        line = host.stdout.readline()
        if not line:
            raise RuntimeError(f"se template: the template engine's host ended (exit {host.wait()}) "
                               f"while it answered `se {' '.join(call['args'])}`")
        asked = json.loads(line)
        if "answer" in asked:
            return asked["answer"]
        kind = "git" if "git" in asked else "program"
        send(answer(kind, asked[kind]))
