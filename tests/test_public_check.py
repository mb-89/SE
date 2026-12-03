"""Tests of the wiring that runs the public check (components/public-check, `se public-check`):
se's hooks, their setup and the check job's steps. What the check finds is its Go tests'. Leaky
sample values are assembled at runtime from fragments, so this file itself passes the check.

git is the door's fake (`door_fake`, tests/conftest.py): in memory for a test that runs the check in
its own process, behind a state file (`shared_fake_git`) for one whose setup scripts or CI gate run
as child processes, and for one whose commits and pushes run se's hooks, which only that fake runs
(in this process, through the process door's fake, tests/fake_processes.py); the fake holds an se
checkout at this one's root at SE_HEAD, so a verdict names that commit. SE's own checkout is
checked by `se hygiene` (its check `public`, the component's own line), a step of CI's `check` job."""

from __future__ import annotations

import contextlib
import importlib.util
import io
import json
import os
import re
import shutil
import subprocess
import sys
import tomllib
from collections.abc import Iterator
from datetime import datetime, timezone
from pathlib import Path

import pytest
import fake_git
import fake_processes as fake_processes_module
import git_door
import process_door
import shell_door
import verdicts
from child_environment import environment

SE_ROOT = Path(__file__).resolve().parents[1]
SE_HEAD = "5e" * 20  # the commit of the se checkout the fake holds at SE_ROOT
BS = "\\"
AT = "@"

LOCAL_FILE, ALLOW_FILE, MACHINE_ENV = ".public-check.local", ".public-check-allow", "SE_PRIVATE_TERMS"

POSITIVE = {
    "user-profile-path": [
        "C:" + BS + "Users" + BS + "alice" + BS + "repo",
        "d:" + "/users/alice/repo",
        "C:" + BS * 2 + "Users" + BS * 2 + "alice",
        "/" + "home/alice/repo",
        "/" + "Users/alice/Documents",
    ],
    "email-address": [
        "alice" + AT + "corp.test",
        "Alice.Smith+x" + AT + "mail.corp.test",
        "alice" + AT + "github.com",
        "alice" + AT + "anthropic.com",
        "noreply" + AT + "mail.github.com",
    ],
    "enterprise-github-host": [
        "https://acme" + ".ghe" + ".com/org/repo",
        "git" + AT + "code.acme" + ".ghe" + ".com:org/repo",
    ],
    "unc-machine-name": [
        BS * 2 + "fileserver01" + BS + "share",
        '"' + BS * 4 + "fileserver01" + BS * 2 + 'share"',
    ],
}

NEGATIVE = {
    "user-profile-path": [
        "C:" + BS + "Users" + BS + "<name>" + BS + "repo",
        "C:" + BS + "Users" + BS + "%USERNAME%",
        "C:" + BS + "Users" + BS + "Public" + BS + "Documents",
        "/" + "home/<name>",
        "/" + "home/user/repo",
        "/" + "Users/{name}/x",
        "https://site.test/home/about",
    ],
    "email-address": [
        "12345+someone" + AT + "users.noreply.github.com",
        "noreply" + AT + "github.com",
        "noreply" + AT + "anthropic.com",
        "Claude <noreply" + AT + "anthropic.com>",
        "alice" + AT + "example.com",
        "bob" + AT + "mail.example.org",
        "git" + AT + "github.com:owner/repo",
        "package" + AT + "1.2.3",
    ],
    "enterprise-github-host": [
        "*" + ".ghe" + ".com",
        "github.com/org/repo",
    ],
    "unc-machine-name": [
        BS * 2 + "?" + BS + "C:" + BS + "long",
        BS * 2 + "." + BS + "pipe" + BS + "x",
        BS * 2 + "localhost" + BS + "c$",
        BS * 2 + "<server>" + BS + "share",
        "C:" + BS * 2 + "tools" + BS * 2 + "x",
        '"' + BS * 2 + 'n"',
        # JSON-escaped control characters and backslashes in source text, not UNC paths.
        '"%%' + BS * 2 + "nkept" + BS * 2 + 'n%%"',
        '"%%' + BS * 2 + "tkept" + BS * 2 + 't%%"',
        '"%%' + BS * 2 + "rkept" + BS * 2 + 'r%%"',
        '"%%' + BS * 4 + "kept" + BS * 4 + '%%"',
    ],
}


def git(repo: Path, *args: str, env: dict[str, str] | None = None) -> subprocess.CompletedProcess[str]:
    """`git -C repo <args>` through the door; a refusal fails the test, naming git's answer."""
    result = git_door.run(*args, root=repo, env=env)
    assert result.returncode == 0, f"git {' '.join(args)}: {result.stderr.strip()}"
    return result


def edited(door: fake_git.FakeGit | fake_git.StateFile) -> contextlib.AbstractContextManager[fake_git.FakeGit]:
    """The fake to change directly: the one in memory as it is, a state file's written back after."""
    return door.edit() if isinstance(door, fake_git.StateFile) else contextlib.nullcontext(door)


def se_checkout(door: fake_git.FakeGit | fake_git.StateFile) -> None:
    """The se checkout the check runs from, as the fake holds it: SE_ROOT at commit SE_HEAD."""
    with edited(door) as fake:
        moment = datetime.now(timezone.utc)
        fake.commits[SE_HEAD] = fake_git.Commit(fake.store_tree({}), (), "se\n", ("alice", "alice"),
                                                ("alice", "alice"), moment, moment)
        fake.repositories[SE_ROOT] = fake_git.Repository(SE_ROOT, False, head=SE_HEAD)
        fake.repositories[SE_ROOT].config["remote.origin.url"] = "https://github.com/alice/SE"


@pytest.fixture
def repo(tmp_path: Path, monkeypatch: pytest.MonkeyPatch, door_fake: fake_git.FakeGit | fake_git.StateFile) -> Path:
    """A repository with a generic identity and an empty, ignored local list, so a run is a full
    check; checked without the machine's ~/.se/local.toml or a machine-level list. Its git is the
    fake in memory, or the state file where the test takes `shared_fake_git` (tests/conftest.py
    `door_fake`), as its child processes run git."""
    from conftest import use_home

    use_home(monkeypatch, tmp_path / "home")
    monkeypatch.delenv(MACHINE_ENV, raising=False)
    se_checkout(door_fake)
    path = tmp_path / "repo"
    path.mkdir()
    fake_git.init(path, "-b", "main")
    git(path, "config", "user.name", "Test")
    git(path, "config", "user.email", "test" + AT + "example.com")
    git(path, "config", "commit.gpgsign", "false")
    git(path, "config", "core.hooksPath", str(tmp_path / "no-hooks"))
    (path / ".git" / "info").mkdir(exist_ok=True)
    (path / ".git" / "info" / "exclude").write_text(f"{LOCAL_FILE}\n",
                                                    encoding="utf-8")
    (path / LOCAL_FILE).write_text("# no terms\n", encoding="utf-8")
    return path


@pytest.fixture
def local(repo: Path) -> Path:
    """The repository's local list."""
    return repo / LOCAL_FILE


def commit(repo: Path, files: dict[str, str | bytes], message: str = "Add files",
           *config: str) -> None:
    for name, content in files.items():
        target = repo / name
        target.parent.mkdir(parents=True, exist_ok=True)
        if isinstance(content, bytes):
            target.write_bytes(content)
        else:
            target.write_text(content, encoding="utf-8", newline="\n")
    git(repo, "add", "-A")
    configs = [arg for item in config for arg in ("-c", item)]
    git(repo, *configs, "commit", "-q", "-m", message)


PROJECT_IDENTITY = '[project]\nidentity = "mb <mb>"\n'


WEB_FLOW = {"GIT_COMMITTER_NAME": "GitHub", "GIT_COMMITTER_EMAIL": "noreply" + AT + "github.com"}


NOREPLY = "users.noreply.github.com"


FAST_FORWARD = '\n[integrate]\nlanding = "fast-forward"\n'


LEAK = "/" + "home/alice"


def git_sh() -> str | None:
    """The POSIX shell: on PATH, or the one shipped with Git for Windows."""
    found = shutil.which("sh")
    if found:
        return found
    found = shutil.which("git")
    if found is None:
        return None
    root = Path(found).resolve().parents[1]  # Git for Windows: <root>/cmd/git.exe
    for candidate in (root / "bin" / "sh.exe", root / "usr" / "bin" / "sh.exe"):
        if candidate.is_file():
            return str(candidate)
    return None


SETUPS = ["sh"] + (["powershell"] if os.name == "nt" else [])


@pytest.fixture
def se_bin(se_binary: Path, repo: Path) -> Iterator[Path]:
    """The se binary built from components/ (tests/conftest.py `se_binary`) in place where setup
    finds it, the test's own ~/.se/bin, under the name and version se_modules.py app-binary
    answers for SE's checkout; setup.sh and setup.ps1 name the checkout's own hooks through its
    `stopped-hooks` (components/start)."""
    release = tomllib.loads((SE_ROOT / "components" / "release.toml").read_text(encoding="utf-8"))
    placed = (Path(os.environ["HOME"]) / ".se" / "bin"
              / f"{release['binary']}-{release['version']}{'.exe' if os.name == 'nt' else ''}")
    placed.parent.mkdir(parents=True, exist_ok=True)
    shutil.copy2(se_binary, placed)
    runme = SE_ROOT / ".se" / ".runtime" / "runme-se"
    before = runme.read_bytes() if runme.exists() else None
    yield placed
    # Setup found the binary in place: it never ran bootstrap.sh --binary, which would write RUNME's
    # record into SE's checkout (tests/test_docs.py holds that file unchanged).
    assert (runme.read_bytes() if runme.exists() else None) == before, "setup placed the se binary itself"


def setup_hooks(kind: str, target: Path, copilot: bool = False) -> subprocess.CompletedProcess[str]:
    if kind == "powershell":
        command = ["powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File",
                   str(SE_ROOT / "scripts" / "setup.ps1"), "-Repo", str(target)] + (["-Copilot"] if copilot else [])
    else:
        shell = git_sh()
        if shell is None:
            pytest.skip("no POSIX shell")
        command = [shell, str(SE_ROOT / "scripts" / "setup.sh"), str(target)] + (["--copilot"] if copilot else [])
    return subprocess.run(command, capture_output=True, text=True, check=False)


def setup_in_process(target: Path, capsys: pytest.CaptureFixture[str],
                     copilot: bool = False) -> subprocess.CompletedProcess[str]:
    """scripts/se_setup.py, which setup.sh and setup.ps1 hand every argument, run in this process.
    Its identity step is the Go delivery component's (`se delivery identity`), whose tests hold what
    it sets; a test that asks what setup asks of it hands its own handler first, which wins."""
    import se_setup
    if isinstance(process_door.BACKEND, fake_processes_module.FakeProcesses) and not any(
            program is fake_processes_module.is_se_delivery for program, _ in process_door.BACKEND.handlers):
        process_door.BACKEND.on(fake_processes_module.is_se_delivery, fake_processes_module.se_delivery(
            {"identity": "Commit identity set\n"}))
    code = se_setup.main([str(target)] + (["--copilot"] if copilot else []))
    out = capsys.readouterr()
    return subprocess.CompletedProcess(["se_setup.py"], code, out.out, out.err)


NAMED = "these hooks of the checkout no longer run (the se binary's own words)"


@pytest.fixture
def stopped_hooks(repo: Path, fake_processes, fake_shell) -> list[list[str]]:
    """The arguments of each run of the se binary setup asks to name the checkout's own hooks
    (`se stopped-hooks`, components/start, whose words its entry-point test holds): the binary in
    place in the test's ~/.se/bin, answered by the process door's fake with one line, NAMED."""
    release = tomllib.loads((SE_ROOT / "components" / "release.toml").read_text(encoding="utf-8"))
    name = f"{release['binary']}-{release['version']}"
    placed = Path.home() / ".se" / "bin" / f"{name}{'.exe' if os.name == 'nt' else ''}"
    placed.parent.mkdir(parents=True, exist_ok=True)
    placed.write_text("", encoding="utf-8")
    ran: list[list[str]] = []

    def named(invocation):
        ran.append(invocation.arguments)
        return f"{NAMED}\n"
    fake_processes.on(name, named)
    return ran


def test_setup_names_the_own_hooks_ignores_the_local_list_once_and_sets_the_identity(
        repo: Path, stopped_hooks: list[list[str]], fake_processes, capsys) -> None:
    """Two preconditions that do not interfere share one repository and its two setup runs: an
    info/exclude without a trailing newline beside a .gitignore that ignores no local list, and the
    project's commit identity; each run names the checkout's own hooks before it moves
    core.hooksPath, and sets the commit identity through the Go delivery component's identity step
    (`se delivery identity`, whose Go tests hold what it sets). The local list goes to info/exclude,
    the checkout's local configuration, never to the tracked .gitignore."""
    identity: list[list[str]] = []
    fake_processes.on(fake_processes_module.is_se_delivery, fake_processes_module.se_delivery(
        {"identity": lambda call: identity.append(call.words[1:]) or "Commit identity set\n"}))
    (repo / ".gitignore").write_text("build/", encoding="utf-8")
    exclude = repo / ".git" / "info" / "exclude"
    exclude.write_text("*.log", encoding="utf-8")
    result = setup_in_process(repo, capsys)
    assert result.returncode == 0, result.stdout + result.stderr
    lines = result.stdout.splitlines()
    assert lines.index(NAMED) < next(i for i, line in enumerate(lines) if line.startswith("core.hooksPath of "))
    assert stopped_hooks == [["stopped-hooks", "--repo", str(repo), "--hooks", se_hooks_path()]]
    assert identity == [["delivery", "identity", "--worktree", str(repo)]]
    again = setup_in_process(repo, capsys)
    assert again.returncode == 0, again.stdout + again.stderr
    assert f"{LOCAL_FILE} added to" not in again.stdout
    assert (repo / ".gitignore").read_text(encoding="utf-8") == "build/"
    assert exclude.read_text(encoding="utf-8") == f"*.log\n{LOCAL_FILE}\n"


def test_setup_places_a_missing_se_binary_through_bootstrap_first(repo: Path, fake_processes, fake_shell,
                                                                 capsys) -> None:
    """Where the pinned se binary is not in ~/.se/bin, `bootstrap.sh --binary` places it, its output on
    stderr; a bootstrap that fails stops setup, naming it, before any config changes."""
    placed = []

    def bootstrap(invocation):
        placed.append(invocation.arguments)
        return 1
    fake_shell.on("bash", bootstrap)
    result = setup_in_process(repo, capsys)
    assert result.returncode == 1
    assert placed == [[str(SE_ROOT / "scripts" / "bootstrap.sh"), "--binary"]]
    assert "se_setup.py: bootstrap.sh --binary exited 1" in result.stderr
    assert git_door.run("config", "merge.se-generated.driver", root=repo).returncode != 0


@pytest.mark.usefixtures("stopped_hooks")
def test_setup_with_copilot_merges_the_settings_pins_no_se_and_ignores_its_folder(repo: Path, capsys) -> None:
    settings = repo / ".github" / "copilot" / "settings.json"
    settings.parent.mkdir(parents=True)
    settings.write_text('{"model": "x", "enabledPlugins": {"other@else": true}}\n', encoding="utf-8")
    manifest = '[project]\nidentity = "alice <alice>"\n'
    (repo / "se.toml").write_text(manifest, encoding="utf-8")
    for _ in range(2):
        result = setup_in_process(repo, capsys, copilot=True)
        assert result.returncode == 0, result.stdout + result.stderr
    data = json.loads(settings.read_text(encoding="utf-8"))
    assert data == {"model": "x",
                    "enabledPlugins": {"other@else": True, "se@se": True},
                    "extraKnownMarketplaces": {"se": {"source": {"source": "github", "repo": "alice/SE"}}}}
    assert (repo / "se.toml").read_text(encoding="utf-8") == manifest  # a project holds no SE pin
    assert (repo / ".gitignore").read_text(encoding="utf-8").splitlines().count(".se/") == 1


def test_se_ignores_its_local_list() -> None:
    lines = (SE_ROOT / ".gitignore").read_text(encoding="utf-8").splitlines()
    assert LOCAL_FILE in lines


def repository_config(state: fake_git.StateFile, repo: Path) -> dict[str, str]:
    """The fake's config of `repo`."""
    return dict(state.load().repositories[repo.resolve()].config)


def repository_files(repo: Path) -> dict[str, bytes]:
    """Every file under `repo`, its .git included, by its path relative to `repo`."""
    return {path.relative_to(repo).as_posix(): path.read_bytes()
            for path in sorted(repo.rglob("*")) if path.is_file()}


def se_hooks_path() -> str:
    """The core.hooksPath setup writes into another repository: se's .githooks, by the path the
    fake's `rev-parse --show-toplevel` answers for se's checkout."""
    return f"{SE_ROOT.as_posix()}/.githooks"


def first_setup(kind: str, repo: Path,
                state: fake_git.StateFile) -> subprocess.CompletedProcess[str]:
    """Run setup of `kind` on the fresh `repo`: of the config it sets core.hooksPath and the merge
    driver of generated files (merge.se-generated, scripts/generated.py "The merge") alone, and it
    changes no file of the project: nothing a commit would carry, not even a .gitignore (the
    fixture's info/exclude ignores the local list already), the state `hooked` gives a hook test
    without running it."""
    before = repository_config(state, repo)
    files = repository_files(repo)
    result = setup_hooks(kind, repo)
    assert result.returncode == 0, result.stdout + result.stderr
    after = repository_config(state, repo)
    changed = {key: value for key, value in after.items() if before.get(key) != value}
    assert not set(before) - set(after), "setup removed config"
    assert not any(str(repo.parent) in value for value in changed.values()), changed
    assert sorted(changed) == ["core.hookspath", "merge.se-generated.driver", "merge.se-generated.name"], changed
    assert changed["merge.se-generated.driver"] == "true"
    if kind == "sh":
        assert changed["core.hookspath"] == se_hooks_path()
    assert repository_files(repo) == files, "setup changed a file"
    return result


@pytest.mark.usefixtures("se_bin")  # setup runs the se binary
@pytest.mark.parametrize("kind", [
    pytest.param("sh", marks=pytest.mark.spawns("entry: scripts/setup.sh")),
    *([pytest.param("powershell", marks=pytest.mark.spawns("entry: scripts/setup.ps1"))] if os.name == "nt" else []),
])
def test_setup_points_core_hooks_path_at_se_hooks_and_writes_nothing_for_copilot_without_it(
        kind: str, repo: Path, shared_fake_git: fake_git.StateFile) -> None:
    """setup.sh's (setup.ps1's) one entry-point test, through se_setup.py and the real se binary: the
    checkout's own hooks in core.hooksPath are named, a sample left out, and named no more once se's
    are in place."""
    folder = repo.parent / "own-hooks"  # the checkout's own hook set, which core.hooksPath names now
    folder.mkdir()
    git(repo, "config", "core.hooksPath", str(folder))
    (folder / "pre-commit").write_text("#!/bin/sh\n", encoding="utf-8")
    (folder / "commit-msg.sample").write_text("#!/bin/sh\n", encoding="utf-8")
    if kind == "powershell":
        assert (Path(os.environ["USERPROFILE"]) / "AppData" / "Local").is_dir()
    result = first_setup(kind, repo, shared_fake_git)
    assert result.returncode == 0, result.stdout + result.stderr
    named = next(line for line in result.stdout.splitlines() if "no longer run" in line)
    assert "no longer run: pre-commit, as core.hooksPath" in named and "sample" not in named
    assert f"config core.hooksPath {folder.as_posix()}" in named
    lines = result.stdout.splitlines()
    assert lines.index(named) < next(i for i, line in enumerate(lines) if line.startswith("core.hooksPath of "))
    hooks = git(repo, "config", "core.hooksPath").stdout.strip()
    assert Path(hooks).resolve() == (SE_ROOT / ".githooks").resolve()
    assert not (repo / ".github").exists()
    assert not (repo / "se.toml").exists()
    assert not (repo / ".gitignore").exists()
    assert "copilot install:" not in result.stdout
    again = setup_hooks(kind, repo)  # se's hooks in place: nothing else stops
    assert again.returncode == 0, again.stdout + again.stderr
    assert "no longer run" not in again.stdout


@pytest.fixture
def hooked(repo: Path, shared_fake_git: fake_git.StateFile) -> Path:
    """`repo` as setup leaves it (`first_setup` holds setup to it): core.hooksPath naming se's
    hooks and the local list ignored (by the fixture's info/exclude), without running setup's shell. Its git is the fake behind a
    state file, the fake that runs the hooks a commit or push runs; the process door's fake runs
    se's hooks in this process (tests/fake_processes.py `HOOKS`)."""
    git(repo, "config", "core.hooksPath", se_hooks_path())
    if isinstance(process_door.BACKEND, fake_processes_module.FakeProcesses):
        # The pre-push hook's guard is the Go delivery component's (`se delivery verified`), whose
        # tests hold its verdicts; here it passes, for a test of what the public check gates.
        process_door.BACKEND.on(fake_processes_module.is_se_delivery, fake_processes_module.se_delivery(
            {"verified": "Verified: the hook's guard passes\n"}))
    return repo


def try_commit(repo: Path, message: str = "Add file") -> subprocess.CompletedProcess[str]:
    git(repo, "add", "-A")
    return git_door.run("commit", "-q", "-m", message, root=repo)


def answered(home: Path, verb: str = "public-check") -> tuple[Path, Path]:
    """Where the test's `se public-check` and `se windows-parity` note each run's arguments, one line
    each (a windows-parity run after its verb), and the file whose text, where it exists, is that
    verb's refusal (its finding line, exit code 1)."""
    home.mkdir(parents=True, exist_ok=True)
    return home / "public-check-runs.txt", home / f"{verb}-refuses.txt"


def stub_check(invocation: fake_processes_module.Invocation) -> fake_processes_module.Answer:
    """`se public-check` and `se windows-parity` as the stub `se` of the real hooks answers them
    (`stub_se`): each notes its arguments after the verb (windows-parity's after its name) and
    refuses where its refusal file exists, recording no verdict."""
    verb = invocation.words[1]
    noted, refuses = answered(Path(os.environ["HOME"]), verb)
    line = " ".join(invocation.words[2:] if verb == "public-check" else invocation.words[1:])
    with noted.open("a", encoding="utf-8") as record:
        record.write(line + "\n")
    if refuses.is_file():
        return fake_processes_module.Answer(1, refuses.read_text(encoding="utf-8"))
    return fake_processes_module.Answer(0, f"{verb}: passed\n")


def stub_se(home: Path, delivery: Path | None = None) -> None:
    """A stub `se` in `home`'s .se/bin, where .githooks/se-check finds it: it carries every verb (`se
    help <verb>`) and answers public-check and windows-parity as `stub_check` does; `se delivery`,
    the pre-push hook's guard, it hands to `delivery`, a real se binary, where one is given. On
    Windows, which starts no shell script as a program, scripts/go_door.py runs `~/.se/bin/se.exe`,
    the name the binary has there, and se-check finds the stub before it: `delivery` is placed
    there."""
    noted, refuses = answered(home)
    parity = answered(home, "windows-parity")[1]
    stub = home / ".se" / "bin" / "se"
    stub.parent.mkdir(parents=True, exist_ok=True)
    if delivery is not None and os.name == "nt":
        shutil.copy2(delivery, stub.with_name("se.exe"))
    handed = f'[ "$1" = delivery ] && exec \'{delivery.as_posix()}\' "$@"\n' if delivery is not None else ""
    stub.write_text(
        "#!/bin/sh\n"
        '[ "$1" = help ] && exit 0\n'
        f"{handed}"
        'verb="$1"\n'
        "shift\n"
        f'case "$verb" in public-check) line="$*"; refuses=\'{refuses.as_posix()}\' ;;\n'
        f'  *) line="$verb $*"; refuses=\'{parity.as_posix()}\' ;; esac\n'
        f"echo \"$line\" >> '{noted.as_posix()}'\n"
        'if [ -f "$refuses" ]; then cat "$refuses"; exit 1; fi\n'
        'echo "$verb: passed"\n', encoding="utf-8")
    stub.chmod(0o755)


def hooks_without_session(tmp_path: Path) -> str:
    """se's hooks from a root of their own, which names no session binary, for the core.hooksPath
    of a test that runs them for real: .githooks/se-check runs the binary .se/.runtime/kern.path of
    se's checkout names before ~/.se/bin/se, so in a checkout whose session start wrote it, the
    test's stub (`stub_se`) would never run. The root links se's .githooks and scripts; the hooks
    find se by their folder's parent, and se's scripts their own root by their resolved path."""
    shadow = tmp_path / "se"
    shadow.mkdir()
    for entry in (".githooks", "scripts"):
        if os.name == "nt":  # a junction needs no symbolic link privilege
            import _winapi
            _winapi.CreateJunction(str(SE_ROOT / entry), str(shadow / entry))
        else:
            (shadow / entry).symlink_to(SE_ROOT / entry, target_is_directory=True)
    return f"{shadow.as_posix()}/.githooks"


@pytest.fixture
def checked(request: pytest.FixtureRequest) -> Path:
    """The test's `se public-check` and `se windows-parity`, answered by `stub_check`; the home
    folder its files are in."""
    fake = request.getfixturevalue("fake_processes")
    fake.on(fake_processes_module.is_public_check, stub_check)
    fake.on(fake_processes_module.is_se_verb("windows-parity"), stub_check)
    return Path(os.environ["HOME"])


def runs(home: Path, verb: str = "public-check") -> list[str]:
    """The runs of one verb the test's `se` noted, in order."""
    noted = answered(home)[0]
    lines = noted.read_text(encoding="utf-8").splitlines() if noted.is_file() else []
    if verb == "public-check":
        return [line for line in lines if not line.startswith("windows-parity")]
    return [line for line in lines if line.startswith(verb)]


def refuse(home: Path, hit: str, verb: str = "public-check") -> None:
    answered(home, verb)[1].write_text(hit + "\n", encoding="utf-8")


def head(repo: Path) -> str:
    return git(repo, "rev-parse", "HEAD").stdout.strip()


def test_the_pre_commit_hook_checks_the_index_and_its_refusal_stops_the_commit(hooked: Path, checked: Path) -> None:
    (hooked / "clean.txt").write_text("clean\n", encoding="utf-8")
    assert try_commit(hooked).returncode == 0
    refuse(checked, "leak.txt:1:1: user-profile-path")
    (hooked / "leak.txt").write_text("more\n", encoding="utf-8")
    result = try_commit(hooked)
    assert result.returncode != 0
    assert "leak.txt:1:1: user-profile-path" in result.stdout + result.stderr
    assert git(hooked, "rev-list", "--count", "HEAD").stdout.strip() == "1"
    assert runs(checked)[0] == f"--se {SE_ROOT} --staged"


def test_the_hooks_run_windows_parity_and_its_refusal_stops_the_commit_and_the_push(
        hooked: Path, tmp_path: Path, checked: Path) -> None:
    """The commit hook runs `se windows-parity --staged` after the public check, the push hook
    `--rev` and `--range` for each pushed ref: a finding refuses either until it is resolved (the
    check's own refusal, its note and its resolution are its Go tests', components/checks)."""
    (hooked / "clean.txt").write_text("clean\n", encoding="utf-8")
    assert try_commit(hooked).returncode == 0
    assert runs(checked, "windows-parity") == ["windows-parity --staged"]
    finding = "tests/test_x.py:1: test-cr-strip: a split on \\r\\n"
    refuse(checked, finding, "windows-parity")
    (hooked / "more.txt").write_text("more\n", encoding="utf-8")
    refused = try_commit(hooked)
    assert refused.returncode != 0 and finding in refused.stdout + refused.stderr
    assert git(hooked, "rev-list", "--count", "HEAD").stdout.strip() == "1"
    assert not [run for run in runs(checked) if "--message-file" in run][1:], "no message check after the refusal"
    remote = tmp_path / "remote.git"
    fake_git.init(remote, "--bare")
    git(hooked, "remote", "add", "origin", str(remote))
    for check in ("suite", "public-check"):  # every push needs both (work_tickets.acceptance)
        verdicts.record(hooked, check, "HEAD", True)
    pushed = git_door.run("push", "-q", "origin", "main:topic", root=hooked)
    assert pushed.returncode != 0 and finding in pushed.stdout + pushed.stderr
    answered(checked, "windows-parity")[1].unlink()
    assert try_commit(hooked).returncode == 0
    for check in ("suite", "public-check"):
        verdicts.record(hooked, check, "HEAD", True)
    assert git_door.run("push", "-q", "origin", "main:topic", root=hooked).returncode == 0


def test_the_commit_msg_hook_checks_the_message_file(hooked: Path, checked: Path) -> None:
    (hooked / "clean.txt").write_text("clean\n", encoding="utf-8")
    assert try_commit(hooked).returncode == 0
    message = [run for run in runs(checked) if "--message-file" in run]
    assert len(message) == 1 and message[0].startswith(f"--se {SE_ROOT} --message-file ")


def test_the_pre_push_hook_gates_what_the_remote_does_not_hold(hooked: Path, tmp_path: Path, checked: Path) -> None:
    remote = tmp_path / "remote.git"
    fake_git.init(remote, "--bare")
    git(hooked, "remote", "add", "origin", str(remote))
    (hooked / "clean.txt").write_text("clean\n", encoding="utf-8")
    assert try_commit(hooked).returncode == 0
    first = head(hooked)
    for check in ("suite", "public-check"):  # every push needs both (work_tickets.acceptance)
        verdicts.record(hooked, check, "HEAD", True)
    push = ["push", "-q", "origin", "main:topic"]  # not the integration branch
    assert git_door.run(*push, root=hooked).returncode == 0
    assert runs(checked)[-1] == f"--se {SE_ROOT} --rev {first} --remote origin --range {first} --not --remotes=origin"
    assert runs(checked, "windows-parity")[-1] == f"windows-parity --rev {first} --range {first} --not --remotes=origin"
    git(hooked, "commit", "-q", "--allow-empty", "--no-verify", "-m", "More")
    refuse(checked, "commit 0123456789ab message:1: enterprise-github-host")
    result = git_door.run(*push, root=hooked)
    assert result.returncode != 0
    assert "message:1: enterprise-github-host" in result.stdout + result.stderr
    second = head(hooked)
    assert runs(checked)[-1] == (f"--se {SE_ROOT} --rev {second} --remote origin --range "
                                 f"{first}..{second} --not --remotes=origin")


@pytest.mark.parametrize("door", [
    pytest.param("real", marks=pytest.mark.spawns(
        "contract: shell, se's hooks run through sh, se-script and se-check, held to their in-process logic "
        "(tests/fake_processes.py HOOKS)")),
    "fake",
])
def test_ses_hooks_run_for_real_answer_as_their_logic_in_process(hooked: Path, tmp_path: Path, door: str,
                                                                 request: pytest.FixtureRequest) -> None:
    """One commit and push through se's real hooks, with a stub `se` whose check notes its
    arguments, and the same through tests/fake_processes.py's HOOKS, which every other hook test
    runs: each hook runs the check with the same flags and stops on its refusal, alike under both.
    The pre-push hook's guard, `se delivery verified`, is the tree's own se binary for real (the
    stub hands it the verb) and the `hooked` fixture's answer in process; the push is of a tag,
    whose tree the guard does not judge: what it judges of a branch is its Go tests'
    (components/delivery/verified_test.go)."""
    home = Path(os.environ["HOME"])
    if door == "real":
        stub_se(home, delivery=request.getfixturevalue("se_binary"))
        git(hooked, "config", "core.hooksPath", hooks_without_session(tmp_path))
    else:
        request.getfixturevalue("checked")
    remote = tmp_path / "remote.git"
    fake_git.init(remote, "--bare")
    git(hooked, "remote", "add", "origin", str(remote))
    (hooked / "clean.txt").write_text("clean\n", encoding="utf-8")
    answers: list[object] = [try_commit(hooked).returncode]
    refuse(home, "leak.txt:1:1: user-profile-path")
    (hooked / "leak.txt").write_text("leak\n", encoding="utf-8")
    refused = try_commit(hooked)
    answers.append((refused.returncode != 0, "leak.txt:1:1: user-profile-path" in refused.stdout + refused.stderr))
    answered(home)[1].unlink()
    answers.append(git_door.run("push", "-q", "origin", "main:refs/tags/checked", root=hooked).returncode)
    noted = answered(home)[0].read_text(encoding="utf-8").splitlines()
    flags = [" ".join(word for word in run.split() if word.startswith("--") or word == "windows-parity")
             for run in noted]
    assert answers == [0, (True, True), 0]
    assert flags == ["--se --staged", "windows-parity --staged", "--se --message-file", "--se --staged",
                     "--se --rev --remote --range --not --remotes=origin",
                     "windows-parity --rev --range --not --remotes=origin"], noted


CO_AUTHOR = "Co-Authored-By: Bot <bot" + AT + "example.com>"
SESSION = "Claude-Session: https://session.example.com/s1"


CI_WORKFLOW = SE_ROOT / ".github" / "workflows" / "check.yml"


def run_ci(tmp_path: Path, fake_processes, env: dict[str, str], hits: list[str] | None = None
           ) -> tuple[subprocess.CompletedProcess[str], list[list[str]]]:
    """The workflow's gate step, `ci_steps.py gate`, in this process, with `env` its step's
    variables; the check it runs is the process door's fake (`public_check`), finding `hits`. Its
    result, and each run's flags after `--repo <checkout> --se <se>`."""
    import ci_steps
    asked = []
    said = "".join(f"{hit}\n" for hit in hits or []) + ("public-check: FAILED with 1 hit(s)\n" if hits else
                                                         "public-check: passed\n")
    fake_processes.on(fake_processes_module.is_public_check,
                      lambda call: asked.append(call.words[6:]) or fake_processes_module.Answer(1 if hits else 0, said))
    out, err = io.StringIO(), io.StringIO()
    before_cwd = os.getcwd()
    try:
        os.chdir(tmp_path)
        with contextlib.redirect_stdout(out), contextlib.redirect_stderr(err):
            code = ci_steps.main(["gate"], env)
    finally:
        os.chdir(before_cwd)
    return subprocess.CompletedProcess(["ci_steps.py", "gate"], code, out.getvalue(), err.getvalue()), asked


@pytest.mark.parametrize("event", ["pull request", "push"])
@pytest.mark.parametrize("refused", [False, True])
def test_the_ci_gate_runs_the_check_with_the_events_flags(tmp_path: Path, fake_processes, event: str,
                                                          refused: bool) -> None:
    """The gate step hands the check a pull request's range or a push's old tip, and fails, naming
    its remedy, where the check refuses; what the check finds in a range is the Go component's
    (components/public-check gates_test.go, push_test.go)."""
    after, before = "a" * 40, "b" * 40
    env = {"AFTER": after, "BEFORE": before, "BRANCH": "main", "DEFAULT": "main",
           "BASE_REF": "main" if event == "pull request" else ""}
    hits = ["commit 0123456789ab message:3: attribution-trailer"] if refused else None
    result, asked = run_ci(tmp_path, fake_processes, env, hits)
    if event == "pull request":
        assert asked == [["--rev", "HEAD", "--range", f"refs/remotes/origin/main..{after}"]]
        assert f"public-check: gating refs/remotes/origin/main..{after}, the commits of the pull request" in result.stdout
    else:
        assert asked == [["--rev", after, "--push", before, "--branch", "main", "--default-branch", "main"]]
    assert result.returncode == (1 if refused else 0), result.stdout + result.stderr
    error = "::error::public-check (components/public-check, guidance/project/public-safety.md) refused the commits"
    assert (error in result.stdout) is refused
    if refused:
        assert "attribution-trailer" in result.stdout and "turn off the editor's co-author setting" in result.stdout


def test_the_ci_gate_runs_the_se_binary_built_from_ses_components() -> None:
    workflow = CI_WORKFLOW.read_text(encoding="utf-8")
    built = workflow[workflow.index("      - name: Build the se binary the commit gate runs"):]
    built = re.split(r"\n      [-#]", built)[0]
    assert built.rstrip().endswith('run: go -C components build -o "$HOME/.se/bin/se" ./cmd/se')
    assert workflow.index("Build the se binary the commit gate runs") < workflow.index("- name: Gate the commits")


def test_the_ci_gate_step_is_one_line_of_its_script() -> None:
    workflow = CI_WORKFLOW.read_text(encoding="utf-8")
    step = workflow[workflow.index("      - name: Gate the commits"):]
    step = re.split(r"\n      [-#]", step)[0]
    assert step.rstrip().endswith("run: python3 scripts/ci_steps.py gate")
    for name in ("BASE_REF", "BEFORE", "AFTER", "BRANCH", "DEFAULT"):
        assert f"          {name}: ${{{{ " in step, name


def test_ci_is_the_check_main_requires_on_pull_requests_and_pushes_to_main() -> None:
    workflow = CI_WORKFLOW.read_text(encoding="utf-8")
    assert re.search(r"(?m)^jobs:\n  check:\n", workflow), "main's ruleset requires a job named check"
    assert re.search(r"(?m)^on:\n  pull_request:\n.*\n  push:\n    branches: \[main\]$", workflow)
    # An edited report reruns, and so does a label change (the issue rule's housekeeping exemption).
    assert "types: [opened, synchronize, reopened, edited, labeled, unlabeled]" in workflow
    # One job, every check the integration runs: the commit gate once kern and the se binary it
    # runs are in place, then the checks of the tree that are no tests run
    # in the suite (se.toml [tests.checks], the layouts first, before the suite rebuilds them),
    # and the one acceptance reads the verdicts after it.
    steps = ["scripts/se_modules.py sync --fresh kern", "build -o \"$HOME/.se/bin/se\" ./cmd/se",
             "scripts/ci_steps.py gate", "scripts/ci_steps.py field-report",
             "scripts/ci_steps.py claimed-files",
             "scripts/work_tickets.py suite --worktree .", "scripts/work_tickets.py accept --worktree ."]
    assert [workflow.index(step) for step in steps] == sorted(workflow.index(step) for step in steps)
    checks = tomllib.loads((SE_ROOT / "se.toml").read_text(encoding="utf-8"))["tests"]["checks"]
    assert [" ".join(check["command"]) for check in checks.values()] == [
        "uv run python scripts/se_plugin.py check", "uv run python scripts/work_tickets.py docs --check",
        "uv run python scripts/go_door.py hygiene --repo .", "uv run python scripts/api_surface.py check", "go vet ./..."]
    for command in ("se_plugin.py check", "docs --check", "go_door.py hygiene", "go vet"):
        assert command not in workflow, f"{command} has one declaration, se.toml [tests.checks]"
    check = re.search(r"(?ms)^  check:\n(.*?)(?=^  \w|\Z)", workflow)[1]
    assert "pytest" not in check, "the suite runs through work_tickets.py suite, within its budget"
    # The nightly run alone is full: it runs every suite beside, also one its paths skip.
    suite = check[check.index("- name: The complete suite and the suites beside it"):]
    suite = suite[:suite.index("\n      - ")]
    assert "EVENT: ${{ github.event_name }}" in suite
    assert 'if [ "$EVENT" = schedule ]; then full=(--full); fi' in suite
    assert 'scripts/work_tickets.py suite --worktree . "${full[@]}"' in suite


def field_report(tmp_path: Path, fake_processes, body: str, answers: dict[str, str] | None = None,
                 work: str | None = "7") -> tuple[subprocess.CompletedProcess[str], list[str]]:
    """The workflow's field-report step, `ci_steps.py field-report`, in this process, for the pull
    request description `body` of alice/example: `gh api` answers by its path from `answers` (else
    "issue body"), the issue rule's parser (`se delivery pr-issues --work-issue`, whose Go tests
    hold what it reads, components/delivery) answers `work`, the work issue the description names
    (None: it names none, exit code 1), and the scripts it hands the report to, work_tickets.py and
    api_surface.py, are recorded. Its answer and the commands it ran, one a line."""
    import ci_steps
    made: list[str] = []

    def named(invocation):
        assert invocation.words[3:] == ["--work-issue", str(tmp_path / "pr-body.md"), "--repository", "alice/example"]
        return fake_processes_module.Answer(1, "") if work is None else f"{work}\n"
    fake_processes.on(fake_processes_module.is_se_delivery, fake_processes_module.se_delivery({"pr-issues": named}))

    def gh(invocation):
        made.append(invocation.text())
        return next((answer for path, answer in (answers or {}).items() if invocation.words[2].endswith(path)),
                    "issue body") + "\n"

    def recorded(invocation):
        made.append(invocation.text())
        return 0
    fake_processes.on("gh", gh).on("work_tickets.py", recorded).on("api_surface.py", recorded)
    env = {"PR_BODY": body, "RUNNER_TEMP": str(tmp_path), "REPOSITORY": "alice/example",
           "GITHUB_ENV": str(tmp_path / "github-env"), "BASE_REF": "main"}
    out = io.StringIO()
    with contextlib.redirect_stdout(out):
        code = ci_steps.main(["field-report"], env)
    return subprocess.CompletedProcess(["ci_steps.py", "field-report"], code, out.getvalue(), ""), made


def test_the_field_report_step_is_one_line_of_its_script() -> None:
    workflow = CI_WORKFLOW.read_text(encoding="utf-8")
    step = workflow[workflow.index("      - name: The pull request's field report follows the template"):]
    step = re.split(r"\n      [-#]", step)[0]
    assert step.rstrip().endswith("run: python3 scripts/ci_steps.py field-report")
    for name in ("PR_BODY", "GH_TOKEN", "REPOSITORY", "BASE_REF"):
        assert f"          {name}: ${{{{ " in step, name


@pytest.mark.parametrize("first_line, checked", [
    ("Refs https://github.com/alice/example/issues/7", True),
    ("Fixes https://github.com/alice/example/issues/7\r", True),
    ("Refs #7", True),  # the short form se delivery pr-issues accepts too
    ("Closes https://github.com/Alice/Example/issues/7", True),
    ("", False),  # a landing pull request: no field report
])
def test_ci_checks_a_pull_requests_field_report_against_its_work_issue(
        tmp_path: Path, fake_processes, first_line: str, checked: bool) -> None:
    body = f"{first_line}\n\n<!-- se:field-report -->\nreport\n" if first_line else "Land a branch\n"
    result, made = field_report(tmp_path, fake_processes, body)
    assert result.returncode == 0, result.stdout + result.stderr
    if checked:
        assert made[0] == "gh api repos/alice/example/issues/7 --jq .body"
        # A work pull request's Component kinds reach the suite's release guard through the
        # job's environment (docs/settings.md "Component versions").
        assert made[1].startswith("uv run python scripts/work_tickets.py field-report --check ")
        assert made[1].endswith(f" --component-kinds-to {tmp_path / 'github-env'}")
        assert made[2] == f"uv run python scripts/api_surface.py check --base origin/main --report {tmp_path / 'pr-body.md'}"
        assert (tmp_path / "issue-body.md").read_text(encoding="utf-8") == "issue body\n"
    else:
        assert made == [] and "no field report in the description" in result.stdout


def test_ci_checks_a_landing_pull_requests_field_report_in_the_work_pull_request(
        tmp_path: Path, fake_processes) -> None:
    report = "Fixes https://github.com/alice/example/issues/5\n\n<!-- se:field-report -->\nreport"
    result, made = field_report(tmp_path, fake_processes, work_tickets_landing_description(), {"/pulls/7": report},
                                work="5")
    assert result.returncode == 0, result.stdout + result.stderr
    assert made[:2] == [
        "gh api repos/alice/example/pulls/7 --jq .body",
        "gh api repos/alice/example/issues/5 --jq .body"]
    # A landing's release commit carries the component versions: it gives the guard no kinds.
    assert made[2].startswith("uv run python scripts/work_tickets.py field-report --check ")
    assert "--component-kinds-to" not in made[2]
    assert "the landing's report is the description of pull request 7" in result.stdout
    assert (tmp_path / "pr-body.md").read_text(encoding="utf-8").endswith("report\n")


def work_tickets_landing_description() -> str:
    """The landing description integrate writes, for work pull request 7 of work issue 5."""
    import work_tickets  # scripts/ is on the path (tests/conftest.py)
    return work_tickets.landing_description("https://github.com/alice/example/pull/7", 7,
                                      "https://github.com/alice/example/issues/5", "minor")


@pytest.mark.parametrize("first_line", [
    "",
    "Refs https://github.com/bob/other/issues/7",  # another repository's issue
])
def test_ci_refuses_a_field_report_that_names_no_work_issue(tmp_path: Path, fake_processes, first_line: str) -> None:
    result, made = field_report(tmp_path, fake_processes, f"{first_line}\n<!-- se:field-report -->\nreport\n",
                                work=None)
    assert result.returncode == 1 and made == []
    assert "::error::field-report: the description's first line must name a work issue" in result.stdout


def test_pr_issues_py_is_a_deprecated_forward_to_se_delivery_pr_issues(tmp_path: Path, fake_processes,
                                                                        monkeypatch, capsys) -> None:
    """scripts/pr_issues.py stands for one release as a forward: its options, paths made absolute,
    handed to `se delivery pr-issues` (components/delivery, whose Go tests hold the rule), one line
    on stderr, and the command's output and exit code."""
    import go_door
    import pr_issues
    monkeypatch.setattr(go_door, "binary", lambda root=None: "se")
    fake_processes.on("se", lambda call: subprocess.CompletedProcess(call.words, 1, "refused\n", ""))
    monkeypatch.chdir(tmp_path)
    assert pr_issues.main(["--release-kind", "--work-issue", "body.md", "--repository", "alice/example"]) == 1
    [call] = fake_processes.calls
    assert call.words == ["se", "delivery", "pr-issues", "--repo", str(tmp_path.resolve()), "--work-issue",
                          str((tmp_path / "body.md").resolve()), "--repository", "alice/example", "--release-kind"]
    out, err = capsys.readouterr()
    assert out == "refused\n"
    assert err.startswith("pr_issues.py is deprecated and goes in the next major release; run: se delivery pr-issues ")


def test_the_field_report_job_skips_issue_body_fetch_for_the_authorized_fix_sentinel(
        tmp_path: Path, fake_processes) -> None:
    """An authorized fix, which the issue rule's parser answers `none` for (components/delivery
    TestTheFieldReportJobSkipsIssueBodyFetchForTheAuthorizedFixSentinel), fetches no issue body and
    hands the check no --issue-body."""
    body = ("Work issue: none, authorized fix\n\n<!-- se:field-report -->\n"
            "**Work issue:** none, authorized fix  **Branch:** fix\n<!-- se:field-report:end -->\n")
    result, made = field_report(tmp_path, fake_processes, body, work="none")
    assert result.returncode == 0, result.stdout + result.stderr
    assert "field-report: authorized fix without a work issue" in result.stdout
    assert [line.split()[0] for line in made] == ["uv", "uv"], "no gh api of an issue"
    assert "--issue-body" not in made[0]


# A push's range (push_range): a work branch is gated on what it brings past the integration
# branch, whose commits were gated where they reached it; the integration branch's push is whole.

GITHUB_ACCOUNT = {"GIT_AUTHOR_NAME": "acct", "GIT_AUTHOR_EMAIL": "1+acct" + AT + NOREPLY, **WEB_FLOW}


# --built: a built page, or a folder of them, checked as a source of its own. Pages are written
# here from fragments, so no tracked file holds the value a test plants.

def island(data: dict, encoding: str = "gzip") -> str:
    """obs's data island holding `data`: base64 gzip of its JSON, plain JSON, or another encoding."""
    import base64
    import gzip
    text = json.dumps(data, ensure_ascii=False, separators=(",", ":")).replace("<", "\\u003c")
    if encoding == "plain":
        return f'<script id="artifact-data" type="application/json" data-artifact-data>{text}</script>'
    body = base64.b64encode(gzip.compress(text.encode("utf-8"), mtime=0)).decode("ascii")
    return ('<script id="artifact-data" type="application/octet-stream" data-artifact-data '
            f'data-compression="{encoding}" data-encoding="{encoding}">{body}</script>')


def built(tmp_path: Path, files: dict[str, str]) -> Path:
    folder = tmp_path / "site"
    for name, content in files.items():
        target = folder / name
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(content, encoding="utf-8", newline="\n")
    return folder


