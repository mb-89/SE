"""The one environment a test hands a child process it starts: the test's own, with its doors' fakes in place.

Reader: whoever writes an entry-point or contract test that starts a process with a changed
environment. A child gets the test process's environment (tests/conftest.py gave it the test's own
home, the git door's variable that names its fake, and none of the runner's variables), changed only
as the test names; it is never built from scratch, so no child loses a door's fake and reaches the
real thing (the flake PR #2131 fixed came from one built by hand). tests/conftest.py refuses a start
whose environment lacks the git door's variable, naming this helper.
"""

from __future__ import annotations

import os
from collections.abc import Iterable, Mapping
from pathlib import Path


def environment(changes: Mapping[str, Path | str] | None = None, *, home: Path | str | None = None,
                path: Iterable[Path | str] | None = None, unset: Iterable[str] = (),
                **variables: Path | str) -> dict[str, str]:
    """The test's environment for a child: `unset` removed, `home` as HOME (and USERPROFILE), `path`
    as the whole PATH, in order, and each of `changes` and `variables` set, as text."""
    env = dict(os.environ)  # the one copy of it a test makes
    variables = {**(changes or {}), **variables}
    for name in unset:
        env.pop(name, None)
    if home is not None:
        env["HOME"] = env["USERPROFILE"] = str(home)
    if path is not None:
        env["PATH"] = os.pathsep.join(str(entry) for entry in path)
    env.update({name: str(value) for name, value in variables.items()})
    return env
