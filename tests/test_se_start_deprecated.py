"""scripts/se_start.py, deprecated for one release (docs/upgrading.md "SE 24"): each command hands its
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
    monkeypatch.setattr(se_start._load("go_door"), "start_binary", lambda root=None: "se")
    fake_processes.on("se", lambda call: subprocess.CompletedProcess(call.words, 3, f"answered {' '.join(call.words[1:])}\n", ""))
    assert se_start.main(argv) == 3
    [call] = fake_processes.calls
    assert call.words == ["se", verb[0], "--se", str(se_start.SE_ROOT), *verb[1:]]
    out, err = capsys.readouterr()
    assert out == f"answered {' '.join(call.words[1:])}\n"
    assert err.startswith(f"se_start.py {argv[-2] if argv[-1] == '--upgrade' else argv[-1]} is deprecated and goes "
                          f"in the next major release; run: se {verb[0]} --se ")


def test_a_released_ses_trial_start_of_this_release_answers_through_the_releases_own_binary(fake_processes, monkeypatch,
                                                                                       capsys, tmp_path):
    """SE 20 to 23 accept a new release only where its `se_start.py --cache <file> --root <project> status
    --offline` exits 0 with `SE <version> started` (v21.0.0's `_starts`): the release's own binary
    (go_door.start_binary, never the machine's installed `se`) answers it with its start-status."""
    asked = []
    monkeypatch.setattr(se_start._load("go_door"), "start_binary", lambda root=None: asked.append(root) or "se-9.9.9")
    fake_processes.on("se-9.9.9", lambda call: subprocess.CompletedProcess(call.words, 0, "SE 9.9.9 started\n", ""))
    cache, project = tmp_path / "cache.json", tmp_path / "project"
    assert se_start.main(["--cache", str(cache), "--root", str(project), "status", "--offline"]) == 0
    assert asked == [se_start.SE_ROOT]
    [call] = fake_processes.calls
    assert call.words == ["se-9.9.9", "start-status", "--se", str(se_start.SE_ROOT), "--root", str(project),
                          "--cache", str(cache), "--offline"]
    out, err = capsys.readouterr()
    assert "SE 9.9.9 started" in out
    assert err.startswith("se_start.py status is deprecated and stays only while released SEs trial-start through it")


# The trial start each supported older release runs against a new release's tree (docs/upgrading.md
# "SE 24"): SE 20 and 21's `_starts`, with and without a project; SE 22 and 23 run their own binary's
# `start-status` on the tree instead, whose options `components/cmd/se/start.go` keeps.
TRIALS = {"SE 20 and 21, with a project": ["--cache", "{cache}", "--root", "{project}", "status", "--offline"],
          "SE 20 and 21, without one": ["--cache", "{cache}", "status", "--offline"]}


@pytest.mark.parametrize("release", sorted(TRIALS))
def test_each_supported_releases_trial_start_runs_against_this_tree(release, fake_processes, monkeypatch, capsys,
                                                                     tmp_path):
    monkeypatch.setattr(se_start._load("go_door"), "start_binary", lambda root=None: "se-9.9.9")
    fake_processes.on("se-9.9.9", lambda call: subprocess.CompletedProcess(call.words, 0, "SE 9.9.9 started\n", ""))
    argv = [word.format(cache=tmp_path / "cache.json", project=tmp_path / "project") for word in TRIALS[release]]
    assert se_start.main(argv) == 0
    assert "SE 9.9.9 started" in capsys.readouterr().out
    [call] = fake_processes.calls
    assert call.words[:4] == ["se-9.9.9", "start-status", "--se", str(se_start.SE_ROOT)] and "--offline" in call.words


def test_status_hands_every_option_of_the_greeting_to_start_status(fake_processes, monkeypatch):
    monkeypatch.setattr(se_start._load("go_door"), "start_binary", lambda root=None: "se")
    fake_processes.on("se", lambda call: subprocess.CompletedProcess(call.words, 0, "", ""))
    assert se_start.main(["status", "--hook", "--host", "copilot", "--note", "a", "--note", "b",
                          "--kern-failed", "why"]) == 0
    [call] = fake_processes.calls
    assert call.words == ["se", "start-status", "--se", str(se_start.SE_ROOT), "--kern-failed", "why", "--hook",
                          "--host", "copilot", "--note", "a", "--note", "b"]


def test_every_option_and_command_says_it_is_deprecated():
    parser = se_start.build_parser()
    helps = [action.help for action in parser._actions if action.help and action.dest not in ("help",)]
    subparsers = next(action for action in parser._actions if action.dest == "command")
    helps += [choice.help for choice in subparsers._choices_actions]
    helps += [action.help for action in subparsers.choices["boot"]._actions if action.dest == "upgrade"]
    helps += [action.help for action in subparsers.choices["status"]._actions if action.dest != "help"]
    assert helps and all(text.startswith("Deprecated") for text in helps), helps
