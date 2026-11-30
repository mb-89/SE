# se:template se/python-test 1.0.0
"""scripts/overhaul.py, deprecated for one release (docs/upgrading.md "SE 25"): `facts`, `check` and
`coverage` hand their options to the se binary's `se overhaul` (components/overhaul), and `new`,
`read`, `deck` and `file` to retro.py's overhaul commands, each answering with that command's output
and exit code."""
from __future__ import annotations

import importlib.util
import subprocess
from pathlib import Path

import pytest

import retro

ROOT = Path(__file__).resolve().parents[1]
spec = importlib.util.spec_from_file_location("overhaul", ROOT / "scripts" / "overhaul.py")
overhaul = importlib.util.module_from_spec(spec)
spec.loader.exec_module(overhaul)


@pytest.mark.parametrize("argv", (["facts", "--repo", "proj", "--json"], ["check", "--repo", "proj"],
                                  ["coverage", "--repo", "proj", "--source", "src"]))
def test_the_go_commands_hand_their_options_to_se_overhaul(argv, fake_processes, monkeypatch, capsys):
    monkeypatch.setattr(overhaul._load("go_door"), "binary", lambda root=None: "se")
    fake_processes.on("se", lambda call: subprocess.CompletedProcess(call.words, 1, "answered\n", "refused\n"))
    assert overhaul.main(argv) == 1
    [call] = fake_processes.calls
    assert call.words == ["se", "overhaul", *argv, "--se", str(overhaul.SE_ROOT)]
    out, err = capsys.readouterr()
    assert out == "answered\n"
    assert err.startswith(f"overhaul.py {argv[0]} is deprecated and goes in the next major release; run: se overhaul {argv[0]}")
    assert err.endswith("refused\n")


@pytest.mark.parametrize("argv", (["new", "--repo", "o/r"], ["read", "50", "--out", "d.md", "--json"],
                                  ["deck", "50", "--draft", "d.md", "--destination", "o.html"],
                                  ["file", "50", "--draft", "d.md", "--worktree", "w"]))
def test_the_run_commands_hand_their_options_to_retros_overhaul_commands(argv, monkeypatch, capsys):
    asked = []
    monkeypatch.setattr(retro, "main", lambda arguments: asked.append(arguments) or 4)
    assert overhaul.main(argv) == 4
    assert asked == [[f"overhaul-{argv[0]}", *argv[1:]]]
    assert capsys.readouterr().err == (f"overhaul.py {argv[0]} is deprecated and goes in the next major release; "
                                       f"run: retro.py overhaul-{argv[0]}\n")


def test_every_option_is_marked_deprecated_for_the_api_surface():
    import api_surface
    entries = api_surface.script_surface((ROOT / "scripts" / "overhaul.py").read_text(encoding="utf-8"))
    assert entries and all(entries.values()), [name for name, deprecated in entries.items() if not deprecated]
