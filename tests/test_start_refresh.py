"""The update at the session's start (docs/start.md "Start and refresh"): an installed SE one release behind
moves to the newest release in the same start, and the core starts from the moved tree's pins; a
remote that cannot be read starts the session with the SE it has, in one line.

The real bootstrap.sh, its git the door's fake behind a state file (`shared_fake_git`); the se
binary is a fake that logs its calls, moves SE as the Go update does and greets with the version
of the SE it is given, as the Go greeting does (components/start, tested there).
"""
from __future__ import annotations

import json
import os
import shutil
import subprocess
import sys
from pathlib import Path

import pytest
import fake_git
import git_door
from shell_paths import BASH, WINDOWS, sh

ROOT = Path(__file__).resolve().parents[1]
pytestmark = pytest.mark.skipif(BASH is None or shutil.which("uv") is None,
                                reason="bootstrap.sh runs in bash and runs SE's scripts through uv")
# What an installed SE's start reads: its scripts, its manifest and release pins (kern's among them,
# components/go.mod), its layout; its se.lock is a local cache, never committed (kern_at_its_lock).
TREE = ("scripts", "se.toml", ".claude-plugin", "agents", "skills", "components/release.toml",
        "components/go.mod", ".gitignore")
# The greeting of the fake se binary below: SE's version from the se.toml of `--se`, and the
# notes for the session.
GREET = """import json, sys, tomllib
from pathlib import Path
args = sys.argv[2:]
se = Path(args[args.index("--se") + 1])
notes = [args[i + 1] for i, word in enumerate(args) if word == "--note"]
first = "SE " + tomllib.loads((se / "se.toml").read_text(encoding="utf-8"))["project"]["version"] + " started"
context = "\\n".join([first, "", "For the session, not part of the report:", *notes, ""])
print(json.dumps({"systemMessage": first, "hookSpecificOutput": {"additionalContext": context}}))
"""

# The se binary: it logs its calls; its `start-update` moves the installed SE (`--se`) to v5.0.1
# as the Go update does (components/start, tested there), through the git door, and fails open
# where origin cannot be read; its `start-status --hook` greets with the version of the SE it is
# given (`--se`), the notes handed to the session.
FAKE_SE = """#!/bin/sh
if [ "$1" = start-status ]; then exec "@PYTHON@" - "$@" <<'GREET'
@GREET@GREET
fi
if [ "$1" = start-update ]; then
  cd "$3" || exit 1
  if ! "@PYTHON@" scripts/git_door.py fetch --quiet origin refs/tags/v5.0.1:refs/tags/v5.0.1 >/dev/null 2>&1; then
    echo "Update at start: SE: cannot reach $("@PYTHON@" scripts/git_door.py remote get-url origin)"
    exit 1
  fi
  "@PYTHON@" scripts/git_door.py -c advice.detachedHead=false checkout --quiet --detach v5.0.1 || exit 1
  echo "Update at start: SE: 5.0.0 -> v5.0.1 ($(pwd))"
  exit 0
fi
input=""
[ "$1" = hook ] && input=" <<$(cat)"
name="${0##*/}"
echo "${name%.exe} $*$input" >> "$HOME/calls"
exit 0
""".replace("@PYTHON@", sh(Path(sys.executable))).replace("@GREET@", GREET)
START = '{"session_id":"s1","hook_event_name":"SessionStart"}'
# The update at start is bootstrap.sh's: it runs the se binary's start-update and, where SE moved, runs
# itself again from the moved tree, whose pins the core starts from. That re-run is shell, so
# these run the hook as a process; the binary's own update is tested in Go
# (components/start/startupdate_test.go).
REFRESH = pytest.mark.spawns("shell: scripts/bootstrap.sh runs the se binary's start-update and "
                             "re-runs itself from the moved tree, run only as a process")


def git(cwd: Path, *args: str) -> str:
    result = git_door.run(*args, root=cwd)
    assert result.returncode == 0, result.stderr
    return result.stdout.strip()


def tag_at_head(repo: Path) -> str:
    """The release tag HEAD carries."""
    return git(repo, "tag", "--points-at", "HEAD", "--list", "v*")


def release(origin: Path, version: str, binary: str) -> None:
    """Commit SE at `version` with its se binary pinned at `binary`, and tag it v<version>."""
    manifest = origin / "se.toml"
    text = manifest.read_text(encoding="utf-8")
    old = next(line for line in text.splitlines() if line.startswith("version = "))
    manifest.write_text(text.replace(old, f'version = "{version}"', 1), encoding="utf-8", newline="\n")
    pins = origin / "components" / "release.toml"
    text = pins.read_text(encoding="utf-8")
    old = next(line for line in text.splitlines() if line.startswith("version = "))
    pins.write_text(text.replace(old, f'version = "{binary}"', 1), encoding="utf-8", newline="\n")
    git(origin, "add", "-A")
    git(origin, "-c", "user.name=alice", "-c", "user.email=alice@example.com", "commit", "-q", "-m", f"v{version}")
    git(origin, "tag", f"v{version}")


@pytest.fixture
def behind(tmp_path, shared_fake_git):
    """SE's origin at 5.0.1 (binary se 0.2.0) and a plugin install cloned from it at 5.0.0 (se 0.1.0),
    as a cloud environment's cached setup script left it: one release behind."""
    origin = fake_git.init(tmp_path / "origin", "-b", "main")
    for name in TREE:
        source, target = ROOT / name, origin / name
        target.parent.mkdir(parents=True, exist_ok=True)
        if source.is_dir():
            shutil.copytree(source, target, ignore=shutil.ignore_patterns("__pycache__"))
        else:
            shutil.copy2(source, target)
    release(origin, "5.0.0", "0.1.0")
    home = tmp_path / "home"
    plugin = fake_git.clone(origin.as_uri(), home / ".claude" / "skills" / "se", "--depth", "1")
    release(origin, "5.0.1", "0.2.0")
    kern_at_its_lock(plugin)
    project = tmp_path / "project"
    project.mkdir()
    (project / ".git").mkdir()  # a checkout: the start's core step runs only inside one
    (project / "se.toml").write_text('[project]\nversion = "1.0.0"\n', encoding="utf-8", newline="\n")
    for binary in ("0.1.0", "0.2.0"):
        fake = home / ".se" / "bin" / f"se-{binary}{'.exe' if WINDOWS else ''}"
        fake.parent.mkdir(parents=True, exist_ok=True)
        fake.write_text(FAKE_SE, encoding="utf-8", newline="\n")
        fake.chmod(0o755)
    return home, plugin, project, tmp_path


def kern_at_its_lock(se: Path) -> None:
    """The installed SE's kern clone at the commit its local cache se.lock records, as an earlier
    start left both (docs/modules.md "The lock"), so the start places nothing (bootstrap.sh
    kern_place reads its HEAD file). The cache is this checkout's, which the suite's setup wrote."""
    import tomllib
    lock = (ROOT / "se.lock").read_text(encoding="utf-8")
    (se / "se.lock").write_text(lock, encoding="utf-8", newline="\n")
    ref = tomllib.loads(lock)["components"]["kern"]["ref"]
    head = se / ".se" / "modules" / "kern" / ".git" / "HEAD"
    head.parent.mkdir(parents=True)
    head.write_text(f"{ref}\n", encoding="utf-8", newline="\n")


def start(home: Path, plugin: Path, project: Path, base: Path) -> dict:
    """The plugin's SessionStart hook, as Claude Code runs it: its greeting's JSON."""
    env = {**os.environ, "HOME": str(home), "USERPROFILE": str(home), "CLAUDE_PROJECT_DIR": sh(project),
           "SE_START_CACHE": str(base / "start-check.json"), "SE_METRICS": str(base / "metrics.jsonl")}
    env.pop("SE_START_REFRESHED", None)
    env.pop("CLAUDE_ENV_FILE", None)
    result = subprocess.run([BASH, sh(plugin / "scripts" / "bootstrap.sh"), "--hook"], env=env, input=START,
                            capture_output=True, text=True, timeout=120)
    assert result.returncode == 0, result.stdout + result.stderr
    return json.loads(result.stdout)


def report(data: dict) -> list[str]:
    """The start report the person sees, from its first line on."""
    return data["systemMessage"].splitlines()


def calls(home: Path) -> list[str]:
    """The core's start and the session's start handed to it, by binary (the greeting also asks
    its status)."""
    log = home / "calls"
    lines = log.read_text(encoding="utf-8").splitlines() if log.exists() else []
    return [line.split(" --root ")[0] for line in lines if " status " not in line]


@REFRESH
def test_a_plugin_one_release_behind_moves_at_start_and_starts_the_core_from_the_new_pins(behind):
    """A fresh clone has no core.hooksPath (git never copies it): the plugin's start has the binary
    of its moved pins set it to the moved SE's hooks, as setup.sh would, so the first commit runs
    the public check. What start-hooks sets, and that a set one stays, is the Go port's
    (components/start/hooks_test.go)."""
    home, plugin, project, base = behind
    fake_git.init(project, "-b", "main")
    data = start(home, plugin, project, base)
    greeting = report(data)
    assert tag_at_head(plugin) == "v5.0.1"
    assert greeting[0] == "SE 5.0.1 started"
    assert (f"\nUpdate at start: SE: 5.0.0 -> v5.0.1 ({plugin.resolve().as_posix()})\n"
            in data["hookSpecificOutput"]["additionalContext"])
    hooks = f"start-hooks --se {plugin.resolve().as_posix()}"
    assert calls(home) == ["se-0.2.0 start", "se-0.2.0 hook SessionStart", f"se-0.2.0 {hooks}"]
    named = (project / ".se" / ".runtime" / "kern.path").read_text(encoding="utf-8").strip()
    assert Path(named).name.startswith("se-0.2.0")
    # The next start has nothing to move and says nothing of it.
    (home / "calls").unlink()
    again = report(start(home, plugin, project, base))
    assert again[0] == "SE 5.0.1 started"
    assert calls(home) == ["se-0.2.0 start", "se-0.2.0 hook SessionStart", f"se-0.2.0 {hooks}"]


@REFRESH
def test_a_remote_that_cannot_be_read_starts_with_the_plugin_it_has_in_one_line(behind):
    home, plugin, project, base = behind
    git(plugin, "remote", "set-url", "origin", (base / "gone").as_uri())
    data = start(home, plugin, project, base)
    assert tag_at_head(plugin) == "v5.0.0"
    assert report(data)[0] == "SE 5.0.0 started"
    assert "\nUpdate at start: SE: cannot reach " in (
        data["hookSpecificOutput"]["additionalContext"])
    assert calls(home) == ["se-0.1.0 start", "se-0.1.0 hook SessionStart",
                           f"se-0.1.0 start-hooks --se {plugin.resolve().as_posix()}"]
