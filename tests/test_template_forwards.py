# se:template se/python-test 1.0.0
"""The deprecated template scripts, scripts/templates.py and scripts/se_templates.py: each command
forwards to the Go engine's `se templates` with its arguments (docs/templating.md "Templates"),
answered here by the engine itself in the test's process (tests/fake_processes.py `se_template`)."""

from __future__ import annotations

import re
from pathlib import Path

import process_door

ROOT = Path(__file__).resolve().parents[1]


def forwarded(script: str, *words: str):
    return process_door.run(["uv", "run", "--no-project", "python", str(ROOT / "scripts" / script), *words],
                            capture_output=True, text=True, encoding="utf-8")


def test_templates_py_forwards_each_command_to_its_go_command(fake_processes):
    done = forwarded("templates.py", "list", "--owned", "--se", str(ROOT), "--tree")
    assert done.returncode == 0 and "scripts/*.py: python-script" in done.stdout
    assert "templates.py is deprecated and goes in the next major release; run: se templates list --owned --se" in done.stderr
    done = forwarded("templates.py", "draft", "work", "--se", str(ROOT), "--tree")
    assert done.returncode == 0 and "\n## Goal\n" in done.stdout


def test_se_templates_py_forwards_each_command_to_its_go_command_and_mode(fake_processes, fake_git_door, tmp_path):
    done = forwarded("se_templates.py", "check", "work", "--body", "<!-- se:fleet -->\n## Goal\n\nA thing.\n",
                     "--se", str(ROOT), "--tree", "--worktree", str(tmp_path))
    assert "se_templates.py is deprecated and goes in the next major release; run: se templates check --filing work" in done.stderr
    assert done.returncode == 0 and re.match(r"refused: \d+ findings\n", done.stdout)
    assert "\n  Situation: missing: write `## Situation`" in done.stdout


def test_an_unknown_command_is_a_usage_error_and_runs_nothing(fake_processes, capsys):
    done = forwarded("se_templates.py", "scaffold")
    assert done.returncode == 2 and "invalid choice" in done.stderr
