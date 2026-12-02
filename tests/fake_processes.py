"""The fake behind the process door (scripts/process_door.py): every program a test's code runs, answered in-process.

Reader: whoever writes a test whose code under test runs a program (`gh`, a project's suite or build
command, one of SE's scripts or hooks), or changes the door.

A test takes the `fake_processes` fixture (tests/conftest.py), which installs a `FakeProcesses`
behind the door for the test. Each program the code under test runs is answered by the first
handler that matches it, and none starts a process:

- a script of SE (`python <se>/scripts/<name>.py ...`, also through `uv run ... python`) by its
  `main(argv)`, imported and called in this process with the call's working directory,
  environment, standard input and output (`run_main`), on by default;
- se's git hooks (`.githooks/pre-commit`, `post-merge`, `commit-msg`, `pre-push`), which the
  fake git runs on a commit or push, by their logic in-process (`HOOKS`): the shell around se's
  scripts, written out;
- anything else by what the test hands `on(<program>, <handler>)`: `gh` by its answers, a suite
  command by a function. A handler takes the `Invocation` and answers an `Answer`, a
  `CompletedProcess`, an exit code or the standard output.

The shell door (scripts/shell_door.py) has a fake of this class of its own, without SE's scripts
and hooks (the `fake_shell` fixture), which answers each shell by the test's handlers only.

A program no handler answers fails the test, naming the command and the remedy; a test failure,
so no `except OSError` of the code under test swallows it. `calls` records every invocation.

`tests/test_process_door.py` holds this fake to the real door: the same `CompletedProcess` for
text and bytes, input, exit codes and `check`.
"""

from __future__ import annotations

import contextlib
import hashlib
import importlib
import io
import json
import locale
import os
import subprocess
import re
import sys
import threading
import tomllib
from collections.abc import Callable, Iterator
from dataclasses import dataclass, field
from pathlib import Path
from typing import Any

import pytest

import go_answers

ROOT = Path(__file__).resolve().parents[1]
SCRIPTS = ROOT / "scripts"
OWNER = "tests/fake_processes.py"


@dataclass(frozen=True)
class Invocation:
    """One program the code under test ran, as it asked the door."""

    argv: list[str] | str
    options: dict[str, Any]

    @property
    def words(self) -> list[str]:
        return self.argv.split() if isinstance(self.argv, str) else list(self.argv)

    @property
    def cwd(self) -> Path | None:
        cwd = self.options.get("cwd")
        return Path(cwd) if cwd is not None else None

    @property
    def env(self) -> dict[str, str] | None:
        return self.options.get("env")

    @property
    def stdin(self) -> bytes:
        given = self.options.get("input")
        if given is None:
            return b""
        return given.encode("utf-8") if isinstance(given, str) else bytes(given)

    @property
    def script(self) -> Path | None:
        """The Python script this runs (`python <script>.py ...`, `uv run ... python <script>.py`), if any."""
        words = self.words
        if not words or not (python(words[0]) or Path(words[0]).name in ("uv", "uv.exe")):
            return None
        script = next((Path(word) for word in words[1:] if word.endswith(".py")), None)
        if script is not None and not script.is_absolute() and self.cwd is not None:
            return self.cwd / script  # as the child resolves it, from its own working directory
        return script

    @property
    def arguments(self) -> list[str]:
        """The arguments after the script, or after the program where it runs none."""
        words = self.words
        hook = se_hook(self)
        if hook is not None:
            return words[next(index for index, word in enumerate(words) if Path(word) == hook) + 1:]
        script = self.script
        if script is None:
            return words[1:]
        return words[next(index for index, word in enumerate(words) if word.endswith(".py")) + 1:]

    def text(self) -> str:
        return " ".join(self.words)


@dataclass
class Answer:
    """What a fake program answers: its exit code and output, text or bytes."""

    returncode: int = 0
    stdout: str | bytes = ""
    stderr: str | bytes = ""


Handler = Callable[[Invocation], "Answer | subprocess.CompletedProcess | int | str | None"]


def python(program: str) -> bool:
    name = Path(program).name.lower().removesuffix(".exe")
    return name.startswith("python") or program == sys.executable


def program_name(invocation: Invocation) -> str:
    """The name a handler matches: the script's file name where the call runs a script, else the
    program's name without `.exe`, `.cmd` or `.bat`."""
    if invocation.script is not None:
        return invocation.script.name
    words = invocation.words
    name = Path(words[0]).name if words else ""
    return executable_name(name)


def executable_name(name: str) -> str:
    """Match executable suffixes without depending on their case or on the spelling used by a handler."""
    for suffix in (".exe", ".cmd", ".bat"):
        if name.lower().endswith(suffix):
            name = name[:-len(suffix)]
            break
    return os.path.normcase(name)


_lock = threading.RLock()


@contextlib.contextmanager
def child_context(invocation: Invocation) -> Iterator[tuple[io.TextIOWrapper, io.TextIOWrapper]]:
    """This process set up as the child would be: its working directory, environment, standard
    input and output, restored after. One at a time, as they are the process's."""
    with _lock:
        out = io.TextIOWrapper(io.BytesIO(), encoding="utf-8", errors="replace", newline="\n", write_through=True)
        err = io.TextIOWrapper(io.BytesIO(), encoding="utf-8", errors="replace", newline="\n", write_through=True)
        given = io.TextIOWrapper(io.BytesIO(invocation.stdin), encoding="utf-8", errors="replace")
        saved = (os.getcwd(), dict(os.environ), sys.stdin, sys.stdout, sys.stderr, list(sys.argv))
        try:
            if invocation.cwd is not None:
                os.chdir(invocation.cwd)
            if invocation.env is not None:
                os.environ.clear()
                os.environ.update(invocation.env)
            sys.stdin, sys.stdout, sys.stderr = given, out, err
            yield out, err
        finally:
            out.flush()
            err.flush()
            cwd, environment, sys.stdin, sys.stdout, sys.stderr, sys.argv[:] = saved
            os.chdir(cwd)
            if dict(os.environ) != environment:
                os.environ.clear()
                os.environ.update(environment)


def exit_code(code: object) -> int:
    """The exit code a `main` return value or `SystemExit` code makes, as the interpreter does."""
    if code is None:
        return 0
    if isinstance(code, bool):
        return int(code)
    if isinstance(code, int):
        return code
    print(code, file=sys.stderr)
    return 1


def run_main(main: Callable[..., object], invocation: Invocation, name: str = "") -> Answer:
    """`main(arguments)` called in this process as the child would run it (`child_context`), its
    exit code and output answered."""
    with child_context(invocation) as (out, err):
        sys.argv[:] = [name or program_name(invocation), *invocation.arguments]
        try:
            code = exit_code(main(invocation.arguments))
        except SystemExit as stop:
            code = exit_code(stop.code)
        return Answer(code, out.buffer.getvalue(), err.buffer.getvalue())


def script_main(path: Path) -> Callable[..., object]:
    """The `main` of SE's script at `path`, imported as the module of its name."""
    if path.resolve().parent != SCRIPTS.resolve():
        pytest.fail(f"{OWNER}: the script {path} is not one of SE's scripts ({SCRIPTS}); answer it with "
                    "fake_processes.on(<name>, <handler>)", pytrace=False)
    module = importlib.import_module(path.stem)
    main = getattr(module, "main", None)
    if main is None:
        pytest.fail(f"{OWNER}: scripts/{path.name} has no main(argv) to run in-process; give it one", pytrace=False)
    return main


def run_script(invocation: Invocation) -> Answer:
    """A Python script that is none of SE's, such as one a test planted as a project's command, run
    as `python <script>` would run it, in this process (`run_main`): for `on(<its name>, run_script)`."""
    import runpy

    path = invocation.script
    if path is None:
        pytest.fail(f"{OWNER}: run_script answers `python <script>.py` only, not `{invocation.text()}`", pytrace=False)
    def main(_arguments: list[str]) -> None:  # one that runs to its end exits 0, as under the interpreter
        runpy.run_path(str(path), run_name="__main__")
    return run_main(main, invocation, path.name)


def se_script(invocation: Invocation) -> Answer:
    return run_main(script_main(invocation.script), invocation)


# se's git hooks (.githooks), their shell written out in-process: each runs se's scripts by their main.
def hook_script(name: str, arguments: list[str], invocation: Invocation, stdin: bytes = b"") -> Answer:
    call = Invocation([sys.executable, str(SCRIPTS / name), *arguments],
                      {**invocation.options, "input": stdin})
    return se_script(call)


def joined(*answers: Answer) -> Answer:
    def text(value: str | bytes) -> bytes:
        return value.encode("utf-8") if isinstance(value, str) else value
    return Answer(answers[-1].returncode, b"".join(text(answer.stdout) for answer in answers),
                  b"".join(text(answer.stderr) for answer in answers))


def hook_check(verb: str, arguments: list[str], invocation: Invocation) -> Answer:
    """The hooks' `se-check <verb> <arguments>`: `se <verb>` through the process door (the public
    check with `--se`), so the test's fake answers it (`public_check`, `windows_parity`, or the
    test's own handler). Which binary runs is go_door's and se-check's own choice, which
    tests/test_go_door.py holds; a test's repository is no checkout of SE, so se-check's order."""
    import process_door

    lead = ["--se", str(SCRIPTS.parent)] if verb == "public-check" else []
    done = process_door.run(["se", verb, *lead, *arguments], cwd=invocation.cwd,
                            capture_output=True, text=True, encoding="utf-8", env=invocation.env)
    return Answer(done.returncode, done.stdout, done.stderr)


def pre_commit(invocation: Invocation) -> Answer:
    regenerated = hook_script("generated.py", ["--root", ".", "regenerate", "--merging", "--warn"], invocation)
    if regenerated.returncode:
        return regenerated
    answers = [regenerated, hook_check("public-check", ["--staged"], invocation)]
    if not answers[-1].returncode:
        answers.append(hook_check("windows-parity", ["--staged"], invocation))
    answers.append(hook_script("commit_checks.py", [], invocation))  # beside the two, whatever they answer
    result = joined(*answers)
    result.returncode = 1 if any(answer.returncode for answer in answers) else 0
    return result


def post_merge(invocation: Invocation) -> Answer:
    if invocation.arguments[:1] == ["1"]:
        return Answer()
    return hook_script("generated.py", ["--root", ".", "regenerate", "--warn", "--commit"], invocation)


def commit_msg(invocation: Invocation) -> Answer:
    return hook_check("public-check", ["--message-file", invocation.arguments[0]], invocation)


def pre_push(invocation: Invocation) -> Answer:
    import git_door

    remote = invocation.arguments[0]
    held = [] if any(space in remote for space in " \t\n") else ["--not", f"--remotes={remote}"]
    answers, status = [Answer()], 0
    for line in invocation.stdin.decode("utf-8").splitlines():
        words = line.split()
        if len(words) != 4:
            continue
        _local_ref, local_sha, remote_ref, remote_sha = words
        if not local_sha.strip("0"):
            continue  # branch deletion
        known = remote_sha.strip("0") and git_door.run(
            "cat-file", "-e", f"{remote_sha}^{{commit}}", cwd=invocation.cwd).returncode == 0
        commits = f"{remote_sha}..{local_sha}" if known else local_sha
        range_text = " ".join([commits, *held])
        for answer in (hook_check("public-check", ["--rev", local_sha, "--remote", remote, "--range", range_text],
                                  invocation),
                       hook_check("windows-parity", ["--rev", local_sha, "--range", range_text], invocation),
                       hook_script("work_tickets.py", ["verified", remote_ref, local_sha], invocation)):
            answers.append(answer)
            status = status or (1 if answer.returncode else 0)
    result = joined(*answers)
    result.returncode = status
    return result


HOOKS: dict[str, Handler] = {"pre-commit": pre_commit, "post-merge": post_merge,
                             "commit-msg": commit_msg, "pre-push": pre_push}


def se_hook(invocation: Invocation) -> Path | None:
    """The se hook this runs (a file of a `.githooks` folder beside `se-script`), if any; through
    the shell git ships on Windows too."""
    for word in invocation.words[:2]:
        path = Path(word)
        if path.name in HOOKS and (path.parent / "se-script").is_file():
            return path
    return None


def is_se(invocation: Invocation) -> bool:
    """A call of the `se` binary, or of `go run ./cmd/se` in SE's components (scripts/go_door.py)."""
    words = invocation.words
    return len(words) > 1 and Path(words[0]).name.split(".")[0].split("-")[0] == "se"


def se_recorded(invocation: Invocation) -> Answer:
    """`se <verb> <lead>` of a Go component, answered from its recording (tests/go_answers.py),
    which the component's Go test holds to the component's answers."""
    return Answer(*go_answers.answer(invocation.words[1:], invocation.stdin))


def is_se_template(invocation: Invocation) -> bool:
    """A call of the Go template engine's command line, `se template <verb>` (scripts/template_door.py)
    or `se templates <command>` (scripts/go_door.py `forward`)."""
    words = invocation.words
    return (len(words) > 2 and Path(words[0]).name.split(".")[0].split("-")[0] == "se"
            and words[1] in ("template", "templates"))


def se_review_verb(invocation: Invocation) -> str | None:
    """The verb of a call of SE's review in Go (scripts/review_door.py), `review-due` or
    `review-filing`: the binary's `se <verb>`, or its own command built from SE's components, `go
    run ./cmd/<verb>`; None for any other call."""
    words = invocation.words
    for verb in ("review-due", "review-filing"):
        binary = len(words) > 1 and Path(words[0]).name.split(".")[0].split("-")[0] == "se" and words[1] == verb
        if binary or words[:3] == ["go", "run", f"./cmd/{verb}"]:
            return verb
    return None


def is_se_origin(invocation: Invocation) -> bool:
    """A call of origin's branch read in Go, `se origin branches` (work_tickets.py origin_branches)."""
    return is_se(invocation) and invocation.words[1:3] == ["origin", "branches"]


def se_origin(invocation: Invocation) -> Answer:
    """`se origin branches` answered from the git door: the fetch and the read of origin's refs the
    Go component makes (components/origin `Branches`, held there on kern's git fake), through
    SE's git door, which the test's fake answers; the answer is the component's JSON, each tip's
    committer time in RFC 3339 UTC."""
    from datetime import datetime, timezone

    import git_door

    request = json.loads(invocation.stdin.decode("utf-8"))
    root = Path(request["dir"])
    if request.get("fetch"):
        done = git_door.run("fetch", "-q", "--prune", "origin", "+refs/heads/*:refs/remotes/origin/*", root=root)
        if done.returncode:
            return Answer(1, "", f"se origin branches: git fetch: {done.stderr.strip()}\n")
    listed = git_door.run("for-each-ref", "--format=%(refname:lstrip=3)%09%(committerdate:iso-strict)",
                          "refs/remotes/origin/", root=root)
    if listed.returncode:
        return Answer(1, "", f"se origin branches: git for-each-ref: {listed.stderr.strip()}\n")
    found = {}
    for line in listed.stdout.splitlines():
        name, _, when = line.partition("\t")
        if name and name != "HEAD" and when:
            found[name] = datetime.fromisoformat(when).astimezone(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
    return Answer(0, json.dumps(found) + "\n", "")


def se_review(invocation: Invocation) -> Answer:
    """`se review-due` and `se review-filing` answered in-process by the review door's fakes, which
    the door's contract (tests/test_review_door.py) holds to the Go review."""
    import fake_review_due
    import fake_review_filing

    fake = fake_review_due if se_review_verb(invocation) == "review-due" else fake_review_filing
    code, out, err = fake.answer_text(invocation.stdin.decode("utf-8"))
    return Answer(code, out, err)


#: The template engine's shared library of this tree, which tests/conftest.py builds and names here
#: before any test collects (`place_tree_builds`, tests/se_binary.py).
TEMPLATE_ENGINE: Path | None = None
_engine: Any = None


def template_engine() -> Any:
    """The template engine loaded into this process (components/cmd/libse), once."""
    global _engine
    if _engine is None:
        import ctypes

        if TEMPLATE_ENGINE is None:
            raise RuntimeError("se template: the template engine is not built; tests/conftest.py "
                               "`place_tree_builds` builds it before the tests collect")
        library = ctypes.CDLL(str(TEMPLATE_ENGINE))
        library.SERun.restype = ctypes.c_void_p
        library.SERun.argtypes = [ctypes.c_char_p, TEMPLATE_GIT]
        library.SEFree.argtypes = [ctypes.c_void_p]
        _engine = library
    return _engine


def _template_git_answer(request: bytes) -> int:
    """A git command the engine runs, answered through the test's git door (its fake), as the
    engine's git function: `{"dir", "args", "env"}` in, `{"code", "stdout", "stderr"}` out, the
    answer kept alive until the next one."""
    import git_door

    asked = json.loads(request.decode("utf-8"))
    if "program" in asked:
        return _template_program_answer(asked)
    arguments = asked["args"]
    where = Path(arguments[1]) if arguments[:1] == ["-C"] and len(arguments) > 1 else Path(asked.get("dir") or ".")
    env = None
    if asked.get("env"):
        env = {**os.environ, **dict(entry.split("=", 1) for entry in asked["env"])}
    if where.resolve() == ROOT and OWN_GIT is not None and (own := OWN_GIT(arguments[2:])) is not None:
        answer = {"code": own[0], "stdout": own[1], "stderr": "" if own[0] == 0 else "fatal: no such object"}
    elif where.resolve() == ROOT and type(git_door.BACKEND).__name__ not in FAKE_GITS:
        # SE's own checkout outside a test's fake repositories: no repository, so the engine reads
        # its working tree, as a test cannot reach its origin
        answer = {"code": 128, "stdout": "", "stderr": "fatal: not a git repository (SE's checkout in a test)"}
    else:
        try:
            done = git_door.run(*arguments, cwd=Path(asked["dir"]) if asked.get("dir") else None, env=env)
            answer = {"code": done.returncode, "stdout": done.stdout, "stderr": done.stderr}
        except BaseException as error:  # the test's door refused it: raised again once the engine answers
            _git_refused.append(error)
            answer = {"code": 128, "stdout": "", "stderr": f"{type(error).__name__}: {error}"}
    _git_answers[:] = [ctypes_text(json.dumps(answer))]
    return _git_answers[0][1]


def _template_program_answer(asked: dict) -> int:
    """A program the engine starts (template.Program: SE's scripts through uv, gh), answered through
    the test's process door, its fake: `{"program", "dir", "args"}` in, `{"code", "stdout",
    "stderr"}` out; a refusal of the door is raised again once the engine answers."""
    import process_door

    try:
        done = process_door.run([asked["program"], *asked["args"]], cwd=asked.get("dir") or None,
                                capture_output=True, text=True, encoding="utf-8")
        answer = {"code": done.returncode, "stdout": done.stdout or "", "stderr": done.stderr or ""}
    except BaseException as error:  # the door refused it: raised again once the engine answers
        _git_refused.append(error)
        answer = {"code": 127, "stdout": "", "stderr": f"{type(error).__name__}: {error}"}
    _git_answers[:] = [ctypes_text(json.dumps(answer))]
    return _git_answers[0][1]


def ctypes_text(text: str) -> tuple[Any, int]:
    import ctypes

    buffer = ctypes.create_string_buffer(text.encode("utf-8"))
    return buffer, ctypes.addressof(buffer)


def _template_git_type() -> Any:
    import ctypes

    return ctypes.CFUNCTYPE(ctypes.c_void_p, ctypes.c_char_p)


TEMPLATE_GIT = _template_git_type()
_template_git = TEMPLATE_GIT(_template_git_answer)
_git_answers: list[tuple[Any, int]] = []
_git_refused: list[BaseException] = []
#: The git history of SE's own checkout a test gives the engine (a test sets it with monkeypatch):
#: each command on that checkout, its words after `-C <root>`, answered as its exit code and output,
#: or None to answer as below.
OWN_GIT: Callable[[list[str]], tuple[int, str] | None] | None = None
#: The git door's fakes (tests/fake_git.py), whose repositories a test builds: a command on SE's
#: own checkout goes to one of them, never to the real git a module collects under.
FAKE_GITS = ("FakeGit", "StateFile")


@contextlib.contextmanager
def at_collection() -> Iterator[None]:
    """The process door's fake while a test module collects, before any test runs under it, for a
    module that asks the engine (`se_template`) for a value of its own, such as a marker line."""
    import process_door

    with process_door.use(FakeProcesses()):
        yield


def se_template(invocation: Invocation) -> Answer:
    """`se template <verb>` answered by the Go engine itself, loaded into this process
    (`template_engine`, built by tests/se_binary.py): the same code the se binary runs, in the environment and the working
    directory the call names, its git through the test's git door. SE's own checkout is read from
    its working tree, as a test cannot reach its origin."""
    import ctypes

    words = invocation.words[1:]
    root = Path(words[words.index("--root") + 1]) if "--root" in words else None
    if root is not None and root.resolve() == ROOT and "--tree" not in words and "--at" not in words:
        words = [*words, "--tree"]
    call = {"args": words, "stdin": invocation.stdin.decode("utf-8"),
            "env": dict(os.environ if invocation.env is None else invocation.env),
            "cwd": str(invocation.cwd or Path.cwd())}
    engine = template_engine()
    _git_refused.clear()
    answer = engine.SERun(json.dumps(call).encode("utf-8"), _template_git)
    try:
        done = json.loads(ctypes.cast(answer, ctypes.c_char_p).value.decode("utf-8"))
    finally:
        engine.SEFree(answer)
    if _git_refused:
        raise _git_refused[0]
    return Answer(done["code"], done["stdout"], done["stderr"])


def is_public_check(invocation: Invocation) -> bool:
    """A run of the public check's command line, `se public-check <flags>` (components/public-check),
    not one of its text verbs, which their recording answers (tests/go_answers.py)."""
    return is_se(invocation) and invocation.words[1] == "public-check" and invocation.words[2:3] != ["text"]


def se_public_check_text(invocation: Invocation) -> Answer:
    """`se public-check text` answered in-process by the public check door's fake, which the door's
    contract (tests/test_public_check_door.py) holds to the Go component."""
    import fake_public_check

    return Answer(*fake_public_check.answer_text(invocation.stdin.decode("utf-8")))


def public_check(hits: list[str] | None = None, code: int | None = None) -> Handler:
    """A handler answering `se public-check` as the check does where it finds `hits` (each a line
    `<location>: <label>...`): its verdict, recorded on the tree of `--rev` as the check records it
    (a check of a built page, of no history, or for a push to another remote than origin records
    none), then its lines and its summary. What the check finds is its Go tests'
    (components/public-check), so no Python twin computes it."""
    def answer(invocation: Invocation) -> Answer:
        import verdicts

        words = invocation.words
        given = {words[i]: words[i + 1] for i in range(2, len(words) - 1) if words[i].startswith("--")}
        found = list(hits or [])
        failed = code if code is not None else (1 if found else 0)
        lines = []
        rev, remote = given.get("--rev"), given.get("--remote")
        if (rev and failed != 2 and "--no-history" not in words and "--built" not in given
                and remote in (None, "origin")):
            root = Path(given.get("--repo") or invocation.cwd or ".")
            tree = verdicts.record(root, "public-check", rev, not found)
            lines.append(f"public-check: verdict recorded on tree {tree[:12]}")
        lines += found
        lines.append(f"public-check: FAILED with {len(found)} hit(s) (se 5e5e5e5); fix each as its line says"
                     if found else "public-check: passed (se 5e5e5e5)")
        return Answer(failed, "\n".join(lines) + "\n")
    return answer


def windows_parity(findings: list[str] | None = None) -> Handler:
    """A handler answering `se windows-parity` as the check does where it finds `findings` (each a
    line `<path>:<line>: <rule>: <what>`) in the files it reads: each line, then its refusal or its
    pass. What the check finds is its Go tests' (components/checks/windows_test.go)."""
    def answer(invocation: Invocation) -> Answer:
        found = list(findings or [])
        root = invocation.cwd or "."
        lines = [f"windows-parity: {line}" for line in found]
        lines.append(f"windows-parity: refused ({len(found)} finding(s)) in {root}" if found
                     else f"windows-parity: passed (0 file(s)) in {root}")
        return Answer(1 if found else 0, "\n".join(lines) + "\n")
    return answer


def landings_se(installed: str | None = None, newest: str | None = None) -> Handler:
    """A handler answering `se landings-se` as the comparison does for an SE at `installed` whose
    newest release is `newest` (default: the SE that runs, current): its line, exit code 1 where the
    SE is older, the remedy a git checkout gets. The comparison and its remedies are its Go tests'
    (components/start/landings_test.go)."""
    def answer(invocation: Invocation) -> Answer:
        words = invocation.words
        se = words[words.index("--se") + 1].replace("\\", "/")
        here = installed or tomllib.loads((Path(se) / "se.toml").read_text(encoding="utf-8"))["project"]["version"]
        top = newest or here
        if tuple(map(int, here.split("."))) >= tuple(map(int, top.split("."))):
            return Answer(0, f"SE {here} runs here; landings check with the newest release, {top}\n")
        install = (f"git -C {se} fetch --depth 1 origin tag v{top} && git -C {se} checkout v{top} && "
                   f"bash {se}/scripts/bootstrap.sh --binary")
        return Answer(1, f"SE {here} runs here, older than {top}, the newest release, which every landing "
                         f"checks with; what passes here can be refused at review, so bring it current "
                         f"first: run: {install}\n")
    return answer


def is_queue_status(invocation: Invocation) -> bool:
    """A call of the Go ticket queue's report, `se queue status` or `se queue close` (components/queue),
    which answers the same report with whether it removed the worktree."""
    return is_se(invocation) and invocation.words[1:2] == ["queue"] and invocation.words[2:3] in (["status"], ["close"])


def is_queue_init(invocation: Invocation) -> bool:
    """A call of the Go ticket queue's `se queue init` (components/queue), as intake asks it."""
    return is_se(invocation) and invocation.words[1:3] == ["queue", "init"]


def is_se_verb(verb: str) -> Callable[[Invocation], bool]:
    """Whether a call is the `se` binary's verb `verb` (scripts/go_door.py)."""
    return lambda invocation: is_se(invocation) and invocation.words[1] == verb


def go_long_lines() -> int:
    """The long-files bound the Go checks hold (components/checks/hygiene.go `LongLines`), read from
    its registry so no test holds a second copy of it."""
    text = (ROOT / "components" / "checks" / "hygiene.go").read_text(encoding="utf-8")
    return int(re.search(r"\bLongLines\s*=\s*([\d_]+)", text)[1].replace("_", ""))


def long_files(files: dict[str, dict] | None = None, limit: int | None = None) -> Handler:
    """A handler answering `se long-files` with `files` (each path's `lines` and `reason`) over the
    bound `limit` (default: the Go checks'), for a test of what a Python caller does with the
    long-files facts; what they hold is the Go checks' tests' (components/checks)."""
    def answer(invocation: Invocation) -> Answer:
        return Answer(0, json.dumps({"limit": go_long_lines() if limit is None else limit, "files": files or {}}))
    return answer


def doors(rows: list[dict] | None = None) -> Handler:
    """A handler answering `se doors --json` with `rows`, each door with its level, contract tests
    and reaches, for a test of what a Python caller does with them; what the door check finds is
    its Go tests' (components/checks/doors_test.go)."""
    def answer(invocation: Invocation) -> Answer:
        assert "--json" in invocation.words, invocation.text()
        return Answer(0, json.dumps(rows or []))
    return answer


#: The report `se queue status --json` prints for a complete queue in a worktree that may be removed.
ELIGIBLE = {"initialized": True, "counts": {"todo": 0, "held": 0, "done": 0},
            "tickets": {"todo": [], "held": [], "done": []}, "notes": [],
            "note_counts": {"resolved": 0, "unresolved": 0}, "complete": True,
            "cleanup_eligible": True, "cleanup_reasons": [], "errors": []}


#: What it prints for a worktree without a queue.
UNINITIALIZED = {**ELIGIBLE, "initialized": False, "complete": False, "cleanup_eligible": False,
                 "cleanup_reasons": [f"Missing or invalid queue directory: {name}" for name in ("done", "held", "notes", "todo")],
                 "errors": [f"Missing or invalid queue directory: {name}" for name in ("done", "held", "notes", "todo")]}


def removed_worktree(worktree: Path) -> str:
    """Remove the linked worktree `worktree` as `se queue close --remove` does, its private queue and
    then git's own removal from its primary checkout, through the test's git door; "" once removed,
    else git's reason."""
    import git_door

    listing = git_door.run("worktree", "list", "--porcelain", root=worktree).stdout
    primary = next((Path(line.removeprefix("worktree ")) for line in listing.splitlines()
                    if line.startswith("worktree ")), None)
    if primary is None:
        return "Normal Git worktree removal failed"
    import shutil

    shutil.rmtree(worktree / ".se", ignore_errors=True)
    done = git_door.run("worktree", "remove", str(worktree), root=primary)
    return "" if done.returncode == 0 else (done.stderr.strip() or "Normal Git worktree removal failed")


def queue_status(report: dict | None = None) -> Handler:
    """A handler answering `se queue status --json` and `se queue close --json` with `report`, for a
    test of what a Python caller does with the queue's report; what the queue reports is its Go
    tests' (components/queue), so no Python twin computes it.
    Without `report`, it answers ELIGIBLE where the worktree holds a queue folder and UNINITIALIZED
    where it holds none: the two reports a landing's close-out stands on. A close drops the missing
    queue's reasons, as the queue's Close does, and with --remove of an eligible worktree removes it
    (`removed_worktree`)."""
    def answer(invocation: Invocation) -> Answer:
        assert "--json" in invocation.words, invocation.text()
        words = invocation.words
        worktree = Path(words[words.index("--worktree") + 1])
        given = report
        if given is None:
            given = ELIGIBLE if (worktree / ".se" / "work").is_dir() else UNINITIALIZED
        if words[2] == "status":
            return Answer(0 if given["initialized"] and not given["errors"] else 1, json.dumps(given))
        # Close lets no missing queue folder decide (SE#2196): a plain worktree goes by its git.
        reasons = [reason for reason in given["cleanup_reasons"]
                   if not reason.startswith("Missing or invalid queue directory")]
        closing = {**given, "removed": False, "cleanup_reasons": reasons, "cleanup_eligible": not reasons}
        if closing["cleanup_eligible"] and "--remove" in words:
            why = removed_worktree(worktree)
            if why:
                closing.update(cleanup_eligible=False, cleanup_reasons=[why])
            else:
                closing["removed"] = True
        return Answer(0 if closing["cleanup_eligible"] else 1, json.dumps(closing, indent=2, sort_keys=True))
    return answer


def queue_init(invocation: Invocation) -> Answer:
    """`se queue init`, answered by making the queue's folders, and with --discovery the discovery
    evidence's index and its record, for a Python caller that writes beside them (intake); what init
    writes is its Go tests' (components/queue)."""
    words = invocation.words
    root = Path(words[words.index("--worktree") + 1])
    work = root / ".se" / "work"
    for name in ("todo", "held", "done", "notes"):
        (work / name).mkdir(parents=True, exist_ok=True)
    if "--discovery" in words:
        probe = words[words.index("--probe-root") + 1] if "--probe-root" in words else ".se/work/probe"
        (root / probe).mkdir(parents=True, exist_ok=True)
        index = root / probe / "evidence.md"
        if not index.exists():
            index.write_text("# Discovery evidence\n\n| Command | Output |\n|---|---|\n", encoding="utf-8", newline="\n")
        (work / "discovery.json").write_text(json.dumps({"root": probe}, indent=2) + "\n", encoding="utf-8", newline="\n")
    return Answer(0, f"Initialized ticket queue in {work}\n")


def asking_work_tickets():
    """The work_tickets module whose route asked `se issues` (its `issues_command` on the stack), as
    its namespace: a test module loads its own, and patches that one."""
    import sys

    frame = sys._getframe(1)
    while frame is not None:
        if frame.f_code.co_name == "issues_command":
            return Namespace(frame.f_globals)
        frame = frame.f_back
    import work_tickets
    return work_tickets


class Namespace:
    """A module's namespace read as its attributes."""

    def __init__(self, names: dict) -> None:
        self.__dict__.update(names)


def is_issues_read(invocation: Invocation) -> bool:
    """A call of the Go issues commands `se issues comments-read` or `body-read` (components/delegation)."""
    return is_se(invocation) and invocation.words[1:2] == ["issues"] and invocation.words[2:3] in (
        ["comments-read"], ["body-read"])


def issues_read(invocation: Invocation) -> Answer:
    """`se issues comments-read` and `body-read`, answered by writing their record as the Go command
    writes it (body-read from `--body-file`, else the snapshot's issue read through the test's gh),
    for a Python caller that checks against it (the field-report check, deliver)."""
    work_tickets = asking_work_tickets()

    words = invocation.words
    root = Path(words[words.index("--worktree") + 1])
    work = root / ".se" / "work"
    work.mkdir(parents=True, exist_ok=True)
    if words[2] == "comments-read":
        count, newest = int(words[words.index("--count") + 1]), words[words.index("--newest") + 1]
        (work / "comments-read.json").write_text(json.dumps({"count": count, "newest": newest}) + "\n",
                                                 encoding="utf-8", newline="\n")
        return Answer(0, f"Recorded {count} comment(s) as read, newest {newest or 'none'}\n")
    if "--body-file" in words:
        body = work_tickets.issue_body_text(Path(words[words.index("--body-file") + 1]))
    else:
        snapshot = json.loads((work / "issue.json").read_text(encoding="utf-8"))
        body = str(work_tickets.fetch_issue(root, int(snapshot["number"]), str(snapshot["repo"]))["body"])
    (work / "body-read.json").write_text(json.dumps({"sha256": read_hash(work_tickets, body)}) + "\n",
                                         encoding="utf-8", newline="\n")
    return Answer(0, "Recorded the work issue's body as read\n")


def read_hash(work_tickets, body: str) -> str:
    """What a read of the work issue's body records, as the Go commands record it
    (components/delegation `BodyHash`): the hash of its text, line endings, surrounding whitespace
    and the beat line aside."""
    # windows-parity: a body GitHub answers or a person saved may hold CRLF, which the hash leaves aside.
    text = work_tickets.without_beat(body.replace("\r\n", "\n")).strip()
    return hashlib.sha256(text.encode("utf-8")).hexdigest()


def is_issues_intake(invocation: Invocation) -> bool:
    """A call of the Go issues command `se issues intake` (components/delegation)."""
    return is_se(invocation) and invocation.words[1:3] == ["issues", "intake"]


def issues_intake(invocation: Invocation) -> Answer:
    """`se issues intake`, answered for a Python caller that stands on what intake records (the
    field-report check, deliver, push): the work issue read through the test's gh (or the files of
    `--issue-body` and `--comments-file`), then intake's snapshot and its comments-read and body-read
    records written as the Go command writes them. What intake writes, its tickets among them, is the
    Go command's tests' (components/delegation answers_python_test.go), so no Python twin plans them."""
    work_tickets = asking_work_tickets()

    words = invocation.words

    def value(option: str) -> str | None:
        return words[words.index(option) + 1] if option in words else None

    root = Path(str(value("--worktree")))
    if value("--issue-body") is not None:
        comments = json.loads(Path(str(value("--comments-file"))).read_text(encoding="utf-8")) \
            if value("--comments-file") else None
        issue = work_tickets.issue_record(json.loads(Path(str(value("--issue-body"))).read_text(encoding="utf-8")),
                                          comments)
    else:
        repo = value("--repo") or work_tickets.resolve_repo(root, None)
        issue = work_tickets.fetch_issue(root, int(str(value("--issue"))), repo)
    work = root / ".se" / "work"
    for name in ("todo", "held", "done", "notes"):
        (work / name).mkdir(parents=True, exist_ok=True)
    if "--discovery" in words or "discovery" in work_tickets.issue_labels(issue):
        probe = value("--probe-root") or ".se/work/probe"
        queue_init(Invocation(["se", "queue", "init", "--worktree", str(root), "--discovery",
                               "--probe-root", probe], {}))
    (work / "issue.json").write_text(json.dumps(issue, indent=2, ensure_ascii=False) + "\n", encoding="utf-8", newline="\n")
    comments = issue["comments"]
    (work / "comments-read.json").write_text(json.dumps({
        "count": len(comments), "newest": str(comments[-1]["id"]) if comments else ""}) + "\n", encoding="utf-8", newline="\n")
    (work / "body-read.json").write_text(json.dumps({"sha256": read_hash(work_tickets, str(issue["body"]))}) + "\n",
                                         encoding="utf-8", newline="\n")
    if work_tickets.IN_PROGRESS_LABEL in work_tickets.issue_labels(issue):  # the claim's beat
        last = work_tickets.beat_of(str(issue["body"]))
        due = last + work_tickets.claim_timeout(root) / 2 if last else work_tickets.utc_now()
        work_tickets.write_beat_record(root, int(issue["number"]), str(issue["repo"]), last, due)
    return Answer(0, f"Work issue #{issue['number']}: {issue['title']} ({issue['url']})\n")


@dataclass
class FakeProcesses:
    """The door's fake for one test: handlers by program name, SE's scripts and hooks in-process."""

    scripts: bool = True
    hooks: bool = True
    handlers: list[tuple[str | Callable[[Invocation], bool], Handler]] = field(default_factory=list)
    calls: list[Invocation] = field(default_factory=list)

    def on(self, program: str | Callable[[Invocation], bool], handler: Handler) -> FakeProcesses:
        """Answer `program` (its name as `program_name` reads it, or a test of the invocation) with
        `handler`; a later handler for the same program wins."""
        self.handlers.insert(0, (program, handler))
        return self

    def handler(self, invocation: Invocation) -> Handler | None:
        name = program_name(invocation)
        for program, handler in self.handlers:
            if (executable_name(program) == name) if isinstance(program, str) else program(invocation):
                return handler
        if is_se(invocation) and go_answers.recorded(invocation.words[1:]):
            return se_recorded
        if is_se_template(invocation):
            return se_template
        if se_review_verb(invocation):
            return se_review
        if is_se_origin(invocation):
            return se_origin
        if is_queue_status(invocation):
            return queue_status()
        if is_queue_init(invocation):
            return queue_init
        if is_delivery_verdict(invocation):
            return delivery_verdict
        if is_se_delivery(invocation):
            return se_delivery()
        if is_issues_intake(invocation):
            return issues_intake
        if is_issues_read(invocation):
            return issues_read
        if is_se_verb("long-files")(invocation):
            return long_files()
        if is_se_verb("doors")(invocation):
            return doors()
        if is_public_check(invocation):
            return public_check()
        if is_se_verb("windows-parity")(invocation):
            return windows_parity()
        if is_se_verb("landings-se")(invocation):
            return landings_se()
        if is_se(invocation) and invocation.words[1:3] == ["public-check", "text"]:
            return se_public_check_text
        hook = se_hook(invocation) if self.hooks else None
        if hook is not None:
            return HOOKS[hook.name]
        if self.scripts and invocation.script is not None and invocation.script.resolve().parent == SCRIPTS.resolve():
            return se_script
        return None

    def run(self, argv: list[str] | str, options: dict[str, Any]) -> subprocess.CompletedProcess:
        invocation = Invocation(argv, dict(options))
        self.calls.append(invocation)
        handler = self.handler(invocation)
        if handler is None:
            pytest.fail(f"{OWNER}: no fake answers `{invocation.text()}`; give the test's fake_processes a handler "
                        f"(fake_processes.on({program_name(invocation)!r}, <handler>)), as {OWNER} says", pytrace=False)
        return completed(invocation, answer_of(handler(invocation)))

    def start(self, argv: list[str], options: dict[str, Any]) -> subprocess.Popen:
        invocation = Invocation(argv, dict(options))
        self.calls.append(invocation)
        pytest.fail(f"{OWNER}: the fake starts no program that runs beside the test (`{invocation.text()}`, "
                    "process_door.start); fake the caller's own seam, or mark the test as the door's contract "
                    "or the script's entry-point test", pytrace=False)


def answer_of(value) -> Answer:
    if isinstance(value, Answer):
        return value
    if isinstance(value, subprocess.CompletedProcess):
        return Answer(value.returncode, value.stdout or "", value.stderr or "")
    if isinstance(value, bool) or value is None:
        return Answer(0 if value in (None, True) else 1)
    if isinstance(value, int):
        return Answer(value)
    return Answer(0, value)


def completed(invocation: Invocation, answer: Answer) -> subprocess.CompletedProcess:
    """`answer` as `subprocess.run` returns it for the call's options: text or bytes, captured or
    written to this process's standard output, and `check` raising."""
    options = invocation.options
    text = bool(options.get("text") or options.get("universal_newlines") or options.get("encoding")
                or options.get("errors"))
    encoding = options.get("encoding") or locale.getpreferredencoding(False)

    def shaped(value: str | bytes) -> str | bytes:
        if isinstance(value, bytes):
            data = value
        else:
            # windows-parity: a text answer's line ends become os.linesep, as a real process's are
            output = value.replace("\r\n", "\n").replace("\r", "\n")
            if os.linesep != "\n":
                output = output.replace("\n", os.linesep)
            data = output.encode(locale.getpreferredencoding(False))
        if not text:
            return data
        decoded = data.decode(encoding, options.get("errors") or "strict")
        # windows-parity: text mode reads universal newlines, as subprocess does
        return decoded.replace("\r\n", "\n").replace("\r", "\n")

    captured = options.get("capture_output")
    stdout = shaped(answer.stdout) if captured or options.get("stdout") == subprocess.PIPE else None
    stderr = shaped(answer.stderr) if captured or options.get("stderr") == subprocess.PIPE else None
    if options.get("stderr") == subprocess.STDOUT and stdout is not None:
        stdout = stdout + shaped(answer.stderr)
    for value, captured_value, stream in ((answer.stdout, stdout, sys.stdout), (answer.stderr, stderr, sys.stderr)):
        if captured_value is None and value and options.get("stdout" if stream is sys.stdout else "stderr") \
                not in (subprocess.DEVNULL, subprocess.STDOUT):
            stream.write(value.decode("utf-8", "replace") if isinstance(value, bytes) else value)
    result = subprocess.CompletedProcess(invocation.argv, answer.returncode, stdout, stderr)
    if options.get("check") and answer.returncode:
        raise subprocess.CalledProcessError(answer.returncode, invocation.argv, stdout, stderr)
    return result



def templates_or(other: Callable[..., subprocess.CompletedProcess]) -> Callable[..., subprocess.CompletedProcess]:
    """A stand-in for `process_door.run` that a test sets to answer its programs with `other`: the
    Go template engine's calls and the one acceptance's reads still get their fakes' answers
    (`se_template`, `delivery_verdict`), and the comparison of the SE that runs with the newest
    release its default one (`landings_se`), as a script's own reads depend on them."""
    def run(arguments, **options) -> subprocess.CompletedProcess:
        invocation = Invocation(arguments, dict(options))
        if is_se(invocation) and go_answers.recorded(invocation.words[1:]):
            return completed(invocation, se_recorded(invocation))
        if is_se_template(invocation):
            return completed(invocation, se_template(invocation))
        if is_delivery_verdict(invocation):
            return completed(invocation, delivery_verdict(invocation))
        if is_se_verb("landings-se")(invocation):
            return completed(invocation, landings_se()(invocation))
        return other(arguments, **options)
    return run


#: `templates_or` where every other program passes with no output (the public check, a child process).
passing = templates_or(lambda arguments, **_: subprocess.CompletedProcess(arguments, 0, "", ""))


# The Go delivery component's answers, kept in their own file (tests/fake_delivery.py), which reads
# this one's Invocation and Answer: imported last, once both are defined.
from fake_delivery import (  # noqa: E402
    GUARD_PASSES, calling_work_tickets, delivered_tip, delivery_verdict, is_delivery_verdict, is_se_delivery,
    se_delivery)
