"""The se binary the tests that run it take (tests/conftest.py `se_binary`): setup.sh and setup.ps1
run its `stopped-hooks` (components/start); and the template engine's host (components/cmd/engine-host),
which the process door's fake starts once per test process to answer `se template` over a pipe
(tests/conftest.py `place_tree_builds`, tests/fake_processes.py `se_template`). Both are plain Go.

Both are built from components/ once per tree and kept in the folder of its build key, the binary
where SE's door runs it in SE's own checkout (scripts/go_door.py `tree_path`), so a later run of
the same tree builds nothing and every test that runs `se` runs the binary the door runs. `uv run
python tests/se_binary.py` places kern at its pin and builds them: the complete suite's setup
(se.toml `[tests] setup`), which the suite's budget does not count, so no budgeted test waits for a
cold Go build.
"""

from __future__ import annotations

import os
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "scripts"))

import go_door  # noqa: E402
import process_door  # noqa: E402
import se_modules  # noqa: E402


def path() -> Path:
    """Where the binary of this tree is kept, the one SE's door runs in SE's own checkout
    (scripts/go_door.py `tree_path`)."""
    return go_door.tree_path(ROOT)


def engine_host() -> Path:
    """Where the template engine's host of this tree is kept, beside the binary."""
    return path().with_name("engine-host.exe" if os.name == "nt" else "engine-host")


def build(binary: Path) -> str:
    """Build `binary` with go from components/; the error where it failed, else ""."""
    return go_door.go_build(binary, "./cmd/se", root=ROOT)


def build_engine_host(built: Path) -> str:
    """Build the engine's host `built` with go from components/; the error where it failed, else ""."""
    return go_door.go_build(built, "./cmd/engine-host", root=ROOT)


def main(argv: list[str] | None = None) -> int:
    """Place kern at its pin and build the binary and the engine's host of this tree where they are
    missing; exit code 1 where any of it failed."""
    try:
        candidate = se_modules.candidate_placed(ROOT, se_modules.KERN)
    except se_modules.ModuleError as error:
        print(f"se_binary: {error}", file=sys.stderr)
        return 1
    if not candidate:
        synced = process_door.run([sys.executable, str(ROOT / "scripts" / "se_modules.py"), "sync", se_modules.KERN],
                                  cwd=ROOT, capture_output=True, text=True, check=False)
        if synced.returncode:
            print(f"se_binary: se_modules.py sync kern failed:\n{synced.stderr}{synced.stdout}", file=sys.stderr)
            return 1
    for target, make in ((path(), build), (engine_host(), build_engine_host)):
        if target.is_file():
            print(f"se_binary: in place: {target}")
            continue
        if error := make(target):
            print(f"se_binary: {error}", file=sys.stderr)
            return 1
        print(f"se_binary: built: {target}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
