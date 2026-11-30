# se:template se/python-test 1.0.0
"""scripts/go_door.py as a command: `go_door.py <verb> <arguments>` runs `se <verb>` through the door's
choice of binary, the paths its flags name made absolute, and answers with its output and exit code."""
from __future__ import annotations

import subprocess
from pathlib import Path

import go_door
import pytest


def test_the_command_runs_the_verb_with_its_paths_absolute_and_answers_as_it(fake_processes, monkeypatch,
                                                                             capsys, tmp_path):
    monkeypatch.chdir(tmp_path)
    monkeypatch.setattr(go_door, "binaries", lambda root=None: ["se"])
    fake_processes.on("se", lambda call: subprocess.CompletedProcess(call.words, 1, "out\n", "err\n"))
    assert go_door.main(["overhaul", "check", "--repo", ".", "--se", "sub", "--json"]) == 1
    [call] = fake_processes.calls
    assert call.words == ["se", "overhaul", "check", "--repo", str(tmp_path), "--se", str(tmp_path / "sub"), "--json"]
    assert capsys.readouterr().out == "out\n"


def test_without_a_verb_the_command_says_so(capsys):
    with pytest.raises(SystemExit) as stopped:
        go_door.main([])
    assert stopped.value.code == 2 and "name the verb" in capsys.readouterr().err


def test_a_binary_older_than_the_verb_is_built_from_ses_components(fake_processes, monkeypatch, capsys):
    monkeypatch.setattr(go_door, "binaries", lambda root=None: ["se"])
    fake_processes.on("se", lambda call: subprocess.CompletedProcess(call.words, 2, "", "unknown verb\n"))
    fake_processes.on("go", lambda call: subprocess.CompletedProcess(call.words, 0, "passed\n", ""))
    assert go_door.main(["overhaul", "check", "--repo", "/abs"]) == 0
    assert fake_processes.calls[-1].words == ["go", "run", "./cmd/se", "overhaul", "check", "--repo", str(Path("/abs").resolve())]
    assert capsys.readouterr().out == "passed\n"
