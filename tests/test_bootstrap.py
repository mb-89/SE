"""bootstrap.sh brings uv, Python and the modules into an empty home, and says what it cannot do."""
from pathlib import Path
import hashlib
import os
import platform
import shutil
import subprocess
import sys
import tarfile
import tomllib
import zipfile

import pytest
import waiting
from shell_paths import BASH, WINDOWS, drop_tool, link_tools, sh, tool_path

ROOT = Path(__file__).resolve().parents[1]
SCRIPT = ROOT / "scripts" / "bootstrap.sh"
# The SE the core is handed as its home (`--home`), as bash names it.
SE_ROOT = sh(ROOT)
# SE's own binary, as se_modules.py app-binary answers it (components/release.toml): kern's core plus
# SE's Go components, the binary `se`. bootstrap fetches, builds and starts it, not the bare kern.
APP = tomllib.loads((ROOT / "components" / "release.toml").read_text(encoding="utf-8"))
NAME, APP_VERSION = APP["binary"], APP["version"]
# The download base app-binary answers: release.toml's path under the home origin names (se_home.py).
APP_BASE = "https://example.com/alice/project/" + APP["download"].replace("{version}", APP_VERSION)
BUILD_DIR, PACKAGE = "components", APP["package"]
TOOLS = ("bash", "sh", "dirname", "grep", "cat", "env", "chmod", "mkdir", "touch", "uname", "tail", "tar",
         "gzip", "sha256sum", "shasum", "setsid", "unzip", "mv", "rm", "ln", "cp", "find", "sleep")
pytestmark = pytest.mark.skipif(BASH is None, reason="bootstrap.sh runs in bash")

# What these tests prove is bootstrap.sh's own shell logic, which runs only as a process: each runs
# the real script under bash, the programs it calls (uv, curl, go, kern) fakes on its PATH. The
# spawn guard (scripts/spawn_guard.py) passes them by these marks, one per part of the script.
UV_STEPS = pytest.mark.spawns("shell: scripts/bootstrap.sh's git, uv and Python steps (install, offline, "
                              "the env file) are shell, run only as a process")
HOOK_STEPS = pytest.mark.spawns("shell: scripts/bootstrap.sh's --hook start (its steps, their order, the "
                                "greeting's notes, the compaction skip) is shell, run only as a process")
COMPONENTS = pytest.mark.spawns("shell: scripts/bootstrap.sh's components step (stop or go on, its lines as "
                                "notes) is shell, run only as a process")
COPILOT = pytest.mark.spawns("shell: scripts/bootstrap.sh and hosts.sh read Copilot's payload and claim its "
                             "session in shell, run only as a process")
KERN_STEP = pytest.mark.spawns("shell: scripts/bootstrap.sh's kern step (checkout, locate, link, start, hand "
                               "over the start) is shell, run only as a process against a fake kern")
KERN_BACKGROUND = pytest.mark.spawns("shell: scripts/bootstrap.sh fetches or builds the binary in a detached "
                                     "bash of its own, run only as a process and awaited by its bell")
SWITCH = pytest.mark.spawns("shell: scripts/bootstrap.sh reads the core switch (SE_HOOK_CORE, "
                            "~/.se/local.toml) in shell, run only as a process")
BINARY = pytest.mark.spawns("shell: scripts/bootstrap.sh --binary (RUNME's `get se`) places the binary in "
                            "shell, run only as a process")
KERN_PLACE = pytest.mark.spawns("shell: scripts/bootstrap.sh's kern_place reads se.lock and kern's HEAD in "
                                "shell, run only as a process")

# A fake uv: `python find` fails until `python install` ran; the core switch's read
# (se_modules.py hooks-core) runs the real script with this interpreter; every other call is logged.
FAKE_UV = """#!/bin/sh
echo "uv $*" >> "$HOME/calls"
case "$*" in *"se_modules.py --local "*" hooks-core"*) shift 5; exec "@PYTHON@" "$@" ;; esac
case "$*" in *"se_modules.py --root "*" app-binary"*) cat "$HOME/app-binary" 2>/dev/null; exit 0 ;; esac
case "$*" in *"se_modules.py --root "*" sync kern"*)
  [ -f "$HOME/kern-sync-fails" ] && { echo "error: module kern: git clone failed"; exit 1; }; exit 0 ;;
esac
case "$1 $2" in
  "python find") [ -f "$HOME/python" ] ;;
  "python install") touch "$HOME/python" ;;
esac
""".replace("@PYTHON@", sh(Path(sys.executable)))
INSTALLER = f"""mkdir -p "$HOME/.local/bin"
cat > "$HOME/.local/bin/uv" <<'UV'
{FAKE_UV}UV
chmod +x "$HOME/.local/bin/uv"
"""
# A fake uv installer, as astral.sh's: puts uv into ~/.local/bin, or fails while "offline".
# The binary's release (docs/start.md "Kern"): served from $HOME/se-release where it exists, else a 404 (22).
FAKE_CURL = f"""#!/bin/sh
echo "curl $*" >> "$HOME/calls"
[ -f "$HOME/offline" ] && exit 6
case "$*" in */releases/download/*)
  while [ "$1" != -o ]; do shift; done
  out="$2"; url="$3"
  [ -f "$HOME/se-release/${{url##*/}}" ] || exit 22
  cat "$HOME/se-release/${{url##*/}}" > "$out"; exit 0 ;;
esac
cat <<'INSTALLER'
{INSTALLER}INSTALLER
"""
# On Windows bootstrap.sh installs uv through PowerShell (astral.sh's install.ps1): the same fake.
FAKE_POWERSHELL = f"""#!/bin/sh
echo "powershell $*" >> "$HOME/calls"
[ -f "$HOME/offline" ] && exit 6
sh <<'INSTALLER'
{INSTALLER}INSTALLER
"""
UV_INSTALL = ("powershell -NoProfile -ExecutionPolicy ByPass -c irm https://astral.sh/uv/install.ps1 | iex"
              if WINDOWS else "curl -LsSf https://astral.sh/uv/install.sh")


# The bash on PATH, which runs the background half of kern's first start (bootstrap.sh
# kern_background): it runs the real bash, then, for that half and where the test's bell is up,
# rings it as it ends (tests/waiting.py), so a test waits for that end, not for a time.
BASH_RINGS = """#!/bin/sh
"@BASH@" "$@"
status=$?
case "$2" in --kern-*)
  [ -f "@BELL@" ] && "@PYTHON@" -c "@RING@" "$(cat "@BELL@")" "background $2 ended" ;;
esac
exit $status
"""


def fake_bin(base: Path, *, git: bool = True) -> Path:
    """A PATH holding only the shell tools the script uses, a fake curl, a bash that rings the
    test's bell as the background half ends (`settled`) and, optionally, git."""
    # setsid, shasum and unzip are not everywhere; bootstrap.sh does without them
    folder = link_tools(base / "bin", TOOLS)
    real = BASH
    if real is not None:  # off the link, which writing through would change the real bash
        (folder / "bash").unlink()
        (folder / "bash").write_text(BASH_RINGS.replace("@BASH@", sh(Path(real))).replace(
            "@BELL@", sh(base / "bell")).replace("@PYTHON@", sh(Path(sys.executable))).replace(
            "@RING@", waiting.RING), encoding="utf-8", newline="\n")
        (folder / "bash").chmod(0o755)
    for name, script in (("curl", FAKE_CURL), ("powershell", FAKE_POWERSHELL)):
        (folder / name).write_text(script, encoding="utf-8", newline="\n")
        (folder / name).chmod(0o755)
    if git:
        (folder / "git").write_text("#!/bin/sh\n", encoding="utf-8", newline="\n")
        (folder / "git").chmod(0o755)
    return folder


def run(home: Path, path: Path, project: Path, *args: str, stdin: str = "",
        **variables: str) -> subprocess.CompletedProcess:
    env = {"HOME": sh(home), "PATH": tool_path(path), "CLAUDE_PROJECT_DIR": sh(project), **variables}
    return subprocess.run([BASH, sh(SCRIPT), *args], env=env, capture_output=True, text=True, timeout=60,
                          input=stdin)


def calls(home: Path) -> list[str]:
    log = home / "calls"
    return log.read_text(encoding="utf-8").splitlines() if log.exists() else []


def uv_in_place(home: Path) -> None:
    """uv and Python in place, as a first start leaves them (the fake installer's uv in ~/.local/bin,
    its `python install` done) and nothing logged: what a test of a later start begins from, with
    no run of the script that it does not test (test_an_empty_home_... proves that first start)."""
    uv = home / ".local" / "bin" / "uv"
    uv.parent.mkdir(parents=True, exist_ok=True)
    uv.write_text(FAKE_UV, encoding="utf-8", newline="\n")
    uv.chmod(0o755)
    (home / "python").touch()


# The bell of each test's machine, by its home: the background half rings it as it ends.
BELLS: dict[Path, waiting.Bell] = {}


@pytest.fixture
def machine(tmp_path):
    bell = BELLS[tmp_path / "home"] = waiting.Bell()
    (tmp_path / "bell").write_text(str(bell.port), encoding="utf-8")
    yield machine_in(tmp_path)
    BELLS.pop(tmp_path / "home").close()


def machine_in(tmp_path: Path) -> tuple[Path, Path, Path]:
    home = tmp_path / "home"
    project = tmp_path / "project"
    home.mkdir()
    project.mkdir()
    (project / ".git").mkdir()  # a checkout: the start's core step runs only inside one
    # se_modules.py app-binary: name, version, download base, build folder, package.
    (home / "app-binary").write_text(f"{NAME} {APP_VERSION} {APP_BASE} {BUILD_DIR} {PACKAGE}\n", encoding="utf-8",
                                     newline="\n")
    (project / "se.toml").write_text('[components.obs]\nref = "%s"\n' % ("0" * 40),
                                     encoding="utf-8", newline="\n")
    # The se binary in place, as every start after a machine's first leaves it: the components
    # step runs through it (bootstrap.sh binary_ready); `unplaced` takes it away.
    kern_bin(home).parent.mkdir(parents=True)
    kern_bin(home).write_text(FAKE_KERN, encoding="utf-8", newline="\n")
    kern_bin(home).chmod(0o755)
    return home, project, tmp_path


def unplaced(home: Path, project: Path) -> None:
    """A machine's first start of the binary's version: no binary in place, and a project with no
    components, so the kern step places it (its background half) and starts it."""
    kern_bin(home).unlink()
    (project / "se.toml").write_text("[project]\n", encoding="utf-8", newline="\n")


# A wrapper of the kind a harness puts first on PATH (an rm guard): it records its call, then hands
# over to the next file of its name on PATH past its own entry.
WRAPPER = """#!/bin/sh
echo "wrapper $*" >> "@LOG@"
past=
IFS=:
for entry in $PATH; do
  if [ -n "$past" ] && [ -x "$entry/cat" ]; then exec "$entry/cat" "$@"; fi
  [ "$entry/cat" -ef "$0" ] && past=1
done
echo "cat: command not found" >&2
exit 127
"""


@pytest.mark.skipif(WINDOWS, reason="a shim runs its file by its path there: a wrapper finds no entry of its own")
@pytest.mark.spawns("shell: the wrapper is an sh script; only bash running it shows it reaches the tool "
                    "past its own entry on the fake path")
def test_a_wrapper_first_on_path_still_reaches_the_tool_after_it_on_the_fake_path(tmp_path, monkeypatch):
    wrapper, log, text = tmp_path / "wrapper", tmp_path / "log", tmp_path / "text"
    wrapper.mkdir()
    (wrapper / "cat").write_text(WRAPPER.replace("@LOG@", str(log)), encoding="utf-8", newline="\n")
    (wrapper / "cat").chmod(0o755)
    text.write_text("through the wrapper\n", encoding="utf-8", newline="\n")
    monkeypatch.setenv("PATH", f"{wrapper}{os.pathsep}{os.environ['PATH']}")
    path = fake_bin(tmp_path)
    assert (path / "cat").resolve() == (wrapper / "cat").resolve(), "the wrapper stays first"
    env = {"PATH": tool_path(path)}
    result = subprocess.run([BASH, "-c", 'cat "$0"', str(text)], env=env, capture_output=True, text=True, timeout=60)
    assert result.returncode == 0 and result.stdout == "through the wrapper\n", result.stderr
    assert log.read_text(encoding="utf-8") == f"wrapper {text}\n"
    drop_tool(path, "cat")
    assert shutil.which("cat", path=env["PATH"]) is None, "no cat is left on the fake path"


@UV_STEPS
def test_an_empty_home_gets_uv_python_and_the_modules_and_a_second_start_is_quiet(machine):
    home, project, base = machine
    path = fake_bin(base)
    first = run(home, path, project)
    assert first.returncode == 0, first.stdout + first.stderr
    assert "installing uv into" in first.stdout and "installing Python 3.11" in first.stdout
    log = calls(home)
    assert log[0] == UV_INSTALL
    assert "uv python install 3.11" in log
    assert f"uv run --no-project --python >=3.11 python {sh(SCRIPT.parent)}/se_modules.py --root {SE_ROOT} " \
           f"app-binary --project {sh(project)}" in log, "the binary the components step runs through is located"
    assert [line for line in log if line.startswith("components ")] == [
        f"components start-components --se {SE_ROOT} --root {sh(project)}"]
    (home / "calls").unlink()
    second = run(home, path, project)
    assert second.returncode == 0 and second.stdout == ""
    assert not any(line.startswith(("curl", "powershell", "uv python install")) for line in calls(home))


@UV_STEPS
def test_an_interrupted_first_start_finishes_when_run_again(machine):
    home, project, base = machine
    path = fake_bin(base)
    (home / "offline").touch()
    offline = run(home, path, project)
    assert offline.returncode == 1
    assert "installing uv failed (offline?). Run this again when online" in offline.stdout
    (home / "offline").unlink()
    again = run(home, path, project)
    assert again.returncode == 0, again.stdout + again.stderr
    assert (home / ".local" / "bin" / "uv").is_file() and (home / "python").is_file()


@UV_STEPS
def test_missing_git_names_the_one_line_to_run(machine):
    home, project, base = machine
    result = run(home, fake_bin(base, git=False), project)
    assert result.returncode == 1
    assert result.stdout.startswith("se bootstrap: git is missing; se's tools run git. Run: ")
    assert calls(home) == []


@COMPONENTS
def test_a_project_without_modules_syncs_nothing(machine):
    home, project, base = machine
    (project / "se.toml").write_text("[project]\n", encoding="utf-8", newline="\n")
    assert run(home, fake_bin(base), project).returncode == 0
    assert not any(line.startswith("uv run") for line in calls(home))


@UV_STEPS
def test_the_session_finds_uv_through_claudes_env_file(machine):
    home, project, base = machine
    env_file = base / "env"
    env = {"HOME": sh(home), "PATH": tool_path(fake_bin(base)), "CLAUDE_PROJECT_DIR": sh(project),
           "CLAUDE_ENV_FILE": str(env_file)}
    subprocess.run([BASH, sh(SCRIPT)], env=env, check=True, capture_output=True, timeout=60)
    assert env_file.read_text(encoding="utf-8") == f'export PATH="{sh(home)}/.local/bin:$PATH"\n'
    assert os.access(home / ".local" / "bin" / "uv", os.X_OK)


@HOOK_STEPS
def test_the_hook_ends_with_ses_greeting_carrying_what_bootstrap_said(machine):
    home, project, base = machine
    result = run(home, fake_bin(base), project, "--hook")
    assert result.returncode == 0, result.stdout + result.stderr
    assert result.stdout == '{"greeting": 1}\n'  # the JSON alone: Claude Code parses the hook's stdout
    start = [line for line in calls(home) if line.startswith("greeting ")]
    assert len(start) == 1
    assert start[0].startswith(f"greeting start-status --se {SE_ROOT} --root {sh(project)} --hook --note se "
                               "bootstrap: installing uv into ")
    assert "--note se bootstrap: installing Python 3.11" in start[0]


@HOOK_STEPS
def test_the_hook_sets_the_projects_commit_identity_at_start(machine):
    """A fresh clone carries the host's default identity until something sets the project's: the
    session's start does, as setup.sh does, through work_tickets.py identity."""
    home, project, base = machine
    path = fake_bin(base)
    assert run(home, path, project, "--hook", stdin=START).returncode == 0
    identity = [line for line in calls(home) if "work_tickets.py" in line]
    assert identity == [f"uv run --no-project --python >=3.11 python {sh(SCRIPT.parent)}/work_tickets.py "
                        f"identity --worktree {sh(project)}"]
    assert calls(home).index(identity[0]) < next(
        index for index, line in enumerate(calls(home)) if line.startswith("greeting "))
    (home / "calls").unlink()
    assert run(home, path, project).returncode == 0  # outside a session's start: setup.sh's
    assert not any("work_tickets.py" in line for line in calls(home))


@pytest.mark.parametrize("host", ["claude", "copilot camelCase", "copilot PascalCase"])
@HOOK_STEPS
def test_the_hook_points_the_projects_hooks_at_se_at_start_under_each_hosts_payload(machine, host):
    """A fresh clone has no core.hooksPath until setup.sh runs: the session's start sets it, under
    Claude's payload (its project variable) and Copilot's two shapes (the payload's cwd), through
    the se binary's start-hooks once the kern step put it in place, which leaves a set one alone
    (components/start)."""
    home, project, base = machine
    path = fake_bin(base)
    if host == "claude":
        result = run(home, path, project, "--hook", stdin=START)
    elif host == "copilot camelCase":
        result = subprocess.run([BASH, sh(SCRIPT), "--hook"], env={"HOME": sh(home), "PATH": tool_path(path)},
                                capture_output=True, text=True, timeout=60, input=COPILOT_START % sh(project),
                                cwd=base)
    else:
        result = copilot_start(home, path, base, PASCAL_START % sh(project))
    assert result.returncode == 0, result.stdout + result.stderr
    hooks = [line for line in calls(home) if " start-hooks" in line]
    assert hooks == [f"hooks start-hooks --se {sh(SCRIPT.parent.parent)} --root {sh(project)}"]
    log = calls(home)
    assert log.index(f"kern start --root {sh(project)} --home {SE_ROOT}") < log.index(hooks[0]) < next(
        index for index, line in enumerate(log) if line.startswith("greeting "))
    (home / "calls").unlink()
    assert run(home, path, project).returncode == 0  # outside a session's start: setup.sh's
    assert not any("start-hooks" in line for line in calls(home))


@HOOK_STEPS
def test_the_hook_names_the_hooks_it_could_not_set_where_the_binary_is_not_in_place(machine):
    """Where the kern step could not put the se binary in place, the hooks step sets nothing and
    says so in one line, naming the next start and setup.sh; the start goes on."""
    home, project, base = machine
    unplaced(home, project)
    path = fake_bin(base)
    uv_in_place(home)
    result = run(home, path, project, "--hook", stdin=START, SE_HOOK_CORE="off")
    assert result.returncode == 0, result.stdout + result.stderr
    assert not any(" start-hooks" in line for line in calls(home))
    note = (f"se bootstrap: core.hooksPath of {sh(project)} not set at this start: the se binary {sh(kern_bin(home))} "
            f"is not in place yet; the next start sets it, or run: sh {sh(SCRIPT.parent)}/setup.sh {sh(project)}")
    assert note in result.stdout.splitlines() and result.stdout.splitlines()[-1] == not_in_place(home)
    assert not any(line.startswith("greeting ") for line in calls(home)), "no binary, no greeting"


@HOOK_STEPS
def test_a_start_that_moved_se_runs_once_more_carrying_what_it_said(machine):
    home, project, base = machine
    (home / "refresh-moves").touch()
    result = run(home, fake_bin(base), project, "--hook", stdin=START)
    assert result.returncode == 0 and result.stdout == '{"greeting": 1}\n', result.stdout + result.stderr
    assert (home / "refreshes").read_text(encoding="utf-8").splitlines() == ["update"]  # once: no loop
    notes = greeting_call(home).split(" --hook ")[1]
    assert notes.startswith("--note se bootstrap: installing uv into ")
    assert "--note se bootstrap: installing Python 3.11" in notes
    assert notes.index("installing Python") < notes.index("--note SE: 1.0.0 -> 2.0.0, updated at this start")


@HOOK_STEPS
def test_every_start_runs_the_update_first_and_hands_its_lines_to_the_session(machine):
    """The update at start (docs/start.md "Start and refresh"): whatever the agent, the start runs
    the update before the components and the greeting, so no session starts on a stale checkout
    or SE; what it says where SE did not move is the session's, line by line."""
    home, project, base = machine
    uv_in_place(home)
    (home / "update-says").write_text("Checkout: main fast-forwarded to 1234567\nkern: 3.0.0 -> 3.1.0\n",
                                      encoding="utf-8", newline="\n")
    result = run(home, fake_bin(base), project, "--hook", stdin=START)
    assert result.returncode == 0 and result.stdout == '{"greeting": 1}\n', result.stdout + result.stderr
    assert (home / "refreshes").read_text(encoding="utf-8").splitlines() == ["update"]
    notes = greeting_call(home)
    assert "--note Checkout: main fast-forwarded to 1234567 --note kern: 3.0.0 -> 3.1.0" in notes
    order = [line.split()[0] for line in calls(home) if line.split()[0] in ("components", "greeting")]
    assert order == ["components", "greeting"]


@HOOK_STEPS
def test_an_update_whose_binary_cannot_be_placed_starts_with_what_is_in_place_in_one_line(machine):
    """The se binary updates at start (components/start): where it cannot be placed, the update
    fails open, naming why, and the start goes on."""
    home, project, base = machine
    unplaced(home, project)
    result = run(home, fake_bin(base), project, "--hook", stdin=START)
    assert result.returncode == 0, result.stdout + result.stderr
    assert not (home / "refreshes").exists()
    assert (f"SE: no update at start: the se binary {sh(kern_bin(home))} is not in place: no {NAME} "
            f"{APP_VERSION} release at {APP_BASE}, and no go to build it from {sh(ROOT)}/{BUILD_DIR}") in result.stdout.splitlines()


@HOOK_STEPS
def test_the_hook_falls_back_to_plain_lines_when_the_greeting_cannot_run(machine):
    home, project, base = machine
    path = fake_bin(base)
    (home / "offline").touch()
    offline = run(home, path, project, "--hook")  # no uv: no greeting, the line that says why
    assert offline.returncode == 1
    assert "installing uv failed (offline?). Run this again when online" in offline.stdout
    (home / "offline").unlink()
    (home / "status-fails").touch()
    failing = run(home, path, project, "--hook")
    assert failing.returncode == 0
    assert failing.stdout.startswith("se bootstrap: installing uv into ")


PLATFORM = {"Linux": "linux", "Darwin": "darwin", "Windows": "windows"}.get(platform.system(), "") + "-" + {
    "x86_64": "amd64", "amd64": "amd64", "aarch64": "arm64", "arm64": "arm64"}.get(platform.machine().lower(), "")
# The release's archive for this platform: Windows' is a zip of se.exe (kern/tools/release).
ASSET = f"{NAME}-{APP_VERSION}-{PLATFORM}.{'zip' if WINDOWS else 'tar.gz'}"
# A fake kern: logs each call with its stdin; `start` fails while $HOME/kern-fails exists. Its
# `start-hooks`, the start's hooks step (components/start), is logged as `hooks <its arguments>`
# and says nothing, as where the hooks are in place; its `start-components`, the components step,
# is logged as `components <its arguments>`, prints `components-say` where it exists and stops the
# start where `components-stop` does; its `start-update`, the update at start, is logged apart,
# prints `update-says` where it exists and moves SE where `refresh-moves` exists, else moves no SE; its `start-status`, SE's
# greeting, is logged as `greeting <its arguments>` and prints a greeting unless `status-fails`
# exists.
FAKE_KERN = """#!/bin/sh
case "$1" in start-hooks) echo "hooks $*" >> "$HOME/calls"; exit 0 ;; esac
case "$1" in start-status)
  echo "greeting $*" >> "$HOME/calls"
  [ -f "$HOME/status-fails" ] && exit 1; echo '{"greeting": 1}'; exit 0 ;;
esac
case "$1" in start-update)
  echo update >> "$HOME/refreshes"
  [ -f "$HOME/update-says" ] && cat "$HOME/update-says"
  [ -f "$HOME/refresh-moves" ] || exit 1
  echo "SE: 1.0.0 -> 2.0.0, updated at this start"; exit 0 ;;
esac
case "$1" in start-components)
  echo "components $*" >> "$HOME/calls"
  [ -f "$HOME/components-say" ] && cat "$HOME/components-say"
  [ -f "$HOME/components-stop" ] && exit 1; exit 0 ;;
esac
input=""
[ "$1" = hook ] && input=" <<$(cat)"
echo "kern $*$input" >> "$HOME/calls"
if [ "$1" = start ] && [ -f "$HOME/kern-fails" ]; then echo "kern start: boom" >&2; exit 2; fi
exit 0
"""
START = '{"session_id":"s1","hook_event_name":"SessionStart"}'


def kern_bin(home: Path) -> Path:
    return home / ".se" / "bin" / f"{NAME}-{APP_VERSION}{'.exe' if WINDOWS else ''}"


def not_in_place(home: Path, cause: str = "") -> str:
    """The line a hook start ends with where the se binary, which writes the start report, is not in
    place: no greeting runs, and the start's notes stand as plain lines above it."""
    return (f"SE cannot start: the se binary {sh(kern_bin(home))}, which writes the start report, is not in "
            f"place{': ' + cause if cause else ''}; start the session again once it is, or run: bash "
            f"{SE_ROOT}/scripts/bootstrap.sh --binary")


def greeting_call(home: Path) -> str:
    [start] = [line for line in calls(home) if line.startswith("greeting start-status ")]
    return start


def settled(home: Path, mode: str = "--kern-") -> list[str]:
    """The calls once the background half of kern's first start has ended, the first whose mode
    starts with `mode`: its bash rings the test's bell as it exits (BASH_RINGS). A hook start whose
    binary is not in place can run two: the placement before the refresh (`--kern-place`) and,
    where that outlasts the wait, the kern step's own fetch that starts the core."""
    BELLS[home].wait(lambda heard: any(line.startswith(f"background {mode}") for line in heard))
    return calls(home)


def release(home: Path, *, corrupt: bool = False) -> None:
    """The se binary's release for this platform, as tools/release builds it: the archive and SHA256SUMS."""
    folder = home / "se-release"
    folder.mkdir()
    staged = home / "staged"
    staged.mkdir()
    exe = f"{NAME}.exe" if WINDOWS else NAME
    (staged / exe).write_text(FAKE_KERN, encoding="utf-8", newline="\n")
    (staged / exe).chmod(0o755)
    asset = ASSET
    if WINDOWS:  # Windows' release is a zip of se.exe (kern/tools/release)
        with zipfile.ZipFile(folder / asset, "w") as archive:
            archive.write(staged / exe, arcname=exe)
    else:
        with tarfile.open(folder / asset, "w:gz") as archive:
            archive.add(staged / exe, arcname=exe)
    digest = hashlib.sha256((folder / asset).read_bytes()).hexdigest()
    (folder / "SHA256SUMS").write_text(f"{'0' * 64 if corrupt else digest}  {asset}\n", encoding="utf-8", newline="\n")


needs_platform = pytest.mark.skipif(PLATFORM.startswith("-") or PLATFORM.endswith("-"),
                                    reason="kern releases linux, darwin and windows on amd64 and arm64")


@KERN_STEP
def test_a_session_start_starts_the_kern_on_this_machine_and_hands_it_the_start(machine):
    home, project, base = machine
    path = fake_bin(base)
    uv_in_place(home)
    result = run(home, path, project, "--hook", stdin=START)
    assert result.returncode == 0 and result.stdout == '{"greeting": 1}\n', result.stdout + result.stderr
    log = [line for line in calls(home) if line.startswith("kern ")]
    assert log == [f"kern start --root {sh(project)} --home {SE_ROOT}", f"kern hook SessionStart --root {sh(project)} <<{START}"]
    assert greeting_call(home).endswith(f"--kern-bin {sh(kern_bin(home))}")
    assert not any(line.startswith("curl") for line in calls(home)), "a binary already here needs no network"
    assert f"uv run --no-project --python >=3.11 python {sh(SCRIPT.parent)}/se_modules.py --root {sh(ROOT)} app-binary --project {sh(project)}" in calls(home)
    # Every later hook finds the binary where the start named it (scripts/se_hook.sh).
    assert (project / ".se" / ".runtime" / "kern.path").read_text(encoding="utf-8") == f"{sh(kern_bin(home))}\n"


# Copilot's camelCase sessionStart payload (an event registered in camelCase): no project variable,
# so the project is the payload's cwd (scripts/hosts.sh).
COPILOT_START = '{"sessionId":"s1","timestamp":1,"cwd":"%s","source":"startup"}'


@COPILOT
def test_a_copilot_start_finds_the_project_by_its_cwd_greets_as_copilot_and_hands_kern_snake_case(machine):
    home, project, base = machine
    path = fake_bin(base)
    uv_in_place(home)
    env = {"HOME": sh(home), "PATH": tool_path(path)}
    result = subprocess.run([BASH, sh(SCRIPT), "--hook"], env=env, capture_output=True, text=True, timeout=60,
                            input=COPILOT_START % sh(project), cwd=base)
    assert result.returncode == 0 and result.stdout == '{"greeting": 1}\n', result.stdout + result.stderr
    assert f"--root {sh(project)} --hook --host copilot " in greeting_call(home)
    handed = '{"session_id":"s1","timestamp":1,"cwd":"%s","source":"startup"}' % sh(project)
    log = [line for line in calls(home) if line.startswith("kern ")]
    assert log == [f"kern start --root {sh(project)} --home {SE_ROOT}", f"kern hook SessionStart --root {sh(project)} <<{handed}"]


# Copilot's start as .github/hooks/se.json registers it: PascalCase `SessionStart`, so a Claude-shaped
# payload, and the hook's environment naming its host.
PASCAL_START = '{"hook_event_name":"SessionStart","session_id":"s1","cwd":"%s","source":"startup"}'


def copilot_start(home: Path, path: Path, cwd: Path, payload: str) -> subprocess.CompletedProcess:
    env = {"HOME": sh(home), "PATH": tool_path(path), "SE_HOOK_HOST": "copilot"}
    return subprocess.run([BASH, sh(SCRIPT), "--hook"], env=env, capture_output=True, text=True, timeout=60,
                          input=payload, cwd=cwd)


@COPILOT
def test_a_copilot_start_with_a_claude_shaped_payload_greets_as_copilot(machine):
    home, project, base = machine
    path = fake_bin(base)
    uv_in_place(home)
    result = copilot_start(home, path, base, PASCAL_START % sh(project))
    assert result.returncode == 0 and result.stdout == '{"greeting": 1}\n', result.stdout + result.stderr
    assert f"--root {sh(project)} --hook --host copilot " in greeting_call(home)


@COPILOT
def test_copilot_starts_a_session_once_however_many_sources_fire(machine):
    """Copilot runs every hook source it finds together; the second start of the same session ends
    quietly, and kern is started once."""
    home, project, base = machine
    path = fake_bin(base)
    uv_in_place(home)
    first = copilot_start(home, path, base, PASCAL_START % sh(project))
    second = copilot_start(home, path, base, PASCAL_START % sh(project))
    assert first.stdout == '{"greeting": 1}\n' and (second.returncode, second.stdout) == (0, "")
    assert [line for line in calls(home) if line.startswith("kern start")] == [f"kern start --root {sh(project)} --home {SE_ROOT}"]
    other = copilot_start(home, path, base, (PASCAL_START % sh(project)).replace('"s1"', '"s2"'))
    assert other.stdout == '{"greeting": 1}\n', "another session starts"


@COPILOT
def test_claude_code_starts_are_not_guarded(machine):
    home, project, base = machine
    path = fake_bin(base)
    uv_in_place(home)
    for _ in range(2):
        assert run(home, path, project, "--hook", stdin=START).stdout == '{"greeting": 1}\n'
    assert not list((project / ".se" / ".runtime").glob("start-*.claim"))


def start_steps(home: Path) -> dict[str, bool]:
    """Which of the steps a compaction skips this start ran, read from the fake uv's logs."""
    log = calls(home)
    return {"refresh": (home / "refreshes").exists(),
            "modules": any(" start-components" in line for line in log),
            "identity": any("work_tickets.py" in line and " identity " in line for line in log),
            "hooks": any(" start-hooks" in line or "core.hooksPath of " in line for line in log),
            "file gate": any("se_templates.py gate --runtime " in line for line in log)}


@HOOK_STEPS
def test_a_start_after_a_compaction_skips_the_refresh_modules_identity_and_hooks_and_still_greets(machine):
    """Claude Code fires SessionStart with source "compact" after every compaction: the steps that
    ran at the session's own start do not run again, and the greeting context still comes, so the
    session keeps <se>."""
    home, project, base = machine
    path = fake_bin(base)
    uv_in_place(home)
    result = run(home, path, project, "--hook", stdin=START.replace("}", ',"source":"compact"}'))
    assert result.returncode == 0 and result.stdout == '{"greeting": 1}\n', result.stdout + result.stderr
    assert start_steps(home) == dict.fromkeys(("refresh", "modules", "identity", "hooks", "file gate"), False)
    assert greeting_call(home)


# The reload at a clear or a compaction (docs/start.md "Clear and compact"): SE's version from its
# manifest, as session_reload reads it.
SE_VERSION = __import__("json").loads((ROOT / ".claude-plugin" / "plugin.json").read_text(encoding="utf-8"))["version"]


@HOOK_STEPS
@pytest.mark.parametrize("source", ("compact", "clear"))
def test_a_clear_or_compaction_after_an_update_reloads_the_core_and_the_guidance_and_greets_again(machine, source):
    """After an update moved the binary's pin and SE under a running session, its next clear or
    compaction stops the old binary's core, starts the new one, asks the session to reread what it
    loaded, and the greeting runs again on the moved SE."""
    home, project, base = machine
    path = fake_bin(base)
    uv_in_place(home)
    old = home / ".se" / "bin" / f"{NAME}-0.0.1{'.exe' if WINDOWS else ''}"
    old.write_text(FAKE_KERN, encoding="utf-8", newline="\n")
    old.chmod(0o755)
    (project / ".se" / ".runtime").mkdir(parents=True)
    (project / ".se" / ".runtime" / "kern.path").write_text(f"{sh(old)}\n", encoding="utf-8", newline="\n")
    record = home / ".se" / ".runtime" / "sessions" / "s1"
    record.parent.mkdir(parents=True)
    record.write_text("SE 0.0.1 at /old/se\n", encoding="utf-8", newline="\n")
    result = run(home, path, project, "--hook", stdin=START.replace("}", f',"source":"{source}"}}'))
    assert result.returncode == 0 and result.stdout == '{"greeting": 1}\n', result.stdout + result.stderr
    kern = [line for line in calls(home) if line.startswith("kern ")]
    assert kern[:2] == [f"kern stop --root {sh(project)}", f"kern start --root {sh(project)} --home {SE_ROOT}"]
    greeting = greeting_call(home)
    assert f"--note SE reloaded: the core of {old.name} stopped, and {kern_bin(home).name} starts in its place" in greeting
    assert (f"--note SE reloaded: this session ran SE 0.0.1 at /old/se and now runs SE {SE_VERSION} at {SE_ROOT}; "
            "reread the agent file the hand-over names") in greeting
    assert greeting.endswith(f"--kern-bin {sh(kern_bin(home))}")
    assert record.read_text(encoding="utf-8") == f"SE {SE_VERSION} at {SE_ROOT}\n"
    assert (project / ".se" / ".runtime" / "kern.path").read_text(encoding="utf-8") == f"{sh(kern_bin(home))}\n"


@HOOK_STEPS
def test_a_start_on_the_same_se_and_binary_reloads_nothing(machine):
    home, project, base = machine
    path = fake_bin(base)
    uv_in_place(home)
    for _ in range(2):
        assert run(home, path, project, "--hook", stdin=START.replace("}", ',"source":"compact"}')).returncode == 0
    assert not any(line.startswith("kern stop") for line in calls(home))
    assert not any("SE reloaded" in line for line in calls(home))


@COPILOT
def test_copilots_pre_compact_is_a_compactions_start_of_its_own_past_the_sessions_claim(machine):
    """Copilot names no start source "compact": its PreCompact runs the start, which takes it as a
    compaction's, once, beside the session's own start."""
    home, project, base = machine
    path = fake_bin(base)
    uv_in_place(home)
    assert copilot_start(home, path, base, PASCAL_START % sh(project)).stdout == '{"greeting": 1}\n'
    before = start_steps(home)
    (home / "calls").unlink()
    (home / "refreshes").unlink()
    compact = (PASCAL_START % sh(project)).replace("SessionStart", "PreCompact")
    first, second = (copilot_start(home, path, base, compact) for _ in range(2))
    assert first.stdout == '{"greeting": 1}\n' and (second.returncode, second.stdout) == (0, ""), first.stderr
    assert before["modules"] and start_steps(home) == dict.fromkeys(("refresh", "modules", "identity", "hooks", "file gate"), False)


# The components at start (se start-components, docs/components.md "Required and optional
# at start"): a required one missing stops the start, its message shown as it is.
STOP = ("SE cannot start: the required component obs is missing (project -> obs).\n"
        "No remote's owner offers a repository obs marked as a component (read: origin).\n"
        "Add a remote of an owner that offers it: git remote add <remote> <address>\n")


@COMPONENTS
def test_a_required_component_missing_stops_the_start_and_the_session_is_shown_why(machine):
    home, project, base = machine
    path = fake_bin(base)
    uv_in_place(home)
    (home / "components-say").write_text(STOP, encoding="utf-8", newline="\n")
    (home / "components-stop").touch()

    result = run(home, path, project, "--hook", stdin=START)

    assert result.returncode == 1 and result.stdout == '{"greeting": 1}\n', result.stdout + result.stderr
    greeting = greeting_call(home)
    assert all(f"--note {line}" in greeting for line in STOP.splitlines()), greeting
    steps = start_steps(home)
    assert steps["modules"] and not steps["identity"] and not steps["hooks"] and not steps["file gate"]
    assert not any(line.startswith("kern ") for line in calls(home)), "no core starts"
    plain = run(home, path, project)
    assert plain.returncode == 1 and plain.stdout == STOP, "without --hook the lines as they are"


@COMPONENTS
def test_an_optional_component_missing_is_a_line_and_the_start_goes_on(machine):
    home, project, base = machine
    path = fake_bin(base)
    uv_in_place(home)
    line = "optional component project -> obs -> style not found on any remote's owner"
    (home / "components-say").write_text(line + "\n", encoding="utf-8", newline="\n")

    result = run(home, path, project, "--hook", stdin=START)

    assert result.returncode == 0 and result.stdout == '{"greeting": 1}\n', result.stdout + result.stderr
    assert f"--note {line}" in greeting_call(home)
    assert start_steps(home) == dict.fromkeys(("refresh", "modules", "identity", "hooks", "file gate"), True)


@COMPONENTS
def test_a_component_check_that_fails_without_a_word_stops_naming_the_command(machine):
    home, project, base = machine
    (home / "components-stop").touch()

    result = run(home, fake_bin(base), project)

    assert result.returncode == 1
    assert result.stdout.endswith(f"se bootstrap: SE cannot start: checking the components of {sh(project)}/se.toml "
                                  f"failed; run: {sh(kern_bin(home))} start-components --se {SE_ROOT} --root "
                                  f"{sh(project)}\n"), result.stdout


@pytest.mark.parametrize("source", ['"source":"startup"', '"source":"resume"', '"source":"clear"', None])
@HOOK_STEPS
def test_every_other_start_runs_every_step(machine, source):
    home, project, base = machine
    path = fake_bin(base)
    uv_in_place(home)
    payload = START if source is None else START.replace("}", f",{source}}}")
    result = run(home, path, project, "--hook", stdin=payload)
    assert result.returncode == 0 and result.stdout == '{"greeting": 1}\n', result.stdout + result.stderr
    assert start_steps(home) == dict.fromkeys(("refresh", "modules", "identity", "hooks", "file gate"), True)


@HOOK_STEPS
def test_the_start_writes_the_file_gates_line_through_se_templates_and_removes_it_without_se_toml(machine):
    """se_hook.sh guards the file tools only where the start left templates-files (docs/templating.md "Templates"):
    `se_templates.py gate --runtime` writes it where a template claims a path and removes it otherwise
    (tests/test_se_templates.py); a project without se.toml loses a line an earlier start left."""
    home, project, base = machine
    path = fake_bin(base)
    assert run(home, path, project, "--hook", stdin=START).returncode == 0
    assert [line for line in calls(home) if "se_templates.py" in line] == [
        f"uv run --no-project --python >=3.11 python {sh(SCRIPT.parent)}/se_templates.py gate --runtime "
        f"{sh(project)}"]
    line = project / ".se" / ".runtime" / "templates-files"
    line.parent.mkdir(parents=True, exist_ok=True)
    line.write_text("claimed\n", encoding="utf-8")
    (project / "se.toml").unlink()
    (home / "calls").unlink()
    assert run(home, path, project, "--hook", stdin=START).returncode == 0
    assert not line.exists() and not any("se_templates.py" in line for line in calls(home))


@KERN_STEP
def test_the_session_finds_se_on_its_path_by_a_stable_name(machine):
    """`se status` works in the session's shells: the start links ~/.se/bin/<name> to the version
    it runs and puts ~/.se/bin on the session's PATH through Claude Code's env file."""
    home, project, base = machine
    path = fake_bin(base)
    uv_in_place(home)
    env_file = base / "env"
    env = {"HOME": sh(home), "PATH": tool_path(path), "CLAUDE_PROJECT_DIR": sh(project),
           "CLAUDE_ENV_FILE": str(env_file)}
    subprocess.run([BASH, sh(SCRIPT), "--hook"], env=env, input=START, check=True, capture_output=True,
                   text=True, timeout=60)
    assert f'export PATH="{sh(home)}/.se/bin:$PATH"\n' in env_file.read_text(encoding="utf-8")
    stable = kern_bin(home).with_name(NAME + (".exe" if WINDOWS else ""))
    (home / "calls").unlink()
    shell = subprocess.run([BASH, "-c", f'. "{sh(env_file)}" && {NAME} status'], env=env,
                           capture_output=True, text=True, timeout=60)
    assert shell.returncode == 0 and calls(home) == ["kern status"], (shell.stderr, calls(home))
    assert os.access(stable, os.X_OK)


@KERN_STEP
def test_the_core_starts_without_uvs_deprecated_tls_variable(machine):
    """core.log holds no deprecation notice of uv's: the core, and every component it places with
    `uv run`, starts with UV_NATIVE_TLS turned into UV_SYSTEM_CERTS."""
    home, project, base = machine
    path = fake_bin(base)
    uv_in_place(home)
    kern_bin(home).parent.mkdir(parents=True, exist_ok=True)
    kern_bin(home).write_text(FAKE_KERN.replace(
        'echo "kern $*$input" >> "$HOME/calls"',
        'echo "kern $*$input native=${UV_NATIVE_TLS-unset} system=${UV_SYSTEM_CERTS-unset}" >> "$HOME/calls"'),
        encoding="utf-8", newline="\n")
    kern_bin(home).chmod(0o755)
    env = {"HOME": sh(home), "PATH": tool_path(path), "CLAUDE_PROJECT_DIR": sh(project), "UV_NATIVE_TLS": "1"}
    subprocess.run([BASH, sh(SCRIPT), "--hook"], env=env, input=START, check=True, capture_output=True,
                   text=True, timeout=60)
    assert f"kern start --root {sh(project)} --home {SE_ROOT} native=unset system=1" in calls(home), calls(home)


@KERN_STEP
def test_a_failed_start_of_kern_is_named_with_its_cause(machine):
    home, project, base = machine
    path = fake_bin(base)
    uv_in_place(home)
    (home / "kern-fails").touch()
    assert run(home, path, project, "--hook", stdin=START).returncode == 0
    assert f"--kern-failed {NAME} start: kern start: boom --kern-bin" in greeting_call(home)
    assert not any("kern hook" in line for line in calls(home)), "no core to hand the start to"


@needs_platform
@pytest.mark.parametrize("missing", [
    (),
    pytest.param(("sha256sum", "setsid"), marks=pytest.mark.skipif(
        WINDOWS, reason="macOS's tools; on Windows, without setsid, the background fetch did not finish")),
], ids=["every-tool", "shasum-no-setsid"])  # as on macOS: the checksum from shasum, no setsid
@KERN_BACKGROUND
def test_the_first_start_of_a_version_fetches_its_release_waits_for_it_then_starts_it(machine, missing):
    """kern is required (docs/boot.md "Required components"): the start waits for the fetch in its
    background and hands the greeting the binary it placed."""
    home, project, base = machine
    unplaced(home, project)
    path = fake_bin(base)
    for tool in missing:
        drop_tool(path, tool)
    if not (path / "sha256sum").exists() and not (path / "shasum").exists():
        pytest.skip("neither sha256sum nor shasum is on this machine")
    uv_in_place(home)
    release(home)
    result = run(home, path, project, "--hook", stdin=START)
    assert result.returncode == 0 and result.stdout == '{"greeting": 1}\n', result.stdout + result.stderr
    assert greeting_call(home).endswith(f"--kern-bin {sh(kern_bin(home))}")
    log = settled(home)
    assert f"curl -fsSL --max-time 2 -o {sh(home)}/.se/bin/{NAME}-{APP_VERSION}.SHA256SUMS {APP_BASE}/SHA256SUMS" in log
    assert f"kern start --root {sh(project)} --home {SE_ROOT}" in log
    assert f"kern hook SessionStart --root {sh(project)} <<{START}" in log
    assert os.access(kern_bin(home), os.X_OK)
    assert sorted(p.name for p in kern_bin(home).parent.iterdir()) == sorted([
        kern_bin(home).name, f"{NAME}-{APP_VERSION}.SHA256SUMS",
        NAME + (".exe" if WINDOWS else "")]), "nothing half-done is left; the stable name is there"


@needs_platform
@KERN_BACKGROUND
def test_an_archive_that_fails_its_checksum_is_never_run(machine):
    home, project, base = machine
    unplaced(home, project)
    path = fake_bin(base)
    uv_in_place(home)
    release(home, corrupt=True)
    assert run(home, path, project, "--hook", stdin=START).returncode == 0
    assert any(ASSET in line for line in settled(home))
    assert not kern_bin(home).exists()
    assert not any(line.startswith("kern ") for line in calls(home))


@needs_platform
@KERN_BACKGROUND
def test_a_first_start_with_components_places_the_binary_before_the_components_step_runs_through_it(machine):
    """The components step runs through the se binary (components/start): where it is not in place,
    the start fetches it first, within the kern step's wait and without starting it; the step then
    runs, and the kern step starts the binary now in place."""
    home, project, base = machine
    kern_bin(home).unlink()
    path = fake_bin(base)
    uv_in_place(home)
    release(home)
    result = run(home, path, project, "--hook", stdin=START)
    assert result.returncode == 0 and result.stdout == '{"greeting": 1}\n', result.stdout + result.stderr
    log = settled(home)
    fetch = next(i for i, line in enumerate(log) if ASSET in line)
    step = log.index(f"components start-components --se {SE_ROOT} --root {sh(project)}")
    core = log.index(f"kern start --root {sh(project)} --home {SE_ROOT}")
    assert fetch < step < core, log
    assert greeting_call(home).endswith(f"--kern-bin {sh(kern_bin(home))}")


@COMPONENTS
def test_a_binary_that_cannot_be_placed_for_the_components_step_stops_the_start_naming_the_remedy(machine):
    home, project, base = machine
    kern_bin(home).unlink()
    path = fake_bin(base)
    uv_in_place(home)
    result = run(home, path, project, "--hook", stdin=START)
    assert result.returncode == 1, result.stdout + result.stderr
    note = (f"se bootstrap: SE cannot start: the se binary {sh(kern_bin(home))}, which resolves the "
            f"components of {sh(project)}/se.toml, is not in place: no {NAME} {APP_VERSION} release at {APP_BASE}, "
            f"and no go to build it from {sh(ROOT)}/{BUILD_DIR}; start the session again once it is, or run: "
            f"bash {SE_ROOT}/scripts/bootstrap.sh --binary")
    assert note in result.stdout.splitlines() and result.stdout.splitlines()[-1] == not_in_place(home)
    steps = start_steps(home)
    assert not steps["modules"] and not steps["identity"] and not steps["hooks"]
    assert not any(line.startswith("kern ") for line in calls(home)), "no core starts"


@KERN_BACKGROUND
def test_with_no_release_kern_is_built_from_ses_kern_and_the_start_waits_for_it(machine):
    home, project, base = machine
    unplaced(home, project)
    path = fake_bin(base)
    uv_in_place(home)
    # A fake go: `go build -o <out> ./cmd/se` in SE's components/ writes the fake binary.
    (path / "go").write_text(f"""#!/bin/sh
echo "go $* in $PWD" >> "$HOME/calls"
cat > "$3" <<'KERN'
{FAKE_KERN}KERN
chmod +x "$3"
""", encoding="utf-8", newline="\n")
    (path / "go").chmod(0o755)
    assert run(home, path, project, "--hook", stdin=START).returncode == 0
    assert greeting_call(home).endswith(f"--kern-bin {sh(kern_bin(home))}")
    log = settled(home)
    assert any(line.startswith("go build -o ") and line.endswith(f"{PACKAGE} in {sh(ROOT)}/{BUILD_DIR}") for line in log)
    assert f"kern start --root {sh(project)} --home {SE_ROOT}" in log and os.access(kern_bin(home), os.X_OK)


@needs_platform
@KERN_BACKGROUND
def test_a_fetch_that_outlasts_the_wait_goes_on_and_the_start_names_kern_failed(machine):
    """SE_KERN_WAIT bounds the wait within the host's hook budget: past it the fetch goes on in its
    background, and the start, whose binary is not in place to greet, ends naming why, with the remedy."""
    home, project, base = machine
    unplaced(home, project)
    path = fake_bin(base)
    uv_in_place(home)
    release(home)
    (path / "sleep").unlink()
    (path / "sleep").write_text("#!/bin/sh\nexit 0\n", encoding="utf-8", newline="\n")
    (path / "sleep").chmod(0o755)
    # The fetch's archive read waits for the test's word, so it outlasts a wait of 0 s.
    (path / "curl").write_text((path / "curl").read_text(encoding="utf-8").replace(
        'case "$*" in */releases/download/*)', 'case "$*" in *.tar.gz*|*.zip*) while [ ! -f "$HOME/go-on" ]; do :; done ;; esac\n'
        'case "$*" in */releases/download/*)', 1), encoding="utf-8", newline="\n")
    result = run(home, path, project, "--hook", stdin=START, SE_KERN_WAIT="0")
    assert result.returncode == 0, result.stdout + result.stderr
    assert result.stdout.splitlines()[-1] == not_in_place(home, (
        f"fetching the {NAME} {APP_VERSION} release for {PLATFORM} took longer than 0 s and goes on "
        f"in the background; start the session again once {sh(kern_bin(home))} is in place"))
    (home / "go-on").touch()
    assert f"kern start --root {sh(project)} --home {SE_ROOT}" in settled(home, "--kern-fetch"), "the fetch went on"


@KERN_STEP
def test_with_no_release_and_no_go_kern_failed_names_both(machine):
    home, project, base = machine
    unplaced(home, project)
    path = fake_bin(base)
    uv_in_place(home)
    result = run(home, path, project, "--hook", stdin=START)
    assert result.returncode == 0
    assert result.stdout.splitlines()[-1] == not_in_place(home, f"no {NAME} {APP_VERSION} release at {APP_BASE}, "
                                                                f"and no go to build it from {sh(ROOT)}/{BUILD_DIR}")


@KERN_STEP
def test_where_origin_names_no_home_the_start_fetches_nothing_and_builds_from_its_folder(machine):
    """app-binary answers `-` for the download base where the checkout's origin names no home: no
    release is asked for, and the start builds the binary from its folder as where none matches."""
    home, project, base = machine
    unplaced(home, project)
    path = fake_bin(base)
    uv_in_place(home)
    (home / "app-binary").write_text(f"{NAME} {APP_VERSION} - {BUILD_DIR} {PACKAGE}\n", encoding="utf-8",
                                     newline="\n")
    result = run(home, path, project, "--hook", stdin=START)
    assert result.returncode == 0
    assert result.stdout.splitlines()[-1] == not_in_place(home, (
        f"no {NAME} {APP_VERSION} release to fetch: the origin of {sh(ROOT)} names no home, and no go to build "
        f"it from {sh(ROOT)}/{BUILD_DIR}"))
    assert not any(line.startswith("curl") for line in calls(home))


@KERN_STEP
def test_a_start_outside_a_git_checkout_starts_the_core_for_ses_root(machine):
    """A session started without sources (docs/install.md "Cloud sessions"), as the cloud's /home/user: kern is
    required, so its core starts for SE's root (docs/boot.md "Required components") and is named
    there; the project gets no binary named, so its later hooks fail open as before. It runs a copy
    of SE's scripts, as the core's files go into SE's root."""
    (machine[1] / ".git").rmdir()
    home, project, path = kern_in_place(machine)
    se = machine[2] / "se"
    shutil.copytree(ROOT / "scripts", se / "scripts")
    for name in ("se.toml", "se.lock"):
        shutil.copy(ROOT / name, se / name)
    env_file = machine[2] / "claude-env"
    env = {"HOME": sh(home), "PATH": tool_path(path), "CLAUDE_PROJECT_DIR": sh(project), "CLAUDE_ENV_FILE": sh(env_file)}
    result = subprocess.run([BASH, sh(se / "scripts" / "bootstrap.sh"), "--hook"], env=env, capture_output=True,
                            text=True, timeout=60, input=START)
    assert result.returncode == 0 and result.stdout == '{"greeting": 1}\n', result.stdout + result.stderr
    kern = [line for line in calls(home) if line.startswith("kern ")]
    assert kern == [f"kern start --root {sh(se)} --home {sh(se)}", f"kern hook SessionStart --root {sh(se)} <<{START}"]
    assert (se / ".se" / ".runtime" / "kern.path").read_text(encoding="utf-8") == f"{sh(kern_bin(home))}\n"
    assert not (project / ".se" / ".runtime" / "kern.path").exists(), "the project's hooks fail open"
    assert greeting_call(home).endswith(f"--kern-bin {sh(kern_bin(home))}")
    assert f'export PATH="{sh(home)}/.se/bin:$PATH"' in env_file.read_text(encoding="utf-8").splitlines()


@pytest.mark.parametrize("worktree", (False, True), ids=("subfolder", "linked-worktree"))
@KERN_STEP
def test_a_start_in_a_subfolder_of_a_checkout_or_a_linked_worktree_starts_the_core(machine, worktree):
    home, project, path = kern_in_place(machine)
    if worktree:  # a linked worktree's .git is a file naming its git directory
        (project / ".git").rmdir()
        (project / ".git").write_text("gitdir: /elsewhere/.git/worktrees/project\n", encoding="utf-8")
    else:
        project = project / "docs"
        project.mkdir()
    result = run(home, path, project, "--hook", stdin=START)
    assert result.returncode == 0, result.stdout + result.stderr
    assert [line for line in calls(home) if line.startswith("kern ")][0] == f"kern start --root {sh(project)} --home {SE_ROOT}"
    assert greeting_call(home).endswith(f"--kern-bin {sh(kern_bin(home))}")


@KERN_STEP
def test_bootstrap_outside_a_session_leaves_kern_alone(machine):
    home, project, base = machine
    path = fake_bin(base)
    uv_in_place(home)
    assert run(home, path, project).returncode == 0
    assert calls(home) and not any(line.startswith("kern ") for line in calls(home)), "no core starts"


@KERN_STEP
def test_without_a_pin_kern_failed_names_it(machine):
    """kern is required: where se_modules.py app-binary answers nothing, no binary is in place to
    greet, and the start ends naming why; nothing is fetched or started."""
    home, project, base = machine
    unplaced(home, project)
    path = fake_bin(base)
    uv_in_place(home)
    (home / "app-binary").unlink()  # se_modules.py app-binary answers nothing
    result = run(home, path, project, "--hook", stdin=START)
    assert result.returncode == 0
    assert result.stdout.splitlines()[-1] == (
        f"SE cannot start: the se binary, which writes the start report, is not in place: SE names no application "
        f"binary for {sh(project)} (se_modules.py app-binary); start the session again once it is, or run: bash "
        f"{SE_ROOT}/scripts/bootstrap.sh --binary")
    assert not any(line.startswith(("curl", "kern ")) for line in calls(home))


# The core switch (docs/running.md "Machine-local `~/.se/local.toml`", scripts/switches/hooks.toml):
# SE_HOOK_CORE in the environment, else [hooks] core in ~/.se/local.toml.
OFF_VALUES = ("off", "OFF", "Off")
ON_VALUES = ("", " off", "off ", "0", "false", "on")
ENV_NOTE = "SE: no core at this start: SE_HOOK_CORE is off in the environment; the hooks answer without one"
LOCAL_NOTE = "SE: no core at this start: [hooks] core is off in ~/.se/local.toml; the hooks answer without one"


def kern_in_place(machine) -> tuple[Path, Path, Path]:
    """uv, Python and the binary in place, the logs empty: the start the switch decides."""
    home, project, base = machine
    path = fake_bin(base)
    uv_in_place(home)
    return home, project, path


def local_file(home: Path, text: str) -> None:
    (home / ".se" / "local.toml").write_text(text, encoding="utf-8", newline="\n")


def files(*folders: Path) -> list[str]:
    return sorted(p.relative_to(folder).as_posix() for folder in folders for p in folder.rglob("*"))


def core_started(home: Path) -> bool:
    return any(line.startswith("kern ") for line in calls(home))


@SWITCH
def test_the_switch_rows_default_is_the_starts_behaviour(machine):
    sys.path.insert(0, str(ROOT / "scripts"))
    import se_switches

    [row] = [switch for switch in se_switches.load().switches if switch.name == "SE_HOOK_CORE"]
    assert (row.default, row.reader) == ("on", "scripts/bootstrap.sh")
    home, project, path = kern_in_place(machine)
    assert run(home, path, project, "--hook", stdin=START).returncode == 0
    assert core_started(home) and (project / ".se" / ".runtime" / "kern.path").exists()


@SWITCH
def test_an_empty_hook_core_variable_starts_as_unset(machine):
    home, project, path = kern_in_place(machine)
    seen = []
    for variables in ({}, {"SE_HOOK_CORE": ""}):
        env_file = home.parent / "env"
        result = run(home, path, project, "--hook", stdin=START, CLAUDE_ENV_FILE=sh(env_file), **variables)
        seen.append((result.returncode, result.stdout, calls(home), files(project, home),
                     env_file.read_text(encoding="utf-8")))
        (home / "calls").unlink()
        env_file.unlink()
    assert seen[0] == seen[1]
    assert not any("hooks-core" in line for line in seen[0][2])


@pytest.mark.parametrize("text", (None, '[paths]\nobs = "~/src/obs"\n'))
@SWITCH
def test_without_hooks_in_the_local_file_the_start_reads_no_setting(machine, text):
    home, project, path = kern_in_place(machine)
    if text is not None:
        local_file(home, text)
    assert run(home, path, project, "--hook", stdin=START).returncode == 0
    assert not any("hooks-core" in line for line in calls(home))
    assert core_started(home)


@pytest.mark.parametrize(("variables", "text", "note"), [
    *(({"SE_HOOK_CORE": value}, None, ENV_NOTE) for value in OFF_VALUES),
    ({"SE_HOOK_CORE": "off"}, '[hooks]\ncore = "on"\n', ENV_NOTE),
    ({}, '[hooks]\ncore = "off"\n', LOCAL_NOTE),
    ({}, '[hooks]\ncore = "OFF"\n', LOCAL_NOTE),
    ({}, "[hooks]\ncore = false\n", LOCAL_NOTE),
], ids=["off", "OFF", "Off", "environment first", "local", "local OFF", "local false"])
@SWITCH
def test_hook_core_off_starts_no_core_and_says_so(machine, variables, text, note):
    home, project, path = kern_in_place(machine)
    if text is not None:
        local_file(home, text)
    runtime = project / ".se" / ".runtime"
    runtime.mkdir(parents=True)
    (runtime / "kern.path").write_text(f"{sh(kern_bin(home))}\n", encoding="utf-8")  # an earlier session's
    env_file = home / "env"
    result = run(home, path, project, "--hook", stdin=START, CLAUDE_ENV_FILE=sh(env_file), **variables)
    assert (result.returncode, result.stdout) == (0, '{"greeting": 1}\n'), result.stderr
    assert not core_started(home)
    # The hooks step alone reads which binary is SE's and runs its start-hooks; no core starts.
    assert sum("app-binary" in line for line in calls(home)) == 1
    assert not any(line.startswith("curl") for line in calls(home))
    assert any(line.startswith("hooks start-hooks ") for line in calls(home))
    assert not (runtime / "kern.path").exists() and not (runtime / "kern-session-start.json").exists()
    assert f"{sh(home)}/.se/bin" not in env_file.read_text(encoding="utf-8")
    greeting = greeting_call(home)
    reason = note.removeprefix("SE: no core at this start: ").removesuffix("; the hooks answer without one")
    assert greeting.endswith(f"--note {note} --kern-off {reason}"), greeting
    assert "--kern-bin" not in greeting and "--kern-failed" not in greeting
    assert any("hooks-core" in line for line in calls(home)) == (not variables)


@pytest.mark.parametrize("value", ON_VALUES)
@SWITCH
def test_any_other_hook_core_value_starts_the_core_as_today(machine, value):
    home, project, path = kern_in_place(machine)
    assert run(home, path, project, "--hook", stdin=START, SE_HOOK_CORE=value).returncode == 0
    assert core_started(home) and "no core at this start" not in greeting_call(home)


@pytest.mark.parametrize("text", ('[hooks]\ncore = "on"\n', "[hooks]\ncore = true\n",
                                  "[hooks]\ncore = 1\n", '[hooks]\ncor = "off"\n'))
@SWITCH
def test_a_local_file_that_does_not_say_off_leaves_the_hooks_on(machine, text):
    home, project, path = kern_in_place(machine)
    local_file(home, text)
    assert run(home, path, project, "--hook", stdin=START).returncode == 0
    assert any("hooks-core" in line for line in calls(home))
    assert core_started(home) and "no core at this start" not in greeting_call(home)


# --binary (RUNME.conf's `get se` line): the binary placed and linked, nothing started. It writes
# into the SE it runs from (.se/.runtime/runme-se), so these run a copy of the script in a folder
# of their own, never in this checkout.
def binary_root(base: Path) -> Path:
    root = base / "se"
    (root / "scripts").mkdir(parents=True)
    for name in ("bootstrap.sh", "hosts.sh"):
        shutil.copy2(SCRIPT.parent / name, root / "scripts" / name)
    return root


def run_binary(home: Path, path: Path, root: Path, mode: str = "--binary") -> subprocess.CompletedProcess:
    env = {"HOME": sh(home), "PATH": tool_path(path)}
    return subprocess.run([BASH, sh(root / "scripts" / "bootstrap.sh"), mode], env=env,
                          capture_output=True, text=True, timeout=60, cwd=root)


def placed(home: Path, root: Path) -> None:
    """The binary in place and linked as its stable name, RUNME's record written, nothing started."""
    assert os.access(kern_bin(home), os.X_OK)
    stable = home / ".se" / "bin" / (NAME + (".exe" if WINDOWS else ""))
    assert stable.exists()
    assert (root / ".se" / ".runtime" / "runme-se").read_text(encoding="utf-8") == f"{APP_VERSION}\n"
    assert not (root / ".se" / ".runtime" / "kern.path").exists()
    assert not any(line.startswith("kern ") for line in calls(home)), "--binary starts nothing"
    assert not any(" sync" in line or " identity " in line or "start-hooks" in line for line in calls(home))


@needs_platform
@BINARY
def test_binary_fetches_the_release_in_the_foreground_links_it_and_starts_nothing(machine):
    home, _, base = machine
    kern_bin(home).unlink()  # --binary places it
    root = binary_root(base)
    release(home)
    result = run_binary(home, fake_bin(base), root)
    assert result.returncode == 0, result.stdout + result.stderr
    placed(home, root)
    assert any(ASSET in line for line in calls(home))


@needs_platform
@BINARY
def test_release_binary_places_the_release_and_links_nothing_so_a_trial_start_switches_nothing(machine):
    """`--release-binary` (go_door.py `release_binary`): the pinned release fetched to
    ~/.se/bin/<name>-<version>, its path the one line on stdout; the machine's ~/.se/bin/<name>, RUNME's
    record and every start are left alone."""
    home, _, base = machine
    kern_bin(home).unlink()
    root = binary_root(base)
    release(home)
    result = run_binary(home, fake_bin(base), root, "--release-binary")
    assert result.returncode == 0, result.stdout + result.stderr
    assert result.stdout.strip().splitlines()[-1] == sh(kern_bin(home)) and os.access(kern_bin(home), os.X_OK)
    assert not (home / ".se" / "bin" / (NAME + (".exe" if WINDOWS else ""))).exists()
    assert not (root / ".se" / ".runtime" / "runme-se").exists()
    assert not any(line.startswith("kern ") for line in calls(home))


@BINARY
def test_binary_builds_with_go_where_no_release_matches(machine):
    home, _, base = machine
    kern_bin(home).unlink()  # --binary places it
    root = binary_root(base)
    path = fake_bin(base)
    (path / "go").write_text(f"""#!/bin/sh
echo "go $* in $PWD" >> "$HOME/calls"
cat > "$3" <<'KERN'
{FAKE_KERN}KERN
chmod +x "$3"
""", encoding="utf-8", newline="\n")
    (path / "go").chmod(0o755)
    (root / BUILD_DIR).mkdir()
    (root / BUILD_DIR / "go.mod").write_text("module se/components\n", encoding="utf-8")
    result = run_binary(home, path, root)
    assert result.returncode == 0, result.stdout + result.stderr
    placed(home, root)
    assert any(line.startswith("go build -o ") and line.endswith(f"{PACKAGE} in {sh(root)}/{BUILD_DIR}")
               for line in calls(home))


@BINARY
def test_binary_without_a_release_or_go_names_both_in_one_line_and_exits_1(machine):
    home, _, base = machine
    kern_bin(home).unlink()  # --binary places it
    root = binary_root(base)
    result = run_binary(home, fake_bin(base), root)
    assert result.returncode == 1
    lines = [line for line in result.stdout.splitlines() if " release at " in line]
    assert lines == [f"se bootstrap: no {NAME} {APP_VERSION} release at {APP_BASE}, and no go to build it "
                     f"from {sh(root)}/{BUILD_DIR}"], result.stdout
    assert not (root / ".se" / ".runtime" / "runme-se").exists()


# kern for the installed SE (scripts/bootstrap.sh kern_place, docs/modules.md "Modules"): an SE that pins kern
# by [components.kern] gets its clone synced before the core starts where it is missing or off the
# commit se.lock locks; at that commit, no process starts.
LOCKED = "b" * 40


def pinning_se(base: Path, head: str | None) -> Path:
    """A copy of SE's start scripts in a folder of its own that pins kern, its clone at `head`."""
    root = binary_root(base)
    (root / "se.toml").write_text('[components.kern]\ngo = "components/go.mod"\n',
                                  encoding="utf-8", newline="\n")
    (root / "se.lock").write_text(f'[components.obs]\nversion = "4.0.1"\nref = "{"a" * 40}"\n\n'
                                  f'[components.kern]\nversion = "0.14.1"\nref = "{LOCKED}"\n',
                                  encoding="utf-8", newline="\n")
    if head is not None:
        (root / ".se" / "modules" / "kern" / ".git").mkdir(parents=True)
        (root / ".se" / "modules" / "kern" / ".git" / "HEAD").write_text(f"{head}\n", encoding="utf-8")
    return root


def run_hook(home: Path, path: Path, project: Path, root: Path) -> subprocess.CompletedProcess:
    env = {"HOME": sh(home), "PATH": tool_path(path), "CLAUDE_PROJECT_DIR": sh(project)}
    return subprocess.run([BASH, sh(root / "scripts" / "bootstrap.sh"), "--hook"], env=env, input=START,
                          capture_output=True, text=True, timeout=60)


def kern_syncs(home: Path, root: Path) -> list[str]:
    return [line for line in calls(home) if f"se_modules.py --root {sh(root)} sync kern" in line]


@pytest.mark.parametrize("head", [None, "c" * 40], ids=["missing", "off-the-lock"])
@KERN_PLACE
def test_a_start_places_the_installed_ses_kern_before_the_core_where_it_is_missing(machine, head):
    home, project, base = machine
    root = pinning_se(base, head)
    path = fake_bin(base)
    uv_in_place(home)
    assert run_hook(home, path, project, root).returncode == 0
    log = calls(home)
    assert len(kern_syncs(home, root)) == 1
    locate = next(i for i, line in enumerate(log) if " app-binary " in line)
    assert log.index(kern_syncs(home, root)[0]) < locate, "placed before the core's binary is located"
    assert "placing kern" not in greeting_call(home)


@KERN_PLACE
def test_an_ses_kern_at_its_lock_starts_no_process(machine):
    home, project, base = machine
    root = pinning_se(base, LOCKED)
    path = fake_bin(base)
    uv_in_place(home)
    assert run_hook(home, path, project, root).returncode == 0
    assert kern_syncs(home, root) == [] and any(" app-binary " in line for line in calls(home))


@KERN_PLACE
def test_a_failed_placement_is_named_in_the_greeting_and_the_start_goes_on(machine):
    home, project, base = machine
    root = pinning_se(base, None)
    path = fake_bin(base)
    uv_in_place(home)
    (home / "kern-sync-fails").touch()
    assert run_hook(home, path, project, root).returncode == 0
    assert (f"--note SE: placing kern for {sh(root)} failed, so this start goes on without it: error: "
            "module kern: git clone failed") in greeting_call(home)
    assert any(" app-binary " in line for line in calls(home)), "the core step goes on"


@BINARY
def test_binary_places_kern_before_it_builds_the_binary_on_it(machine):
    """The build fallback builds $pins/$builddir, whose go.mod replaces kern by the placed clone:
    --binary syncs it first; the build names its folder and package, no default of kern/."""
    home, _, base = machine
    kern_bin(home).unlink()  # --binary places it
    root = pinning_se(base, None)
    path = fake_bin(base)
    (path / "go").write_text(f"""#!/bin/sh
echo "go $* in $PWD" >> "$HOME/calls"
cat > "$3" <<'KERN'
{FAKE_KERN}KERN
chmod +x "$3"
""", encoding="utf-8", newline="\n")
    (path / "go").chmod(0o755)
    (root / BUILD_DIR).mkdir()
    (root / BUILD_DIR / "go.mod").write_text("module se/components\n\nreplace kern => ../.se/modules/kern\n",
                                             encoding="utf-8")
    result = run_binary(home, path, root)
    assert result.returncode == 0, result.stdout + result.stderr
    log = calls(home)
    build = next(i for i, line in enumerate(log) if line.startswith("go build -o "))
    assert log[build].endswith(f"{PACKAGE} in {sh(root)}/{BUILD_DIR}")
    assert log.index(kern_syncs(home, root)[0]) < build
    assert "$se_root/kern" not in SCRIPT.read_text(encoding="utf-8"), "--kern-build names its folder"
