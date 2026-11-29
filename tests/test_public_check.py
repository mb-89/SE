"""Tests of se's hooks, setup scripts and CI gate that run the public check, `se public-check`
(components/public-check, whose Go tests hold what it finds), and of SE's own line of history,
which scripts/hygiene.py's public check covers. Here only the wiring is held: each runs the check
with its flags and acts on its exit code and output. Leaky sample values are assembled at runtime
from fragments, so this file itself passes the check.

git is the door's fake (`door_fake`, tests/conftest.py): in memory for a test in its own process,
behind a state file (`shared_fake_git`) for one whose setup scripts or hooks run as child processes
or through the process door's fake (tests/fake_processes.py), which answers `se public-check` too;
the fake holds an se checkout at this one's root at SE_HEAD."""

from __future__ import annotations

import contextlib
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
import hygiene
import verdicts
import shell_door

SE_ROOT = Path(__file__).resolve().parents[1]
SE_HEAD = "5e" * 20  # the commit of the se checkout the fake holds at SE_ROOT
LOCAL_FILE = ".public-check.local"
AT = "@"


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
    monkeypatch.delenv("SE_PRIVATE_TERMS", raising=False)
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


@pytest.mark.spawns("shell: scripts/setup.sh (setup.ps1 on Windows) names the checkout's own hooks before it "
                    "moves core.hooksPath and appends the local list to an info/exclude without its last "
                    "newline in its own shell, run only as a process")
@pytest.mark.usefixtures("shared_fake_git", "se_bin")  # its child processes run git and the se binary
@pytest.mark.parametrize("kind", SETUPS)
def test_setup_names_the_own_hooks_ignores_the_local_list_once_and_sets_the_identity(
        kind: str, repo: Path) -> None:
    """Three preconditions that do not interfere share one repository and its two setup runs: the
    checkout's own hooks in core.hooksPath, an info/exclude without a trailing newline beside a
    .gitignore that ignores no local list, and the project's commit identity. The local list goes
    to info/exclude, the checkout's local configuration, never to the tracked .gitignore."""
    folder = repo.parent / "own-hooks"  # the checkout's own hook set, which core.hooksPath names now
    folder.mkdir()
    git(repo, "config", "core.hooksPath", str(folder))
    (folder / "pre-commit").write_text("#!/bin/sh\n", encoding="utf-8")
    (folder / "commit-msg.sample").write_text("#!/bin/sh\n", encoding="utf-8")
    (repo / ".gitignore").write_text("build/", encoding="utf-8")
    exclude = repo / ".git" / "info" / "exclude"
    exclude.write_text("*.log", encoding="utf-8")
    (repo / "se.toml").write_text('[project]\nidentity = "alice <alice>"\n', encoding="utf-8")
    if kind == "powershell":
        assert (Path(os.environ["USERPROFILE"]) / "AppData" / "Local").is_dir()
    result = setup_hooks(kind, repo)
    assert result.returncode == 0, result.stdout + result.stderr
    named = next(line for line in result.stdout.splitlines() if "no longer run" in line)
    assert "no longer run: pre-commit, as core.hooksPath" in named and "sample" not in named
    assert f"config core.hooksPath {folder.as_posix()}" in named
    lines = result.stdout.splitlines()
    assert lines.index(named) < next(i for i, line in enumerate(lines) if line.startswith("core.hooksPath of "))
    assert git(repo, "config", "user.name").stdout.strip() == "alice"
    assert git(repo, "config", "user.email").stdout.strip() == "alice"
    again = setup_hooks(kind, repo)  # se's hooks in place: nothing else stops
    assert again.returncode == 0, again.stdout + again.stderr
    assert "no longer run" not in again.stdout
    assert (repo / ".gitignore").read_text(encoding="utf-8") == "build/"
    assert exclude.read_text(encoding="utf-8") == f"*.log\n{LOCAL_FILE}\n"


@pytest.mark.spawns("shell: scripts/setup.sh --copilot (setup.ps1 -Copilot on Windows) hands copilot.py "
                    "install the repository after its own steps, a wiring of the shell run only as a process")
@pytest.mark.usefixtures("shared_fake_git", "se_bin")  # its child processes run git and the se binary
@pytest.mark.parametrize("kind", SETUPS)
def test_setup_with_copilot_merges_the_settings_pins_no_se_and_ignores_its_folder(kind: str, repo: Path) -> None:
    settings = repo / ".github" / "copilot" / "settings.json"
    settings.parent.mkdir(parents=True)
    settings.write_text('{"model": "x", "enabledPlugins": {"other@else": true}}\n', encoding="utf-8")
    manifest = '[project]\nidentity = "alice <alice>"\n'
    (repo / "se.toml").write_text(manifest, encoding="utf-8")
    for _ in range(2):
        result = setup_hooks(kind, repo, copilot=True)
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


@pytest.mark.spawns("entry: scripts/setup.sh (scripts/setup.ps1 on Windows)")
@pytest.mark.usefixtures("se_bin")  # setup runs the se binary
@pytest.mark.parametrize("kind", SETUPS)
def test_setup_points_core_hooks_path_at_se_hooks_and_writes_nothing_for_copilot_without_it(
        kind: str, repo: Path, shared_fake_git: fake_git.StateFile) -> None:
    result = first_setup(kind, repo, shared_fake_git)
    assert result.returncode == 0, result.stdout + result.stderr
    hooks = git(repo, "config", "core.hooksPath").stdout.strip()
    assert Path(hooks).resolve() == (SE_ROOT / ".githooks").resolve()
    assert not (repo / ".github").exists()
    assert not (repo / "se.toml").exists()
    assert not (repo / ".gitignore").exists()
    assert "copilot install:" not in result.stdout


@pytest.fixture
def hooked(repo: Path, shared_fake_git: fake_git.StateFile) -> Path:
    """`repo` as setup leaves it (`first_setup` holds setup to it): core.hooksPath naming se's
    hooks and the local list ignored (by the fixture's info/exclude), without running setup's shell. Its git is the fake behind a
    state file, the fake that runs the hooks a commit or push runs; the process door's fake runs
    se's hooks in this process (tests/fake_processes.py `HOOKS`)."""
    git(repo, "config", "core.hooksPath", se_hooks_path())
    return repo


def try_commit(repo: Path, message: str = "Add file") -> subprocess.CompletedProcess[str]:
    git(repo, "add", "-A")
    return git_door.run("commit", "-q", "-m", message, root=repo)


def answered(home: Path) -> tuple[Path, Path]:
    """Where the test's `se public-check` notes each run's arguments, one line each, and the file
    whose text, where it exists, is the check's refusal (its hit line, exit code 1)."""
    home.mkdir(parents=True, exist_ok=True)
    return home / "public-check-runs.txt", home / "public-check-refuses.txt"


def stub_check(invocation: fake_processes_module.Invocation) -> fake_processes_module.Answer:
    """`se public-check` as the stub `se` of the real hooks answers it (`stub_se`): it notes its
    arguments after the verb and refuses where the refusal file exists, recording no verdict."""
    noted, refuses = answered(Path(os.environ["HOME"]))
    with noted.open("a", encoding="utf-8") as record:
        record.write(" ".join(invocation.words[2:]) + "\n")
    if refuses.is_file():
        return fake_processes_module.Answer(1, refuses.read_text(encoding="utf-8"))
    return fake_processes_module.Answer(0, "public-check: passed\n")


def stub_se(home: Path) -> None:
    """A stub `se` in `home`'s .se/bin, where .githooks/se-check finds it: it carries the verb (`se
    help public-check`) and answers it as `stub_check` does."""
    noted, refuses = answered(home)
    stub = home / ".se" / "bin" / "se"
    stub.parent.mkdir(parents=True, exist_ok=True)
    stub.write_text(
        "#!/bin/sh\n"
        '[ "$1" = help ] && exit 0\n'
        "shift\n"
        f"echo \"$*\" >> '{noted.as_posix()}'\n"
        f"if [ -f '{refuses.as_posix()}' ]; then cat '{refuses.as_posix()}'; exit 1; fi\n"
        "echo 'public-check: passed'\n", encoding="utf-8")
    stub.chmod(0o755)


@pytest.fixture
def checked(request: pytest.FixtureRequest) -> Path:
    """The test's `se public-check`, answered by `stub_check`; the home folder its files are in."""
    fake = request.getfixturevalue("fake_processes")
    fake.on(fake_processes_module.is_public_check, stub_check)
    return Path(os.environ["HOME"])


def runs(home: Path) -> list[str]:
    noted = answered(home)[0]
    return noted.read_text(encoding="utf-8").splitlines() if noted.is_file() else []


def refuse(home: Path, hit: str) -> None:
    answered(home)[1].write_text(hit + "\n", encoding="utf-8")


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
    runs: each hook runs the check with the same flags and stops on its refusal, alike under both."""
    home = Path(os.environ["HOME"])
    if door == "real":
        stub_se(home)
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
    for check in ("suite", "public-check"):  # every push needs both (work_tickets.acceptance)
        verdicts.record(hooked, check, "HEAD", True)
    answers.append(git_door.run("push", "-q", "origin", "main:topic", root=hooked).returncode)
    flags = [" ".join(word for word in run.split() if word.startswith("--")) for run in runs(home)]
    assert answers == [0, (True, True), 0]
    assert flags == ["--se --staged", "--se --message-file", "--se --staged",
                     "--se --rev --remote --range --not --remotes=origin"], runs(home)


# SE's own line of history, which scripts/hygiene.py's public check covers.

def foreign_line(repo: Path) -> str:
    """A line without the public check below SE's, as the Go line is; returns its tip."""
    commit(repo, {"main.go": "package main\n"}, "Old line")
    return head(repo)


@pytest.mark.parametrize("marker", hygiene.SE_LINE_MARKERS)
def test_se_line_leaves_a_foreign_line_below_it_alone(repo: Path, marker: str) -> None:
    base = foreign_line(repo)
    commit(repo, {marker: "# check\n"}, "Switch to se")
    commit(repo, {"README.md": "clean\n"}, "Add readme")
    assert hygiene.se_line(repo) == f"HEAD --not {base}"
    assert len(git(repo, "rev-list", "HEAD", "--not", base).stdout.split()) == 2


def test_se_line_reads_either_marker_as_the_same_line(repo: Path) -> None:
    """The line runs on across the check's move to Go: the Python original's file, then the Go
    check's public list."""
    base = foreign_line(repo)
    first, second = hygiene.SE_LINE_MARKERS
    commit(repo, {first: "# check\n"}, "Switch to se")
    git(repo, "rm", "-q", first)
    commit(repo, {second: "# terms\n"}, "Port the check to Go")
    assert hygiene.se_line(repo) == f"HEAD --not {base}"


def test_se_line_includes_both_sides_of_a_merge_ref(repo: Path) -> None:
    """GitHub's merge ref of a pull request into main: first parent the Go line's tip, second the
    switch commits; both the merge and the switch commits are SE's line."""
    base = foreign_line(repo)
    commit(repo, {hygiene.SE_LINE_MARKERS[-1]: "# check\n"}, "Switch to se")
    tip = head(repo)
    git(repo, "checkout", "-q", "--detach", base)
    git(repo, "merge", "-q", "--no-ff", "-m", "Merge", tip)
    assert hygiene.se_line(repo) == f"HEAD --not {base}"


def test_hygienes_public_check_runs_the_check_over_ses_own_line(repo: Path, checked: Path) -> None:
    base = foreign_line(repo)
    commit(repo, {hygiene.SE_LINE_MARKERS[-1]: "# check\n"}, "Switch to se")
    assert hygiene.public_findings(repo) == []
    assert runs(checked) == [f"--repo {repo} --se {SE_ROOT} --history HEAD --not {base}"]
    refuse(checked, "commit 0123456789ab author: email-address")
    assert "commit 0123456789ab author: email-address" in hygiene.public_findings(repo)


CI_WORKFLOW = SE_ROOT / ".github" / "workflows" / "check.yml"


def step_script(name: str) -> str:
    """The shell of the check workflow's step `name`, the first `run: |` block after its name."""
    lines = CI_WORKFLOW.read_text(encoding="utf-8").splitlines()
    named = lines.index(f"      - name: {name}")
    start = next(index for index in range(named, len(lines)) if lines[index].strip().startswith("run:"))
    if lines[start].strip() != "run: |":
        return lines[start].strip().removeprefix("run: ")
    block = []
    for line in lines[start + 1:]:
        if line.strip() and not line.startswith(" " * 10):
            break
        block.append(line[10:])
    return "\n".join(block)


@pytest.mark.spawns("contract: shell, the workflow's gate step runs the se binary the step before it builds "
                    "with the flags of a pull request or a push and fails, naming its remedy, on a refusal")
@pytest.mark.parametrize("event", ["pull request", "push"])
@pytest.mark.parametrize("refused", [False, True])
def test_the_ci_gate_runs_the_check_with_the_events_flags(tmp_path: Path, event: str, refused: bool) -> None:
    stub_se(tmp_path)
    if refused:
        refuse(tmp_path, "commit 0123456789ab message:3: attribution-trailer")
    after, before = "a" * 40, "b" * 40
    env = {**os.environ, "RUNNER_TEMP": str(tmp_path / ".se" / "bin"), "AFTER": after, "BEFORE": before,
           "BRANCH": "main", "DEFAULT": "main", "BASE_REF": "main" if event == "pull request" else ""}
    result = shell_door.run(["bash", "-e", "-c", step_script("Gate the commits")], env=env, cwd=tmp_path,
                            capture_output=True, text=True, check=False)
    if event == "pull request":
        flags = f"--se . --rev HEAD --range refs/remotes/origin/main..{after}"
        said = f"public-check: gating refs/remotes/origin/main..{after}, the commits of the pull request into main"
        assert said in result.stdout
    else:
        flags = f"--se . --rev {after} --push {before} --branch main --default-branch main"
    assert runs(tmp_path) == [flags]
    assert result.returncode == (1 if refused else 0), result.stdout + result.stderr
    error = "::error::public-check (components/public-check, AGENTS.md 'Public safety') refused the commits"
    assert (error in result.stdout) is refused
    if refused:
        assert "attribution-trailer" in result.stdout and "turn off the editor's co-author setting" in result.stdout


def test_the_ci_gate_runs_the_se_binary_built_from_ses_components() -> None:
    built = step_script("Build the se binary the commit gate runs")
    assert built == 'go -C components build -o "$RUNNER_TEMP/se" ./cmd/se'


def test_ci_is_the_check_main_requires_on_pull_requests_and_pushes_to_main() -> None:
    workflow = CI_WORKFLOW.read_text(encoding="utf-8")
    assert re.search(r"(?m)^jobs:\n  check:\n", workflow), "main's ruleset requires a job named check"
    assert re.search(r"(?m)^on:\n  pull_request:\n.*\n  push:\n    branches: \[main\]$", workflow)
    # An edited report reruns, and so does a label change (the issue rule's housekeeping exemption).
    assert "types: [opened, synchronize, reopened, edited, labeled, unlabeled]" in workflow
    # One job, every check the integration runs: the checks of the tree that are no tests run
    # in the suite (se.toml [tests.checks], the layouts first, before the suite rebuilds them),
    # and the one acceptance reads the verdicts after it.
    steps = ["scripts/se_modules.py sync --frozen kern", "actions/setup-go", "go -C components build",
             '"$RUNNER_TEMP/se" public-check --se . --rev',
             "scripts/work_tickets.py field-report --check", "scripts/api_surface.py check --base",
             "scripts/se_templates.py check-files --changed",
             "scripts/work_tickets.py suite --worktree .", "scripts/work_tickets.py accept --worktree ."]
    assert [workflow.index(step) for step in steps] == sorted(workflow.index(step) for step in steps)
    checks = tomllib.loads((SE_ROOT / "se.toml").read_text(encoding="utf-8"))["tests"]["checks"]
    assert [" ".join(check["command"]) for check in checks.values()] == [
        "uv run python scripts/se_plugin.py check", "uv run python scripts/work_tickets.py docs --check",
        "uv run python scripts/hygiene.py", "uv run python scripts/api_surface.py check", "go vet ./..."]
    for command in ("se_plugin.py check", "docs --check", "hygiene.py", "go vet"):
        assert command not in workflow, f"{command} has one declaration, se.toml [tests.checks]"
    check = re.search(r"(?ms)^  check:\n(.*?)(?=^  \w|\Z)", workflow)[1]
    assert "pytest" not in check, "the suite runs through work_tickets.py suite, within its budget"
    # The nightly run alone is full: it runs every suite beside, also one its paths skip.
    suite = check[check.index("- name: The complete suite and the suites beside it"):]
    suite = suite[:suite.index("\n      - ")]
    assert "EVENT: ${{ github.event_name }}" in suite
    assert 'if [ "$EVENT" = schedule ]; then full=(--full); fi' in suite
    assert 'scripts/work_tickets.py suite --worktree . "${full[@]}"' in suite


def field_report_script() -> str:
    """The shell of the check workflow's field-report step."""
    return step_script("The pull request's field report follows the template")


# The field-report step's shell-to-CLI contract covers its marker and issue routing with real bash,
# gh and uv as scripts on its PATH, and the same Python running this suite.
FIELD_REPORT_SHELL = pytest.mark.spawns(
    "contract: shell, the workflow's field-report step routes its markers and issue through gh, Python and uv")


def field_report_python(bin_dir: Path) -> None:
    python = bin_dir / "python3"
    python.write_text(f"#!/bin/sh\nexec '{Path(sys.executable).as_posix()}' \"$@\"\n", encoding="utf-8")
    python.chmod(0o755)


@FIELD_REPORT_SHELL
@pytest.mark.parametrize("first_line, checked", [
    ("Refs https://github.com/alice/example/issues/7", True),
    ("Fixes https://github.com/alice/example/issues/7\r", True),
    ("Refs #7", True),  # the short form pr_issues.py accepts too
    ("Closes https://github.com/Alice/Example/issues/7", True),
    ("", False),  # a landing pull request: no field report
])
def test_ci_checks_a_pull_requests_field_report_against_its_work_issue(
        tmp_path: Path, first_line: str, checked: bool) -> None:
    calls = tmp_path / "calls.txt"
    bin_dir = tmp_path / "bin"
    bin_dir.mkdir()
    field_report_python(bin_dir)
    for name, script in {"gh": f'echo "gh $*" >> \'{calls}\'\necho "issue body"\n',
                         "uv": f'echo "uv $*" >> \'{calls}\'\n'}.items():
        (bin_dir / name).write_text("#!/bin/sh\n" + script, encoding="utf-8")
        (bin_dir / name).chmod(0o755)
    body = f"{first_line}\n\n<!-- se:field-report -->\nreport\n" if first_line else "Land a branch\n"
    env = {**os.environ, "PATH": f"{bin_dir}{os.pathsep}{os.environ['PATH']}", "PR_BODY": body,
           "RUNNER_TEMP": str(tmp_path), "REPOSITORY": "alice/example",
           "GITHUB_ENV": str(tmp_path / "github-env")}
    result = shell_door.run(["bash", "-e", "-c", field_report_script()], env=env, cwd=SE_ROOT,
                            capture_output=True, text=True, check=False)
    assert result.returncode == 0, result.stdout + result.stderr
    made = calls.read_text(encoding="utf-8").splitlines() if calls.exists() else []
    if checked:
        assert made[0] == "gh api repos/alice/example/issues/7 --jq .body"
        # A work pull request's Component kinds reach the suite's release guard through the
        # job's environment (docs/settings.md "Component versions").
        assert made[1].startswith("uv run python scripts/work_tickets.py field-report --check ")
        assert made[1].endswith(f" --component-kinds-to {tmp_path / 'github-env'}")
        assert (tmp_path / "issue-body.md").read_text(encoding="utf-8") == "issue body\n"
    else:
        assert made == [] and "no field report in the description" in result.stdout


@FIELD_REPORT_SHELL
def test_ci_checks_a_landing_pull_requests_field_report_in_the_work_pull_request(
        tmp_path: Path) -> None:
    calls = tmp_path / "calls.txt"
    bin_dir = tmp_path / "bin"
    bin_dir.mkdir()
    field_report_python(bin_dir)
    report = "Fixes https://github.com/alice/example/issues/5\n\n<!-- se:field-report -->\nreport"
    gh = (f'echo "gh $*" >> \'{calls}\'\n'
          f'case "$2" in */pulls/7) printf \'%s\\n\' \'{report}\';; *) echo "issue body";; esac\n')
    for name, script in {"gh": gh, "uv": f'echo "uv $*" >> \'{calls}\'\n'}.items():
        (bin_dir / name).write_text("#!/bin/sh\n" + script, encoding="utf-8")
        (bin_dir / name).chmod(0o755)
    body = work_tickets_landing_description()
    env = {**os.environ, "PATH": f"{bin_dir}{os.pathsep}{os.environ['PATH']}", "PR_BODY": body,
           "RUNNER_TEMP": str(tmp_path), "REPOSITORY": "alice/example",
           "GITHUB_ENV": str(tmp_path / "github-env")}
    result = shell_door.run(["bash", "-e", "-c", field_report_script()], env=env, cwd=SE_ROOT,
                            capture_output=True, text=True, check=False)
    assert result.returncode == 0, result.stdout + result.stderr
    made = calls.read_text(encoding="utf-8").splitlines()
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


@FIELD_REPORT_SHELL
@pytest.mark.parametrize("first_line", [
    "",
    "Refs https://github.com/bob/other/issues/7",  # another repository's issue
])
def test_ci_refuses_a_field_report_that_names_no_work_issue(tmp_path: Path, first_line: str) -> None:
    bin_dir = tmp_path / "bin"
    bin_dir.mkdir()
    field_report_python(bin_dir)
    env = {**os.environ, "PATH": f"{bin_dir}{os.pathsep}{os.environ['PATH']}",
           "PR_BODY": f"{first_line}\n<!-- se:field-report -->\nreport\n",
           "RUNNER_TEMP": str(tmp_path), "REPOSITORY": "alice/example"}
    result = shell_door.run(["bash", "-e", "-c", field_report_script()], env=env, cwd=SE_ROOT,
                            capture_output=True, text=True, check=False)
    assert result.returncode == 1
    assert "::error::field-report: the description's first line must name a work issue" in result.stdout
