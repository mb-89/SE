"""scripts/se_start.py, deprecated for one release (docs/upgrading.md "SE 23"): each command hands its
options to the se binary's verb of the same job and answers with its output and exit code."""
from __future__ import annotations

import importlib.util
import subprocess
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[1]
spec = importlib.util.spec_from_file_location("se_start", ROOT / "scripts" / "se_start.py")
se_start = importlib.util.module_from_spec(spec)
spec.loader.exec_module(se_start)


@pytest.mark.parametrize(("argv", "verb"), (
    (["check"], ["start-check"]),
    (["--root", "proj", "refresh"], ["refresh", "--root", "proj"]),
    (["--local", "l.toml", "--cache", "c.json", "boot", "--upgrade"], ["boot", "--local", "l.toml", "--cache", "c.json", "--upgrade"]),
    (["--root", "proj", "update"], ["update", "--root", "proj"]),
))
def test_each_deprecated_command_hands_its_options_to_the_se_binarys_verb(argv, verb, fake_processes, monkeypatch, capsys):
    monkeypatch.setattr(se_start.go_door, "binary", lambda root: "se")
    fake_processes.on("se", lambda call: subprocess.CompletedProcess(call.words, 3, f"answered {' '.join(call.words[1:])}\n", ""))
    assert se_start.main(argv) == 3
    [call] = fake_processes.calls
    assert call.words == ["se", verb[0], "--se", str(se_start.SE_ROOT), *verb[1:]]
    out, err = capsys.readouterr()
    assert out == f"answered {' '.join(call.words[1:])}\n"
    assert err.startswith(f"se_start.py {argv[-2] if argv[-1] == '--upgrade' else argv[-1]} is deprecated and goes "
                          f"in the next major release; run: se {verb[0]} --se ")


def test_every_option_and_command_says_it_is_deprecated():
    parser = se_start.build_parser()
    helps = [action.help for action in parser._actions if action.help and action.dest not in ("help",)]
    subparsers = next(action for action in parser._actions if action.dest == "command")
    helps += [choice.help for choice in subparsers._choices_actions]
    helps += [action.help for action in subparsers.choices["boot"]._actions if action.dest == "upgrade"]
    assert helps and all(text.startswith("Deprecated") for text in helps), helps
