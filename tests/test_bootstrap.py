"""The session's start: bootstrap.sh brings uv and Python and hands over; se_bootstrap.py places the
se binary and runs the start's steps through it, saying what it cannot do.

One entry-point test runs the real bootstrap.sh under bash with a fake uv, curl and git on its PATH
(the shell's whole part: git, uv, Python, the hand-over). Every other test calls
scripts/se_bootstrap.py's `main` in-process: the se binary, go and SE's scripts are answered by the
process door's fake (`fake_processes`), the start that runs again after an update by the shell
door's (`fake_shell`), the release by a fake `download`, and the detached placement by a fake
`detach` that runs it in this process.
"""
from __future__ import annotations

import contextlib
import hashlib
import io
import os
import platform
import shutil
import subprocess
import sys
import tarfile
import tomllib
import zipfile
from dataclasses import dataclass, field
from pathlib import Path

import pytest

import child_environment
import fake_processes as fake_programs
import go_door
import se_bootstrap
import se_modules
from shell_paths import BASH, WINDOWS, drop_tool, link_tools, sh, tool_path

ROOT = Path(__file__).resolve().parents[1]
SCRIPT = ROOT / "scripts" / "bootstrap.sh"
# SE's own binary, as se_modules.py app-binary answers it (components/release.toml): kern's core plus
# SE's Go components, the binary `se`. The start fetches, builds and starts it, not the bare kern.
APP = tomllib.loads((ROOT / "components" / "release.toml").read_text(encoding="utf-8"))
NAME, APP_VERSION = APP["binary"], APP["version"]
# The download base app-binary answers: release.toml's path under the home origin names (se_home.py).
APP_BASE = "https://example.com/alice/project/" + APP["download"].replace("{version}", APP_VERSION)
BUILD_DIR, PACKAGE = "components", APP["package"]
START = '{"session_id":"s1","hook_event_name":"SessionStart"}'
GREETING = '{"greeting": 1}\n'
EXE = ".exe" if os.name == "nt" else ""


def P(path: Path) -> str:
    """`path` as the start's lines name it."""
    return Path(path).as_posix()


# --- The shell: one entry-point test --------------------------------------------------------------

TOOLS = ("bash", "sh", "dirname", "cat", "chmod", "mkdir", "touch", "uname")
# A fake uv: `python find` fails until `python install` ran; `run`, the hand-over, logs the TLS
# variables and its stdin and answers for se_bootstrap.py; every call is logged.
FAKE_UV = """#!/bin/sh
echo "uv $*" >> "$HOME/calls"
case "$1 $2" in
  "python find") [ -f "$HOME/python" ]; exit ;;
  "python install") touch "$HOME/python"; exit 0 ;;
esac
if [ "$1" = run ]; then
  echo "env native=${UV_NATIVE_TLS-unset} system=${UV_SYSTEM_CERTS-unset}" >> "$HOME/calls"
  echo "stdin $(cat)" >> "$HOME/calls"
  echo "handed over"; exit 3
fi
"""
INSTALLER = f"""mkdir -p "$HOME/.local/bin"
cat > "$HOME/.local/bin/uv" <<'UV'
{FAKE_UV}UV
chmod +x "$HOME/.local/bin/uv"
"""
# A fake uv installer, as astral.sh's: puts uv into ~/.local/bin, or fails while "offline".
FAKE_CURL = f"""#!/bin/sh
echo "curl $*" >> "$HOME/calls"
[ -f "$HOME/offline" ] && exit 6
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


def fake_bin(base: Path, *, git: bool = True) -> Path:
    """A PATH holding only the shell tools the script uses, a fake curl and PowerShell and, optionally, git."""
    folder = link_tools(base / "bin", TOOLS)
    for name, script in (("curl", FAKE_CURL), ("powershell", FAKE_POWERSHELL)):
        (folder / name).write_text(script, encoding="utf-8", newline="\n")
        (folder / name).chmod(0o755)
    if git:
        (folder / "git").write_text("#!/bin/sh\n", encoding="utf-8", newline="\n")
        (folder / "git").chmod(0o755)
    return folder


def shell_calls(home: Path) -> list[str]:
    log = home / "calls"
    return log.read_text(encoding="utf-8").splitlines() if log.exists() else []


@pytest.mark.skipif(BASH is None, reason="bootstrap.sh runs in bash")
@pytest.mark.spawns("entry: scripts/bootstrap.sh")
def test_bootstrap_sh_brings_git_uv_and_python_then_hands_over_its_arguments_stdin_and_lines(tmp_path):
    """The shell's part: git missing names the one line to run; uv and Python go into an empty home,
    an interrupted first start finishes when run again, the session's later shells find uv through
    Claude's env file, and the start hands over to se_bootstrap.py with its arguments, its stdin,
    the lines it said and UV_NATIVE_TLS turned into UV_SYSTEM_CERTS; a second start is quiet."""
    home, project, env_file = tmp_path / "home", tmp_path / "project", tmp_path / "env"
    home.mkdir()
    project.mkdir()

    def run(path: Path, *args: str, stdin: str = "") -> subprocess.CompletedProcess:
        env = child_environment.environment(
            {"HOME": sh(home), "PATH": tool_path(path), "CLAUDE_PROJECT_DIR": sh(project),
             "CLAUDE_ENV_FILE": str(env_file), "UV_NATIVE_TLS": "1"},
            unset=["UV_SYSTEM_CERTS", "SE_START_REFRESHED"])
        return subprocess.run([BASH, sh(SCRIPT), *args], env=env, capture_output=True, text=True, timeout=60,
                              input=stdin)

    no_git = run(fake_bin(tmp_path / "no-git", git=False))
    assert no_git.returncode == 1
    assert no_git.stdout.startswith("se bootstrap: git is missing; se's tools run git. Run: ")
    assert shell_calls(home) == []

    path = fake_bin(tmp_path)
    (home / "offline").touch()
    offline = run(path, "--hook", stdin=START)
    assert offline.returncode == 1
    assert "installing uv failed (offline?). Run this again when online" in offline.stdout
    assert offline.stdout.startswith("se bootstrap: installing uv into "), "the plain lines, no greeting"
    (home / "offline").unlink()
    (home / "calls").unlink()

    first = run(path, "--hook", stdin=START)
    assert (first.returncode, first.stdout) == (3, "handed over\n"), first.stderr
    log = shell_calls(home)
    assert log[0] == UV_INSTALL and "uv python install 3.11" in log
    said = (f"--said se bootstrap: installing uv into {sh(home)}/.local/bin (se's scripts run with it) "
            "--said se bootstrap: installing Python 3.11 with uv (se's scripts need 3.11 or newer)")
    assert f"uv run --no-project --python >=3.11 python {sh(ROOT)}/scripts/se_bootstrap.py --hook {said}" in log
    assert log[-2:] == ["env native=unset system=1", f"stdin {START}"]
    assert env_file.read_text(encoding="utf-8") == f'export PATH="{sh(home)}/.local/bin:$PATH"\n'
    assert os.access(home / ".local" / "bin" / "uv", os.X_OK) and (home / "python").is_file()

    (home / "calls").unlink()
    second = run(path, "--binary")
    assert (second.returncode, second.stdout) == (3, "handed over\n")
    assert not any(line.startswith(("curl", "powershell", "uv python install")) for line in shell_calls(home))
    assert f"uv run --no-project --python >=3.11 python {sh(ROOT)}/scripts/se_bootstrap.py --binary" in shell_calls(home)


# A wrapper of the kind a harness puts first on PATH (an rm guard): it hands over to the next file of
# its name on PATH past its own entry.
WRAPPER = "#!/bin/sh\nexec cat \"$@\"\n"


@pytest.mark.skipif(WINDOWS, reason="a shim runs its file by its path there: a wrapper finds no entry of its own")
def test_a_wrapper_first_on_path_stays_first_and_the_tool_after_it_is_in_the_next_rank(tmp_path, monkeypatch):
    wrapper = tmp_path / "wrapper"
    wrapper.mkdir()
    (wrapper / "cat").write_text(WRAPPER, encoding="utf-8", newline="\n")
    (wrapper / "cat").chmod(0o755)
    real = shutil.which("cat")
    if real is None:
        pytest.skip("no cat on this machine")
    monkeypatch.setenv("PATH", f"{wrapper}{os.pathsep}{os.environ['PATH']}")
    path = fake_bin(tmp_path)
    assert (path / "cat").resolve() == (wrapper / "cat").resolve(), "the wrapper stays first"
    assert (path / ".later" / "1" / "cat").resolve() == Path(real).resolve(), "the tool past it, in the next rank"
    assert tool_path(path).split(":")[:2] == [sh(path), sh(path / ".later" / "1")]
    drop_tool(path, "cat")
    assert shutil.which("cat", path=tool_path(path).replace(":", os.pathsep)) is None, "no cat is left"


# --- The start, in-process ------------------------------------------------------------------------

PLATFORM = se_bootstrap.machine_platform(platform.system(), platform.machine())
# The release's archive for this platform: Windows' is a zip of se.exe (kern/tools/release).
ASSET = f"{NAME}-{APP_VERSION}-{PLATFORM}.{'zip' if WINDOWS else 'tar.gz'}"
needs_platform = pytest.mark.skipif(not PLATFORM, reason="kern releases linux, darwin and windows on amd64 and arm64")


class Running:
    """A detached placement as `detach` answers it: done (0) or still going (None)."""

    def __init__(self, code: int | None) -> None:
        self.code = code

    def poll(self) -> int | None:
        return self.code


@dataclass
class Machine:
    """One test's machine: its home, project and fakes, and what they were asked."""

    home: Path
    project: Path
    base: Path
    calls: list[str] = field(default_factory=list)
    refreshes: list[str] = field(default_factory=list)
    flags: set[str] = field(default_factory=set)
    release: dict[str, bytes] = field(default_factory=dict)
    app: tuple[str, ...] | None = (NAME, APP_VERSION, APP_BASE, BUILD_DIR, PACKAGE)
    components_say: str = ""
    update_says: str = ""
    held: list[se_bootstrap.Placement] = field(default_factory=list)
    locates: int = 0

    @property
    def bin(self) -> Path:
        return self.home / ".se" / "bin" / f"{NAME}-{APP_VERSION}{EXE}"

    @property
    def tools(self) -> Path:
        return self.base / "tools"

    def place_binary(self) -> None:
        self.bin.parent.mkdir(parents=True, exist_ok=True)
        self.bin.write_text("the se binary\n", encoding="utf-8")
        self.bin.chmod(0o755)

    def unplaced(self) -> None:
        """A machine's first start of the binary's version: no binary in place, and a project with no
        components, so the kern step places it (its background) and starts it."""
        self.bin.unlink()
        (self.project / "se.toml").write_text("[project]\n", encoding="utf-8", newline="\n")

    def go(self) -> None:
        """A go on PATH, which the start finds to build the binary (the fake answers its build)."""
        tool = self.tools / f"go{EXE}"
        tool.write_text("#!/bin/sh\n", encoding="utf-8", newline="\n")
        tool.chmod(0o755)


def se_binary(machine: Machine):
    """The se binary: each verb logged as the start's steps read it; `start-status` greets unless
    `status-fails`, `start-update` says `update_says` and moves SE where `refresh-moves`, `start-components` says
    `components_say` and stops where `components-stop`, `start` fails where `kern-fails`."""
    def answer(invocation: fake_programs.Invocation):
        words = invocation.words
        verb, said = words[1], " ".join(words[1:])
        if verb == "start-hooks":
            machine.calls.append(f"hooks {said}")
            return 0
        if verb == "templates":
            machine.calls.append(f"file gate {said}")
            return 0
        if verb == "start-status":
            machine.calls.append(f"greeting {said}")
            return 1 if "status-fails" in machine.flags else fake_programs.Answer(0, GREETING)
        if verb == "start-update":
            machine.refreshes.append("update")
            if "refresh-moves" not in machine.flags:
                return fake_programs.Answer(1, machine.update_says)
            return fake_programs.Answer(0, machine.update_says + "SE: 1.0.0 -> 2.0.0, updated at this start\n")
        if verb == "start-components":
            machine.calls.append(f"components {said}")
            return fake_programs.Answer(1 if "components-stop" in machine.flags else 0, machine.components_say)
        given = f" <<{invocation.stdin.decode('utf-8')}" if verb == "hook" else ""
        machine.calls.append(f"kern {said}{given}")
        if verb == "start" and "kern-fails" in machine.flags:
            invocation.options["stderr"].write("kern start: boom\n")
            return 2
        if verb == "hook" and "kern-hook-fails" in machine.flags:
            invocation.options["stderr"].write("kern hook: no answer\n")
            return 1
        if verb == "hook" and "kern-hook-empty" in machine.flags:
            return 1
        return 0
    return answer


def script_call(machine: Machine, name: str):
    def answer(invocation: fake_programs.Invocation):
        words = " ".join(invocation.arguments)
        machine.calls.append(f"{name} {words}")
        if name == "se_modules.py" and "kern-sync-fails" in machine.flags:
            return fake_programs.Answer(1, "error: module kern: git clone failed\n")
        if name == "se_guidance.py" and "forget-fails" in machine.flags:
            return 2
        return 0
    return answer


def go_build(machine: Machine):
    """`go build -o <out> <package>` in the build folder: writes the binary."""
    def answer(invocation: fake_programs.Invocation):
        words = invocation.words
        machine.calls.append(f"go {' '.join(words[1:])} in {P(invocation.cwd)}")
        Path(words[3]).write_text("built\n", encoding="utf-8")
        Path(words[3]).chmod(0o755)
        return 0
    return answer


def archive(corrupt: bool = False) -> dict[str, bytes]:
    """The se binary's release for this platform, as tools/release builds it: the archive and SHA256SUMS."""
    exe = f"{NAME}{EXE}"
    data = io.BytesIO()
    if WINDOWS:
        with zipfile.ZipFile(data, "w") as zipped:
            zipped.writestr(exe, "the released se binary\n")
    else:
        with tarfile.open(fileobj=data, mode="w:gz") as tarred:
            payload = b"the released se binary\n"
            member = tarfile.TarInfo(exe)
            member.size, member.mode = len(payload), 0o755
            tarred.addfile(member, io.BytesIO(payload))
    digest = hashlib.sha256(data.getvalue()).hexdigest()
    return {ASSET: data.getvalue(), "SHA256SUMS": f"{'0' * 64 if corrupt else digest}  {ASSET}\n".encode()}


@pytest.fixture
def machine(tmp_path, monkeypatch, fake_processes, fake_shell) -> Machine:
    home = Path(os.environ["HOME"])
    project = tmp_path / "project"
    project.mkdir()
    (project / ".git").mkdir()  # a checkout: the start's core step runs only inside one
    (project / "se.toml").write_text('[components.obs]\nref = "%s"\n' % ("0" * 40), encoding="utf-8", newline="\n")
    found = Machine(home, project, tmp_path)
    # The se binary in place, as every start after a machine's first leaves it: the components
    # step runs through it (binary_ready); `unplaced` takes it away.
    found.place_binary()
    found.tools.mkdir()
    monkeypatch.setenv("PATH", str(found.tools))
    monkeypatch.setenv("CLAUDE_PROJECT_DIR", str(project))
    for name in ("CLAUDE_ENV_FILE", "SE_START_REFRESHED", "SE_HOOK_CORE", "SE_KERN_WAIT", "SE_HOOK_HOST"):
        monkeypatch.delenv(name, raising=False)
    monkeypatch.chdir(tmp_path)

    def app_binary(se_root: Path, _project: Path):
        found.locates += 1
        found.calls.append("app-binary")
        if found.app is None:
            return None
        return se_modules.AppBinary(*found.app), se_root

    def download(url: str, target: Path, timeout: float) -> bool:
        found.calls.append(f"download {url} to {P(target)} in {timeout} s")
        name = url.rsplit("/", 1)[-1]
        if not url.startswith(APP_BASE + "/") or name not in found.release:
            return False
        target.write_bytes(found.release[name])
        return True

    def detach(argv: list[str], _environment) -> Running:
        placement = se_bootstrap.Placement.parse(argv[argv.index("--place") + 1])
        found.calls.append(f"background {'fetch' if placement.url else 'build'}")
        if "hold" in found.flags:
            found.held.append(placement)
            return Running(None)
        se_bootstrap.place(placement)
        return Running(0)

    monkeypatch.setattr(se_bootstrap, "read_app_binary", app_binary)
    monkeypatch.setattr(se_bootstrap, "download", download)
    monkeypatch.setattr(se_bootstrap, "detach", detach)
    fake_processes.on(lambda invocation: Path(invocation.words[0]).parent == found.bin.parent, se_binary(found))
    for name in ("se_modules.py", "work_tickets.py", "se_guidance.py"):
        fake_processes.on(name, script_call(found, name))
    fake_processes.on("go", go_build(found))

    def again(invocation: fake_programs.Invocation):  # the moved tree's start, run once more
        root = Path(invocation.words[1]).parents[1]
        found.calls.append(f"again {' '.join(invocation.words[2:])}")
        return fake_programs.run_main(lambda _: se_bootstrap.main(["--hook", "--se", str(root)]), invocation)
    fake_shell.on("bash", again)
    return found


@dataclass
class Result:
    returncode: int
    stdout: str


def run(machine: Machine, *args: str, stdin: str = "", said: tuple[str, ...] = ()) -> Result:
    """se_bootstrap.py as bootstrap.sh hands over to it: `args`, the lines the shell said, `stdin`."""
    out = io.StringIO()
    saved = sys.stdin
    sys.stdin = io.StringIO(stdin)
    try:
        with contextlib.redirect_stdout(out):
            code = se_bootstrap.main([*args, *(word for line in said for word in ("--said", line))])
    finally:
        sys.stdin = saved
    return Result(code, out.getvalue())


INSTALLED = ("se bootstrap: installing uv into ~/.local/bin (se's scripts run with it)",
             "se bootstrap: installing Python 3.11 with uv (se's scripts need 3.11 or newer)")


def greeting_call(machine: Machine) -> str:
    [start] = [line for line in machine.calls if line.startswith("greeting start-status ")]
    return start


def not_in_place(machine: Machine, cause: str = "", path: bool = True) -> str:
    """The line a hook start ends with where the se binary, which writes the start report, is not in
    place: no greeting runs, and the start's notes stand as plain lines above it."""
    named = f" {P(machine.bin)}" if path else ""
    return (f"SE cannot start: the se binary{named}, which writes the start report, is not in "
            f"place{': ' + cause if cause else ''}; start the session again once it is, or run: bash "
            f"{P(ROOT)}/scripts/bootstrap.sh --binary")


def start_steps(machine: Machine) -> dict[str, bool]:
    """Which of the steps a compaction skips this start ran."""
    log = machine.calls
    return {"refresh": bool(machine.refreshes),
            "modules": any(line.startswith("components start-components") for line in log),
            "identity": any(line.startswith("work_tickets.py identity ") for line in log),
            "hooks": any(line.startswith("hooks start-hooks") or "core.hooksPath of " in line for line in log),
            "file gate": any(line.startswith("file gate templates gate --runtime ") for line in log)}


def kern_calls(machine: Machine) -> list[str]:
    return [line for line in machine.calls if line.startswith("kern ")]


def test_a_plain_start_runs_the_components_step_through_the_located_binary_and_a_second_is_quiet(machine):
    first = run(machine, said=INSTALLED)
    assert first.returncode == 0 and first.stdout.splitlines() == list(INSTALLED)
    assert "app-binary" in machine.calls, "the binary the components step runs through is located"
    assert [line for line in machine.calls if line.startswith("components ")] == [
        f"components start-components --se {ROOT} --root {machine.project}"]
    second = run(machine)
    assert (second.returncode, second.stdout) == (0, "")
    assert not any(line.startswith("download") for line in machine.calls)


def test_a_project_without_modules_syncs_nothing(machine, fake_processes):
    (machine.project / "se.toml").write_text("[project]\n", encoding="utf-8", newline="\n")
    assert run(machine).returncode == 0
    assert fake_processes.calls == [] and machine.calls == []


def test_the_hook_ends_with_ses_greeting_carrying_what_bootstrap_said(machine):
    result = run(machine, "--hook", said=INSTALLED)
    assert result.returncode == 0
    assert result.stdout == GREETING  # the JSON alone: Claude Code parses the hook's stdout
    start = greeting_call(machine)
    assert start.startswith(f"greeting start-status --se {ROOT} --root {machine.project} --hook --note se "
                            "bootstrap: installing uv into ")
    assert "--note se bootstrap: installing Python 3.11" in start


def test_the_hook_sets_the_projects_commit_identity_at_start(machine):
    """A fresh clone carries the host's default identity until something sets the project's: the
    session's start does, as setup.sh does, through work_tickets.py identity."""
    assert run(machine, "--hook", stdin=START).returncode == 0
    identity = [line for line in machine.calls if line.startswith("work_tickets.py")]
    assert identity == [f"work_tickets.py identity --worktree {machine.project}"]
    assert machine.calls.index(identity[0]) < next(
        index for index, line in enumerate(machine.calls) if line.startswith("greeting "))
    machine.calls.clear()
    assert run(machine).returncode == 0  # outside a session's start: setup.sh's
    assert not any("work_tickets.py" in line for line in machine.calls)


# Copilot's camelCase sessionStart payload (an event registered in camelCase): no project variable,
# so the project is the payload's cwd (scripts/hosts.sh).
COPILOT_START = '{"sessionId":"s1","timestamp":1,"cwd":"%s","source":"startup"}'
# Copilot's start as .github/hooks/se.json registers it: PascalCase `SessionStart`, so a Claude-shaped
# payload, and the hook's environment naming its host.
PASCAL_START = '{"hook_event_name":"SessionStart","session_id":"s1","cwd":"%s","source":"startup"}'


def json_path(path: Path) -> str:
    return str(path).replace("\\", "\\\\")


def copilot_start(machine: Machine, monkeypatch, payload: str) -> Result:
    monkeypatch.delenv("CLAUDE_PROJECT_DIR")
    monkeypatch.setenv("SE_HOOK_HOST", "copilot")
    return run(machine, "--hook", stdin=payload)


@pytest.mark.parametrize("host", ["claude", "copilot camelCase", "copilot PascalCase"])
def test_the_hook_points_the_projects_hooks_at_se_at_start_under_each_hosts_payload(machine, monkeypatch, host):
    """A fresh clone has no core.hooksPath until setup.sh runs: the session's start sets it, under
    Claude's payload (its project variable) and Copilot's two shapes (the payload's cwd), through
    the se binary's start-hooks once the kern step put it in place, which leaves a set one alone
    (components/start)."""
    if host == "claude":
        result = run(machine, "--hook", stdin=START)
    elif host == "copilot camelCase":
        monkeypatch.delenv("CLAUDE_PROJECT_DIR")
        result = run(machine, "--hook", stdin=COPILOT_START % json_path(machine.project))
    else:
        result = copilot_start(machine, monkeypatch, PASCAL_START % json_path(machine.project))
    assert result.returncode == 0
    hooks = [line for line in machine.calls if " start-hooks" in line]
    assert hooks == [f"hooks start-hooks --se {ROOT} --root {machine.project}"]
    log = machine.calls
    assert log.index(f"kern start --root {machine.project} --home {ROOT}") < log.index(hooks[0]) < next(
        index for index, line in enumerate(log) if line.startswith("greeting "))
    machine.calls.clear()
    monkeypatch.setenv("CLAUDE_PROJECT_DIR", str(machine.project))
    assert run(machine).returncode == 0  # outside a session's start: setup.sh's
    assert not any("start-hooks" in line for line in machine.calls)


def test_the_hook_names_the_hooks_it_could_not_set_where_the_binary_is_not_in_place(machine, monkeypatch):
    """Where the kern step could not put the se binary in place, the hooks step sets nothing and
    says so in one line, naming the next start and setup.sh; the start goes on."""
    machine.unplaced()
    monkeypatch.setenv("SE_HOOK_CORE", "off")
    result = run(machine, "--hook", stdin=START)
    assert result.returncode == 0
    assert not any(" start-hooks" in line for line in machine.calls)
    note = (f"se bootstrap: core.hooksPath of {P(machine.project)} not set at this start: the se binary "
            f"{P(machine.bin)} is not in place yet; the next start sets it, or run: sh {P(ROOT)}/scripts/setup.sh "
            f"{P(machine.project)}")
    assert note in result.stdout.splitlines() and result.stdout.splitlines()[-1] == not_in_place(machine)
    assert not any(line.startswith("greeting ") for line in machine.calls), "no binary, no greeting"


def test_a_start_that_moved_se_runs_once_more_carrying_what_it_said(machine):
    machine.flags.add("refresh-moves")
    result = run(machine, "--hook", stdin=START, said=INSTALLED)
    assert result.returncode == 0 and result.stdout == GREETING
    assert machine.refreshes == ["update"]  # once: no loop
    assert "again --hook" in machine.calls
    notes = greeting_call(machine).split(" --hook ")[1]
    assert notes.startswith("--note se bootstrap: installing uv into ")
    assert "--note se bootstrap: installing Python 3.11" in notes
    assert notes.index("installing Python") < notes.index("--note SE: 1.0.0 -> 2.0.0, updated at this start")


def test_every_start_runs_the_update_first_and_hands_its_lines_to_the_session(machine):
    """The update at start (docs/start.md "Start and refresh"): whatever the agent, the start runs
    the update before the components and the greeting, so no session starts on a stale checkout
    or SE; what it says where SE did not move is the session's, line by line."""
    machine.update_says = "Checkout: main fast-forwarded to 1234567\nkern: 3.0.0 -> 3.1.0\n"
    result = run(machine, "--hook", stdin=START)
    assert result.returncode == 0 and result.stdout == GREETING
    assert machine.refreshes == ["update"]
    assert "--note Checkout: main fast-forwarded to 1234567 --note kern: 3.0.0 -> 3.1.0" in greeting_call(machine)
    order = [line.split()[0] for line in machine.calls if line.split()[0] in ("components", "greeting")]
    assert order == ["components", "greeting"]


def test_an_update_whose_binary_cannot_be_placed_starts_with_what_is_in_place_in_one_line(machine):
    """The se binary updates at start (components/start): where it cannot be placed, the update
    fails open, naming why, and the start goes on."""
    machine.unplaced()
    result = run(machine, "--hook", stdin=START)
    assert result.returncode == 0
    assert not machine.refreshes
    assert (f"SE: no update at start: the se binary {P(machine.bin)} is not in place: no {NAME} "
            f"{APP_VERSION} release at {APP_BASE}, and no go to build it from {P(ROOT)}/{BUILD_DIR}") in result.stdout.splitlines()


def test_the_hook_falls_back_to_plain_lines_when_the_greeting_cannot_run(machine):
    machine.flags.add("status-fails")
    failing = run(machine, "--hook", said=INSTALLED)
    assert failing.returncode == 0
    assert failing.stdout.startswith("se bootstrap: installing uv into ")
    assert GREETING not in failing.stdout


def test_a_session_start_starts_the_kern_on_this_machine_and_hands_it_the_start(machine):
    result = run(machine, "--hook", stdin=START)
    assert result.returncode == 0 and result.stdout == GREETING
    assert kern_calls(machine) == [f"kern start --root {machine.project} --home {ROOT}",
                                   f"kern hook SessionStart --root {machine.project} --wait 60s --unanswered 1 <<{START}"]
    assert greeting_call(machine).endswith(f"--kern-bin {P(machine.bin)}")
    assert not any(line.startswith("download") for line in machine.calls), "a binary already here needs no network"
    assert "app-binary" in machine.calls
    # Every later hook finds the binary where the start named it (scripts/se_hook.sh).
    assert go_door.session_file(machine.project).read_text(encoding="utf-8") == f"{P(machine.bin)}\n"


def test_a_failed_session_start_hook_is_reported_as_a_core_failure(machine):
    machine.flags.add("kern-hook-fails")
    run(machine, "--hook", stdin=START)
    assert "--kern-failed" in greeting_call(machine)
    assert "kern hook: no answer" in greeting_call(machine)


def test_a_successful_session_start_without_context_is_not_a_core_failure(machine):
    machine.flags.add("kern-hook-empty")
    run(machine, "--hook", stdin=START)
    assert "--kern-failed" not in greeting_call(machine)


def test_a_copilot_start_finds_the_project_by_its_cwd_greets_as_copilot_and_hands_kern_snake_case(machine, monkeypatch):
    monkeypatch.delenv("CLAUDE_PROJECT_DIR")
    payload = COPILOT_START % json_path(machine.project)
    result = run(machine, "--hook", stdin=payload)
    assert result.returncode == 0 and result.stdout == GREETING
    assert f"--root {machine.project} --hook --host copilot " in greeting_call(machine)
    handed = payload.replace('"sessionId"', '"session_id"')
    assert kern_calls(machine) == [f"kern start --root {machine.project} --home {ROOT}",
                                   f"kern hook SessionStart --root {machine.project} --wait 60s --unanswered 1 <<{handed}"]


def test_a_copilot_start_with_a_claude_shaped_payload_greets_as_copilot(machine, monkeypatch):
    result = copilot_start(machine, monkeypatch, PASCAL_START % json_path(machine.project))
    assert result.returncode == 0 and result.stdout == GREETING
    assert f"--root {machine.project} --hook --host copilot " in greeting_call(machine)


def test_copilot_starts_a_session_once_however_many_sources_fire(machine, monkeypatch):
    """Copilot runs every hook source it finds together; the second start of the same session ends
    quietly, and kern is started once."""
    payload = PASCAL_START % json_path(machine.project)
    first = copilot_start(machine, monkeypatch, payload)
    second = run(machine, "--hook", stdin=payload)
    assert first.stdout == GREETING and (second.returncode, second.stdout) == (0, "")
    assert [line for line in machine.calls if line.startswith("kern start")] == [
        f"kern start --root {machine.project} --home {ROOT}"]
    other = run(machine, "--hook", stdin=payload.replace('"s1"', '"s2"'))
    assert other.stdout == GREETING, "another session starts"


def test_claude_code_starts_are_not_guarded(machine):
    for _ in range(2):
        assert run(machine, "--hook", stdin=START).stdout == GREETING
    assert not list((machine.project / ".se" / ".runtime").glob("start-*.claim"))


def test_a_start_after_a_compaction_skips_the_refresh_modules_identity_and_hooks_and_still_greets(machine):
    """Claude Code fires SessionStart with source "compact" after every compaction: the steps that
    ran at the session's own start do not run again, and the greeting context still comes, so the
    session keeps <se>."""
    result = run(machine, "--hook", stdin=START.replace("}", ',"source":"compact"}'))
    assert result.returncode == 0 and result.stdout == GREETING
    assert start_steps(machine) == dict.fromkeys(("refresh", "modules", "identity", "hooks", "file gate"), False)
    assert greeting_call(machine)


# The guidance record at a clear or a compaction (docs/start.md "Clear and compact"): the notes
# printed to the session are gone from its context, so its start clears their record.

def forget_calls(machine: Machine) -> list[str]:
    return [line for line in machine.calls if line.startswith("se_guidance.py ")]


@pytest.mark.parametrize("source", ("compact", "clear"))
def test_a_clear_or_compaction_clears_the_sessions_guidance_record_after_the_core_starts(machine, source):
    result = run(machine, "--hook", stdin=START.replace("}", f',"source":"{source}"}}'))
    assert result.returncode == 0 and result.stdout == GREETING
    assert forget_calls(machine) == [f"se_guidance.py forget --session s1 --root {machine.project}"]
    starts = [index for index, line in enumerate(machine.calls) if line.startswith("kern start")]
    assert starts and starts[0] < machine.calls.index(forget_calls(machine)[0]), \
        "the record is cleared in the core this start started"


@pytest.mark.distinct("asserts the session's own start keeps its record")
def test_a_sessions_own_start_leaves_its_guidance_record(machine):
    assert run(machine, "--hook", stdin=START).stdout == GREETING
    assert forget_calls(machine) == []


def test_a_record_not_cleared_after_a_compaction_is_said_with_the_command(machine):
    machine.flags.add("forget-fails")
    result = run(machine, "--hook", stdin=START.replace("}", ',"source":"compact"}'))
    assert result.returncode == 0
    assert any(line.startswith("greeting start-status ") and "the guidance record of session s1 was "
               "not cleared after the compact; run: " in line and "se_guidance.py forget --session s1"
               in line for line in machine.calls)


# The reload at a clear or a compaction (docs/start.md "Clear and compact"): SE's version from its
# manifest, as session_reload reads it.
SE_VERSION = __import__("json").loads((ROOT / ".claude-plugin" / "plugin.json").read_text(encoding="utf-8"))["version"]


@pytest.mark.parametrize("source", ("compact", "clear"))
def test_a_clear_or_compaction_after_an_update_reloads_the_core_and_the_guidance_and_greets_again(machine, source):
    """After an update moved the binary's pin and SE under a running session, its next clear or
    compaction stops the old binary's core, starts the new one, asks the session to reread what it
    loaded, and the greeting runs again on the moved SE."""
    old = machine.home / ".se" / "bin" / f"{NAME}-0.0.1{EXE}"
    old.write_text("the old se binary\n", encoding="utf-8")
    old.chmod(0o755)
    runtime = machine.project / ".se" / ".runtime"
    runtime.mkdir(parents=True)
    (runtime / go_door.SESSION_FILE.name).write_text(f"{P(old)}\n", encoding="utf-8", newline="\n")
    record = machine.home / ".se" / ".runtime" / "sessions" / "s1"
    record.parent.mkdir(parents=True)
    record.write_text("SE 0.0.1 at /old/se\n", encoding="utf-8", newline="\n")
    result = run(machine, "--hook", stdin=START.replace("}", f',"source":"{source}"}}'))
    assert result.returncode == 0 and result.stdout == GREETING
    assert kern_calls(machine)[:2] == [f"kern stop --root {machine.project}",
                                       f"kern start --root {machine.project} --home {ROOT}"]
    greeting = greeting_call(machine)
    assert f"--note SE reloaded: the core of {old.name} stopped, and {machine.bin.name} starts in its place" in greeting
    assert (f"--note SE reloaded: this session ran SE 0.0.1 at /old/se and now runs SE {SE_VERSION} at {P(ROOT)}; "
            "reread the agent file the hand-over names") in greeting
    assert greeting.endswith(f"--kern-bin {P(machine.bin)}")
    assert record.read_text(encoding="utf-8") == f"SE {SE_VERSION} at {P(ROOT)}\n"
    assert (runtime / go_door.SESSION_FILE.name).read_text(encoding="utf-8") == f"{P(machine.bin)}\n"


def test_a_start_on_the_same_se_and_binary_reloads_nothing(machine):
    for _ in range(2):
        assert run(machine, "--hook", stdin=START.replace("}", ',"source":"compact"}')).returncode == 0
    assert not any(line.startswith("kern stop") for line in machine.calls)
    assert not any("SE reloaded" in line for line in machine.calls)


def test_copilots_pre_compact_is_a_compactions_start_of_its_own_past_the_sessions_claim(machine, monkeypatch):
    """Copilot names no start source "compact": its PreCompact runs the start, which takes it as a
    compaction's, once, beside the session's own start."""
    payload = PASCAL_START % json_path(machine.project)
    assert copilot_start(machine, monkeypatch, payload).stdout == GREETING
    before = start_steps(machine)
    machine.calls.clear()
    machine.refreshes.clear()
    compact = payload.replace("SessionStart", "PreCompact")
    first, second = (run(machine, "--hook", stdin=compact) for _ in range(2))
    assert first.stdout == GREETING and (second.returncode, second.stdout) == (0, "")
    assert before["modules"] and start_steps(machine) == dict.fromkeys(
        ("refresh", "modules", "identity", "hooks", "file gate"), False)


# The components at start (se start-components, docs/components.md "Required and optional at
# start"): a required one missing stops the start, its message shown as it is.
STOP = ("SE cannot start: the required component obs is missing (project -> obs).\n"
        "No remote's owner offers a repository obs marked as a component (read: origin).\n"
        "Add a remote of an owner that offers it: git remote add <remote> <address>\n")


def test_a_required_component_missing_stops_the_start_and_the_session_is_shown_why(machine):
    machine.components_say = STOP
    machine.flags.add("components-stop")
    result = run(machine, "--hook", stdin=START)
    assert result.returncode == 1 and result.stdout == GREETING
    greeting = greeting_call(machine)
    assert all(f"--note {line}" in greeting for line in STOP.splitlines()), greeting
    steps = start_steps(machine)
    assert steps["modules"] and not steps["identity"] and not steps["hooks"] and not steps["file gate"]
    assert not kern_calls(machine), "no core starts"
    plain = run(machine)
    assert plain.returncode == 1 and plain.stdout == STOP, "without --hook the lines as they are"


def test_an_optional_component_missing_is_a_line_and_the_start_goes_on(machine):
    line = "optional component project -> obs -> style not found on any remote's owner"
    machine.components_say = line + "\n"
    result = run(machine, "--hook", stdin=START)
    assert result.returncode == 0 and result.stdout == GREETING
    assert f"--note {line}" in greeting_call(machine)
    assert start_steps(machine) == dict.fromkeys(("refresh", "modules", "identity", "hooks", "file gate"), True)


def test_a_component_check_that_fails_without_a_word_stops_naming_the_command(machine):
    machine.flags.add("components-stop")
    result = run(machine)
    assert result.returncode == 1
    assert result.stdout.endswith(f"se bootstrap: SE cannot start: checking the components of {P(machine.project)}/se.toml "
                                  f"failed; run: {P(machine.bin)} start-components --se {P(ROOT)} --root "
                                  f"{P(machine.project)}\n"), result.stdout


@pytest.mark.parametrize("source", ['"source":"startup"', '"source":"resume"', '"source":"clear"', None])
def test_every_other_start_runs_every_step(machine, source):
    payload = START if source is None else START.replace("}", f",{source}}}")
    result = run(machine, "--hook", stdin=payload)
    assert result.returncode == 0 and result.stdout == GREETING
    assert start_steps(machine) == dict.fromkeys(("refresh", "modules", "identity", "hooks", "file gate"), True)


def test_the_start_writes_the_file_gates_line_through_the_binary_and_removes_it_without_se_toml(machine):
    """se_hook.sh guards the file tools only where the start left templates-files (docs/templating.md
    "Templates"): the binary's `se templates gate --runtime` writes it where a template claims a path and
    removes it otherwise (components/template); a project without se.toml loses a line an earlier start left."""
    assert run(machine, "--hook", stdin=START).returncode == 0
    assert [line for line in machine.calls if line.startswith("file gate ")] == [
        f"file gate templates gate --runtime {machine.project} --se {ROOT}"]
    line = machine.project / ".se" / ".runtime" / "templates-files"
    line.parent.mkdir(parents=True, exist_ok=True)
    line.write_text("claimed\n", encoding="utf-8")
    (machine.project / "se.toml").unlink()
    machine.calls.clear()
    assert run(machine, "--hook", stdin=START).returncode == 0
    assert not line.exists() and not any(line.startswith("file gate ") for line in machine.calls)


def test_the_session_finds_se_on_its_path_by_a_stable_name(machine, monkeypatch):
    """`se status` works in the session's shells: the start links ~/.se/bin/<name> to the version
    it runs and puts ~/.se/bin on the session's PATH through Claude Code's env file."""
    env_file = machine.base / "env"
    monkeypatch.setenv("CLAUDE_ENV_FILE", str(env_file))
    assert run(machine, "--hook", stdin=START).returncode == 0
    assert f'export PATH="{se_bootstrap.bash_path(machine.home)}/.se/bin:$PATH"\n' in env_file.read_text(encoding="utf-8")
    stable = machine.bin.with_name(NAME + EXE)
    assert os.access(stable, os.X_OK) and os.path.samefile(stable, machine.bin)


def test_bash_path_names_a_windows_drive_as_bash_does():
    assert se_bootstrap.bash_path(Path("/srv/se")) == "/srv/se"
    assert se_bootstrap.bash_path(Path("D:/srv/se")) == "/d/srv/se"


def test_a_failed_start_of_kern_is_named_with_its_cause(machine):
    machine.flags.add("kern-fails")
    assert run(machine, "--hook", stdin=START).returncode == 0
    assert f"--kern-failed {NAME} start: kern start: boom --kern-bin" in greeting_call(machine)
    assert not any("kern hook" in line for line in machine.calls), "no core to hand the start to"


@needs_platform
def test_the_first_start_of_a_version_fetches_its_release_waits_for_it_then_starts_it(machine):
    """kern is required (docs/boot.md "Required components"): the start waits for the fetch in its
    background and hands the greeting the binary it placed."""
    machine.unplaced()
    machine.release = archive()
    result = run(machine, "--hook", stdin=START)
    assert result.returncode == 0 and result.stdout == GREETING
    assert greeting_call(machine).endswith(f"--kern-bin {P(machine.bin)}")
    sums = machine.home / ".se" / "bin" / f"{NAME}-{APP_VERSION}.SHA256SUMS"
    assert f"download {APP_BASE}/SHA256SUMS to {P(sums)} in 2 s" in machine.calls
    assert "background fetch" in machine.calls
    assert f"kern start --root {machine.project} --home {ROOT}" in machine.calls
    assert f"kern hook SessionStart --root {machine.project} --wait 60s --unanswered 1 <<{START}" in machine.calls
    assert os.access(machine.bin, os.X_OK)
    assert machine.bin.read_text(encoding="utf-8") == "the released se binary\n"
    assert sorted(p.name for p in machine.bin.parent.iterdir()) == sorted([
        machine.bin.name, sums.name, NAME + EXE]), "nothing half-done is left; the stable name is there"


@needs_platform
def test_an_archive_that_fails_its_checksum_is_never_run(machine):
    machine.unplaced()
    machine.release = archive(corrupt=True)
    assert run(machine, "--hook", stdin=START).returncode == 0
    assert any(ASSET in line for line in machine.calls)
    assert not machine.bin.exists()
    assert not kern_calls(machine)


@needs_platform
def test_a_first_start_with_components_places_the_binary_before_the_components_step_runs_through_it(machine):
    """The components step runs through the se binary (components/start): where it is not in place,
    the start fetches it first, within the kern step's wait and without starting it; the step then
    runs, and the kern step starts the binary now in place."""
    machine.bin.unlink()
    machine.release = archive()
    result = run(machine, "--hook", stdin=START)
    assert result.returncode == 0 and result.stdout == GREETING
    log = machine.calls
    fetch = next(i for i, line in enumerate(log) if ASSET in line or line == "background fetch")
    step = log.index(f"components start-components --se {ROOT} --root {machine.project}")
    core = log.index(f"kern start --root {machine.project} --home {ROOT}")
    assert fetch < step < core, log
    assert greeting_call(machine).endswith(f"--kern-bin {P(machine.bin)}")


def test_a_binary_that_cannot_be_placed_for_the_components_step_stops_the_start_naming_the_remedy(machine):
    machine.bin.unlink()
    result = run(machine, "--hook", stdin=START)
    assert result.returncode == 1
    note = (f"se bootstrap: SE cannot start: the se binary {P(machine.bin)}, which resolves the "
            f"components of {P(machine.project)}/se.toml, is not in place: no {NAME} {APP_VERSION} release at "
            f"{APP_BASE}, and no go to build it from {P(ROOT)}/{BUILD_DIR}; start the session again once it is, "
            f"or run: bash {P(ROOT)}/scripts/bootstrap.sh --binary")
    assert note in result.stdout.splitlines() and result.stdout.splitlines()[-1] == not_in_place(machine)
    steps = start_steps(machine)
    assert not steps["modules"] and not steps["identity"] and not steps["hooks"]
    assert not kern_calls(machine), "no core starts"


def test_with_no_release_kern_is_built_from_ses_kern_and_the_start_waits_for_it(machine):
    machine.unplaced()
    machine.go()
    assert run(machine, "--hook", stdin=START).returncode == 0
    assert greeting_call(machine).endswith(f"--kern-bin {P(machine.bin)}")
    assert "background build" in machine.calls
    assert any(line.startswith("go build -o ") and line.endswith(f"{PACKAGE} in {P(ROOT)}/{BUILD_DIR}")
               for line in machine.calls)
    assert f"kern start --root {machine.project} --home {ROOT}" in machine.calls and os.access(machine.bin, os.X_OK)


@needs_platform
def test_a_fetch_that_outlasts_the_wait_goes_on_and_the_start_names_kern_failed(machine, monkeypatch):
    """SE_KERN_WAIT bounds the wait within the host's hook budget: past it the fetch goes on in its
    background, and the start, whose binary is not in place to greet, ends naming why, with the remedy."""
    machine.unplaced()
    machine.release = archive()
    machine.flags.add("hold")
    monkeypatch.setenv("SE_KERN_WAIT", "0")
    result = run(machine, "--hook", stdin=START)
    assert result.returncode == 0
    assert result.stdout.splitlines()[-1] == not_in_place(machine, (
        f"fetching the {NAME} {APP_VERSION} release for {PLATFORM} took longer than 0 s and goes on "
        f"in the background; start the session again once {P(machine.bin)} is in place"))
    # Two placements: the update's, which starts nothing, and the kern step's, which starts the core.
    assert [bool(placement.root) for placement in machine.held] == [False, True]
    se_bootstrap.place(machine.held[-1])  # the background goes on
    assert f"kern start --root {machine.project} --home {ROOT}" in machine.calls, "the fetch went on"


def test_with_no_release_and_no_go_kern_failed_names_both(machine):
    machine.unplaced()
    result = run(machine, "--hook", stdin=START)
    assert result.returncode == 0
    assert result.stdout.splitlines()[-1] == not_in_place(machine, f"no {NAME} {APP_VERSION} release at {APP_BASE}, "
                                                                   f"and no go to build it from {P(ROOT)}/{BUILD_DIR}")


def test_where_origin_names_no_home_the_start_fetches_nothing_and_builds_from_its_folder(machine):
    """app-binary answers no download base where the checkout's origin names no home: no release is
    asked for, and the start builds the binary from its folder as where none matches."""
    machine.unplaced()
    machine.app = (NAME, APP_VERSION, "", BUILD_DIR, PACKAGE)
    result = run(machine, "--hook", stdin=START)
    assert result.returncode == 0
    assert result.stdout.splitlines()[-1] == not_in_place(machine, (
        f"no {NAME} {APP_VERSION} release to fetch: the origin of {P(ROOT)} names no home, and no go to build "
        f"it from {P(ROOT)}/{BUILD_DIR}"))
    assert not any(line.startswith("download") for line in machine.calls)


def se_copy(base: Path) -> Path:
    """An installed SE of its own, so what the start writes into SE's root stays out of this checkout."""
    root = base / "se"
    (root / "scripts").mkdir(parents=True)
    return root


def test_a_start_outside_a_git_checkout_starts_the_core_for_ses_root(machine, monkeypatch):
    """A session started without sources (docs/install.md "Cloud sessions"), as the cloud's /home/user: kern is
    required, so its core starts for SE's root (docs/boot.md "Required components") and is named
    there; the project points its later hooks to that core. It runs from a copy of SE, as the
    core's files go into SE's root."""
    (machine.project / ".git").rmdir()
    se = se_copy(machine.base)
    for name in ("se.toml", "se.lock"):
        shutil.copy(ROOT / name, se / name)
    env_file = machine.base / "claude-env"
    monkeypatch.setenv("CLAUDE_ENV_FILE", str(env_file))
    result = run(machine, "--hook", "--se", str(se), stdin=START)
    assert result.returncode == 0 and result.stdout == GREETING
    assert kern_calls(machine) == [f"kern start --root {se} --home {se}", f"kern hook SessionStart --root {se} --wait 60s --unanswered 1 <<{START}"]
    assert go_door.session_file(se).read_text(encoding="utf-8") == f"{P(machine.bin)}\n"
    assert not go_door.session_file(machine.project).exists()
    assert (machine.project / ".se" / ".runtime" / "kern.root").read_text(encoding="utf-8").strip() == str(se)
    assert greeting_call(machine).endswith(f"--kern-bin {P(machine.bin)}")
    assert (f'export PATH="{se_bootstrap.bash_path(machine.home)}/.se/bin:$PATH"'
            in env_file.read_text(encoding="utf-8").splitlines())


@pytest.mark.parametrize("worktree", (False, True), ids=("subfolder", "linked-worktree"))
def test_a_start_in_a_subfolder_of_a_checkout_or_a_linked_worktree_starts_the_core(machine, monkeypatch, worktree):
    project = machine.project
    if worktree:  # a linked worktree's .git is a file naming its git directory
        (project / ".git").rmdir()
        (project / ".git").write_text("gitdir: /elsewhere/.git/worktrees/project\n", encoding="utf-8")
    else:
        project = project / "docs"
        project.mkdir()
        monkeypatch.setenv("CLAUDE_PROJECT_DIR", str(project))
    result = run(machine, "--hook", stdin=START)
    assert result.returncode == 0
    assert kern_calls(machine)[0] == f"kern start --root {project} --home {ROOT}"
    assert greeting_call(machine).endswith(f"--kern-bin {P(machine.bin)}")


def test_bootstrap_outside_a_session_leaves_kern_alone(machine):
    assert run(machine).returncode == 0
    assert machine.calls and not kern_calls(machine), "no core starts"


def test_without_a_pin_kern_failed_names_it(machine):
    """kern is required: where se_modules.py app-binary answers nothing, no binary is in place to
    greet, and the start ends naming why; nothing is fetched or started."""
    machine.unplaced()
    machine.app = None
    result = run(machine, "--hook", stdin=START)
    assert result.returncode == 0
    assert result.stdout.splitlines()[-1] == not_in_place(machine, (
        f"SE names no application binary for {P(machine.project)} (se_modules.py app-binary)"), path=False)
    assert not any(line.startswith(("download", "kern ")) for line in machine.calls)


def test_the_application_binary_is_read_from_se_modules(tmp_path, monkeypatch):
    """The one reader of the binary to run is se_modules (app_root, app_binary), as `se_modules.py
    app-binary` prints it; where it names none, the start has none."""
    app = se_modules.AppBinary(NAME, APP_VERSION, APP_BASE, BUILD_DIR, PACKAGE)
    monkeypatch.setattr(se_modules, "app_root", lambda se_root, project: tmp_path)
    monkeypatch.setattr(se_modules, "app_binary", lambda root: app)
    assert se_bootstrap.read_app_binary(ROOT, tmp_path) == (app, tmp_path)

    def none(_root):
        raise se_modules.ModuleError("no [components.kern] with go")
    monkeypatch.setattr(se_modules, "app_binary", none)
    assert se_bootstrap.read_app_binary(ROOT, tmp_path) is None


# The core switch (docs/running.md "Machine-local `~/.se/local.toml`", scripts/switches/hooks.toml):
# SE_HOOK_CORE in the environment, else [hooks] core in ~/.se/local.toml.
OFF_VALUES = ("off", "OFF", "Off")
ON_VALUES = ("", " off", "off ", "0", "false", "on")
ENV_NOTE = "SE: no core at this start: SE_HOOK_CORE is off in the environment; the hooks answer without one"
LOCAL_NOTE = "SE: no core at this start: [hooks] core is off in ~/.se/local.toml; the hooks answer without one"


def local_file(machine: Machine, text: str) -> None:
    (machine.home / ".se" / "local.toml").write_text(text, encoding="utf-8", newline="\n")


def files(*folders: Path) -> list[str]:
    return sorted(p.relative_to(folder).as_posix() for folder in folders for p in folder.rglob("*"))


def test_the_switch_rows_default_is_the_starts_behaviour(machine):
    import se_switches

    [row] = [switch for switch in se_switches.load().switches if switch.name == "SE_HOOK_CORE"]
    assert (row.default, row.reader) == ("on", "scripts/se_bootstrap.py")
    assert run(machine, "--hook", stdin=START).returncode == 0
    assert kern_calls(machine) and go_door.session_file(machine.project).exists()


def test_an_empty_hook_core_variable_starts_as_unset(machine, monkeypatch):
    seen = []
    env_file = machine.base / "env"
    for value in (None, ""):
        if value is not None:
            monkeypatch.setenv("SE_HOOK_CORE", value)
        monkeypatch.setenv("CLAUDE_ENV_FILE", str(env_file))
        result = run(machine, "--hook", stdin=START)
        seen.append((result.returncode, result.stdout, list(machine.calls), files(machine.project, machine.home),
                     env_file.read_text(encoding="utf-8")))
        machine.calls.clear()
        env_file.unlink()
    assert seen[0] == seen[1]


@pytest.mark.parametrize("text", (None, '[paths]\nobs = "~/src/obs"\n'))
def test_without_hooks_in_the_local_file_the_start_starts_the_core(machine, text):
    if text is not None:
        local_file(machine, text)
    assert se_bootstrap.core_switch({}, machine.home / ".se" / "local.toml") == ""
    assert run(machine, "--hook", stdin=START).returncode == 0
    assert kern_calls(machine)


@pytest.mark.parametrize(("variables", "text", "note"), [
    *(({"SE_HOOK_CORE": value}, None, ENV_NOTE) for value in OFF_VALUES),
    ({"SE_HOOK_CORE": "off"}, '[hooks]\ncore = "on"\n', ENV_NOTE),
    ({}, '[hooks]\ncore = "off"\n', LOCAL_NOTE),
    ({}, '[hooks]\ncore = "OFF"\n', LOCAL_NOTE),
    ({}, "[hooks]\ncore = false\n", LOCAL_NOTE),
], ids=["off", "OFF", "Off", "environment first", "local", "local OFF", "local false"])
def test_hook_core_off_starts_no_core_and_says_so(machine, monkeypatch, variables, text, note):
    if text is not None:
        local_file(machine, text)
    for name, value in variables.items():
        monkeypatch.setenv(name, value)
    runtime = machine.project / ".se" / ".runtime"
    runtime.mkdir(parents=True)
    (runtime / go_door.SESSION_FILE.name).write_text(f"{P(machine.bin)}\n", encoding="utf-8")  # an earlier session's
    env_file = machine.home / "env"
    monkeypatch.setenv("CLAUDE_ENV_FILE", str(env_file))
    result = run(machine, "--hook", stdin=START)
    assert (result.returncode, result.stdout) == (0, GREETING)
    assert not kern_calls(machine)
    # The hooks step alone reads which binary is SE's and runs its start-hooks; no core starts.
    assert machine.locates == 1
    assert not any(line.startswith("download") for line in machine.calls)
    assert any(line.startswith("hooks start-hooks ") for line in machine.calls)
    assert not (runtime / go_door.SESSION_FILE.name).exists() and not (runtime / "kern-session-start.json").exists()
    assert not env_file.exists() or "/.se/bin" not in env_file.read_text(encoding="utf-8")
    greeting = greeting_call(machine)
    reason = note.removeprefix("SE: no core at this start: ").removesuffix("; the hooks answer without one")
    assert greeting.endswith(f"--note {note} --kern-off {reason}"), greeting
    assert "--kern-bin" not in greeting and "--kern-failed" not in greeting
    layer = se_modules.hooks_core(variables, se_modules.load_local(machine.home / ".se" / "local.toml"))[1]
    assert layer == ("environment" if variables else "local")


@pytest.mark.parametrize("value", ON_VALUES)
def test_any_other_hook_core_value_starts_the_core_as_today(machine, monkeypatch, value):
    monkeypatch.setenv("SE_HOOK_CORE", value)
    assert run(machine, "--hook", stdin=START).returncode == 0
    assert kern_calls(machine) and "no core at this start" not in greeting_call(machine)


@pytest.mark.parametrize("text", ('[hooks]\ncore = "on"\n', "[hooks]\ncore = true\n",
                                  "[hooks]\ncore = 1\n", '[hooks]\ncor = "off"\n'))
def test_a_local_file_that_does_not_say_off_leaves_the_hooks_on(machine, text):
    local_file(machine, text)
    assert se_bootstrap.core_switch({}, machine.home / ".se" / "local.toml") == ""
    assert run(machine, "--hook", stdin=START).returncode == 0
    assert kern_calls(machine) and "no core at this start" not in greeting_call(machine)


# --binary (the `get se` entry of se.toml's [runme]): the binary placed and linked, nothing started. It writes
# into the SE it runs from (.se/.runtime/runme-se), so these run with an SE of their own.
def placed(machine: Machine, root: Path) -> None:
    """The binary in place and linked as its stable name, RUNME's record written, nothing started."""
    assert os.access(machine.bin, os.X_OK)
    assert machine.bin.with_name(NAME + EXE).exists()
    assert (root / ".se" / ".runtime" / "runme-se").read_text(encoding="utf-8") == f"{APP_VERSION}\n"
    assert not go_door.session_file(root).exists()
    assert not kern_calls(machine), "--binary starts nothing"
    assert not any(" sync" in line or " identity " in line or "start-hooks" in line for line in machine.calls)


@needs_platform
def test_binary_fetches_the_release_in_the_foreground_links_it_and_starts_nothing(machine):
    machine.bin.unlink()  # --binary places it
    root = se_copy(machine.base)
    machine.release = archive()
    result = run(machine, "--binary", "--se", str(root))
    assert result.returncode == 0, result.stdout
    placed(machine, root)
    assert any(ASSET in line for line in machine.calls) and "background fetch" not in machine.calls


@needs_platform
def test_release_binary_places_the_release_and_links_nothing_so_a_trial_start_switches_nothing(machine):
    """`--release-binary` (go_door.py `release_binary`): the pinned release fetched to
    ~/.se/bin/<name>-<version>, its path the one line on stdout; the machine's ~/.se/bin/<name>, RUNME's
    record and every start are left alone."""
    machine.bin.unlink()
    root = se_copy(machine.base)
    machine.release = archive()
    result = run(machine, "--release-binary", "--se", str(root))
    assert result.returncode == 0, result.stdout
    assert result.stdout.strip().splitlines()[-1] == str(machine.bin) and os.access(machine.bin, os.X_OK)
    assert not machine.bin.with_name(NAME + EXE).exists()
    assert not (root / ".se" / ".runtime" / "runme-se").exists()
    assert not kern_calls(machine)


def test_binary_builds_with_go_where_no_release_matches(machine):
    machine.bin.unlink()  # --binary places it
    root = se_copy(machine.base)
    machine.go()
    (root / BUILD_DIR).mkdir()
    (root / BUILD_DIR / "go.mod").write_text("module se/components\n", encoding="utf-8")
    result = run(machine, "--binary", "--se", str(root))
    assert result.returncode == 0, result.stdout
    placed(machine, root)
    assert any(line.startswith("go build -o ") and line.endswith(f"{PACKAGE} in {P(root)}/{BUILD_DIR}")
               for line in machine.calls)


def test_binary_without_a_release_or_go_names_both_in_one_line_and_exits_1(machine):
    machine.bin.unlink()  # --binary places it
    root = se_copy(machine.base)
    result = run(machine, "--binary", "--se", str(root))
    assert result.returncode == 1
    lines = [line for line in result.stdout.splitlines() if " release at " in line]
    assert lines == [f"se bootstrap: no {NAME} {APP_VERSION} release at {APP_BASE}, and no go to build it "
                     f"from {P(root)}/{BUILD_DIR}"], result.stdout
    assert not (root / ".se" / ".runtime" / "runme-se").exists()


# kern for the installed SE (se_bootstrap.py kern_place, docs/modules.md "Modules"): an SE that pins kern
# by [components.kern] gets its clone synced before the core starts where it is missing or off the
# commit se.lock locks; at that commit, no process starts.
LOCKED = "b" * 40


def pinning_se(base: Path, head: str | None) -> Path:
    """An SE of its own that pins kern, its clone at `head`."""
    root = se_copy(base)
    (root / "se.toml").write_text('[components.kern]\ngo = "components/go.mod"\n', encoding="utf-8", newline="\n")
    (root / "se.lock").write_text(f'[components.obs]\nversion = "4.0.1"\nref = "{"a" * 40}"\n\n'
                                  f'[components.kern]\nversion = "0.14.1"\nref = "{LOCKED}"\n',
                                  encoding="utf-8", newline="\n")
    if head is not None:
        (root / ".se" / "modules" / "kern" / ".git").mkdir(parents=True)
        (root / ".se" / "modules" / "kern" / ".git" / "HEAD").write_text(f"{head}\n", encoding="utf-8")
    return root


def kern_syncs(machine: Machine, root: Path) -> list[str]:
    return [line for line in machine.calls if line == f"se_modules.py --root {root} sync kern"]


@pytest.mark.parametrize("head", [None, "c" * 40], ids=["missing", "off-the-lock"])
def test_a_start_places_the_installed_ses_kern_before_the_core_where_it_is_missing(machine, head):
    root = pinning_se(machine.base, head)
    assert run(machine, "--hook", "--se", str(root), stdin=START).returncode == 0
    log = machine.calls
    assert len(kern_syncs(machine, root)) == 1
    assert log.index(kern_syncs(machine, root)[0]) < log.index("app-binary"), "placed before the binary is located"
    assert "placing kern" not in greeting_call(machine)


def test_an_ses_kern_at_its_lock_starts_no_process(machine):
    root = pinning_se(machine.base, LOCKED)
    assert run(machine, "--hook", "--se", str(root), stdin=START).returncode == 0
    assert kern_syncs(machine, root) == [] and "app-binary" in machine.calls


def test_a_failed_placement_is_named_in_the_greeting_and_the_start_goes_on(machine):
    root = pinning_se(machine.base, None)
    machine.flags.add("kern-sync-fails")
    assert run(machine, "--hook", "--se", str(root), stdin=START).returncode == 0
    assert (f"--note SE: placing kern for {P(root)} failed, so this start goes on without it: error: "
            "module kern: git clone failed") in greeting_call(machine)
    assert "app-binary" in machine.calls, "the core step goes on"


def test_binary_places_kern_before_it_builds_the_binary_on_it(machine):
    """The build fallback builds the binary's folder, whose go.mod replaces kern by the placed clone:
    --binary syncs it first; the build names its folder and package, no default of kern/."""
    machine.bin.unlink()  # --binary places it
    root = pinning_se(machine.base, None)
    machine.go()
    (root / BUILD_DIR).mkdir()
    (root / BUILD_DIR / "go.mod").write_text("module se/components\n\nreplace kern => ../.se/modules/kern\n",
                                             encoding="utf-8")
    result = run(machine, "--binary", "--se", str(root))
    assert result.returncode == 0, result.stdout
    log = machine.calls
    build = next(i for i, line in enumerate(log) if line.startswith("go build -o "))
    assert log[build].endswith(f"{PACKAGE} in {P(root)}/{BUILD_DIR}")
    assert log.index(kern_syncs(machine, root)[0]) < build


def test_a_placement_round_trips_through_its_one_argument():
    placement = se_bootstrap.Placement("/b/se-1.0.0", url="https://example.com/a.tar.gz", sums="/b/s", exe="se",
                                       root="/p", start="/p/start.json", home="/se")
    assert se_bootstrap.Placement.parse(placement.text()) == placement


def test_the_platform_is_named_as_the_releases_name_it():
    assert se_bootstrap.machine_platform("Linux", "x86_64") == "linux-amd64"
    assert se_bootstrap.machine_platform("Darwin", "arm64") == "darwin-arm64"
    assert se_bootstrap.machine_platform("Windows", "AMD64") == "windows-amd64"
    assert se_bootstrap.machine_platform("MINGW64_NT-10.0", "x86_64") == "windows-amd64"
    assert se_bootstrap.machine_platform("FreeBSD", "x86_64") == ""
    assert se_bootstrap.machine_platform("Linux", "riscv64") == ""
