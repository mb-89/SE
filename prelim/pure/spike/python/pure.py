"""``pure``: the mark of a function whose answer rests on its arguments and on the installed package alone.

Reader: whoever writes a function that asks no clock and no environment, reads no file outside the
package, starts no process, and changes neither its arguments nor a global. The package's own files
count as its code: they do not change while it runs.

``@pure``                          a promise, checked in the tests; nothing is kept, a call costs nothing more
``@pure(keep=PROCESS)``            the answers of this process are kept
``@pure(keep=RUNS)``               they are also kept in files, for later runs and parallel workers, where
                                   OBS_PURE_KEPT names a folder

An argument of a kept function is a value that == compares whole: text, a number, a tuple, a frozen dataclass; the check
refuses an object, whose state may change behind the kept answer, and two equal arguments of other types, as (1,) and (True,). An
answer that a caller could change is handed out as a copy; ``shared=True`` hands out the one object,
which the check then compares at each call. A call that raises is run again. Which functions to keep
is measured: OBS_PURE=measure writes what each marked function cost and what keeping it saves
(report.py of the spike reads it). OBS_PURE=check checks the promise (the module's second half).
"""
from __future__ import annotations

import contextlib
import dataclasses
import enum
import functools
import hashlib
import json
import marshal
import os
import pickle
import random
import re
import sys
import threading
import time
from datetime import date, time as time_of_day
from pathlib import Path, PurePath
from typing import Callable

PROCESS, RUNS = "process", "runs"
ENTRIES = 4096
"""How many answers a function keeps in a process; the language server runs for days."""
MARKED: dict[str, dict[str, object]] = {}
"""Every marked function by name, with how it is kept."""
_FIXED = (str, bytes, int, float, bool, type(None), frozenset)
_PACKAGE = Path(__file__).resolve().parent
_MODE = os.environ.get("OBS_PURE", "")


def pure(function: Callable | None = None, *, keep: str | None = None, shared: bool = False,
         rests_on: tuple[str, ...] = (), tool: bool = False) -> Callable:
    """The mark. ``rests_on`` names package files a function kept over runs reads, besides those its
    modules name; ``tool`` marks a function that asks a pinned tool, such as the diagram browser, so
    the check lets it start processes and threads."""
    if function is None:
        return functools.partial(pure, keep=keep, shared=shared, rests_on=rests_on, tool=tool)
    name = f"{function.__module__}.{function.__qualname__}"
    MARKED[name] = {"keep": keep, "shared": shared}
    if _MODE == "measure":
        return _measured(name, function, keep, shared)
    body = _checked(name, function, tool) if _MODE == "check" else function
    if keep is None:
        return body
    if keep == RUNS and os.environ.get("OBS_PURE_KEPT"):
        body = _filed(name, body, function.__module__, rests_on)

    @functools.lru_cache(maxsize=ENTRIES, typed=True)
    def kept(*arguments, **options):
        answer = body(*arguments, **options)
        asked = _whole((arguments, options), name) if _MODE == "check" else None
        if shared:
            return False, answer, _frozen(answer) if _MODE == "check" else None, asked
        fixed = isinstance(answer, _FIXED)
        return not fixed, answer if fixed else pickle.dumps(answer, pickle.HIGHEST_PROTOCOL), None, asked

    @functools.wraps(function)
    def call(*arguments, **options):
        if name in _fresh:
            return function(*arguments, **options)
        packed, answer, was, asked = kept(*arguments, **options)
        if asked is not None and asked != _whole((arguments, options), name):
            raise NotPure(f"{name}: these arguments get the answer of others that == them: {asked[:200]}. Expected: equal arguments "
                          "are the same value. Remedy: hand in one type, such as int(x), and compare every field.")
        if was is not None and _frozen(answer) != was:
            raise NotPure(f"{name}: a caller changed the kept answer. Expected: callers only read a shared answer. "
                          "Remedy: copy it before the change, or drop shared=True.")
        return pickle.loads(answer) if packed else answer

    call.cache_info, call.cache_clear = kept.cache_info, kept.cache_clear
    return call


_fresh: list[str] = []


@contextlib.contextmanager
def fresh(function: Callable):
    """Each call of the kept ``function`` runs it and keeps nothing: for a test that replaces what it calls."""
    _fresh.append(f"{function.__module__}.{function.__qualname__}")
    try:
        yield
    finally:
        _fresh.pop()


# Answers in files, for later runs and parallel workers.

_IMPORTS = re.compile(r"^\s*(?:from obs\.(\w+) import|import obs\.(\w+)|from obs import (\([^)]*\)|.*))", re.MULTILINE)


@functools.cache
def code_key(module: str, rests_on: tuple[str, ...] = ()) -> str:
    """The content of the module, of every package module and package file it names, directly or through
    another, and the names of the installed distributions with their versions."""
    modules = {path.stem: path for path in _PACKAGE.glob("*.py")}
    data = {path.name: path for path in _PACKAGE.glob("*.json")}
    digest, waiting, seen = hashlib.sha256(sys.version.encode()), [module.rpartition(".")[2]], {}
    while waiting:
        name = waiting.pop()
        if name in seen:
            continue
        seen[name] = source = (modules.get(name) or data[name]).read_text(encoding="utf-8")
        if name in modules:
            named = {name for match in _IMPORTS.finditer(source) for part in match.groups() if part for name in re.findall(r"\w+", part)}
            waiting += named & modules.keys()
            waiting += [other for other in data if other in source]
    for name, source in sorted({**seen, **{file: _PACKAGE.joinpath(file).read_text(encoding="utf-8") for file in rests_on}}.items()):
        digest.update(f"{name}\0{source}\0".encode())
    for folder in {Path(entry) for entry in sys.path if entry.endswith("site-packages")}:
        digest.update("\0".join(sorted(entry for entry in os.listdir(folder) if entry.endswith(".dist-info"))).encode())
    return digest.hexdigest()[:16]


def _filed(name: str, body: Callable, module: str, rests_on: tuple[str, ...]) -> Callable:
    def call(*arguments, **options):
        folder = Path(os.environ["OBS_PURE_KEPT"], name, code_key(module, rests_on))
        file = folder / hashlib.sha256(json.dumps([arguments, options], sort_keys=True).encode()).hexdigest()[:32]
        try:
            return json.loads(file.read_bytes())
        except (OSError, ValueError):
            pass
        answer = body(*arguments, **options)
        text = json.dumps(answer)
        if json.loads(text) != answer:
            raise TypeError(f"{name}: its answer is no JSON value. Expected: text, numbers, lists and dicts, which a "
                            "file holds. Remedy: keep=PROCESS.")
        try:
            folder.mkdir(parents=True, exist_ok=True)
            staged = folder / f"{file.name}.{os.getpid()}"
            staged.write_text(text, encoding="utf-8")
            os.replace(staged, file)
        except OSError:  # Another process holds or wrote the same answer.
            pass
        return answer
    return call


# The check (OBS_PURE=check): is a marked function pure?

class NotPure(BaseException):
    """A function marked ``pure`` is not; the message has the cause and the remedy. No ``except Exception`` of the
    code under the check takes it for an error of its own."""


CHECKS = 5
"""How many different calls of a function one process checks; the check runs the body three times."""
_WRITES = ("os.remove", "os.rename", "os.mkdir", "os.rmdir", "os.putenv", "shutil.", "subprocess.", "socket.", "os.posix_spawn", "os.system", "os.chmod", "os.symlink", "os.link", "sqlite3.",
           "_thread.start_new_thread", "os.listdir", "os.scandir")
_watching: dict[int, list[str]] = {}
"""The threads that run a function under the check, each with what the function did."""
_ROOTS = tuple({os.path.realpath(path) for path in (_PACKAGE, sys.prefix, sys.base_prefix)})


def _importing() -> bool:
    frame = sys._getframe(2)
    while frame is not None:
        if frame.f_code.co_filename.startswith("<frozen importlib"):
            return True
        frame = frame.f_back
    return False


def _heard(event: str, arguments: tuple) -> None:
    did = _watching.get(threading.get_ident()) if _watching else None
    if did is None or event != "open" and not event.startswith(_WRITES) or _importing():
        return
    if event == "open":
        path, mode, flags = arguments
        if isinstance(path, int):
            return
        path = os.path.realpath(os.fsdecode(path))
        writes = flags & (os.O_WRONLY | os.O_RDWR) if isinstance(flags, int) else False
        if "__pycache__" not in path and (writes or not path.startswith(_ROOTS)):
            did.append(f"{'wrote' if writes else 'read'} the file {path}")
    elif event.startswith(_WRITES):
        if event in ("os.listdir", "os.scandir") and arguments[0] and os.path.realpath(os.fsdecode(arguments[0])).startswith(_ROOTS):
            return
        did.append(f"{event}{arguments[:1]}")


def _door(name: str, real: Callable) -> Callable:
    """``real``, which notes its caller where the caller is under the check."""
    @functools.wraps(real)
    def call(*arguments, **options):
        did = _watching.get(threading.get_ident())
        if did is not None and not _importing():
            did.append(f"asked {name}")
        return real(*arguments, **options)
    return call


class _Environment:
    """``os.environ``, which notes each use under the check."""

    def __init__(self, real) -> None:
        self._real = real

    def __getattr__(self, name):
        did = _watching.get(threading.get_ident())
        if did is not None and not _importing():
            did.append("read os.environ")
        return getattr(self._real, name)

    def __getitem__(self, key): return self.__getattr__("__getitem__")(key)
    def __contains__(self, key): return self.__getattr__("__contains__")(key)
    def __iter__(self): return self.__getattr__("__iter__")()
    def __len__(self): return self.__getattr__("__len__")()
    def __setitem__(self, key, value): self.__getattr__("__setitem__")(key, value)
    def __delitem__(self, key): self.__getattr__("__delitem__")(key)


_DOORS = [(time, name) for name in ("time", "time_ns", "strftime", "localtime", "gmtime", "mktime", "monotonic", "perf_counter")] + \
         [(random, name) for name in ("random", "randint", "choice", "shuffle", "getrandbits", "seed")] + \
         [(os, name) for name in ("getcwd", "urandom", "getpid")]


def _frozen(value: object) -> bytes | None:
    """The value's content, or None where it has none that can be compared, such as a compiled validator."""
    try:
        return marshal.dumps(value, 2)  # Version 2 writes no references, so equal values give equal bytes.
    except ValueError:
        pass
    try:
        return pickle.dumps(value)
    except Exception:  # Any object may refuse to be pickled, with any error.
        return None


def _whole(value: object, name: str) -> str:
    """The value with the type of each part, for the arguments of a kept function; an object is no value."""
    if value is None or type(value) in (str, bytes, int, float, bool, complex) or isinstance(value, (type, enum.Enum, PurePath, date, time_of_day)):
        return repr(value)
    if type(value) is tuple:
        return f"({','.join(_whole(part, name) for part in value)})"
    if type(value) is frozenset:
        return f"{{{','.join(sorted(_whole(part, name) for part in value))}}}"
    if type(value) is dict:  # the keyword arguments
        return ",".join(f"{key}={_whole(part, name)}" for key, part in sorted(value.items()))
    if dataclasses.is_dataclass(value) and type(value).__dataclass_params__.frozen:
        return f"{type(value).__qualname__}({','.join(_whole(getattr(value, field.name), name) for field in dataclasses.fields(value))})"
    raise NotPure(f"{name}: an argument is a {type(value).__qualname__}, whose state may change behind the kept answer. Expected: text, a number, "
                  "a tuple, a frozen dataclass of these. Remedy: hand in the value the function reads, or drop keep=.")


def _globals() -> dict[str, bytes]:
    """The plain values, lists, dicts and sets that the package's modules hold."""
    return {f"{module}.{name}": frozen for module, loaded in list(sys.modules.items()) if module.startswith("obs.") and module != __name__
            for name, value in list(vars(loaded).items()) if isinstance(value, (list, dict, set, int, float, str, tuple)) and not name.startswith("__")
            and (frozen := _frozen(value)) is not None}


def _outcome(function: Callable, arguments: tuple, options: dict) -> tuple[object, Exception | None]:
    try:
        return function(*arguments, **options), None
    except Exception as error:
        return None, error


def _checked(name: str, function: Callable, tool: bool) -> Callable:
    seen: set = set()

    @functools.wraps(function)
    def call(*arguments, **options):
        given, me = _frozen((arguments, options)), threading.get_ident()
        defaults = _frozen((function.__defaults__, function.__kwdefaults__))
        if len(seen) >= CHECKS or given in seen or me in _watching:
            return function(*arguments, **options)
        seen.add(given)
        found: list[str] = []
        # The first run may import and compile, which _heard leaves out; what it keeps for the others is seen in this run alone.
        held = _globals()
        saved = [(module, door, getattr(module, door)) for module, door in _DOORS]
        environment = os.environ
        if not tool:
            _watching[me] = found
        try:
            if not tool:
                for module, door, real in saved:
                    setattr(module, door, _door(f"{module.__name__}.{door}", real))
                os.environ = _Environment(environment)
            first, failed = _outcome(function, arguments, options)
            again = [_outcome(function, arguments, options) for _ in range(1 if tool else 2)]
        finally:
            _watching.pop(me, None)
            for module, door, real in saved:
                setattr(module, door, real)
            os.environ = environment
        if given is not None and _frozen((arguments, options)) != given:
            found.append("changed an argument")
        if _frozen((function.__defaults__, function.__kwdefaults__)) != defaults:
            found.append("changed a default argument")
        now = _globals()
        found += [f"changed the global {key}" for key in held if now.get(key) != held[key]]
        for other, error in again:
            if repr(error) != repr(failed) or failed is None and _differ(first, other):
                found.append("gave two answers for the same arguments")
        if found:
            raise NotPure(f"{name} is marked pure and {'; '.join(dict.fromkeys(found))}. Expected: an answer that rests on the arguments and the "
                          "installed package alone. Remedy: hand the value in as an argument, or remove the mark.")
        if failed is not None:
            raise failed
        return first
    return call


def _differ(one: object, two: object) -> bool:
    a, b = _frozen(one), _frozen(two)
    try:
        return a is not None and a != b and not one == two
    except Exception:
        return False


if _MODE == "check":
    sys.addaudithook(_heard)


# The measurement (OBS_PURE=measure): what does a function cost, and what would keeping it save?

_NOTES: dict[str, dict[str, object]] = {}


def _measured(name: str, function: Callable, keep: str | None, shared: bool) -> Callable:
    """The function with its costs noted. A kept one stays kept, so what calls it is not charged for it; a repeated
    call then counts as the mean of the others."""
    note = _NOTES[name] = {"keep": keep, "calls": 0, "body": 0.0, "again": 0.0, "hit": 0.0, "unhashable": 0, "different": 0}
    seen: dict = {}
    clock = time.perf_counter

    @functools.wraps(function)
    def call(*arguments, **options):
        note["calls"] += 1
        start = clock()
        try:
            key = functools._make_key(arguments, options, True)
            known = key in seen
        except TypeError:
            note["unhashable"] += 1
            key = _frozen((arguments, options))
            known = key in seen
        note["hit"] += clock() - start
        if known and keep:
            note["again"] += note["body"] / note["different"]
            return seen[key]
        start = clock()
        try:
            answer = function(*arguments, **options)
        finally:
            spent = clock() - start
            note["again" if known else "body"] += spent
            note["different"] += not known
        seen[key] = answer if keep else None
        if not shared and not isinstance(answer, _FIXED):
            start = clock()
            pickle.loads(pickle.dumps(answer, pickle.HIGHEST_PROTOCOL))
            note["hit"] += clock() - start
        return answer

    call.cache_clear, call.cache_info = seen.clear, lambda: None
    return call


def _write_notes() -> None:
    folder = Path(os.environ.get("OBS_PURE_NOTES", "."))
    folder.mkdir(parents=True, exist_ok=True)
    (folder / f"pure-{os.getpid()}.json").write_text(json.dumps(
        {name: note for name, note in _NOTES.items() if note["calls"]}, indent=1), encoding="utf-8")


if _MODE == "measure":
    import atexit

    atexit.register(_write_notes)
