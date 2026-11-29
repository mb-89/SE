# se:template se/python-module 1.0.0
"""The one door to SE's Go components (`components/`): a Python script asks a verb of the `se`
binary here and keeps no implementation of its own (work issue "go-port-replaces-original";
`components/ports.toml` names each port and the Python originals it retires).

Each call runs `se <verb> <lead> <flags>` through the process door, the request's JSON on its
stdin and the answer's JSON on its stdout: `se template <verb>` (scripts/template_door.py),
`se retro-due count` (scripts/retro.py `countdowns`), `se queue <command>` (scripts/work_tickets.py
`queue_status` and `queue_command`, a command line whose answer is its stdout, stderr and exit code). The binary is the session's: the one its
start named (`.se/.runtime/kern.path` of SE's checkout), else `~/.se/bin/se`, else `se` on the
PATH. Where that binary is older than the verb (it answers a usage error, exit code 2: no such
verb, or no such lead of it), or there is none, the door builds the binary from SE's own
`components/` with `go run`, so a caller never falls back to a Python original; first it asks the
next binary of that order, which may carry the verb. So it does
where the binary is older than the checkout's templates: it refuses to load them over an action, a
kind or a field key a later release added (OLDER_THAN_TREE), as a released binary does until the
release that carries them reaches the session.

Tests answer it through the process door's fake (`tests/fake_processes.py`).
"""

from __future__ import annotations

import json
import os
import shutil
import subprocess
import tomllib
from datetime import datetime, timezone
from pathlib import Path

import process_door

ROOT = Path(__file__).resolve().parents[1]


class GoDoorError(RuntimeError):
    """The component refused the request or could not answer it: its reason, as it said it."""


def clock() -> datetime:
    """The moment a request to a Go component counts to where its caller names none: now. Tests pin
    it (tests/conftest.py `go_clock`), so the request a test sends is one the component's recording
    holds (tests/go_answers.py)."""
    return datetime.now(timezone.utc)


#: What a binary older than the checkout's templates answers when it cannot load them: an action, a
#: kind or a field key it does not know (components/template/load.go), each a load error.
OLDER_THAN_TREE = ("' is none of ", " has unknown keys ", " has kind ")


def older_than_tree(stderr: str) -> bool:
    """Whether a refusal says the binary cannot load the checkout's templates, being older."""
    return any(marker in stderr for marker in OLDER_THAN_TREE) and "templates/" in stderr


def binaries(root: Path = ROOT) -> list[str]:
    """The `se` binaries the door may run, in its order: the session's (`kern.path`),
    `~/.se/bin/se`, PATH's; each once, `se` alone where none is placed."""
    try:
        named = (root / ".se" / ".runtime" / "kern.path").read_text(encoding="utf-8").strip()
    except OSError:
        named = ""
    installed = Path.home() / ".se" / "bin" / "se"
    found = [named if named and Path(named).is_file() else "", str(installed) if installed.is_file() else "",
             shutil.which("se") or ""]
    return list(dict.fromkeys(item for item in found if item)) or ["se"]


def binary(root: Path = ROOT) -> str:
    """The `se` binary the door runs first: the session's (`kern.path`), else `~/.se/bin/se`, else PATH's."""
    return binaries(root)[0]


def release_binary(root: Path = ROOT) -> str | None:
    """The `se` binary of `root`'s own release, the version its `components/release.toml` declares:
    `~/.se/bin/se-<version>`, where bootstrap.sh places a release's binary. Where it is not placed,
    `root`'s own `scripts/bootstrap.sh --release-binary` places it there (fetched from its release,
    else built with go) and links nothing, so a trial start of a release never runs an older
    installed binary that lacks a verb it needs, and never switches the machine's `~/.se/bin/se`
    before the switch is decided. None where `root` declares no release or its binary cannot be
    placed."""
    try:
        version = tomllib.loads((root / "components" / "release.toml").read_text(encoding="utf-8"))["version"]
    except (OSError, KeyError, tomllib.TOMLDecodeError):
        return None
    placed = Path.home() / ".se" / "bin" / f"se-{version}{'.exe' if os.name == 'nt' else ''}"
    script = root / "scripts" / "bootstrap.sh"
    if not placed.is_file() and script.is_file():
        try:
            process_door.run(["bash", str(script), "--release-binary"], cwd=root, capture_output=True,
                             text=True, encoding="utf-8", timeout=300)
        except (OSError, subprocess.SubprocessError):
            return None
    return str(placed) if placed.is_file() else None


def start_binary(root: Path = ROOT) -> str:
    """The binary a start of `root` runs: its own release's (`release_binary`), else the session's or
    the machine's (`binary`)."""
    return release_binary(root) or binary(root)


def completed(words: list[str], request: dict | None = None, *, root: Path = ROOT) -> subprocess.CompletedProcess:
    """The run of `se <words>`, `request`'s JSON on its stdin (none: empty), the binary chosen for the
    checkout `root`, built from SE's own `components/` where that binary is older than the call;
    GoDoorError where no binary answers."""
    data = "" if request is None else json.dumps(request)
    older, done = True, None
    for placed in binaries(root):  # the next placed binary where one is older than the call
        try:
            done = process_door.run([placed, *words], input=data,
                                    capture_output=True, text=True, encoding="utf-8")
            # older than the call: a usage error (no such verb, or no such lead of it), or templates it cannot load
            older = done.returncode == 2 or (done.returncode != 0 and older_than_tree(done.stderr or ""))
        except FileNotFoundError:
            older, done = True, None  # no se binary on this machine, as on a fresh CI runner
        if not older:
            break
    if older and (ROOT / "components" / "go.mod").is_file():
        done = process_door.run(["go", "run", "./cmd/se", *words], input=data,
                                capture_output=True, text=True, encoding="utf-8", cwd=ROOT / "components")
    if done is None:
        raise GoDoorError(f"no se binary answers se {' '.join(words[:2])}, and {ROOT} holds no components/ "
                          "to build it from; install SE's binary (docs/install.md)")
    return done


def call(words: list[str], request: dict | None = None, *, root: Path = ROOT, answered: tuple[int, ...] = (0,)
         ) -> tuple[int, str]:
    """The exit code and stdout of `se <words>` (`completed`); GoDoorError with the component's reason
    where it exits with a code `answered` does not name, or no binary answers."""
    done = completed(words, request, root=root)
    if done.returncode not in answered:
        raise GoDoorError((done.stderr or done.stdout or f"se {' '.join(words[:2])} failed").strip())
    return done.returncode, done.stdout


def ask(words: list[str], request: dict, *, root: Path = ROOT, answered: tuple[int, ...] = (0,)) -> dict:
    """The answer of `se <words>` to `request`, the binary chosen for the checkout `root`;
    GoDoorError with the component's reason where it refuses or fails."""
    return json.loads(call(words, request, root=root, answered=answered)[1])
