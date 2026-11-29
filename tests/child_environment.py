"""The one builder of a child process's environment in SE's tests: the test process's own, which
tests/conftest.py set up (its home, its git door, the runner's variables cleared), with the
test's changes over it. A test never copies os.environ itself."""

from __future__ import annotations

import os
from collections.abc import Iterable, Mapping
from pathlib import Path


def environment(changes: Mapping[str, Path | str] | None = None, *, home: Path | str | None = None,
                path: Iterable[Path | str] | None = None, unset: Iterable[str] = (),
                **variables: Path | str) -> dict[str, str]:
    """The child's environment: this process's, `changes` and then `variables` set over it (a Path
    as its text), `home` its HOME (and USERPROFILE on Windows), `path` its whole PATH, in order,
    and each name of `unset` removed."""
    child = dict(os.environ)
    for name, value in {**(changes or {}), **variables}.items():
        child[name] = str(value)
    if home is not None:
        child["HOME"] = str(home)
        if os.name == "nt":
            child["USERPROFILE"] = str(home)
    if path is not None:
        child["PATH"] = os.pathsep.join(str(folder) for folder in path)
    for name in unset:
        child.pop(name, None)
    return child
