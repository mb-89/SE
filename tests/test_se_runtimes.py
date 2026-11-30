"""The machine door of the runtime check (scripts/se_runtimes.py), held to the fake the start's tests
use (tests/test_start_components.py, `SE_RUNTIMES=fake:`): the real probe reads a runtime's version
from its own command. Its RUNME runs here behind the shell door's fake; RUNME.sh's one entry-point
test (tests/test_runme.py) holds the same check to the real RUNME.sh.
"""
from __future__ import annotations

import platform
import sys
from pathlib import Path

import pytest
import se_runtimes

ROOT = Path(__file__).resolve().parents[1]


@pytest.mark.spawns("contract: se_runtimes.Machine.version, the machine door's probe, runs the runtime's own "
                    "command (python --version) that the start's fake machine stands in for")
def test_the_probe_reads_a_runtimes_version_from_its_own_command():
    machine = se_runtimes.Machine(path=str(Path(sys.executable).parent))

    assert machine.version("python") == platform.python_version()
    assert se_runtimes.Machine(path="").version("python") is None, "none on PATH: missing"


def app_root(tmp_path: Path, *entries: str) -> Path:
    root = tmp_path / "app"
    root.mkdir()
    (root / "RUNME.sh").write_text("#!/bin/sh\n", encoding="utf-8", newline="\n")
    (root / "se.toml").write_text(se_runtimes.runme_settings(list(entries)), encoding="utf-8", newline="\n")
    return root


@pytest.mark.skipif(sys.platform == "win32", reason="the node got is a file without .exe, which Windows does "
                    "not find as a command")
def test_runme_gets_a_missing_runtime_from_the_entries_the_check_writes(tmp_path, fake_shell, fake_processes,
                                                                    monkeypatch):
    """The door runs RUNME.sh, copied beside the se.toml the check wrote, in sh with no input; the
    probe then asks the node it got, on the root's `path` entries."""
    monkeypatch.setenv("PATH", "")  # no node of the machine answers
    root = app_root(tmp_path, "path runtimes", "get node unix make-node", "run true")
    ran = []

    def runme(invocation):
        folder = Path(invocation.words[1]).parent
        ran.append((invocation.words[0], Path(invocation.words[1]).name, invocation.options.get("stdin"),
                    se_runtimes.runme_lines(folder)))
        (root / "runtimes").mkdir()
        (root / "runtimes" / "node").write_text("", encoding="utf-8")
        (root / "runtimes" / "node").chmod(0o755)
        return ""
    fake_shell.on("sh", runme)
    fake_processes.on("node", lambda invocation: "v20.11.1\n")
    needs = [se_runtimes.Need("node", "^20", ("app", "lib"))]

    said = se_runtimes.check(root, needs, se_runtimes.machine({}, root))

    assert said == ["runtime node 20.11.1: got through RUNME (for app -> lib)"]
    assert [(sh, name, stdin) for sh, name, stdin, _ in ran] == [("sh", "RUNME.sh", se_runtimes.subprocess.DEVNULL)]
    written = ran[0][3]
    assert written[0] == f"path {(root / 'runtimes').as_posix()}" and written[-1] == "run true"
    assert f"get node unix cd {root.as_posix()} && make-node" in written, "a command way runs in the root"
    assert (root / se_runtimes.GET_DIR / "RUNME.sh").is_file(), "RUNME.sh is copied beside the se.toml"


def test_runmes_own_remedy_names_a_runtime_it_could_not_get(tmp_path, fake_shell):
    """RUNME's last line is the remedy the refusal names, its `RUNME: ` dropped."""
    root = app_root(tmp_path, "get node unix exit 3", "run true")
    fake_shell.on("sh", lambda invocation: se_runtimes.subprocess.CompletedProcess(
        invocation.argv, 1, "", f"RUNME: installing node: x\nRUNME: node is missing; run: cd {root.as_posix()} && "
                                "exit 3\n"))

    with pytest.raises(se_runtimes.ModuleError) as refused:
        se_runtimes.check(root, [se_runtimes.Need("node", "^20", ("app",))], se_runtimes.Machine(path=""))

    assert str(refused.value).splitlines()[1] == "  node ^20 (for app): missing; RUNME could not get it: node is " \
                                                 f"missing; run: cd {root.as_posix()} && exit 3"


def test_without_runme_sh_the_door_says_none_gets_it(tmp_path):
    root = tmp_path / "app"
    root.mkdir()
    assert se_runtimes.Machine(path="").runme(root, tmp_path) == (2, f"no RUNME.sh in {root} gets it")


def test_the_entries_it_writes_read_back_as_written_and_a_wrong_shape_refuses(tmp_path):
    """runme_settings writes each entry as a string RUNME reads (RUNME.sh's header): a literal one, or
    a basic one escaping only backslash and quote where the entry holds a quote; runme_lines reads
    them back, and refuses `lines` of another shape, naming the file."""
    entries = ["run x 'a' \\ \"b\"", 'need "q" command q', "path ~/bin"]
    (tmp_path / "se.toml").write_text(se_runtimes.runme_settings(entries), encoding="utf-8")
    assert se_runtimes.runme_lines(tmp_path) == entries
    assert "    'path ~/bin',\n" in (tmp_path / "se.toml").read_text(encoding="utf-8")
    assert se_runtimes.runme_lines(tmp_path / "none") == []
    (tmp_path / "se.toml").write_text("[runme]\nlines = 'run x'\n", encoding="utf-8")
    with pytest.raises(se_runtimes.ModuleError, match=r"se\.toml: \[runme\] lines must be a list of strings"):
        se_runtimes.runme_lines(tmp_path)
