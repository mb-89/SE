"""The run form of SE's scripts (`scripts/se_script.py` RUN, `command_line`): from a project's
checkout that is itself a Python project, it neither syncs that project nor writes into it."""

from __future__ import annotations

import os
import shlex
import subprocess
import sys
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "scripts"))

import se_script  # noqa: E402

SCRIPT = ROOT / "scripts" / "work_tickets.py"


def snapshot(folder: Path) -> dict[str, bytes]:
    """Every file under `folder`, by its relative path, with its bytes."""
    return {path.relative_to(folder).as_posix(): path.read_bytes()
            for path in sorted(folder.rglob("*")) if path.is_file()}


def test_the_command_line_runs_the_script_in_no_project() -> None:
    line = se_script.command_line("/se/scripts/work_tickets.py", "sync", "--worktree", ".")
    assert line == "uv run --no-project python /se/scripts/work_tickets.py sync --worktree ."
    assert se_script.command_line("<se>/scripts/<name>.py") == "uv run --no-project python <se>/scripts/<name>.py"


@pytest.mark.spawns("contract: uv, SE's run form run from a Python project's checkout leaves it untouched")
def test_an_se_script_run_from_a_python_project_leaves_its_checkout_untouched(tmp_path: Path) -> None:
    """The se-pylib case: SE's script run through uv with the project of the working directory, a
    Python project, synced it and wrote an untracked `uv.lock` (and `.venv`) there, which the next
    merge refused as unknown files."""
    project = tmp_path / "project"
    project.mkdir()
    (project / "pyproject.toml").write_text(
        '[project]\nname = "project"\nversion = "0.1.0"\nrequires-python = ">=3.11"\ndependencies = []\n',
        encoding="utf-8")
    before = snapshot(project)
    result = subprocess.run(shlex.split(se_script.command_line(SCRIPT, "--help"), posix=os.name != "nt"), cwd=project,
                            capture_output=True, text=True, check=False)
    assert result.returncode == 0, result.stdout + result.stderr
    assert "usage: work_tickets.py" in result.stdout
    assert snapshot(project) == before
    assert not (project / ".venv").exists()
