# se:template se/python-module 1.0.0
"""The one door to writes into a checkout outside a commit: its lock (rule book tst-006, a suite
never mutates its checkout).

`held(root)` holds the checkout's lock for its body, a file in the checkout's own git directory
(`.git`, or the one a linked worktree's `.git` file names), so the lock is never a change in the
tree; a folder git does not manage keeps it in `<root>/.se/`. `work_tickets.py
suite` and `integrate` hold it for their whole run, and the suite's setup (tests/conftest.py: the
plugin layout, kern's clone, obs, the se binary) holds it while it writes; so a landing never
switches the tree a suite reads, and two setups never write it at once. A holder adds its lock to the
locks `SE_CHECKOUT_LOCK` names to its children (a path list), so the suite a landing runs, and its
pytest, do not wait for their own parent, nor a suite a test runs in its own folder for the one
that runs the test.

`exclusive(path, seconds)` is the operating system's lock on a file (fcntl's on POSIX, LockFileEx
on Windows): it wakes the next holder as the last one lets go, lets go by itself where its holder
dies, and fails past `seconds` of waiting, naming the file. tests/waiting.py hands it to the tests.
"""

from __future__ import annotations

import contextlib
import os
import threading
from collections.abc import Iterator
from pathlib import Path

#: The lock's file name, in the checkout's git directory.
LOCK = "se-checkout.flock"
#: The variable a holder names its locks in, for its children: a path list (os.pathsep).
VARIABLE = "SE_CHECKOUT_LOCK"
#: How long a holder waits for another's run, a landing's or a suite's: past either's budget.
WAIT_SECONDS = 1800.0


class Locked(TimeoutError):
    """A lock still held by another past the wait, naming its file."""


def _kernel32():
    """kernel32 and an OVERLAPPED for its file locks, on the file's first byte."""
    import ctypes
    from ctypes import wintypes

    class Overlapped(ctypes.Structure):
        _fields_ = [("Internal", ctypes.c_void_p), ("InternalHigh", ctypes.c_void_p),
                    ("Offset", wintypes.DWORD), ("OffsetHigh", wintypes.DWORD),
                    ("hEvent", wintypes.HANDLE)]

    return ctypes.WinDLL("kernel32", use_last_error=True), Overlapped()


def _windows_lock(handle, flags: int) -> bool:
    """LockFileEx on the file's first byte: blocks until it is free, or fails at once where
    `flags` holds LOCKFILE_FAIL_IMMEDIATELY."""
    import ctypes
    import msvcrt
    from ctypes import wintypes

    kernel32, overlapped = _kernel32()
    return bool(kernel32.LockFileEx(wintypes.HANDLE(msvcrt.get_osfhandle(handle.fileno())),
                                    wintypes.DWORD(flags), wintypes.DWORD(0), wintypes.DWORD(1),
                                    wintypes.DWORD(0), ctypes.byref(overlapped)))


def _windows_unlock(handle) -> None:
    import ctypes
    import msvcrt
    from ctypes import wintypes

    kernel32, overlapped = _kernel32()
    kernel32.UnlockFileEx(wintypes.HANDLE(msvcrt.get_osfhandle(handle.fileno())), wintypes.DWORD(0),
                          wintypes.DWORD(1), wintypes.DWORD(0), ctypes.byref(overlapped))


EXCLUSIVE, AT_ONCE = 0x2, 0x1  # LOCKFILE_EXCLUSIVE_LOCK, LOCKFILE_FAIL_IMMEDIATELY


def _lock(handle) -> None:
    if os.name == "nt":
        _windows_lock(handle, EXCLUSIVE)
    else:
        import fcntl
        fcntl.flock(handle.fileno(), fcntl.LOCK_EX)


def _try_lock(handle) -> bool:
    if os.name == "nt":
        return _windows_lock(handle, EXCLUSIVE | AT_ONCE)
    import fcntl
    try:
        fcntl.flock(handle.fileno(), fcntl.LOCK_EX | fcntl.LOCK_NB)
    except OSError:
        return False
    return True


def _unlock(handle) -> None:
    if os.name == "nt":
        _windows_unlock(handle)
    else:
        import fcntl
        fcntl.flock(handle.fileno(), fcntl.LOCK_UN)


@contextlib.contextmanager
def exclusive(path: Path, seconds: float) -> Iterator[None]:
    """Hold the lock of the file `path` (created where missing) for the body, across processes;
    a holder that dies lets go. Fails past `seconds` of waiting, naming the file.

    A wait that gives up leaves its handle to the waiting thread, which lets go of the lock and
    closes the handle if it ever gets it: closing a handle while another thread waits on it in
    LockFileEx blocks on Windows until the lock is granted, which hung every refused wait."""
    path.parent.mkdir(parents=True, exist_ok=True)
    handle = open(path, "a+b")
    try:
        if not _try_lock(handle):
            if not _wait(handle, seconds):
                handle = None  # the waiting thread owns it now
                raise Locked(f"{path} is still locked after {seconds} s")
        try:
            yield
        finally:
            _unlock(handle)
    finally:
        if handle is not None:
            handle.close()


def _wait(handle, seconds: float) -> bool:
    """Whether a thread blocked on the lock gets it within `seconds`; where it does not, the
    thread keeps the handle and lets go of the lock and the handle once it gets it."""
    taken, decided = threading.Event(), threading.Lock()
    abandoned = []

    def wait() -> None:
        _lock(handle)
        with decided:
            if not abandoned:
                taken.set()
                return
        _unlock(handle)
        handle.close()

    threading.Thread(target=wait, daemon=True).start()
    taken.wait(seconds)
    with decided:
        if taken.is_set():
            return True
        abandoned.append(True)
        return False


def lock_path(root: Path) -> Path:
    """The lock of the checkout at `root`, read from its files alone (no git): in its `.git`
    folder, or in the git directory its `.git` file names (a linked worktree's), else in `.se/`."""
    root = Path(os.path.realpath(root))
    dot_git = root / ".git"
    if dot_git.is_dir():
        return dot_git / LOCK
    try:
        text = dot_git.read_text(encoding="utf-8").strip()
    except OSError:
        text = ""
    if text.startswith("gitdir:"):
        return (root / text.removeprefix("gitdir:").strip()).resolve() / LOCK
    return root / ".se" / LOCK


@contextlib.contextmanager
def held(root: Path, seconds: float | None = None) -> Iterator[None]:
    """Hold the checkout's lock for the body, and name it, beside the locks held already, to the
    children it starts; where this process or a parent already holds it (`SE_CHECKOUT_LOCK` names
    it), the body runs at once. Waits up to `seconds` (default WAIT_SECONDS) for another holder;
    past it raises `Locked`."""
    lock = str(lock_path(root))
    earlier = os.environ.get(VARIABLE)
    if lock in (earlier or "").split(os.pathsep):
        yield
        return
    with exclusive(Path(lock), WAIT_SECONDS if seconds is None else seconds):
        os.environ[VARIABLE] = os.pathsep.join(filter(None, (earlier, lock)))
        try:
            yield
        finally:
            if earlier is None:
                os.environ.pop(VARIABLE, None)
            else:
                os.environ[VARIABLE] = earlier
