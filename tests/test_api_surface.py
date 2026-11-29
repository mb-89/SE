"""SE's own surface and its release proof (scripts/api_surface.py, docs/modules.md "SE's own surface")."""

from __future__ import annotations

import sys
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "scripts"))

import api_surface  # noqa: E402
import git_door  # noqa: E402

pytestmark = pytest.mark.usefixtures("fake_git_door")

SCRIPT = '''
import argparse
parser = argparse.ArgumentParser()
parser.add_argument("--root", help="the checkout")
commands = parser.add_subparsers()
commands.add_parser("sync", help="place each component")
old = commands.add_parser("old", help="Deprecated: use sync")
old.add_argument("--quiet", help="say " "less")
old.add_argument("names", nargs="*")
commands.add_parser(NAME)
'''


def test_the_surface_is_each_literal_command_and_option_and_a_help_starting_deprecated_marks_it():
    assert api_surface.script_surface(SCRIPT) == {"--root": False, "sync": False, "old": True, "--quiet": False}


def test_ses_surface_file_matches_its_scripts():
    """The committed file is what `write` writes from this checkout's code."""
    assert (ROOT / api_surface.SURFACE).read_text(encoding="utf-8") == api_surface.text(api_surface.surface(ROOT))
    assert "candidate" in api_surface.surface(ROOT)["se_modules.py"]


BASE = {"se_modules.py": {"sync": False, "old": True, "--quiet": False}}


def test_a_removal_needs_its_deprecation_at_the_base_and_its_breaking_line():
    assert api_surface.refusals(BASE, BASE, None) == []
    current = {"se_modules.py": {"sync": False}}
    refused = api_surface.refusals(BASE, current, None)
    assert refused == ["se_modules.py --quiet: removed without being marked deprecated first; keep it, its help "
                       "starting with \"Deprecated\", for one release before it goes"]
    with_old = {"se_modules.py": {"sync": False, "--quiet": False}}
    assert api_surface.refusals(BASE, with_old, None) == [], "a deprecated entry may go"
    [line] = api_surface.refusals(BASE, with_old, "## Removed\n\nNone\n")
    assert "se_modules.py old: removed, and the field report names no `**Breaking:** se_modules.py old` line" in line
    assert api_surface.refusals(BASE, with_old, "- **Breaking:** `se_modules.py old`, replaced by sync\n") == []
    assert api_surface.refusals(BASE, {}, "**Breaking:** se_modules.py old")[0].startswith("se_modules.py --quiet")


def checkout(tmp_path: Path, script: str) -> Path:
    root = tmp_path / "se"
    (root / "scripts").mkdir(parents=True)
    (root / "scripts" / "tool.py").write_text(script, encoding="utf-8")
    return root


def commit_all(root: Path) -> None:
    for arguments in (("add", "-A"), ("-c", "user.name=alice", "-c", "user.email=alice@example.com",
                                      "commit", "-q", "-m", "surface")):
        assert git_door.run(*arguments, root=root).returncode == 0


def test_write_then_check_against_a_base_refuses_an_undeprecated_removal(tmp_path, capsys):
    root = checkout(tmp_path, SCRIPT)
    assert git_door.run("init", "-q", str(root)).returncode == 0
    assert api_surface.main(["--root", str(root), "check"]) == 1
    assert "differs from the scripts' code: run uv run python scripts/api_surface.py write" in capsys.readouterr().err
    commit_all(root)
    assert api_surface.main(["--root", str(root), "write"]) == 0
    assert api_surface.main(["--root", str(root), "check", "--base", "HEAD"]) == 0
    assert "HEAD holds no scripts/api-surface.toml; nothing to diff" in capsys.readouterr().out
    commit_all(root)
    (root / "scripts" / "tool.py").write_text(SCRIPT.replace('old.add_argument("--quiet", help="say " "less")\n', ""),
                                              encoding="utf-8")
    assert api_surface.main(["--root", str(root), "write"]) == 0
    assert api_surface.main(["--root", str(root), "check", "--base", "HEAD"]) == 1
    assert "tool.py --quiet: removed without being marked deprecated first" in capsys.readouterr().err
    (root / "scripts" / "tool.py").write_text(SCRIPT.replace('commands.add_parser("sync", help="place each component")\n'
                                                             'old = ', 'old = '), encoding="utf-8")
    assert api_surface.main(["--root", str(root), "write"]) == 0
    report = tmp_path / "report.md"
    report.write_text("**Breaking:** tool.py sync\n", encoding="utf-8")
    assert api_surface.main(["--root", str(root), "check", "--base", "HEAD", "--report", str(report)]) == 1
    assert "tool.py sync: removed without being marked deprecated first" in capsys.readouterr().err
    (root / "scripts" / "tool.py").write_text(SCRIPT.replace('old = commands.add_parser("old", help="Deprecated: use sync")\n'
                                                             'old.add_argument', 'commands.add_argument'), encoding="utf-8")
    assert api_surface.main(["--root", str(root), "write"]) == 0
    assert "old" not in api_surface.surface(root)["tool.py"]
    report.write_text("**Breaking:** tool.py old\n", encoding="utf-8")
    assert api_surface.main(["--root", str(root), "check", "--base", "HEAD", "--report", str(report)]) == 0
    assert "no removal from SE's surface is refused against HEAD" in capsys.readouterr().out
