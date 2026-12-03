# se:template se/python-test 1.0.0
"""The Go library `se new repo --kind go-library` scaffolds (templates/software-go-library.md), built
and tested with Go's real toolchain, beside the suite: its package derives its Version from the
release.toml it embeds (docs/settings.md "Version copies"), so the release.toml a landing raises is
the version the built package reports, with no copy to move."""

from __future__ import annotations

import os
import shutil
import subprocess
from pathlib import Path

import pytest

import child_environment
import component_versions
import se_new

ROOT = Path(__file__).resolve().parents[1]
NAME = "se-golib"

pytestmark = pytest.mark.spawns("contract: Go's toolchain formats, vets and tests the go-library "
                                "template's scaffolded package, beside the suite")


def go(*args: str, cwd: Path) -> subprocess.CompletedProcess:
    """Go's `args` in `cwd`; it stamps no VCS status, as the folder holds no repository."""
    goflags = " ".join(filter(None, [os.environ.get("GOFLAGS", ""), "-buildvcs=false"]))
    return subprocess.run(["go", *args], cwd=cwd, capture_output=True, text=True, timeout=300,
                          env=child_environment.environment({"GOFLAGS": goflags}))


def gofmt() -> str:
    """The gofmt of the toolchain `go` runs: a Go installed as a shim (the go-bin package) puts only
    `go` on PATH, and gofmt stays in its GOROOT's bin."""
    goroot = go("env", "GOROOT", cwd=ROOT).stdout.strip()
    found = shutil.which("gofmt", path=str(Path(goroot) / "bin"))
    assert found, f"no gofmt in {goroot}"
    return found


def test_the_built_go_library_reports_the_version_its_release_toml_names(tmp_path, fake_git_door):
    files = se_new.repository_files(NAME, "go-library", se_new.KINDS["go-library"], ROOT,
                                    ("alice", "alice"))
    library = tmp_path / NAME
    for path, text in files.items():
        (library / path).parent.mkdir(parents=True, exist_ok=True)
        (library / path).write_text(text, encoding="utf-8", newline="\n")
    sources = sorted(path for path in files if path.endswith(".go"))
    package = next(path for path in sources if not path.endswith("_test.go"))[:-len(".go")]

    # gofmt -l lists nothing, as the library's own CI checks.
    listed = subprocess.run([gofmt(), "-l", *sources], cwd=library, capture_output=True, text=True,
                            timeout=60, env=child_environment.environment({}))
    assert listed.returncode == 0 and listed.stdout == "", listed.stdout + listed.stderr
    for step in (("vet", "./..."), ("test", "./...")):
        done = go(*step, cwd=library)
        assert done.returncode == 0, done.stdout + done.stderr

    # A landing raises release.toml (work_tickets.raise_release_file): the built package follows.
    release = library / "release.toml"
    release.write_text(component_versions.with_version(release.read_text(encoding="utf-8"), (0, 2, 0)),
                       encoding="utf-8", newline="\n")
    (library / "raised_test.go").write_text(
        f'package {package}_test\n\nimport (\n\t"testing"\n\n\t"{NAME}"\n)\n\n'
        f'func TestTheRaisedVersion(t *testing.T) {{\n\tif {package}.Version != "0.2.0" {{\n'
        f'\t\tt.Fatalf("Version is %s, release.toml names 0.2.0", {package}.Version)\n\t}}\n}}\n',
        encoding="utf-8", newline="\n")
    done = go("test", "-count=1", "./...", cwd=library)
    assert done.returncode == 0, done.stdout + done.stderr
