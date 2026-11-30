"""The se binary the tests that run it take (tests/conftest.py `se_binary`): setup.sh and setup.ps1
run its `stopped-hooks` (components/start); and the template engine as a shared library
(components/cmd/libse), which the process door's fake loads to answer `se template` in the test's
own process (tests/conftest.py `place_template_engine`, tests/fake_processes.py `se_template`).

Both are built from components/ once per tree and kept in `.se/.runtime/test-se/<build key>`, so a
later run of the same tree builds nothing. `uv run python tests/se_binary.py` places kern at its pin
and builds them: the complete suite's setup (se.toml `[tests] setup`), which the suite's budget does
not count, so no budgeted test waits for a cold Go build.
"""

from __future__ import annotations

import hashlib
import os
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "scripts"))

import process_door  # noqa: E402
import se_modules  # noqa: E402

KERN = se_modules.kern_dir(ROOT)


def key() -> str:
    """What the binary is built from: every Go source, go.mod and go.sum under components/ but its
    tests and testdata, and kern's commit, as one digest."""
    digest = hashlib.sha256()
    components = ROOT / "components"
    for path in sorted(components.rglob("*")):
        name = path.relative_to(components).as_posix()
        if (path.is_file() and not name.endswith("_test.go") and "/testdata/" not in f"/{name}"
                and path.suffix in (".go", ".mod", ".sum")):
            digest.update(name.encode() + b"\0" + path.read_bytes() + b"\0")
    try:
        digest.update((KERN / ".git" / "HEAD").read_bytes())
    except OSError:
        pass
    return digest.hexdigest()[:16]


def path() -> Path:
    """Where the binary of this tree is kept."""
    return ROOT / ".se" / ".runtime" / "test-se" / key() / ("se.exe" if os.name == "nt" else "se")


def library() -> Path:
    """Where the template engine's shared library of this tree is kept, beside the binary."""
    name = {"nt": "libse.dll"}.get(os.name, "libse.dylib" if sys.platform == "darwin" else "libse.so")
    return path().with_name(name)


def build(binary: Path) -> str:
    """Build `binary` with go from components/; the error where it failed, else ""."""
    return go_build(binary, "./cmd/se")


def build_library(built: Path) -> str:
    """Build the shared library `built` with go and cgo from components/; the error where it
    failed, else ""."""
    return go_build(built, "./cmd/libse", "-buildmode=c-shared")


def go_build(target: Path, package: str, *flags: str) -> str:
    part = target.with_name(f"part{os.getpid()}-{target.name}")
    part.parent.mkdir(parents=True, exist_ok=True)
    built = process_door.run(["go", "build", *flags, "-o", str(part), package], cwd=ROOT / "components",
                             capture_output=True, text=True, check=False)
    if built.returncode:
        return f"go build {package} failed:\n{built.stderr}"
    part.replace(target)
    part.with_suffix(".h").unlink(missing_ok=True)  # the C header c-shared writes beside it
    return ""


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
            print(f"se_binary: {error}", file=sys.stderr)
            return 1
        print(f"se_binary: built: {target}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
