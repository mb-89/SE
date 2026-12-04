#!/usr/bin/env -S uv run python
# se:template se/python-script 1.0.0
"""The one door to SE's Go components (`components/`): a Python script asks a verb of the `se`
binary here and keeps no implementation of its own (work issue "go-port-replaces-original";
`components/ports.toml` names each port and the Python originals it retires).

Each call runs `se <verb> <lead> <flags>` through the process door, the request's JSON on its
stdin and the answer's JSON on its stdout: `se template <verb>` (scripts/template_door.py),
`se retro-due count` (scripts/retro.py `countdowns`), `se queue <command>` (scripts/work_tickets.py
`queue_status` and `queue_command`, a command line whose answer is its stdout, stderr and exit
code). A script command whose implementation is a component's routes to its verb with the
caller's standard streams (`route`), such as `work_tickets.py identity` to `se delivery identity`.

In SE's own checkout (`own_checkout`: the call is for this SE and made inside it) the binary is
the one built from its tree (`tree_binary`, rebuilt where the tree changed), so a check there runs
the checks of the tree it checks, as CI does. Elsewhere it is the session's: the one its start
named (`.se/.runtime/kern.path` of SE's checkout, `session_file`), else `~/.se/bin/se`, else `se`
on the PATH. Where that binary is older than the verb (it answers a usage error, exit code 2: no such
verb, or no such lead of it), or there is none, the door builds the binary from SE's own
`components/` with `go run`, so a caller never falls back to a Python original; first it asks the
next binary of that order, which may carry the verb. So it does
where the binary is older than the checkout's templates: it refuses to load them over an action, a
kind or a field key a later release added (OLDER_THAN_TREE), as a released binary does until the
release that carries them reaches the session.

`go_door.py <verb> [<arguments>]` runs `se <verb>` so, for a command line that names no binary
(se.toml `[tests.checks]`, `[commit_checks]`, as `<se>/scripts/go_door.py`): the value of each of
PATH_FLAGS made absolute, its stdout and stderr printed, its exit code 0 or 1 returned, 2 where it could not
answer.

Tests answer it through the process door's fake (`tests/fake_processes.py`).
"""

from __future__ import annotations

import argparse
import functools
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import time
import tomllib
from datetime import datetime, timezone
from pathlib import Path

import process_door
import se_script

ROOT = Path(__file__).resolve().parents[1]


class GoDoorError(RuntimeError):
    """The component refused the request or could not answer it: its reason, as it said it."""


def clock() -> datetime:
    """The moment a request to a Go component counts to where its caller names none: now. Tests pin
    it (tests/conftest.py `go_clock`), so the request a test sends is one the component's recording
    holds (tests/go_answers.py)."""
    return datetime.now(timezone.utc)


#: What a binary older than the checkout's templates answers when it cannot load them: an action, a
#: kind or a field key it does not know (components/template/load.go), each a load error.
OLDER_THAN_TREE = ("' is none of ", " has unknown keys ", " has kind ")


def older_than_tree(stderr: str) -> bool:
    """Whether a refusal says the binary cannot load the checkout's templates, being older."""
    return any(marker in stderr for marker in OLDER_THAN_TREE) and "templates/" in stderr


#: How a session comes to run the binary its checkout pins, as the start says it
#: (components/start PinnedRemedy).
PINNED_REMEDY = "restart the session, whose start places and runs the pinned binary"
_REFUSED_TEMPLATE = re.compile(r"templates/([\w.-]+)\.md")
_VERSION = re.compile(r"^version:[ \t]*[\"']?([^\"'\s]+)", re.MULTILINE)
_BINARY_VERSION = re.compile(r"-(\d+\.\d+\.\d+)(?:\.exe)?$")


def older_engine(binary_path: str, stderr: str, root: Path = ROOT) -> str:
    """What a gate says where the binary `binary_path` cannot load the checkout's templates
    (`older_than_tree`): the template it refused with its version, the binary's version and the one
    `root` pins, and the update (SE#1988)."""
    name = Path(binary_path).resolve().name if binary_path else ""
    running = (found[1] if (found := _BINARY_VERSION.search(name)) else "unknown")
    try:
        pinned = tomllib.loads((root / "components" / "release.toml").read_text(encoding="utf-8"))["version"]
    except (OSError, KeyError, tomllib.TOMLDecodeError):
        pinned = "unknown"
    refused = "the checkout's templates"
    if named := _REFUSED_TEMPLATE.search(stderr):
        refused = f"templates/{named[1]}.md"
        try:
            text = (root / "templates" / f"{named[1]}.md").read_text(encoding="utf-8")
        except OSError:
            text = ""
        if version := _VERSION.search(text):
            refused += f" {version[1]}"
    return (f"the se binary {running} cannot load {refused}, which needs the se {pinned} the checkout pins; "
            f"to update: {PINNED_REMEDY}")


#: The file a session's start names its binary in, below the checkout it started for.
SESSION_FILE = Path(".se") / ".runtime" / "kern.path"
#: The folder the binary built from SE's own tree is kept in, one folder per build key (`tree_key`).
TREE_FOLDER = Path(".se") / ".runtime" / "tree-se"


def session_file(root: Path = ROOT) -> Path:
    """The file in which the session's start named its `se` binary for the checkout `root`."""
    return Path(root) / SESSION_FILE


def own_checkout(root: Path = ROOT) -> bool:
    """Whether a call for the checkout `root` is made in SE's own checkout: `root` is this SE, its
    tree holds the binary's source (`components/cmd/se`), and the working directory lies in it. A
    project's calls, made in the project, keep the session's binary."""
    here = ROOT.resolve()
    try:
        return (Path(root).resolve() == here and (here / "components" / "cmd" / "se").is_dir()
                and Path.cwd().resolve().is_relative_to(here))
    except OSError:  # a working directory that is gone
        return False


@functools.cache
def tree_key(root: Path = ROOT) -> str:
    """What the binary of `root`'s tree is built from, as one digest: every Go source, go.mod and
    go.sum under components/ but its tests and testdata, and the commit of kern's clone
    (se_modules.py `kern_dir`). Once per process: no call changes the tree it runs in."""
    import se_modules

    digest = hashlib.sha256()
    components = Path(root) / "components"
    for path in sorted(components.rglob("*")):
        name = path.relative_to(components).as_posix()
        if (path.suffix in (".go", ".mod", ".sum") and not name.endswith("_test.go")
                and "/testdata/" not in f"/{name}" and path.is_file()):
            digest.update(name.encode() + b"\0" + path.read_bytes() + b"\0")
    try:
        digest.update((se_modules.kern_dir(Path(root)) / ".git" / "HEAD").read_bytes())
    except OSError:
        pass
    return digest.hexdigest()[:16]


#: The Go sources the binary is built from, as .githooks/se-binary names them to git.
GO_SOURCES = (":(glob)components/**/*.go", ":(glob)components/**/*.mod", ":(glob)components/**/*.sum",
              ":(exclude,glob)components/**/*_test.go", ":(exclude,glob)components/**/testdata/**")


@functools.cache
def shared_path(root: Path = ROOT) -> Path | None:
    """Where .githooks/se-binary keeps the binary of `root`'s staged Go sources, in the store of the
    clone's git directory its worktrees share, by the same key (git's ids of GO_SOURCES and kern's
    commit), so a binary the hooks or this door build is the other's too; None where the working
    tree's Go sources are not the index's, or git cannot say, whose binary `tree_key` names. One git
    process, the common directory read as the hook reads it: a process costs a Windows machine a
    tenth of a second on every call through the door."""
    if not (Path(root) / ".git").exists():
        return None  # a copy that is no clone: no index to key on, as se-binary answers
    import git_door

    try:  # -t tags each line: H the index's, C changed in the working tree, ? untracked
        tagged = git_door.output("ls-files", "-s", "-t", "-m", "-o", "--exclude-standard", "--", *GO_SOURCES,
                                 root=root)
    except (RuntimeError, OSError, subprocess.SubprocessError):
        return None
    lines = tagged.splitlines(keepends=True)
    if any(not line.startswith(b"H ") for line in lines):
        return None
    listed = b"".join(line[2:] for line in lines)
    dotgit = Path(root) / ".git"
    try:
        named = dotgit.read_text(encoding="utf-8").strip() if dotgit.is_file() else ""
    except OSError:
        return None
    if named.startswith("gitdir: "):
        common = (dotgit.parent / named.removeprefix("gitdir: ")).resolve().as_posix().rsplit("/worktrees/", 1)[0]
    else:
        common = dotgit.as_posix() if dotgit.is_dir() else ""
    if not common:
        return None
    try:
        kern = (Path(root) / ".se" / "modules" / "kern" / ".git" / "HEAD").read_text(encoding="utf-8").splitlines()[0].strip()
    except (OSError, IndexError):
        kern = ""
    kern = kern[:12] if kern and all(c in "0123456789abcdef" for c in kern) else "none"
    key = hashlib.sha1(b"blob %d\0" % len(listed) + listed).hexdigest()  # git hash-object of the listing
    return Path(common) / "se-tree" / f"{key}-{kern}" / ("se.exe" if os.name == "nt" else "se")


def tree_path(root: Path = ROOT) -> Path:
    """Where the binary of `root`'s tree is kept: the clone's shared store where the working tree's
    Go sources are the index's (`shared_path`), else a folder of its build key in the checkout, so a
    changed tree builds anew and an unchanged one builds nothing."""
    return shared_path(root) or Path(root) / TREE_FOLDER / tree_key(root) / ("se.exe" if os.name == "nt" else "se")


def go_build(target: Path, package: str, *flags: str, root: Path = ROOT) -> str:
    """Build `package` of `root`'s components/ into `target` with go, through a part file the
    finished build replaces it by, so no reader runs half a binary; the error where it failed,
    else ""."""
    part = target.with_name(f"part{os.getpid()}-{target.name}")
    part.parent.mkdir(parents=True, exist_ok=True)
    try:
        built = process_door.run(["go", "build", *flags, "-o", str(part), package], cwd=Path(root) / "components",
                                 capture_output=True, text=True, check=False)
    except (OSError, subprocess.SubprocessError) as error:
        return f"go build {package} failed: {error}"
    if built.returncode:
        return f"go build {package} failed:\n{built.stderr}"
    for attempt in range(REPLACE_TRIES):
        try:
            part.replace(target)
            break
        except PermissionError:  # Windows: a scanner holds a freshly linked binary for a moment
            if attempt == REPLACE_TRIES - 1:
                raise
            time.sleep(0.5)
    return ""


#: How often go_build tries to put a finished build in place, half a second apart.
REPLACE_TRIES = 20


#: The environment variable through which se's hooks name the binary they resolved for the staged
#: tree (.githooks/se-binary), so a check they run in a copy of that tree builds none of its own.
TREE_BINARY_ENV = "SE_TREE_BINARY"


def tree_binary(root: Path = ROOT) -> str | None:
    """The `se` binary built from `root`'s tree: the one the hook named (`TREE_BINARY_ENV`), else
    `tree_path`, built with go where it is missing and the build folders of earlier trees removed;
    None where go cannot build it, so the door runs the session's binary, saying why."""
    named = os.environ.get(TREE_BINARY_ENV, "")
    if named and Path(named).is_file():
        return named
    built = tree_path(root)
    if built.is_file():
        return str(built)
    if shutil.which("go") is None:
        return None
    if error := go_build(built, "./cmd/se", "-ldflags=-s -w", root=root):
        print(f"go_door: the binary of this tree could not be built, so the session's runs: {error}", file=sys.stderr)
        return None
    if built.parent.parent == Path(root) / TREE_FOLDER:  # the shared store keeps other worktrees' keys
        for earlier in built.parent.parent.iterdir():
            if earlier != built.parent:
                shutil.rmtree(earlier, ignore_errors=True)  # one a running process holds stays
    return str(built)


def binaries(root: Path = ROOT) -> list[str]:
    """The `se` binaries the door may run, in its order: in SE's own checkout the binary of its tree
    alone (`own_checkout`, `tree_binary`); else the session's (`session_file`), `~/.se/bin/se`
    (`se.exe` on Windows), PATH's; each once, `se` alone where none is placed."""
    if own_checkout(root) and (tree := tree_binary(root)):
        return [tree]
    try:
        named = session_file(root).read_text(encoding="utf-8").strip()
    except OSError:
        named = ""
    # On Windows the placed binary is se.exe: missing it, every routed command built se anew.
    placed = [Path.home() / ".se" / "bin" / name for name in (("se.exe", "se") if os.name == "nt" else ("se",))]
    installed = next((str(path) for path in placed if path.is_file()), "")
    found = [named if named and Path(named).is_file() else "", installed, shutil.which("se") or ""]
    return list(dict.fromkeys(item for item in found if item)) or ["se"]


def binary(root: Path = ROOT) -> str:
    """The `se` binary the door runs first (`binaries`): in SE's own checkout its tree's, else the
    session's, else `~/.se/bin/se`, else PATH's."""
    return binaries(root)[0]


def release_binary(root: Path = ROOT) -> str | None:
    """The `se` binary of `root`'s own release, the version its `components/release.toml` declares:
    `~/.se/bin/se-<version>`, where bootstrap.sh places a release's binary. Where it is not placed,
    `root`'s own `scripts/bootstrap.sh --release-binary` places it there (fetched from its release,
    else built with go) and links nothing, so a trial start of a release never runs an older
    installed binary that lacks a verb it needs, and never switches the machine's `~/.se/bin/se`
    before the switch is decided. None where `root` declares no release or its binary cannot be
    placed."""
    try:
        version = tomllib.loads((root / "components" / "release.toml").read_text(encoding="utf-8"))["version"]
    except (OSError, KeyError, tomllib.TOMLDecodeError):
        return None
    placed = Path.home() / ".se" / "bin" / f"se-{version}{'.exe' if os.name == 'nt' else ''}"
    script = root / "scripts" / "bootstrap.sh"
    if not placed.is_file() and script.is_file():
        try:
            process_door.run(["bash", str(script), "--release-binary"], cwd=root, capture_output=True,
                             text=True, encoding="utf-8", errors="replace", timeout=300)
        except (OSError, subprocess.SubprocessError):
            return None
    return str(placed) if placed.is_file() else None


def start_binary(root: Path = ROOT) -> str:
    """The binary a start of `root` runs: its own release's (`release_binary`), else the session's or
    the machine's (`binary`)."""
    return release_binary(root) or binary(root)


def completed(words: list[str], request: dict | None = None, *, root: Path = ROOT,
              stdin: str | None = None) -> subprocess.CompletedProcess:
    """The run of `se <words>`, `request`'s JSON on its stdin (none: `stdin`, else empty), the binary
    chosen for the checkout `root`, built from SE's own `components/` where that binary is older than
    the call; GoDoorError where no binary answers."""
    data = (stdin or "") if request is None else json.dumps(request)
    older, done = True, None
    for engine in dict.fromkeys([binary(root), *binaries(root)]):  # the next where one is older than the call
        too_old = ""
        try:
            done = process_door.run([engine, *words], input=data,
                                    capture_output=True, text=True, encoding="utf-8", errors="replace")
            # older than the call: a usage error (no such verb, or no such lead of it), or templates it cannot load
            if done.returncode != 0 and older_than_tree(done.stderr or ""):
                too_old = older_engine(engine, done.stderr, ROOT)
            # (a verb that answers exit code 2 with its answer on stdout, such as `se issues paused`'s plan,
            # is no usage error)
            older = (done.returncode == 2 and not (done.stdout or "").strip()) or bool(too_old)
        except FileNotFoundError:
            older, done = True, None  # no se binary on this machine, as on a fresh CI runner
        if not older:
            break
    if too_old and not (ROOT / "components" / "go.mod").is_file():
        raise GoDoorError(f"{too_old}; the gate refuses rather than skip the check: {done.stderr.strip()}")
    if too_old:
        print(f"go_door: {too_old}; this gate runs the checkout's own engine (go run) and skips no check",
              file=sys.stderr)
    if older and (ROOT / "components" / "go.mod").is_file():
        done = process_door.run(["go", "run", "./cmd/se", *words], input=data,
                                capture_output=True, text=True, encoding="utf-8", errors="replace", cwd=ROOT / "components")
    if done is None:
        raise GoDoorError(f"no se binary answers se {' '.join(words[:2])}, and {ROOT} holds no components/ "
                          "to build it from; install SE's binary (docs/install.md)")
    return done


def call(words: list[str], request: dict | None = None, *, root: Path = ROOT, answered: tuple[int, ...] = (0,)
         ) -> tuple[int, str]:
    """The exit code and stdout of `se <words>` (`completed`); GoDoorError with the component's reason
    where it exits with a code `answered` does not name, or no binary answers."""
    done = completed(words, request, root=root)
    if done.returncode not in answered:
        raise GoDoorError((done.stderr or done.stdout or f"se {' '.join(words[:2])} failed").strip())
    return done.returncode, done.stdout


def knows(binary_: str, words: list[str]) -> bool:
    """Whether `binary_` answers `se <words>` (a verb and its lead): its `<words> --help` exits 0,
    where a binary older than the verb or the lead answers a usage error."""
    try:
        done = process_door.run([binary_, *words, "--help"], capture_output=True, text=True, encoding="utf-8", errors="replace")
    except FileNotFoundError:
        return False
    return done.returncode == 0


def route(words: list[str], *, root: Path = ROOT) -> int:
    """Run `se <words>` with this process's standard streams, as the script command it stands for
    printed and read them, and answer its exit code: the route of a script command whose
    implementation is the Go component's (`work_tickets.py identity` runs `se delivery identity`).
    The tree's own binary needs no probe; the session's is used where it knows the verb's lead
    (`knows`), else it is built from SE's own `components/` into a folder of its own and run from
    this process's working directory, so a relative path the command takes (`--worktree .`) names
    the caller's checkout, not SE's `components/`."""
    chosen = binary(root)
    env = {**os.environ, "SE_ROOT": str(ROOT)}  # the checkout whose scripts the verb calls out to
    tree = own_checkout(root) and not os.environ.get(TREE_BINARY_ENV) and chosen == str(tree_path(root))
    if tree or knows(chosen, words[:2]) or not (ROOT / "components" / "go.mod").is_file():
        try:
            return process_door.run([chosen, *words], env=env).returncode
        except FileNotFoundError:
            raise GoDoorError(f"no se binary answers se {' '.join(words[:2])}, and {ROOT} holds no "
                              "components/ to build it from; install SE's binary (docs/install.md)") from None
    with tempfile.TemporaryDirectory(prefix="se-route-") as folder:
        built = str(Path(folder) / ("se.exe" if os.name == "nt" else "se"))
        done = process_door.run(["go", "build", "-o", built, "./cmd/se"], cwd=ROOT / "components", env=env)
        if done.returncode != 0:
            return done.returncode
        return process_door.run([built, *words], env=env).returncode


def ask(words: list[str], request: dict, *, root: Path = ROOT, answered: tuple[int, ...] = (0,)) -> dict:
    """The answer of `se <words>` to `request`, the binary chosen for the checkout `root`;
    GoDoorError with the component's reason where it refuses or fails."""
    return json.loads(call(words, request, root=root, answered=answered)[1])


#: The `render` component's verb (components/render): SE's pages and decks, built in Go.
RENDER = "render"


def render(words: list[str], request: dict | None = None, *, root: Path = ROOT) -> subprocess.CompletedProcess:
    """The run of `se render <words> --se <root>`, `request`'s JSON on its stdin: the pages and decks
    SE builds (components/render), its output as it said it."""
    return completed([RENDER, *words, "--se", str(root)], request, root=root)


def deck_arguments(parser) -> None:
    """The options of a command that builds a run's deck through `se render run-deck` (retro.py and
    overhaul.py `deck`): its HTML file, the host its answers go back to and the answers it records."""
    parser.add_argument("--destination", type=Path, required=True, metavar="HTML", help="the deck's HTML file")
    parser.add_argument("--host", help="the host the person's answers go back to (se render deck build "
                                       "--host; default: the one this runs under)")
    parser.add_argument("--answers", type=Path, metavar="FILE",
                        help="the person's answers (answers.json): build the deck as their record")


def run_deck(kind, title: str, subtitle: str, steps: list[tuple[str, str]], decisions: list[tuple[str, str]],
             destination: Path, host: str | None = None, answers: Path | None = None) -> tuple[int, str]:
    """Build the deck of a run of `kind` (scripts/issue_kinds.py KINDS) from its parts into
    `destination`, its one HTML file (`se render run-deck`): its exit code and what it said on stderr."""
    words = ["run-deck", "--destination", str(Path(destination).resolve())]
    words += ["--host", host] if host else []
    words += ["--answers", str(Path(answers).resolve())] if answers else []
    request = {"kind": {"noun": kind.noun, "document_type": kind.document_type or "",
                        "anything_else": kind.anything_else},
               "title": title, "subtitle": subtitle, "steps": [list(step) for step in steps],
               "decisions": [list(decision) for decision in decisions]}
    done = render(words, request)
    return done.returncode, (done.stderr or "").strip()


def finding_note(item: dict, problem: str, what: str, losses: str) -> str:
    """A judged finding's decision chapter body, a note of the decision template (`se render
    finding-note`); GoDoorError with the component's reason where it refuses."""
    request = {"item": {key: item.get(key) for key in ("finding", "title", "body", "others")},
               "problem": problem, "what": what, "losses": losses}
    done = render(["finding-note"], request)
    if done.returncode:
        raise GoDoorError((done.stderr or done.stdout or "se render finding-note failed").strip()
                          .removeprefix("render finding-note: "))
    return json.loads(done.stdout)["body"]


def deprecated(script: str, words: list[str], argv: list[str]) -> int:
    """A deprecated script's forward to its `se render` verb (`forward`)."""
    return forward(script, [RENDER, *words, *argv, "--se", str(ROOT)])


def deprecation(script: str, command: str) -> str:
    """The line a deprecated script says on stderr: that it goes, and the `command` to run instead."""
    return f"{script} is deprecated and goes in the next major release; run: {command}"


def forward(script: str, words: list[str], *, root: Path = ROOT) -> int:
    """A deprecated script's forward to `se <words>` (`completed`): it says so in one line on stderr,
    hands on this process's stdin where it is no terminal, and answers with the verb's output and
    exit code (docs/upgrading.md "SE 25")."""
    print(deprecation(script, f"se {' '.join(words)}"), file=sys.stderr)
    try:
        stdin = None if sys.stdin is None or sys.stdin.isatty() else sys.stdin.read()
    except (OSError, ValueError):  # a stdin that cannot be read, as under a test runner
        stdin = None
    try:
        done = completed(words, root=root, stdin=stdin)
    except GoDoorError as error:
        print(error, file=sys.stderr)
        return 2
    sys.stdout.write(done.stdout or "")
    sys.stderr.write(done.stderr or "")
    return done.returncode


#: The flags whose value the command line makes absolute, as a binary built with `go run` runs in
#: SE's `components/`, not where the command was typed.
PATH_FLAGS = frozenset({"--repo", "--root", "--se", "--doors", "--worktree"})


def main(argv: list[str] | None = None) -> int:
    parser = se_script.parser(prog="go_door.py", description="Run `se <verb>` through the door: the "
                              "session's binary, else one built from SE's components.")
    parser.add_argument("words", nargs=argparse.REMAINDER, help="the verb and its arguments")
    args = parser.parse_args(argv)
    if not args.words:
        parser.error("name the verb")
    words = [str(Path(word).resolve()) if before in PATH_FLAGS else word
             for before, word in zip(["", *args.words], args.words)]
    try:
        done = completed(words, root=ROOT)
    except GoDoorError as error:
        print(f"go_door.py: se {' '.join(args.words[:1])}: {error}", file=sys.stderr)
        return 2
    sys.stderr.write(done.stderr or "")  # the verb's warnings, as it said them
    if done.returncode not in (0, 1):
        print(f"go_door.py: se {' '.join(args.words[:1])}: exit code {done.returncode}", file=sys.stderr)
        sys.stdout.write(done.stdout or "")
        return 2
    sys.stdout.write(done.stdout or "")
    return done.returncode


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
