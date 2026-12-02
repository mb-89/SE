"""The se binary the tests that run it take (tests/conftest.py `se_binary`): setup.sh and setup.ps1
run its `stopped-hooks` (components/start); and the template engine as a shared library
(components/cmd/libse), which the process door's fake loads to answer `se template` in the test's
own process (tests/conftest.py `place_tree_builds`, tests/fake_processes.py `se_template`).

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
import tomllib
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


def library() -> Path:
    """Where the template engine's shared library of this tree is kept, beside the binary."""
    name = {"nt": "libse.dll"}.get(os.name, "libse.dylib" if sys.platform == "darwin" else "libse.so")
    return path().with_name(name)


def build(binary: Path) -> str:
    """Build `binary` with go from components/; the error where it failed, else ""."""
    return go_door.go_build(binary, "./cmd/se", root=ROOT)


def build_library(built: Path) -> str:
    """Build the shared library `built` with go and cgo from components/; the error where it
    failed, else ""."""
    return go_door.go_build(built, "./cmd/libse", "-buildmode=c-shared", root=ROOT)


def battery_bypassed() -> bool:
    """TEMP-BYPASS: whether se.toml [tests] temp_bypass is set (the owner's decision of 2 Dec 2026)."""
    settings = tomllib.loads((ROOT / "se.toml").read_text(encoding="utf-8"))
    return bool((settings.get("tests") or {}).get("temp_bypass"))


def main(argv: list[str] | None = None) -> int:
    """Place kern at its pin and build the binary and the library of this tree where they are
    missing; exit code 1 where any of it failed."""
    synced = process_door.run([sys.executable, str(ROOT / "scripts" / "se_modules.py"), "sync", se_modules.KERN],
                              cwd=ROOT, capture_output=True, text=True, check=False)
    if synced.returncode:
        print(f"se_binary: se_modules.py sync kern failed:\n{synced.stderr}{synced.stdout}", file=sys.stderr)
        return 1
    for target, make in ((path(), build), (library(), build_library)):
        if target.is_file():
            print(f"se_binary: in place: {target}")
            continue
        if error := make(target):
            if make is build_library and battery_bypassed():
                # TEMP-BYPASS: only the tests load the library, and no test runs.
                print(f"se_binary: battery bypassed, library not built: {error}", file=sys.stderr)
                continue
            print(f"se_binary: {error}", file=sys.stderr)
            return 1
        print(f"se_binary: built: {target}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
