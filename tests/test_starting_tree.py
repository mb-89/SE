"""work_tickets.py's starting tree: a landing in SE's own checkout runs its code from the commit it started on.

`integrate` merges a branch into the checkout it runs in and reads on. Run in SE's own checkout, the
one that holds the scripts, it runs its code from a detached worktree of the commit the checkout
stood at (`from_starting_tree`), so a branch that moves a data file main's code reads still lands
(PR #2178's landing failed reading scripts/public-check-terms.toml, which its merge had moved). The
child process is answered at the process door by a program run in a thread over real pipes: no
process starts, as tests/fake_processes.py's fake starts none."""

from __future__ import annotations

import importlib.util
import io
import itertools
import json
import os
import subprocess
import sys
import threading
from collections.abc import Callable
from pathlib import Path

import pytest

import child_environment
import fake_git
import git_door
import go_door
import process_door
import shell_door
import work_tickets

pytestmark = pytest.mark.usefixtures("fake_git_door")

SCRIPTS = Path(__file__).resolve().parents[1] / "scripts"
TERMS = Path(__file__).resolve().parents[1] / "components" / "public-check" / "terms.toml"
#: The landing code of main that reads a data file beside it, as the Python public check read its
#: terms there before its port (components/public-check).
READER = (
    "import tomllib\nfrom pathlib import Path\n\n"
    "TERMS_FILE = Path(__file__).with_name('public-check-terms.toml')\n\n\n"
    "def load_public_terms():\n    return tomllib.loads(TERMS_FILE.read_text(encoding='utf-8'))['term']\n")
#: What `bridged`'s other end runs: the starting tree's argv and options as the door was asked, the
#: child's channel to its parent and its stderr; its exit code.
Program = Callable[[list[str], dict, work_tickets.ParentChannel, io.TextIOBase], int]
LOADED = itertools.count()


class ChildInThread:
    """A started process as `bridged` reads it, its program run in a thread over real pipes."""

    def __init__(self, program: Callable[[work_tickets.ParentChannel, io.TextIOBase], int]) -> None:
        answers_read, answers_write = os.pipe()
        out_read, out_write = os.pipe()
        err_read, err_write = os.pipe()
        self.stdin = os.fdopen(answers_write, "w", encoding="utf-8", newline="\n")
        self.stdout = os.fdopen(out_read, "r", encoding="utf-8", newline="\n")
        self.stderr = os.fdopen(err_read, "r", encoding="utf-8", newline="\n")
        answers = os.fdopen(answers_read, "r", encoding="utf-8", newline="\n")
        messages = os.fdopen(out_write, "w", encoding="utf-8", newline="\n")
        err = os.fdopen(err_write, "w", encoding="utf-8", newline="\n")
        self.code: int | None = None

        def run() -> None:
            channel = work_tickets.ParentChannel(messages, answers)
            try:
                self.code = program(channel, err)
            finally:
                err.close()
                channel.close()

        self.thread = threading.Thread(target=run, name="starting-tree-child")
        self.thread.start()

    def wait(self) -> int:
        self.thread.join()
        assert self.code is not None, "the child's program raised"
        return self.code


class ThreadedProcesses:
    """The process door's backend of these tests: `start` answers the starting tree's child by
    `program` (`ChildInThread`) and records what it was asked; `run` answers a git hook the fake
    behind a state file runs (`hooks`) by `hook_answer`, and is asked nothing else."""

    def __init__(self, program: Program) -> None:
        self.program = program
        self.started: list[tuple[list[str], dict]] = []
        self.hooks: list[Path] = []

    def run(self, argv, options) -> subprocess.CompletedProcess:
        # git starts a hook itself, or through the shell it ships where the platform cannot (Windows)
        hook = next((index for index, word in enumerate(argv[:2])
                     if Path(word).parent.name == work_tickets.HOOKS_FOLDER), None)
        if hook is not None:
            self.hooks.append(Path(argv[hook]))
            return hook_answer(argv[hook:])
        pytest.fail(f"the starting tree's test runs no program: {argv}", pytrace=False)

    def start(self, argv: list[str], options: dict) -> ChildInThread:
        self.started.append((argv, options))
        return ChildInThread(lambda channel, err: self.program(argv, options, channel, err))


#: The hooks of the hooks test: main's pre-push accepts, the branch's refuses every push.
ACCEPTING_HOOK = "#!/bin/sh\nexit 0\n"
REFUSING_HOOK = "#!/bin/sh\necho 'pre-push: refused, whatever is pushed'\nexit 1\n"


def hook_answer(argv: list[str]) -> subprocess.CompletedProcess:
    """A hook of the hooks test as the shell would run it, by its text (ACCEPTING_HOOK,
    REFUSING_HOOK): no shell starts."""
    text = Path(argv[0]).read_text(encoding="utf-8")
    if text == REFUSING_HOOK:
        return subprocess.CompletedProcess(argv, 1, b"pre-push: refused, whatever is pushed\n", b"")
    assert text == ACCEPTING_HOOK, f"no hook of this test: {argv[0]}"
    return subprocess.CompletedProcess(argv, 0, b"", b"")


def git(*arguments: str) -> str:
    done = git_door.run(*arguments)
    assert done.returncode == 0, f"git {' '.join(arguments)}: {done.stderr}"
    return done.stdout.strip()


def load(path: Path):
    """The module at `path`, imported under a name of its own, as a process from that tree would."""
    spec = importlib.util.spec_from_file_location(f"loaded_{path.stem}_{next(LOADED)}", path)
    module = importlib.util.module_from_spec(spec)
    sys.modules[spec.name] = module  # its dataclasses look their module up while it loads
    try:
        spec.loader.exec_module(module)
    finally:
        del sys.modules[spec.name]
    return module


@pytest.fixture
def se_checkout(tmp_path: Path, monkeypatch) -> Path:
    """A checkout standing in for SE's own (work_tickets.CHECKOUT): main holds the landing code that
    reads the public check's terms beside it, and the branch `move` moves those terms elsewhere, as
    PR #2178 did. Its runtime folder names the session's binary (go_door.py `session_file`)."""
    root = fake_git.init(tmp_path / "se", "-b", "main")
    git("-C", str(root), "config", "user.name", "alice")
    git("-C", str(root), "config", "user.email", "alice@example.com")
    (root / "scripts").mkdir()
    (root / "scripts" / "work_tickets.py").write_bytes((SCRIPTS / "work_tickets.py").read_bytes())
    (root / "scripts" / "public_check.py").write_text(READER, encoding="utf-8")
    (root / "scripts" / "public-check-terms.toml").write_bytes(TERMS.read_bytes())
    git("-C", str(root), "add", "scripts")
    git("-C", str(root), "commit", "-q", "-m", "main")
    git("-C", str(root), "switch", "-q", "-c", "move")
    moved = root / "components" / "public-check" / "terms.toml"
    moved.parent.mkdir(parents=True)
    moved.write_bytes(TERMS.read_bytes())
    git("-C", str(root), "rm", "-q", "scripts/public-check-terms.toml")
    git("-C", str(root), "add", "components")
    git("-C", str(root), "commit", "-q", "-m", "Move the public check's terms")
    git("-C", str(root), "switch", "-q", "main")
    (root / ".se" / ".runtime").mkdir(parents=True)
    go_door.session_file(root).write_text("/opt/se/bin/se-4.4.0\n", encoding="utf-8")
    monkeypatch.setattr(work_tickets, "CHECKOUT", root)
    return root


def test_a_landing_whose_branch_moves_a_data_file_its_code_reads_lands(se_checkout, capsys):
    """The landing's child merges `move`, which deletes scripts/public-check-terms.toml, into the
    checkout and then runs main's public check from its starting tree: it reads the terms main's
    code reads, beside that code, while the checkout's own copy of the code no longer can."""
    root = se_checkout
    started = git("-C", str(root), "rev-parse", "HEAD")
    seen: dict[str, object] = {}

    def landing(argv, options, channel, err) -> int:
        tree = Path(argv[1]).parents[1]
        seen["head"] = git("-C", str(tree), "rev-parse", "HEAD")
        seen["kern"] = go_door.session_file(tree).read_text(encoding="utf-8")
        git("-C", str(root), "merge", "--no-ff", "-q", "-m", "Integrate move", "move")
        seen["merged away"] = not (root / "scripts" / "public-check-terms.toml").exists()
        checker = load(tree / "scripts" / "public_check.py")  # main's code, as the child imports it
        terms = checker.load_public_terms()
        channel.send({"out": f"Public check: {len(terms)} public terms from {checker.TERMS_FILE}\n"})
        print("landed", file=err)
        return 0

    backend = ThreadedProcesses(landing)
    with process_door.use(backend):
        code = work_tickets.main(["integrate", "7", "--worktree", str(root)])

    captured = capsys.readouterr()
    assert code == 0, captured.err
    (argv, options), = backend.started
    tree = Path(argv[1]).parents[1]
    assert argv == [sys.executable, str(tree / "scripts" / "work_tickets.py"),
                    "integrate", "7", "--worktree", str(root)]
    assert options["env"][work_tickets.STARTING_TREE] == work_tickets.STARTING_TREE_DIRECT
    assert options["cwd"] == os.getcwd()
    assert seen == {"head": started, "kern": "/opt/se/bin/se-4.4.0\n", "merged away": True}
    assert f"public terms from {tree / 'scripts' / 'public-check-terms.toml'}" in captured.out
    assert f"runs its code from {tree}, {root} at {started[:12]} as it started" in captured.err
    assert "landed" in captured.err
    with pytest.raises(FileNotFoundError):  # what the landing escaped: the merged tree's copy
        load(root / "scripts" / "public_check.py").load_public_terms()
    assert not tree.exists()
    assert git("-C", str(root), "worktree", "list", "--porcelain").count("worktree ") == 1
    assert go_door.session_file(root).read_text(encoding="utf-8") == "/opt/se/bin/se-4.4.0\n"


def test_a_landing_whose_branch_changes_its_hooks_pushes_through_the_starting_trees_hooks(
        shared_fake_git, tmp_path, monkeypatch, capsys):
    """The landing's child merges `hooks`, whose pre-push refuses every push, into a checkout whose
    core.hooksPath names its `.githooks`, and pushes: git runs the starting tree's pre-push, which
    accepts (PR #2156's landing push was refused by the merged tree's), and the checkout's config
    stays as it was. The same push with the checkout's own hooks is refused."""
    root = fake_git.init(tmp_path / "se", "-b", "main")
    for key, value in (("user.name", "alice"), ("user.email", "alice@example.com"),
                       ("core.hooksPath", work_tickets.HOOKS_FOLDER)):
        git("-C", str(root), "config", key, value)
    hook = Path(work_tickets.HOOKS_FOLDER) / "pre-push"
    (root / hook).parent.mkdir()
    (root / hook).write_text(ACCEPTING_HOOK, encoding="utf-8", newline="\n")
    git("-C", str(root), "add", "-A")
    git("-C", str(root), "commit", "-q", "--no-verify", "-m", "main")
    origin = fake_git.init(tmp_path / "origin.git", "--bare")
    git("-C", str(root), "remote", "add", "origin", str(origin))
    git("-C", str(root), "push", "-q", "--no-verify", "origin", "main")
    git("-C", str(root), "switch", "-q", "-c", "hooks")
    (root / hook).write_text(REFUSING_HOOK, encoding="utf-8", newline="\n")
    git("-C", str(root), "commit", "-q", "--no-verify", "-am", "The pre-push refuses everything")
    git("-C", str(root), "switch", "-q", "main")
    monkeypatch.setattr(work_tickets, "CHECKOUT", root)
    seen: dict[str, object] = {}

    def landing(argv, options, channel, err) -> int:
        tree = Path(argv[1]).parents[1]
        env = options["env"]  # the child's environment, which every git command it runs inherits
        git_door.run("merge", "--no-ff", "-q", "-m", "Integrate hooks", "hooks", root=root, env=env)
        for folder in (root, tree):  # git keeps a hook's mode; the fake writes none
            (folder / hook).chmod(0o755)
        own = git_door.run("push", "origin", "HEAD:refs/heads/main", root=root)
        seen["own hooks"] = (own.returncode, own.stdout.strip())
        pushed = git_door.run("push", "-q", "origin", "HEAD:refs/heads/main", root=root, env=env)
        seen["pushed"] = pushed.returncode
        seen["config"] = git_door.run("config", "--get", "core.hooksPath", root=root, env=env).stdout.strip()
        return pushed.returncode

    backend = ThreadedProcesses(landing)
    with process_door.use(backend), shell_door.use(backend):
        code = work_tickets.main(["integrate", "7", "--worktree", str(root)])

    assert code == 0, capsys.readouterr().err
    (argv, _), = backend.started
    tree = Path(argv[1]).parents[1]
    assert seen == {"own hooks": (1, "pre-push: refused, whatever is pushed"), "pushed": 0,
                    "config": str(tree / work_tickets.HOOKS_FOLDER)}
    assert backend.hooks == [root / hook, tree / hook]
    assert git("-C", str(origin), "rev-parse", "main") == git("-C", str(root), "rev-parse", "HEAD")
    assert git("-C", str(root), "config", "--get", "core.hooksPath") == work_tickets.HOOKS_FOLDER
    assert work_tickets.STARTING_TREE not in os.environ and "GIT_CONFIG_COUNT" not in os.environ


def test_the_starting_trees_hooks_follow_the_configuration_the_environment_passes(tmp_path, monkeypatch):
    """A host's own environment configuration reaches the child as it was, the starting tree's
    hooks path after it; a count git could not read stops the landing before anything runs."""
    monkeypatch.setenv("GIT_CONFIG_COUNT", "1")
    monkeypatch.setenv("GIT_CONFIG_KEY_0", "credential.interactive")
    monkeypatch.setenv("GIT_CONFIG_VALUE_0", "false")
    env = work_tickets.starting_tree_environment(tmp_path, False)
    assert {name: env[name] for name in env if name.startswith(("GIT_CONFIG_COUNT", "GIT_CONFIG_KEY_", "GIT_CONFIG_VALUE_"))} == {
        "GIT_CONFIG_COUNT": "2", "GIT_CONFIG_KEY_0": "credential.interactive", "GIT_CONFIG_VALUE_0": "false",
        "GIT_CONFIG_KEY_1": "core.hooksPath", "GIT_CONFIG_VALUE_1": str(tmp_path / work_tickets.HOOKS_FOLDER)}
    assert env[work_tickets.STARTING_TREE] == work_tickets.STARTING_TREE_DIRECT
    monkeypatch.setenv("GIT_CONFIG_COUNT", "one")
    with pytest.raises(work_tickets.QueueError, match="GIT_CONFIG_COUNT is 'one'.*nothing was run"):
        work_tickets.starting_tree_environment(tmp_path, True)


def test_a_relay_step_of_the_starting_tree_goes_through_its_parents_step(se_checkout, capsys):
    """Under kern's relay the child asks each GitHub step through its parent: the parent's step
    numbers it once, its answer comes back, and a refused step is the child's error."""
    asked: list[tuple[str, dict, str, str]] = []

    def session(tool, input_, note, wait):
        asked.append((tool, input_, note, wait))
        if tool == "merge_pull_request":
            raise RuntimeError("the call through kern stopped: kern gave it up")
        return {"number": input_["pullNumber"], "state": "open"}

    def landing(argv, options, channel, err) -> int:
        answer = channel.step("pull_request_read", {"method": "get", "pullNumber": 7}, "the pull request", "")
        channel.send({"out": f"read #{answer['number']}, {answer['state']}\n"})
        try:
            channel.step("merge_pull_request", {"pullNumber": 20}, "the squash", "60s")
        except RuntimeError as error:
            print(f"error: {error}", file=err)
            return 1
        return 0

    backend = ThreadedProcesses(landing)
    with process_door.use(backend), work_tickets.sibling("se_relay").stepping(session):
        code = work_tickets.main(["integrate", "7", "--worktree", str(se_checkout)])

    captured = capsys.readouterr()
    assert code == 1
    (_, options), = backend.started
    assert options["env"][work_tickets.STARTING_TREE] == work_tickets.STARTING_TREE_STEPS
    assert asked == [("pull_request_read", {"method": "get", "pullNumber": 7}, "step 1: the pull request", ""),
                     ("merge_pull_request", {"pullNumber": 20}, "step 2: the squash", "60s")]
    assert "read #7, open" in captured.out
    assert "error: the call through kern stopped: kern gave it up" in captured.err


def test_a_landing_in_another_checkout_runs_in_this_process(tmp_path, monkeypatch):
    """A landing whose checkout is not the one holding these scripts changes none of their files:
    it runs here, and no starting tree is made."""
    ran: list[str] = []
    monkeypatch.setattr(work_tickets, "run_command", lambda args: ran.append(args.command) or 0)
    backend = ThreadedProcesses(lambda *_: pytest.fail("a starting tree was started"))
    with process_door.use(backend):
        assert work_tickets.main(["integrate", "7", "--worktree", str(tmp_path)]) == 0
    assert ran == ["integrate"] and backend.started == []


def test_the_parent_passes_on_what_is_no_message_as_it_stands(capsys):
    """A stdout line that is none of the channel's messages, such as a usage text the child printed
    before its channel opened, reaches stdout unchanged; a step without a relay is refused."""

    def child(channel, err) -> int:
        channel.messages.write("usage: work_tickets.py integrate\n")
        channel.messages.flush()
        try:
            channel.step("issue_read", {}, "", "")
        except RuntimeError as error:
            channel.send({"out": f"{error}\n"})
        return 2

    assert work_tickets.bridged(ChildInThread(child), None) == 2
    out = capsys.readouterr().out
    assert out.splitlines() == ["usage: work_tickets.py integrate",
                                "the starting tree's parent runs no relay step: it runs outside kern's relay"]


def test_the_starting_trees_process_runs_its_command_itself_through_its_channel(tmp_path, monkeypatch):
    """The process the variable marks routes nothing to kern, takes the variable out of its
    environment, and sends what it prints to its parent as `out` messages."""
    source = tmp_path / "metrics.jsonl"
    source.write_text('{"command": "work_tickets.py sync", "start": "2026-11-29T00:00:00Z", '
                      '"wall_seconds": 3}\n', encoding="utf-8", newline="\n")
    to_parent_read, to_parent_write = os.pipe()
    answers_read, answers_write = os.pipe()
    channel = work_tickets.ParentChannel(os.fdopen(to_parent_write, "w", encoding="utf-8"),
                                         os.fdopen(answers_read, "r", encoding="utf-8"))
    monkeypatch.setattr(work_tickets.ParentChannel, "opened", classmethod(lambda cls: channel))
    monkeypatch.setattr(work_tickets.se_script, "route", lambda *_: pytest.fail("routed to kern"))
    monkeypatch.setenv(work_tickets.STARTING_TREE, work_tickets.STARTING_TREE_DIRECT)
    seen: list[str | None] = []
    monkeypatch.setattr(work_tickets, "recorded_run", lambda args, words: seen.append(
        os.environ.get(work_tickets.STARTING_TREE)) or print("Metrics: 1 runs") or 0)

    assert work_tickets.main(["metrics", "--file", str(source)]) == 0

    os.close(answers_write)
    with os.fdopen(to_parent_read, "r", encoding="utf-8") as sent:
        assert [json.loads(line) for line in sent] == [{"out": "Metrics: 1 runs"}, {"out": "\n"}]
    assert seen == [None]


@pytest.mark.spawns("entry: scripts/work_tickets.py")
def test_the_starting_trees_process_talks_to_its_parent_over_its_own_streams(tmp_path):
    """A real child marked as the starting tree's takes its stdin and stdout for the channel: its
    printed lines arrive as `out` messages, its stderr as itself, and its exit code is the call's."""
    source = tmp_path / "metrics.jsonl"
    source.write_text('{"command": "work_tickets.py sync", "start": "2026-11-29T00:00:00Z", '
                      '"wall_seconds": 3}\n', encoding="utf-8", newline="\n")
    env = child_environment.environment({work_tickets.STARTING_TREE: work_tickets.STARTING_TREE_DIRECT})
    for arguments, expected in ((["metrics", "--file", str(source), "--since", "2026-11-29"], 0),
                                (["config", "--worktree", str(tmp_path / "missing")], 1)):
        process = process_door.start(
            [sys.executable, str(SCRIPTS / "work_tickets.py"), *arguments], cwd=tmp_path, env=env,
            stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
            text=True, encoding="utf-8", errors="replace")
        out, err = io.StringIO(), io.StringIO()
        with pytest.MonkeyPatch.context() as patch:
            patch.setattr(sys, "stdout", out)
            patch.setattr(sys, "stderr", err)
            code = work_tickets.bridged(process, None)
        assert code == expected, out.getvalue() + err.getvalue()
        if expected == 0:
            assert "Metrics: 1 runs since 2026-11-29" in out.getvalue()
        else:
            assert "error:" in err.getvalue() and out.getvalue() == ""
