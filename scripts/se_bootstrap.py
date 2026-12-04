#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""The session's start after the shell: place the se binary, then run the start's steps through it.

Usage: `bash scripts/bootstrap.sh [--hook | --binary | --release-binary]`, which brings git, uv and
Python and then hands over here with its arguments, its standard input and the lines it said
(`--said`); `uv run python scripts/se_bootstrap.py --help` for the options. What each step does is
docs/start.md "Start and refresh" and docs/install.md "Install"; this file owns the order:

- `--hook` (the SessionStart hook of Claude Code's plugin and of Copilot's hook files): the hook's
  JSON on stdin is the session's start. Under Copilot, which runs every hook source it finds
  together, a second start of the same session and kind within a minute ends quietly (its claim in
  `<project>/.se/.runtime`). A start after a compaction (the payload's source `compact`, or
  Copilot's PreCompact) runs only the core, the clearing of the session's guidance record
  (`se_guidance.py forget`, which a clear's start runs too) and the greeting. Every other start runs, in order: the
  update (`se start-update`; where it moved SE, the moved tree's `bootstrap.sh --hook` runs once
  more, carrying what this one said in SE_START_REFRESHED), the components step (`se start-components`), the commit identity
  (`work_tickets.py identity`), the file gate's line (`se templates gate --runtime`), the core
  (`se start` and the session's start handed to it, unless SE_HOOK_CORE or `[hooks] core` of
  `~/.se/local.toml` is off), the hooks (`se start-hooks`), and SE's greeting (`se start-status
  --hook`) carrying every line said on the way and the core's state. Every hook start reloads
  what changed under its session (docs/start.md "Clear and compact"): a core of another binary than
  this start's is stopped, and a session that ran on another SE is asked to reread what it loaded.
- no mode (SE's first start elsewhere): the components step alone; its lines as plain lines.
- `--binary` (the `get se` entry of se.toml `[runme]`): the binary SE's own checkout pins, placed in the
  foreground, linked as `~/.se/bin/<name>`, its version written to `<se>/.se/.runtime/runme-se`.
- `--release-binary` (scripts/go_door.py `release_binary`): the same binary placed and linked
  nowhere; its path is the one line on stdout.

The binary (docs/start.md "Kern") is the one `se_modules.py app-binary` names, at
`~/.se/bin/<name>-<version>`: fetched from its release where one matches this platform, checked
against its SHA256SUMS, else built with go from its folder on the installed SE's kern, placed first
at its lock (`kern_place`). A start places it in a detached child of its own (`--place`) and waits
for it up to SE_KERN_WAIT seconds (45 by default); a placement that runs longer goes on, and the
start says so. Every program starts through scripts/process_door.py, a shell through
scripts/shell_door.py; the one HTTP read is `download`.

Exit code 0 when everything is in place, 1 when a step needs the person: the line on stdout says
what to run and why (the plugin's hook passes it on to the session).
"""

from __future__ import annotations

import argparse
import hashlib
import io
import json
import logging
import os
import platform
import re
import shutil
import subprocess
import sys
import tarfile
import time
import tomllib
import urllib.request
import zipfile
from collections.abc import Callable, Mapping
from dataclasses import asdict, dataclass, field, replace
from pathlib import Path, PurePosixPath

import go_door
import hosts
import process_door
import se_modules
import se_script
import shell_door

LOG = logging.getLogger(__name__)
ROOT = Path(__file__).resolve().parents[1]
#: The prefix of a line this start says itself, as the shell's `say`.
SAY = "se bootstrap: "
#: The lines the start before SE's move said, carried into the start the update runs again.
REFRESHED_VARIABLE = "SE_START_REFRESHED"
#: How long a start waits for its binary's placement, in seconds.
WAIT_VARIABLE = "SE_KERN_WAIT"
DEFAULT_WAIT = 45
#: A Copilot start of a session claimed this recently is the same start, fired by another source.
CLAIM_SECONDS = 60
OS_NAMES = {"linux": "linux", "darwin": "darwin", "windows": "windows"}
ARCH_NAMES = {"x86_64": "amd64", "amd64": "amd64", "aarch64": "arm64", "arm64": "arm64"}
SESSION_ID = re.compile(r'[^"/\\]+')


class Finished(Exception):
    """The start ends here with `code`: what it had to say is said."""

    def __init__(self, code: int) -> None:
        super().__init__(code)
        self.code = code


def machine_platform(system: str, machine: str) -> str:
    """`<os>-<arch>` as the binary's releases name them, or "" for a machine they do not serve."""
    name = system.lower()
    os_name = OS_NAMES.get(name) or ("windows" if name.startswith(("mingw", "msys", "cygwin")) else "")
    arch = ARCH_NAMES.get(machine.lower(), "")
    return f"{os_name}-{arch}" if os_name and arch else ""


def snake_case(text: str) -> str:
    """The hook payload `text` with each of Copilot's camelCase fields renamed to its snake_case name
    (scripts/hosts.sh SE_PAYLOAD_KEYS), the rest of the text as it is, so kern gets it unchanged."""
    for camel, snake in hosts.payload_keys().items():
        text = text.replace(f'"{camel}"', f'"{snake}"')
    return text


def event_of(text: str) -> dict:
    """The payload's JSON object, {} where it holds none."""
    try:
        event = json.loads(text) if text.strip() else {}
    except ValueError:
        return {}
    return event if isinstance(event, dict) else {}


def project_of(environment: Mapping[str, str], event: Mapping[str, object], cwd: Path) -> Path:
    """The project of this start: the host's project variable, else the payload's cwd, else `cwd`."""
    named = hosts.project_dir(environment)
    if named:
        return Path(named)
    given = event.get("cwd")
    return Path(given) if isinstance(given, str) and given else cwd


def bash_path(path: Path) -> str:
    """`path` as bash names it: on Windows `C:/x` becomes `/c/x`, for a PATH line bash reads."""
    text = path.as_posix()
    if re.match(r"^[A-Za-z]:/", text):
        return f"/{text[0].lower()}{text[2:]}"
    return text


def stable_name(binary: Path) -> Path:
    """`~/.se/bin/<name>` for `~/.se/bin/<name>-<version>[.exe]`."""
    base = binary.name
    extension = ".exe" if base.endswith(".exe") else ""
    return binary.with_name(re.split(r"-[0-9]", base, maxsplit=1)[0] + extension)


def link(binary: Path) -> None:
    """`~/.se/bin/<name>` names the version in place, so `se status` works from the session's PATH: a
    symbolic link where the file system makes one, else a hard link (Windows without the symbolic
    link privilege), else a copy."""
    stable = stable_name(binary)
    try:
        if stable.is_symlink() or stable.exists():
            stable.unlink()
        stable.symlink_to(binary.name)
        return
    except OSError:
        pass
    try:
        os.link(binary, stable)
    except OSError:
        shutil.copy2(binary, stable)


def executable(path: Path | None) -> bool:
    return path is not None and path.is_file() and os.access(path, os.X_OK)


def inside_checkout(project: Path) -> bool:
    """Whether `project` or a folder above it holds a `.git`, the folder or a linked worktree's file."""
    return any((folder / ".git").exists() for folder in (project, *project.parents))


def last_line(text: str) -> str:
    lines = text.rstrip("\n").splitlines()
    return lines[-1] if lines else ""


def download(url: str, target: Path, timeout: float) -> bool:
    """`url` written to `target`; False where it cannot be read, with nothing left at `target`."""
    try:
        with urllib.request.urlopen(url, timeout=timeout) as response:
            target.write_bytes(response.read())
        return True
    except (OSError, ValueError):
        target.unlink(missing_ok=True)
        return False


def listed(sums: Path, line: str) -> bool:
    """Whether the SHA256SUMS file `sums` holds `line`."""
    try:
        return line in sums.read_text(encoding="utf-8").splitlines()
    except OSError:
        return False


def binary_of(archive: Path, exe: str) -> bytes | None:
    """The file `exe` of a release archive (a zip on Windows, else a gzipped tar), None without it."""
    try:
        if archive.name.endswith(".zip"):
            with zipfile.ZipFile(archive) as opened:
                return opened.read(exe)
        with tarfile.open(archive, "r:gz") as opened:
            member = opened.extractfile(exe)
            return member.read() if member is not None else None
    except (OSError, KeyError, tarfile.TarError, zipfile.BadZipFile):
        return None


def put(binary: Path, data: bytes) -> None:
    """`data` at `binary`, executable, written beside it first so no half-written binary runs."""
    part = binary.with_name(f"{binary.name}.part{os.getpid()}")
    part.write_bytes(data)
    part.chmod(0o755)
    os.replace(part, binary)


def fetch(binary: Path, url: str, sums: Path, exe: str) -> bool:
    """The release archive at `url`, checked against `sums`, its binary `exe` put at `binary`."""
    part = binary.with_name(f"{binary.name}.part{os.getpid()}.d")
    archive = part / PurePosixPath(url).name
    try:
        part.mkdir(parents=True, exist_ok=True)
        if not download(url, archive, 120):
            return False
        digest = hashlib.sha256(archive.read_bytes()).hexdigest()
        if not listed(sums, f"{digest}  {archive.name}"):
            LOG.warning("%s does not match %s; it is not run", archive.name, sums)
            return False
        data = binary_of(archive, exe)
        if data is None:
            return False
        put(binary, data)
        return True
    finally:
        shutil.rmtree(part, ignore_errors=True)


def build(binary: Path, folder: Path, package: str) -> bool:
    """The binary built with go from `folder` into `binary`; its go.mod replaces kern by the clone
    `kern_place` put in place."""
    part = binary.with_name(f"{binary.name}.part{os.getpid()}")
    try:
        built = process_door.run(["go", "build", "-o", str(part), package], cwd=folder).returncode == 0
    except OSError:
        return False
    if not built or not part.is_file():
        return False
    os.replace(part, binary)
    return True


def run_core(binary: Path, root: Path, start: Path, home: Path) -> bool:
    """The core started for its checkout `root` and handed the session's start (the file `start`);
    False where it does not start, its error in `<root>/.se/.runtime/kern-start.err`. `--home`: a
    project that keeps no wiring of its own is served SE's (kern's cli.Source)."""
    link(binary)
    error_file = root / ".se" / ".runtime" / "kern-start.err"
    with error_file.open("w", encoding="utf-8") as errors:
        started = process_door.run([str(binary), "start", "--root", str(root), "--home", str(home)],
                                   stdout=subprocess.DEVNULL, stderr=errors)
    if started.returncode != 0:
        return False
    with error_file.open("w", encoding="utf-8") as errors:
        handed = process_door.run([str(binary), "hook", "SessionStart", "--root", str(root),
                                  "--wait", "60s", "--unanswered", "1"], input=start.read_bytes(),
                                 stdout=subprocess.DEVNULL, stderr=errors)
    # A successful hook that returns no context also exits with --unanswered's code.
    if handed.returncode not in (0, 1) and not error_file.read_text(encoding="utf-8").strip():
        error_file.write_text(f"kern hook: exited {handed.returncode} without an answer\n", encoding="utf-8")
    return handed.returncode in (0, 1) and not error_file.read_text(encoding="utf-8").strip()


@dataclass(frozen=True)
class Placement:
    """What a detached child (`--place`) does: fetch the binary (`url`, `sums`, `exe`) or build it
    (`folder`, `package`), then, where `root` is set, start the core for it with `start`."""

    binary: str
    url: str = ""
    sums: str = ""
    exe: str = ""
    folder: str = ""
    package: str = ""
    root: str = ""
    start: str = ""
    home: str = ""

    def text(self) -> str:
        return json.dumps(asdict(self), sort_keys=True)

    @classmethod
    def parse(cls, text: str) -> Placement:
        return cls(**json.loads(text))


def place(placement: Placement) -> int:
    """The placement's work, in the detached child: the binary put in place, then the core started."""
    binary = Path(placement.binary)
    if placement.url:
        fetch(binary, placement.url, Path(placement.sums), placement.exe)
    else:
        build(binary, Path(placement.folder), placement.package)
    if placement.root and executable(binary):
        run_core(binary, Path(placement.root), Path(placement.start), Path(placement.home))
    return 0


def detach(argv: list[str], environment: Mapping[str, str]) -> subprocess.Popen:
    """`argv` started in a process of its own, so the hook's end does not end it."""
    options: dict = {"stdin": subprocess.DEVNULL, "stdout": subprocess.DEVNULL, "stderr": subprocess.DEVNULL,
                     "env": dict(environment)}
    if os.name == "nt":
        options["creationflags"] = subprocess.DETACHED_PROCESS | subprocess.CREATE_NEW_PROCESS_GROUP
    else:
        options["start_new_session"] = True
    return process_door.start(argv, **options)


def wait(process: subprocess.Popen, seconds: int, pause: Callable[[float], None] = time.sleep) -> None:
    """Until `process` ends, up to `seconds`."""
    for _ in range(seconds * 10):
        if process.poll() is not None:
            return
        pause(0.1)


@dataclass(frozen=True)
class Binary:
    """The application binary this start places, as `se_modules.py app-binary` names it, on this
    machine: `pins` is the checkout it was read from, `base` its download base ("-" for none)."""

    name: str
    version: str
    base: str
    build_dir: str
    package: str
    pins: Path
    platform: str
    home: Path

    @property
    def suffix(self) -> str:
        return ".exe" if self.platform.startswith("windows-") else ""

    @property
    def exe(self) -> str:
        return self.name + self.suffix

    @property
    def path(self) -> Path:
        return self.home / ".se" / "bin" / f"{self.name}-{self.version}{self.suffix}"

    @property
    def asset(self) -> str:
        return f"{self.name}-{self.version}-{self.platform}.{'zip' if self.suffix else 'tar.gz'}"

    @property
    def sums(self) -> Path:
        return self.home / ".se" / "bin" / f"{self.name}-{self.version}.SHA256SUMS"

    @property
    def source(self) -> Path:
        return self.pins / self.build_dir


def read_app_binary(se_root: Path, project: Path) -> tuple[se_modules.AppBinary, Path] | None:
    """The application binary SE names for `project` and the checkout it read it from (the project
    where it is SE's own checkout, else `se_root`); None where it names none."""
    try:
        source = se_modules.app_root(se_root, project)
        return se_modules.app_binary(source), source
    except (se_modules.ModuleError, OSError, ValueError) as error:
        LOG.info("no application binary for %s: %s", project, error)
        return None


def lock_ref(lock: Path) -> str:
    """The commit `se.lock` locks kern at, "" where it locks none."""
    try:
        table = tomllib.loads(lock.read_text(encoding="utf-8")).get("components", {}).get("kern", {})
    except (OSError, tomllib.TOMLDecodeError, AttributeError):
        return ""
    ref = table.get("ref") if isinstance(table, dict) else None
    return ref if isinstance(ref, str) else ""


def core_switch(environment: Mapping[str, str], local: Path) -> str:
    """Why the core is off at this start, "" where it is on: SE_HOOK_CORE in the environment answers
    first wherever it is set, else `[hooks] core` of the machine's local file (se_modules.hooks_core);
    a local file that cannot be read leaves it on."""
    try:
        config = se_modules.load_local(local)
    except se_modules.ModuleError as error:
        LOG.warning("%s", error)
        config = se_modules.LocalConfig(paths={}, urls={})
    answer, layer = se_modules.hooks_core(environment, config)
    if answer != "off":
        return ""
    if layer == "environment":
        return f"{se_modules.HOOK_CORE_VARIABLE} is off in the environment"
    return "[hooks] core is off in ~/.se/local.toml"


def wait_seconds(environment: Mapping[str, str]) -> int:
    try:
        return max(0, int(environment.get(WAIT_VARIABLE) or DEFAULT_WAIT))
    except ValueError:
        return DEFAULT_WAIT


@dataclass
class Start:
    """One start: what it read, what it said, and the binary it placed."""

    se_root: Path
    project: Path
    environment: dict[str, str]
    mode: str = ""  # hook, binary, release-binary, or "" for a plain run
    payload: str = ""  # the session's start, in snake_case
    raw: str = ""  # the session's start as the host wrote it, for a start run again
    host: str = "claude"
    event: dict = field(default_factory=dict)
    notes: list[str] = field(default_factory=list)
    kern_args: list[str] = field(default_factory=list)
    binary: Binary | None = None
    cause: str = ""
    kern_placed: bool = False

    @property
    def hook(self) -> bool:
        return self.mode == "hook"

    @property
    def kind(self) -> str:
        """What kind of start this is: "compact" after a compaction (Claude Code's source "compact", or
        Copilot's PreCompact event), "clear" after a clear (the source "clear"), else "start"."""
        if not self.hook:
            return "start"
        if self.event.get("source") == "compact" or self.event.get("hook_event_name") == "PreCompact":
            return "compact"
        return "clear" if self.event.get("source") == "clear" else "start"

    @property
    def compact(self) -> bool:
        return self.kind == "compact"

    @property
    def home(self) -> Path:
        return Path(self.environment.get("HOME") or Path.home())

    @property
    def manifest(self) -> Path:
        return self.project / "se.toml"

    @property
    def runtime(self) -> Path:
        return self.project / ".se" / ".runtime"

    def wait(self) -> int:
        return wait_seconds(self.environment)

    def path(self) -> str:
        """The binary's path for a line, "" where none is located."""
        return self.binary.path.as_posix() if self.binary else ""

    def said_path(self) -> str:
        return f" {self.path()}" if self.binary else ""

    def say(self, line: str) -> None:
        self.notes.append(SAY + line)

    def need(self, line: str) -> None:
        self.say(line)
        self.finish(1)

    # The end: in --hook mode SE's greeting carrying the notes, where the se binary is in place to run
    # it (the greeting appears even when a step failed); otherwise the notes as plain lines.
    def finish(self, code: int) -> None:
        if self.hook:
            self.session_reload()
        if self.hook and self.binary is None:
            self.locate()
        placed = self.binary is not None and executable(self.binary.path)
        if self.hook and placed:
            argv = [str(self.binary.path), "start-status", "--se", str(self.se_root), "--root", str(self.project),
                    "--hook"]
            if self.host == "copilot":
                argv += ["--host", "copilot"]
            for note in self.notes:
                argv += ["--note", note]
            greeting = process_door.run(argv + self.kern_args, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL,
                                        text=True, encoding="utf-8", env=self.environment)
            if greeting.returncode == 0:
                sys.stdout.write(greeting.stdout)
                raise Finished(code)
        for note in self.notes:
            print(note)
        if self.hook and not placed:
            failed = next((self.kern_args[i + 1] for i, word in enumerate(self.kern_args[:-1])
                           if word == "--kern-failed"), "")
            print(f"SE cannot start: the se binary{self.said_path()}, which writes the start report, is not in "
                  f"place{': ' + failed if failed else ''}; start the session again once it is, or run: bash "
                  f"{self.se_root.as_posix()}/scripts/bootstrap.sh --binary")
        raise Finished(code)

    def session_reload(self) -> None:
        """The session's reload (docs/start.md "Clear and compact"): each hook start records the SE it
        ran on for its session in ~/.se/.runtime/sessions/<session id>; where a later start of the same
        session (a clear, a compaction, a resume) runs on another SE, its note asks the session to
        reread what it loaded, as those files changed under it."""
        session = self.event.get("session_id")
        if not isinstance(session, str) or not SESSION_ID.fullmatch(session):
            return
        record = self.home / ".se" / ".runtime" / "sessions" / session
        try:
            manifest = json.loads((self.se_root / ".claude-plugin" / "plugin.json").read_text(encoding="utf-8"))
            version = manifest.get("version") if isinstance(manifest, dict) else None
        except (OSError, ValueError):
            version = None
        now = f"SE {version or 'of no version'} at {self.se_root.as_posix()}"
        try:
            before = record.read_text(encoding="utf-8").splitlines()[0] if record.is_file() else ""
        except (OSError, IndexError):
            before = ""
        if before and before != now:
            self.notes.append(f"SE reloaded: this session ran {before} and now runs {now}; reread the agent file the "
                              "hand-over names and every skill and guidance note loaded before this start, as their "
                              "files changed")
        try:
            record.parent.mkdir(parents=True, exist_ok=True)
            record.write_text(f"{now}\n", encoding="utf-8")
        except OSError as error:
            LOG.info("no record of the session's SE: %s", error)

    def kern_reload(self, before: str, binary: Binary, root: Path) -> None:
        """The core's reload: where the binary the last start named for this checkout (kern.path) is
        another than this start's, as after an update moved its pin, that core is stopped, so the start
        runs the new binary's core and no hook or MCP call is answered by the old one."""
        old = Path(before) if before else None
        if old is None or old == binary.path or not executable(old):
            return
        stopped = process_door.run([str(old), "stop", "--root", str(root)], stdout=subprocess.DEVNULL,
                                   stderr=subprocess.DEVNULL, env=self.environment)
        if stopped.returncode == 0:
            self.notes.append(f"SE reloaded: the core of {old.name} stopped, and {binary.path.name} starts in its place")

    def locate(self) -> Binary | None:
        """The application binary this start places, once found (docs/start.md "Kern")."""
        if self.binary is not None:
            return self.binary
        found = read_app_binary(self.se_root, self.project)
        if found is None:
            return None
        app, pins = found
        if not all((app.name, app.version, app.build_dir, app.package)):
            return None
        self.binary = Binary(app.name, app.version, app.download or se_modules.NO_BASE, app.build_dir, app.package,
                             pins, machine_platform(platform.system(), platform.machine()), self.home)
        self.binary.path.parent.mkdir(parents=True, exist_ok=True)
        return self.binary

    def release_cause(self, binary: Binary) -> str:
        """Why no release of the binary matches this platform, "" where one does: one small read."""
        if binary.base == se_modules.NO_BASE:
            return f"no {binary.name} {binary.version} release to fetch: the origin of {binary.pins.as_posix()} names no home"
        if not binary.platform:
            return f"no {binary.name} release for {platform.system()} {platform.machine()}"
        if not download(f"{binary.base}/SHA256SUMS", binary.sums, 2):
            return f"no {binary.name} {binary.version} release at {binary.base}"
        try:
            sums = binary.sums.read_text(encoding="utf-8").splitlines()
        except OSError:
            sums = []
        if not any(line.endswith(f"  {binary.asset}") for line in sums):
            return f"the {binary.name} {binary.version} release has no {binary.asset}"
        return ""

    def can_build(self, binary: Binary) -> bool:
        return (shutil.which("go", path=self.environment.get("PATH")) is not None
                and (binary.source / "go.mod").is_file())

    def no_go(self, cause: str, binary: Binary) -> str:
        return f"{cause}, and no go to build it from {binary.source.as_posix()}"

    def background(self, placement: Placement) -> None:
        """The placement in a detached child of its own, waited for up to SE_KERN_WAIT seconds."""
        try:
            process = detach([sys.executable, str(Path(__file__).resolve()), "--place", placement.text()],
                             self.environment)
        except OSError as error:
            LOG.warning("the placement could not start: %s", error)
            return
        wait(process, self.wait())

    def placing(self, binary: Binary, then: Placement | None = None) -> str:
        """The binary fetched or built in the background, the core of `then` started once it is in
        place; what it is doing, or "" where it can do neither (`cause` then says why)."""
        core = then or Placement("")
        self.cause = self.release_cause(binary)
        if not self.cause:
            self.background(replace(core, binary=str(binary.path), url=f"{binary.base}/{binary.asset}",
                                    sums=str(binary.sums), exe=binary.exe))
            return f"fetching the {binary.name} {binary.version} release for {binary.platform}"
        if self.can_build(binary):
            self.background(replace(core, binary=str(binary.path), folder=str(binary.source), package=binary.package))
            return f"{self.cause}; building it from {binary.source.as_posix()}"
        self.cause = self.no_go(self.cause, binary)
        return ""

    def kern_place(self) -> None:
        """kern for the installed SE (its se.toml [components.kern], docs/modules.md "Modules"), which a
        build of its binary builds on: synced where its clone in .se/modules/kern is missing or not at
        the commit the local cache se.lock records (none on a fresh install, as no repository commits
        it: docs/modules.md "The lock"), both read from the files alone. Where that fails, the start goes on
        without it and the greeting names the cause. Once per start."""
        if self.kern_placed:
            return
        self.kern_placed = True
        manifest = self.se_root / "se.toml"
        try:
            text = manifest.read_text(encoding="utf-8")
        except OSError:
            return
        if not re.search(r"^\[components\.kern\]", text, re.MULTILINE):
            return
        head_file = self.se_root / ".se" / "modules" / "kern" / ".git" / "HEAD"
        try:
            head = head_file.read_text(encoding="utf-8").strip()
        except OSError:
            head = ""
        locked = lock_ref(self.se_root / "se.lock")
        if locked and head == locked:
            return
        synced = process_door.run([sys.executable, str(self.se_root / "scripts" / "se_modules.py"), "--root",
                                   str(self.se_root), "sync", "kern"], stdout=subprocess.PIPE,
                                  stderr=subprocess.STDOUT, text=True, encoding="utf-8", env=self.environment)
        if synced.returncode != 0:
            self.notes.append(f"SE: placing kern for {self.se_root.as_posix()} failed, so this start goes on "
                              f"without it: {last_line(synced.stdout or '')}")

    def binary_ready(self) -> bool:
        """The binary in place before the steps that run through it: located, then fetched or built in
        the background that the start waits for, never started; False where it is not, `cause` then
        saying why."""
        if self.binary is not None and executable(self.binary.path):
            return True
        self.kern_place()
        binary = self.locate()
        if binary is None:
            self.cause = f"SE names no application binary for {self.project.as_posix()} (se_modules.py app-binary)"
            return False
        if executable(binary.path):
            return True
        doing = self.placing(binary)
        if not doing:
            return False
        if executable(binary.path):
            return True
        self.cause = f"{doing} took longer than {self.wait()} s and goes on in the background"
        return False

    def binary_place(self) -> Binary:
        """The binary this checkout pins, at ~/.se/bin/<name>-<version>, in the foreground: fetched from
        its release, else built with go; linked nowhere."""
        self.project = self.se_root
        self.kern_place()
        binary = self.locate()
        if binary is None:
            self.need(f"SE's checkout {self.se_root.as_posix()} names no application binary (se_modules.py app-binary)")
        if executable(binary.path):
            return binary
        cause = self.release_cause(binary)
        if not cause and not fetch(binary.path, f"{binary.base}/{binary.asset}", binary.sums, binary.exe):
            cause = f"fetching {binary.base}/{binary.asset} failed"
        if cause and not executable(binary.path):
            if not self.can_build(binary):
                self.need(self.no_go(cause, binary))
            if not build(binary.path, binary.source, binary.package):
                self.need(f"{cause}, and building it from {binary.source.as_posix()} with go failed")
        return binary

    # The steps, in their order.

    def update(self) -> None:
        """The update at start (docs/start.md "Start and refresh"): every session, whatever its agent,
        starts current, as the hook runs before the agent gets control. The se binary runs it (`se
        start-update`, components/start); where SE moved, the start runs again from the moved tree,
        once, carrying what this one said. It fails open: an update that cannot reach a remote, stops
        at the checkout or fails, or a binary not in place, says so in its lines and the start goes on
        with what is in place."""
        if not self.hook or self.compact or self.environment.get(REFRESHED_VARIABLE):
            return
        if not self.binary_ready():
            self.notes.append(f"SE: no update at start: the se binary{self.said_path()} is not in place: {self.cause}")
            return
        moved = process_door.run([str(self.binary.path), "start-update", "--se", str(self.se_root), "--root",
                                  str(self.project)], stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, text=True,
                                 encoding="utf-8", env=self.environment)
        said = [line for line in (moved.stdout or "").splitlines() if line]
        if moved.returncode != 0:
            self.notes += said
            return
        carried = "".join(f"{note}\n" for note in self.notes) + "\n".join(said)
        again = shell_door.run(["bash", str(self.se_root / "scripts" / "bootstrap.sh"), "--hook"], input=self.raw,
                               capture_output=True, text=True, encoding="utf-8",
                               env={**self.environment, REFRESHED_VARIABLE: carried})
        sys.stdout.write(again.stdout or "")
        sys.stderr.write(again.stderr or "")
        raise Finished(again.returncode)

    def components(self) -> None:
        """The tree of the project's se.toml [components], resolved before the core starts by the se
        binary's start-components (docs/components.md "Required and optional at start"): an optional
        component missing is one line and the start goes on; a required one missing stops it, and so
        does a binary that is not in place."""
        if self.compact or not self.manifest.is_file():
            return
        if not re.search(r"^\[components\.", self.manifest.read_text(encoding="utf-8"), re.MULTILINE):
            return
        if not self.binary_ready():
            self.need(f"SE cannot start: the se binary{self.said_path()}, which resolves the components of "
                      f"{self.manifest.as_posix()}, is not in place: {self.cause}; start the session again once it "
                      f"is, or run: bash {self.se_root.as_posix()}/scripts/bootstrap.sh --binary")
        resolved = process_door.run([str(self.binary.path), "start-components", "--se", str(self.se_root), "--root",
                                     str(self.project)], stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, text=True,
                                    encoding="utf-8", env=self.environment)
        said = [line for line in (resolved.stdout or "").splitlines() if line]
        self.notes += said
        if resolved.returncode != 0:
            if said:
                self.finish(1)
            self.need(f"SE cannot start: checking the components of {self.manifest.as_posix()} failed; run: "
                      f"{self.path()} start-components --se {self.se_root.as_posix()} --root {self.project.as_posix()}")

    def script(self, name: str, *arguments: str) -> int:
        """SE's script `name` run on `arguments`, its output dropped; its exit code."""
        return process_door.run([sys.executable, str(self.se_root / "scripts" / name), *arguments],
                                stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, env=self.environment).returncode

    def identity(self) -> None:
        """The commit identity (docs/install.md "Install"): the project's checkout gets it as setup.sh
        sets it; work_tickets.py identity owns which one."""
        if not self.hook or self.compact or not self.manifest.is_file():
            return
        if self.script("work_tickets.py", "identity", "--worktree", str(self.project)) != 0:
            self.say(f"setting the commit identity of {self.project.as_posix()} failed; run: "
                     + se_script.command_line(f"{self.se_root.as_posix()}/scripts/work_tickets.py", "identity",
                                              "--worktree", self.project.as_posix()))

    def file_gate(self) -> None:
        """The file gate's line (docs/templating.md "Templates"): where a template claims a path, the line
        in <project>/.se/.runtime/templates-files, which se_hook.sh reads, as the se binary in place
        writes it (`se templates gate --runtime`); removed otherwise, and where no binary is in place."""
        if not self.hook or self.compact:
            return
        line = self.runtime / "templates-files"
        binary = self.locate() if self.manifest.is_file() else None  # in place already; this step places none
        if binary is None or not executable(binary.path) or process_door.run(
                [str(binary.path), "templates", "gate", "--runtime", str(self.project), "--se", str(self.se_root)],
                stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, env=self.environment).returncode != 0:
            line.unlink(missing_ok=True)

    def core(self) -> None:
        """The core switch (docs/running.md "Machine-local `~/.se/local.toml`"), then the kern step:
        off, this start runs no core and leaves no kern.path, so the later hooks answer without one."""
        if not self.hook:
            return
        core_root = self.runtime / "kern.root"
        core_root.unlink(missing_ok=True)
        off = core_switch(self.environment, self.home / ".se" / "local.toml")
        if off:
            go_door.session_file(self.project).unlink(missing_ok=True)
            self.notes.append(f"SE: no core at this start: {off}; the hooks answer without one")
            self.kern_args += ["--kern-off", off]
            return
        self.kern_step()

    def kern_step(self) -> None:
        """kern, one of SE's required components (docs/boot.md "Required components"): started at every
        session's start for the project's checkout, or SE's root for a project inside none; the
        session's shells find it as `se`."""
        root = self.project if inside_checkout(self.project) else self.se_root
        if not same(self.project, self.se_root):
            self.kern_place()
        binary = self.locate()
        if binary is None:
            self.kern_args += ["--kern-failed", f"SE names no application binary for {root.as_posix()} "
                                                "(se_modules.py app-binary)"]
            return
        runtime = root / ".se" / ".runtime"
        runtime.mkdir(parents=True, exist_ok=True)
        try:
            before = go_door.session_file(root).read_text(encoding="utf-8").strip()
        except OSError:
            before = ""
        go_door.session_file(root).write_text(f"{binary.path.as_posix()}\n", encoding="utf-8")
        if not same(root, self.project):
            self.runtime.mkdir(parents=True, exist_ok=True)
            (self.runtime / "kern.root").write_text(f"{root}\n", encoding="utf-8")
        env_file = self.environment.get("CLAUDE_ENV_FILE")
        if env_file:
            with open(env_file, "a", encoding="utf-8", newline="\n") as lines:
                lines.write(f'export PATH="{bash_path(self.home)}/.se/bin:$PATH"\n')
        start = runtime / "kern-session-start.json"
        start.write_text(self.payload, encoding="utf-8", newline="")
        self.kern_reload(before, binary, root)
        if executable(binary.path):
            if not run_core(binary.path, root, start, self.se_root):
                error = runtime / "kern-start.err"
                said = last_line(error.read_text(encoding="utf-8")) if error.is_file() else ""
                self.kern_args += ["--kern-failed", f"{binary.name} start: {said}"]
            self.kern_args += ["--kern-bin", binary.path.as_posix()]
            return
        # The first start of this version: fetched or built in a background that this start waits for,
        # which then starts the core.
        doing = self.placing(binary, Placement("", root=str(root), start=str(start), home=str(self.se_root)))
        if not doing:
            self.kern_args += ["--kern-failed", self.cause]
        elif executable(binary.path):
            self.kern_args += ["--kern-bin", binary.path.as_posix()]
        else:
            self.kern_args += ["--kern-failed", f"{doing} took longer than {self.wait()} s and goes on in the "
                                                f"background; start the session again once {binary.path.as_posix()} "
                                                "is in place"]

    def guidance(self) -> None:
        """A compaction's or a clear's start clears the session's guidance record (docs/guidance.md
        "Once per session"), in the core the step before started and in its file: the notes printed
        before are gone from the agent's context, so the next call prints them again."""
        session = self.event.get("session_id")
        if self.kind not in ("compact", "clear") or not isinstance(session, str) or not SESSION_ID.fullmatch(session):
            return
        if self.script("se_guidance.py", "forget", "--session", session, "--root", str(self.project)) != 0:
            self.say(f"the guidance record of session {session} was not cleared after the {self.kind}; "
                     "run: " + se_script.command_line(f"{self.se_root.as_posix()}/scripts/se_guidance.py",
                                                      "forget", "--session", session, "--root",
                                                      self.project.as_posix()))

    def hooks(self) -> None:
        """The hooks (guidance/project/public-safety.md): a checkout whose core.hooksPath is unset gets se's hooks,
        as setup.sh sets them; the se binary's start-hooks owns which (components/start)."""
        if not self.hook or self.compact or not self.manifest.is_file():
            return
        binary = self.locate()
        if binary is not None and executable(binary.path):
            said = process_door.run([str(binary.path), "start-hooks", "--se", str(self.se_root), "--root",
                                     str(self.project)], stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, text=True,
                                    encoding="utf-8", env=self.environment)
            line = (said.stdout or "").rstrip("\n")
            if line:
                self.notes.append(line)
            return
        self.say(f"core.hooksPath of {self.project.as_posix()} not set at this start: the se binary"
                 f"{self.said_path()} is not in place yet; the next start sets it, or run: sh "
                 f"{self.se_root.as_posix()}/scripts/setup.sh {self.project.as_posix()}")

    def claimed(self, now: float) -> bool:
        """Under Copilot, whether this start is the session's own and not a second source of it: the
        claim `<project>/.se/.runtime/start-<session>-<kind>.claim`, taken once a minute; a clear or
        a compaction of that session is a start of its own."""
        session = self.event.get("session_id")
        if self.host != "copilot" or not isinstance(session, str) or not SESSION_ID.fullmatch(session) \
                or self.environment.get(REFRESHED_VARIABLE):
            return True
        claim = self.runtime / f"start-{session}-{self.kind}.claim"
        try:
            self.runtime.mkdir(parents=True, exist_ok=True)
            if claim.is_file() and now - claim.stat().st_mtime < CLAIM_SECONDS:
                return False
            claim.unlink(missing_ok=True)
            claim.open("x").close()
        except OSError:
            return False
        return True

    def run(self, now: float) -> int:
        """Every step of this start in its order; the exit code."""
        try:
            if self.hook and not self.claimed(now):
                return 0
            self.update()
            if self.mode == "binary":
                binary = self.binary_place()
                link(binary.path)
                runme = self.se_root / ".se" / ".runtime"
                runme.mkdir(parents=True, exist_ok=True)
                (runme / "runme-se").write_text(f"{binary.version}\n", encoding="utf-8")
                self.finish(0)
            if self.mode == "release-binary":
                print(self.binary_place().path)
                return 0
            self.components()
            self.identity()
            self.file_gate()
            self.core()
            self.guidance()
            self.hooks()
            self.finish(0)
        except Finished as end:
            return end.code
        return 0


def same(one: Path, other: Path) -> bool:
    try:
        return one.samefile(other)
    except OSError:
        return False


def read_stdin() -> str:
    """The hook's JSON on stdin, "" from a terminal."""
    try:
        if sys.stdin is None or sys.stdin.isatty():
            return ""
        return sys.stdin.read()
    except (OSError, ValueError, io.UnsupportedOperation):
        return ""


def make_parser() -> argparse.ArgumentParser:
    """The script's parser: the library's, with the start's modes."""
    parser = se_script.parser(prog="se_bootstrap.py", description=__doc__.split("\n\n")[0])
    modes = parser.add_mutually_exclusive_group()
    modes.add_argument("--hook", dest="mode", action="store_const", const="hook",
                       help="the SessionStart hook: the session's start on stdin, SE's greeting as the hook's JSON")
    modes.add_argument("--binary", dest="mode", action="store_const", const="binary",
                       help="place SE's pinned binary in the foreground and link it as ~/.se/bin/<name> (RUNME)")
    modes.add_argument("--release-binary", dest="mode", action="store_const", const="release-binary",
                       help="place SE's pinned binary and link nothing; print its path")
    modes.add_argument("--place", metavar="JSON", help="the detached child of a start: do this placement")
    parser.add_argument("--said", action="append", default=[], metavar="LINE",
                        help="a line bootstrap.sh said before it handed over, carried into the greeting")
    parser.add_argument("--se", type=Path, default=ROOT, help="the installed SE; default: this script's checkout")
    return parser


def main(argv: list[str] | None = None) -> int:
    """Run the start on `argv`; its exit code."""
    options = make_parser().parse_args(argv)
    if options.place:
        return place(Placement.parse(options.place))
    environment = dict(os.environ)
    raw = read_stdin() if options.mode == "hook" else ""
    payload = snake_case(raw)
    event = event_of(payload)
    refreshed = [line for line in environment.get(REFRESHED_VARIABLE, "").splitlines() if line]
    start = Start(se_root=options.se.resolve(), project=project_of(environment, event, Path.cwd()),
                  environment=environment, mode=options.mode or "", payload=payload, raw=raw,
                  host=hosts.hook_host(environment, event_of(raw)), event=event,
                  notes=[*refreshed, *options.said])
    LOG.info("start: %s for %s", start.mode or "plain", start.project)
    return start.run(time.time())


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
