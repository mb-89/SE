"""A fake git behind the git door (scripts/git_door.py): repositories, commits, branches, tags and
remotes in memory, the working tree on disk, so code under test reads and writes its files as with
real git. It answers the commands SE's tests use, with git's exit codes and the refusal texts SE's
code reads; anything else exits 129, naming what the fake lacks.

tests/test_git_door.py holds it to real git's contract: the same cases run against both. Install it
with `git_door.use(FakeGit())` (the `fake_git_door` fixture in tests/conftest.py). Like CI's bare runner
it knows no identity of its own: a commit or merge needs one from `-c`, the environment or the
repository's config.
"""

from __future__ import annotations

import base64
import copy
import difflib
import fnmatch
import hashlib
import io
import json
import os
import re
import shutil
import subprocess
import sys
import tarfile
import time
import urllib.parse
from collections.abc import Iterator
from contextlib import contextmanager
from dataclasses import dataclass, field
from datetime import datetime, timezone
from pathlib import Path

import git_door

if "process_door" not in sys.modules:  # a child's door may run a copy of SE's scripts that lacks it
    import importlib.util
    _spec = importlib.util.spec_from_file_location(
        "process_door", Path(__file__).resolve().parents[1] / "scripts" / "process_door.py")
    sys.modules["process_door"] = importlib.util.module_from_spec(_spec)
    _spec.loader.exec_module(sys.modules["process_door"])
import process_door  # noqa: E402

if "waiting" not in sys.modules:  # a child's door loads this file by its path, beside no tests/ on sys.path
    import importlib.util
    _spec = importlib.util.spec_from_file_location("waiting", Path(__file__).with_name("waiting.py"))
    sys.modules["waiting"] = importlib.util.module_from_spec(_spec)
    _spec.loader.exec_module(sys.modules["waiting"])
import waiting  # noqa: E402

ZERO_IDENTITY = "Author identity unknown\n\n*** Please tell me who you are.\n"


class Refusal(Exception):
    def __init__(self, code: int, message: str) -> None:
        super().__init__(message)
        self.code, self.message = code, message


@dataclass(frozen=True)
class Commit:
    tree: str
    parents: tuple[str, ...]
    message: str
    author: tuple[str, str]
    committer: tuple[str, str]
    author_date: datetime
    committer_date: datetime


@dataclass
class Repository:
    path: Path
    bare: bool
    head: str = "refs/heads/main"  # a ref name, or a commit for a detached HEAD
    refs: dict[str, str] = field(default_factory=dict)
    config: dict[str, str] = field(default_factory=dict)
    index: dict[str, bytes] = field(default_factory=dict)
    conflicts: list[str] = field(default_factory=list)  # what a failed merge left conflicted
    main: Repository | None = None  # a linked worktree's repository; its refs and config are main's

    @property
    def git_dir(self) -> Path:
        if self.main is not None:
            return self.main.git_dir / "worktrees" / self.path.name
        return self.path if self.bare else self.path / ".git"

    @property
    def common_dir(self) -> Path:
        return (self.main or self).git_dir


def tree_id(files: dict[str, bytes], folder: str = "") -> str:
    """The id git gives the tree of `folder` ("" the root) of `files` (path to content, every file
    a plain one, 100644): what kern's git fake answers for `<rev>^{tree}` too, so a verdict a Python
    script records on a tree is the one a Go command reads (tests/test_git_door.py holds it to git)."""
    prefix = f"{folder}/" if folder else ""  # windows-parity: a path inside a git tree, never on disk
    entries: dict[str, tuple[bytes, bytes]] = {}  # git's sort key: a folder's name ends in "/"
    for path, data in files.items():
        if not path.startswith(prefix):
            continue
        name, _, rest = path[len(prefix):].partition("/")
        if rest and name + "/" not in entries:
            entries[name + "/"] = (b"40000 " + name.encode(), bytes.fromhex(tree_id(files, prefix + name)))
        elif rest:
            continue
        else:
            entries[name] = (b"100644 " + name.encode(),
                             hashlib.sha1(b"blob %d\0" % len(data) + data).digest())
    body = b"".join(head + b"\0" + raw for _, (head, raw) in sorted(entries.items()))
    return hashlib.sha1(b"tree %d\0" % len(body) + body).hexdigest()


class FakeGit:
    """The git door's backend for tests (git_door.Backend)."""

    def __init__(self) -> None:
        self.repositories: dict[Path, Repository] = {}
        self.trees: dict[str, dict[str, bytes]] = {}
        self.commits: dict[str, Commit] = {}
        self.calls: list[list[str]] = []
        # A bare repository whose pre-receive hook declines every push, to the message given
        self.declining: dict[Path, str] = {}

    # The door's call

    def run(self, argv: list[str], *, cwd: Path | None, env: dict[str, str] | None,
            stdin: bytes | None, timeout: float | None,
            hooked: bool = False) -> subprocess.CompletedProcess[bytes]:
        """One git command; `hooked` once the hooks it runs have passed (StateFile), as the fake
        in memory runs none and refuses a command that would."""
        self.calls.append(list(argv))
        try:
            call, command = self.parse(argv, cwd, env, stdin)
            handler = getattr(self, "git_" + command.replace("-", "_"), None)
            if handler is None:
                raise Refusal(129, f"fake git: no `{command}` (tests/fake_git.py answers only what the tests use)")
            if not hooked and self.hooks(call, command):
                raise Refusal(129, f"fake git: `{command}` would run a hook of core.hooksPath, which only the "
                                   "fake behind a state file runs (the shared_fake_git fixture)")
            out = handler(call)
            return subprocess.CompletedProcess(["git", *argv], 0, _bytes(out), b"")
        except Refusal as refusal:
            return subprocess.CompletedProcess(["git", *argv], refusal.code, b"", _bytes(refusal.message + "\n"))

    def popen(self, argv: list[str], **_) -> subprocess.Popen:
        """The fake streams nothing (git_door.popen: fast-export into fast-import); the stream is
        the contract suite's to hold against real git."""
        raise NotImplementedError(f"fake git: no stream (git {' '.join(argv)}); only real git streams, "
                                  "in tests/test_git_door.py")

    def parse(self, argv: list[str], cwd: Path | None, env: dict[str, str] | None,
              stdin: bytes | None) -> tuple[Call, str]:
        """The call and the command `git <argv>` makes, its `-C` and `-c` options applied over the
        configuration its environment passes (`environment_options`), both the command line's."""
        environment = dict(os.environ if env is None else env)
        where, options, arguments = Path(cwd or Path.cwd()), environment_options(environment), list(argv)
        while arguments and arguments[0] in ("-C", "-c"):
            flag, value = arguments[0], arguments[1]
            arguments = arguments[2:]
            if flag == "-C":
                where = where / value
            else:
                key, _, setting = value.partition("=")
                options[key.lower()] = setting
        command, *rest = arguments or ["help"]
        return Call(where, options, environment, rest, stdin), command

    # Hooks: what git runs from core.hooksPath (else <git dir>/hooks) before a commit or a push

    def hooks(self, call: Call, command: str) -> list[Hook]:
        """The hooks `command` runs, in order, each with its arguments and stdin: pre-commit and
        commit-msg (the message in `<git dir>/COMMIT_EDITMSG`) before a commit, pre-push before a
        push (`<remote> <url>`, a line `<local ref> <local sha> <remote ref> <remote sha>` per ref);
        none with `--no-verify`. A hook is an executable file; git reads back no message a
        commit-msg hook edits, nor does the fake."""
        if command not in ("commit", "push") or "--no-verify" in call.args:
            return []
        try:
            repository = self.find(call.where)
        except Refusal:
            return []
        configured = call.options.get("core.hookspath") or repository.config.get("core.hookspath")
        root = repository.git_dir if repository.bare else repository.path
        folder = (root / configured) if configured else repository.common_dir / "hooks"
        names = ("pre-commit", "commit-msg") if command == "commit" else ("pre-push",)
        found = [folder / name for name in names if executable(folder / name)]
        if not found:
            return []
        if command == "commit":
            if any(a.startswith("-") and not a.startswith("--") and "a" in a.removesuffix("m") for a in call.args):
                raise Refusal(129, "fake git: no hooks with `commit -a`; stage the files first")
            message = next(call.args[i + 1] for i, a in enumerate(call.args)
                           if a.startswith("-") and not a.startswith("--") and a.endswith("m"))
            edit = repository.git_dir / "COMMIT_EDITMSG"
            edit.write_text(message.strip() + "\n", encoding="utf-8")
            return [Hook(hook, [str(edit)] if hook.name == "commit-msg" else [], b"", root) for hook in found]
        name, *specs = [a for a in call.args if not a.startswith("-")]
        remote = self.remote(repository, name)
        lines = []
        for spec in specs:
            source, destination = self.push_refs(repository, spec)
            old = remote.refs.get(destination, "0" * 40)
            if source:
                local = source if source.startswith("refs/") or source == "HEAD" else \
                    next((f"refs/{kind}/{source}" for kind in ("heads", "tags")
                          if f"refs/{kind}/{source}" in repository.refs), source)
                lines.append(f"{local} {self.resolve(repository, source)} {destination} {old}\n")
            else:
                lines.append(f"(delete) {'0' * 40} {destination} {old}\n")
        url = repository.config.get(f"remote.{name}.url", name)
        return [Hook(found[0], [name, url], "".join(lines).encode(), root)]

    def push_refs(self, repository: Repository, spec: str) -> tuple[str, str]:
        """A push spec's source (empty for a deletion) and the remote ref it moves."""
        source, _, destination = spec.removeprefix("+").partition(":")
        destination = destination or source
        if not destination.startswith("refs/"):
            tag = not spec.count(":") and f"refs/tags/{source}" in repository.refs \
                and f"refs/heads/{source}" not in repository.refs
            destination = f"refs/{'tags' if tag else 'heads'}/{destination}"
        return source, destination

    # Repositories

    def find(self, where: Path) -> Repository:
        place = where.resolve()
        for candidate in (place, *place.parents):
            if candidate in self.repositories:
                return self.repositories[candidate]
        raise Refusal(128, "fatal: not a git repository (or any of the parent directories): .git")

    def remote(self, repository: Repository, name: str) -> Repository:
        url = repository.config.get(f"remote.{name}.url", name)
        if url.startswith("file:"):
            import urllib.request
            url = urllib.request.url2pathname(urllib.parse.urlparse(url).path)
        return self.find(Path(url))

    # Objects

    def store_tree(self, files: dict[str, bytes]) -> str:
        """Keep the tree of `files` (path to content) under the id git gives it (`tree_id`)."""
        tree = tree_id(files)
        self.trees[tree] = dict(files)
        return tree

    def store_commit(self, commit: Commit) -> str:
        sha = hashlib.sha1(repr((commit, len(self.commits))).encode()).hexdigest()
        self.commits[sha] = commit
        return sha

    def ancestors(self, sha: str) -> set[str]:
        seen, todo = set(), [sha]
        while todo:
            current = todo.pop()
            if current not in seen:
                seen.add(current)
                todo.extend(self.commits[current].parents)
        return seen

    def first_parents(self, sha: str) -> list[str]:
        line = [sha]
        while self.commits[line[-1]].parents:
            line.append(self.commits[line[-1]].parents[0])
        return line

    def resolve(self, repository: Repository, rev: str) -> str:
        """The object `rev` names: a commit, or a tree for `<rev>^{tree}`."""
        if rev.endswith("^{tree}"):
            return self.commits[self.resolve(repository, rev[:-7])].tree
        if rev.endswith("^{commit}"):
            rev = rev[:-9]
        steps = 0
        if "~" in rev:
            rev, _, count = rev.partition("~")
            steps = int(count or 1)
        while rev.endswith("^"):
            rev, steps = rev[:-1], steps + 1
        sha = self.commit_of(repository, rev)
        for _ in range(steps):
            parents = self.commits[sha].parents
            if not parents:
                raise Refusal(128, f"fatal: ambiguous argument '{rev}': unknown revision")
            sha = parents[0]
        return sha

    def commit_of(self, repository: Repository, rev: str) -> str:
        if rev == "HEAD":
            rev = repository.head
        for name in (rev, f"refs/heads/{rev}", f"refs/tags/{rev}", f"refs/remotes/{rev}"):
            if name in repository.refs:
                return repository.refs[name]
        if len(rev) >= 4 and all(c in "0123456789abcdef" for c in rev):
            found = [sha for sha in self.commits if sha.startswith(rev)]
            if len(found) == 1:
                return found[0]
        raise Refusal(128, f"fatal: ambiguous argument '{rev}': unknown revision or path not in the working tree.")

    def head_commit(self, repository: Repository) -> str | None:
        try:
            return self.commit_of(repository, "HEAD")
        except Refusal:
            return None

    def identity(self, call: Call, repository: Repository, role: str) -> tuple[str, str]:
        name = (call.env.get(f"GIT_{role}_NAME") or call.options.get("user.name")
                or repository.config.get("user.name"))
        email = (call.env.get(f"GIT_{role}_EMAIL") or call.options.get("user.email")
                 or repository.config.get("user.email"))
        if not name or not email:
            raise Refusal(128, ZERO_IDENTITY + "fatal: unable to auto-detect email address")
        return name, email

    def commit_tree(self, call: Call, repository: Repository, tree: str, parents: tuple[str, ...],
                    message: str) -> str:
        author = self.identity(call, repository, "AUTHOR")
        committer = self.identity(call, repository, "COMMITTER")
        sha = self.store_commit(Commit(tree, parents, message.strip() + "\n", author, committer,
                                       date(call, "AUTHOR"), date(call, "COMMITTER")))
        if repository.head.startswith("refs/"):
            repository.refs[repository.head] = sha
        else:
            repository.head = sha
        return sha

    def check_out(self, repository: Repository, tree: str) -> None:
        """Make the working tree and the index `tree`'s files."""
        for path in repository.index:
            (repository.path / path).unlink(missing_ok=True)
        files = self.trees[tree]
        for path, data in files.items():
            target = repository.path / path
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_bytes(data)
        repository.index = dict(files)
        if not repository.bare:  # git writes its index on the first checkout, not before
            (repository.git_dir / "index").touch()

    # The commands

    def git_init(self, call: Call) -> str:
        args = call.args
        bare = "--bare" in args
        branch = args[args.index("-b") + 1] if "-b" in args else "main"
        named = [a for a in args if not a.startswith("-") and a != branch]
        path = (call.where / named[-1] if named else call.where).resolve()
        path.mkdir(parents=True, exist_ok=True)
        repository = Repository(path, bare, head=f"refs/heads/{branch}")
        repository.git_dir.mkdir(exist_ok=True)
        self.repositories[path] = repository
        return ""

    def git_config(self, call: Call) -> str:
        """`config [--local] [--get] <key> [<value>]`: a read answers the command line's value
        (`-c`, the environment's configuration) over the repository's, the repository's alone with
        `--local`; a write sets the repository's."""
        repository = self.find(call.where)
        args = [a for a in call.args if a not in ("--local", "--get")]
        if len(args) == 1:
            given = None if "--local" in call.args else call.options.get(args[0].lower())
            value = given if given is not None else repository.config.get(args[0].lower())
            if value is None:
                raise Refusal(1, "")
            return value + "\n"
        repository.config[args[0].lower()] = args[1]
        return ""

    def git_remote(self, call: Call) -> str:
        repository = self.find(call.where)
        if not call.args:
            return "".join(f"{key.split('.')[1]}\n" for key in repository.config
                           if key.startswith("remote.") and key.endswith(".url"))
        verb, name, *url = call.args
        if verb == "add":
            repository.config[f"remote.{name}.url"] = url[0]
            return ""
        if verb == "get-url":
            if f"remote.{name}.url" not in repository.config:
                raise Refusal(2, f"error: No such remote '{name}'")
            return repository.config[f"remote.{name}.url"] + "\n"
        if verb == "set-url":
            if f"remote.{name}.url" not in repository.config:
                raise Refusal(2, f"error: No such remote '{name}'")
            repository.config[f"remote.{name}.url"] = url[0]
            return ""
        raise Refusal(129, f"fake git: no `remote {verb}`")

    def git_add(self, call: Call) -> str:
        """`add -A`, `add .` or `add <path>...`: the paths' files as they are on disk, a missing one
        leaving the index; an ignored file stays out unless it is tracked already or `-f` adds it."""
        repository = self.find(call.where)
        present = self.on_disk(repository, force="-f" in call.args or "--force" in call.args)
        paths = [a for a in call.args if not a.startswith("-")]
        if not paths or "." in paths or "-A" in call.args or "--all" in call.args:
            repository.index = present
            return ""
        for path in paths:
            name = (call.where / path).resolve().relative_to(repository.path).as_posix()
            inside = [known for known in {*present, *repository.index}
                      if known == name or known.startswith(name + "/")]
            if not inside:
                raise Refusal(128, f"fatal: pathspec '{path}' did not match any files")
            for known in inside:
                if known in present:
                    repository.index[known] = present[known]
                else:
                    repository.index.pop(known, None)
        return ""

    def on_disk(self, repository: Repository, force: bool = False) -> dict[str, bytes]:
        """The working tree's files git sees: without .git, other worktrees nested in it and the
        untracked files its ignore patterns ignore (all of them with `force`)."""
        root = repository.path
        nested = [other.path for other in self.repositories.values()
                  if other.path != root and other.path.is_relative_to(root)]
        patterns = [] if force else ignore_patterns(root, repository.common_dir)
        files = {}
        for path in sorted(root.rglob("*")):
            name = path.relative_to(root).as_posix()
            if not path.is_file() or ".git" in path.relative_to(root).parts \
                    or any(path.is_relative_to(other) for other in nested):
                continue
            if name in repository.index or not ignored(name, patterns):
                files[name] = path.read_bytes()
        return files

    def git_check_ignore(self, call: Call) -> str:
        """`check-ignore [-q] <path>...`: the paths the root .gitignore ignores; exit 1 for none."""
        repository = self.find(call.where)
        patterns = ignore_patterns(repository.path, repository.common_dir)
        found = [path for path in call.args if not path.startswith("-")
                 if ignored((call.where / path).resolve().relative_to(repository.path).as_posix(), patterns)]
        if not found:
            raise Refusal(1, "")
        return "" if "-q" in call.args else "".join(f"{path}\n" for path in found)

    def git_commit(self, call: Call) -> str:
        """`commit [-q] [-a] [--allow-empty] [--amend] -m <message>`, short flags combined as git takes
        them (`-qam`); `--amend` replaces HEAD by a commit on HEAD's parents."""
        repository = self.find(call.where)
        flags = "".join(a[1:] for a in call.args if a.startswith("-") and not a.startswith("--"))
        message = next(call.args[i + 1] for i, a in enumerate(call.args)
                       if a.startswith("-") and not a.startswith("--") and a.endswith("m"))
        if "a" in flags:  # every tracked file as it is now; new files stay untracked
            repository.index = {path: (repository.path / path).read_bytes() for path in repository.index
                                if (repository.path / path).is_file()}
        head = self.head_commit(repository)
        tree = self.store_tree(repository.index)
        if "--amend" in call.args:
            if head is None:
                raise Refusal(128, "fatal: You have nothing to amend.")
            self.commit_tree(call, repository, tree, self.commits[head].parents, message)
            return ""
        if head is not None and self.commits[head].tree == tree and "--allow-empty" not in call.args:
            raise Refusal(1, "nothing to commit, working tree clean")
        self.commit_tree(call, repository, tree, (head,) if head else (), message)
        return ""

    def git_rev_parse(self, call: Call) -> str:
        repository = self.find(call.where)
        args = list(call.args)
        if "--git-common-dir" in args:
            return f"{repository.common_dir}\n"
        if "--show-toplevel" in args:
            if repository.bare:
                raise Refusal(128, "fatal: this operation must be run in a work tree")
            return f"{repository.path.as_posix()}\n"
        if "--show-prefix" in args:
            prefix = call.where.resolve().relative_to(repository.path.resolve()).as_posix().removeprefix(".")
            return f"{prefix}/\n" if prefix else "\n"
        if "--absolute-git-dir" in args or "--git-dir" in args:
            return f"{repository.git_dir}\n"
        if "--git-path" in args:
            return f"{repository.common_dir / args[args.index('--git-path') + 1]}\n"
        if "--is-bare-repository" in args:
            return "true\n" if repository.bare else "false\n"
        if "--is-shallow-repository" in args:
            return "true\n" if (repository.common_dir / "shallow").is_file() else "false\n"
        verify = "--verify" in args
        quiet = "--quiet" in args or "-q" in args
        short = next((a for a in args if a.startswith("--short")), None)
        revs = [a for a in args if not a.startswith("-")]
        if "--abbrev-ref" in args:
            head = repository.head
            return (head.removeprefix("refs/heads/") if head.startswith("refs/") else "HEAD") + "\n"
        try:
            sha = self.resolve(repository, revs[0])
        except (Refusal, KeyError):
            if verify and quiet:
                raise Refusal(1, "")
            raise Refusal(128, f"fatal: Needed a single revision" if verify else
                          f"fatal: ambiguous argument '{revs[0]}': unknown revision or path not in the working tree.")
        if short:
            sha = sha[:int(short.partition("=")[2] or 7)]
        return sha + "\n"

    def git_branch(self, call: Call) -> str:
        """`branch --show-current`, `branch -D <name>` (refused for a branch a worktree has out),
        `branch <name> [<start>]`; `-q` changes nothing."""
        repository = self.find(call.where)
        call = Call(call.where, call.options, call.env, [a for a in call.args if a not in ("-q", "--quiet")])
        if call.args == ["--show-current"]:
            return repository.head.removeprefix("refs/heads/") + "\n" if repository.head.startswith("refs/") else ""
        if len(call.args) == 2 and call.args[0] in ("-D", "-d"):
            name = f"refs/heads/{call.args[1]}"
            if name not in repository.refs:
                raise Refusal(1, f"error: branch '{call.args[1]}' not found")
            if any(other.head == name for other in self.worktrees(repository)):
                raise Refusal(1, f"error: cannot delete branch '{call.args[1]}' used by worktree")
            del repository.refs[name]
            return ""
        if 1 <= len(call.args) <= 2 and not call.args[0].startswith("-"):
            name = f"refs/heads/{call.args[0]}"
            if name in repository.refs:
                raise Refusal(128, f"fatal: a branch named '{call.args[0]}' already exists")
            repository.refs[name] = self.resolve(repository, call.args[1] if len(call.args) > 1 else "HEAD")
            return ""
        raise Refusal(129, f"fake git: no `branch {' '.join(call.args)}`")

    def git_update_ref(self, call: Call) -> str:
        """`update-ref <ref> <new> [<old>]` and `update-ref -d <ref> [<old>]`: all zeros as `new`
        deletes the ref, as `old` requires that it does not exist; a ref not at `old` is refused."""
        repository = self.find(call.where)
        args = [a for a in call.args if a != "-d"]
        name, rest = args[0], args[1:]
        new, old = (None, rest[0] if rest else None) if "-d" in call.args else \
            (rest[0], rest[1] if len(rest) > 1 else None)
        if old is not None:
            current = repository.refs.get(name)
            expected = None if set(old) == {"0"} else self.resolve(repository, old)
            if current != expected:
                raise Refusal(128, f"fatal: update_ref failed for ref '{name}': cannot lock ref '{name}': "
                                   f"is at {current or '0' * 40} but expected {old}")
        if new is None or set(new) == {"0"}:
            repository.refs.pop(name, None)
        else:
            repository.refs[name] = self.resolve(repository, new)
        return ""

    def git_tag(self, call: Call) -> str:
        """`tag [-f|--force] <name> [<rev>]` makes a lightweight tag (an existing one only with
        `--force`), `tag -d <name>` deletes one; `tag --list [<pattern>]` and `tag --points-at <rev>
        --list [<pattern>]` list the tags, sorted by name, matching the pattern (a glob)."""
        repository = self.find(call.where)
        args = list(call.args)
        if "--list" in args or "-l" in args or "--points-at" in args:
            at = None
            if "--points-at" in args:
                where = args.index("--points-at")
                at = self.resolve(repository, args[where + 1])
                del args[where:where + 2]
            patterns = [a for a in args if not a.startswith("-")] or ["*"]
            names = sorted(name.removeprefix("refs/tags/") for name, sha in repository.refs.items()
                           if name.startswith("refs/tags/") and (at is None or sha == at))
            return "".join(f"{name}\n" for name in names if any(fnmatch.fnmatchcase(name, p) for p in patterns))
        name, *rev = [a for a in call.args if not a.startswith("-")]
        if "-d" in args or "--delete" in args:
            if f"refs/tags/{name}" not in repository.refs:
                raise Refusal(1, f"error: tag '{name}' not found.")
            del repository.refs[f"refs/tags/{name}"]
            return ""
        if f"refs/tags/{name}" in repository.refs and not {"-f", "--force"} & set(args):
            raise Refusal(128, f"fatal: tag '{name}' already exists")
        repository.refs[f"refs/tags/{name}"] = self.resolve(repository, rev[0] if rev else "HEAD")
        return ""

    def git_switch(self, call: Call) -> str:
        """`switch [-q] [--discard-changes] <branch>`, `switch -c|-C <branch> [<start>]` (`-C` resets one),
        `switch --orphan <branch>`, a branch with no commit whose first commit has no parent."""
        repository = self.find(call.where)
        args = [a for a in call.args if a not in ("-q", "--quiet", "--discard-changes")]
        if args[0] == "--orphan":  # a branch without a commit yet, the tracked files gone
            for path in repository.index:
                (repository.path / path).unlink(missing_ok=True)
            repository.index = {}
            repository.head = f"refs/heads/{args[1]}"
            return ""
        if args[0] in ("-c", "-C"):
            name = f"refs/heads/{args[1]}"
            if name in repository.refs and args[0] == "-c":
                raise Refusal(128, f"fatal: a branch named '{args[1]}' already exists")
            start = self.resolve(repository, args[2]) if len(args) > 2 else self.head_commit(repository)
            if start is not None:
                repository.refs[name] = start
            repository.head = name
            if len(args) > 2:
                self.check_out(repository, self.commits[start].tree)
            return ""
        name = f"refs/heads/{args[0]}"
        if name not in repository.refs:
            raise Refusal(128, f"fatal: invalid reference: {args[0]}")
        repository.head = name
        self.check_out(repository, self.commits[repository.refs[name]].tree)
        return ""

    def git_checkout(self, call: Call) -> str:
        """`checkout [-q] -b <branch> [<start>]` and `checkout [-q] <branch>`, as `switch` does;
        `checkout <rev> -- <path>...`, the paths' files at the commit into the index and on disk."""
        args = [a for a in call.args if a not in ("-q", "--quiet")]
        if args and args[0] == "-b":
            return self.git_switch(Call(call.where, call.options, call.env, ["-c", *args[1:]]))
        if len(args) == 1 and not args[0].startswith("-"):
            return self.git_switch(Call(call.where, call.options, call.env, args))
        if len(args) == 2 and args[0] == "--detach":
            repository = self.find(call.where)
            sha = self.resolve(repository, args[1])
            self.check_out(repository, self.commits[sha].tree)
            repository.head = sha
            return ""
        if "--" in args and args.index("--") == 1:
            repository = self.find(call.where)
            files = self.trees[self.commits[self.resolve(repository, args[0])].tree]
            for path in args[2:]:
                name = (call.where / path).resolve().relative_to(repository.path).as_posix()
                names = within(sorted(files), [name])
                if not names:
                    raise Refusal(1, f"error: pathspec '{path}' did not match any file(s) known to git")
                for found in names:
                    (repository.path / found).parent.mkdir(parents=True, exist_ok=True)
                    (repository.path / found).write_bytes(files[found])
                    repository.index[found] = files[found]
            return ""
        raise Refusal(129, f"fake git: no `checkout {' '.join(call.args)}`")

    def git_reset(self, call: Call) -> str:
        """`reset [-q] --hard [<rev>]`: the branch (or the detached HEAD) moves to the commit, and
        the index and working tree become its files."""
        args = [a for a in call.args if a not in ("-q", "--quiet")]
        if not args or args[0] != "--hard" or len(args) > 2:
            raise Refusal(129, f"fake git: no `reset {' '.join(call.args)}`")
        repository = self.find(call.where)
        sha = self.resolve(repository, args[1] if len(args) == 2 else "HEAD")
        self.check_out(repository, self.commits[sha].tree)
        if repository.head.startswith("refs/"):
            repository.refs[repository.head] = sha
        else:
            repository.head = sha
        return ""

    def git_gc(self, call: Call) -> str:
        """`gc [-q] [--prune=now]`: nothing to do, as the fake keeps no objects per repository; what
        a repository reaches is what its refs name."""
        return ""

    def git_symbolic_ref(self, call: Call) -> str:
        """`symbolic-ref [--short] HEAD [<ref>]`: the branch HEAD names, or HEAD set to name `<ref>`
        (a branch that need not exist yet; a bare repository's default branch)."""
        repository = self.find(call.where)
        args = [a for a in call.args if not a.startswith("-")]
        if args[0] != "HEAD":
            raise Refusal(129, f"fake git: no `symbolic-ref {' '.join(call.args)}`")
        if len(args) == 2:
            repository.head = args[1]
            return ""
        if not repository.head.startswith("refs/"):
            raise Refusal(128, "fatal: ref HEAD is not a symbolic ref")
        return (repository.head.removeprefix("refs/heads/") if "--short" in call.args else repository.head) + "\n"

    def git_rm(self, call: Call) -> str:
        """`rm [-q] [--cached] <path>...`: the paths leave the index, and without --cached the disk."""
        repository = self.find(call.where)
        for path in (a for a in call.args if not a.startswith("-")):
            name = (call.where / path).resolve().relative_to(repository.path).as_posix()
            if name not in repository.index:
                raise Refusal(128, f"fatal: pathspec '{path}' did not match any files")
            del repository.index[name]
            if "--cached" not in call.args:
                (repository.path / name).unlink(missing_ok=True)
        return ""

    def worktrees(self, repository: Repository) -> list[Repository]:
        """The main repository of `repository` and its linked worktrees, the main one first."""
        main = repository.main or repository
        return [main, *(other for other in self.repositories.values() if other.main is main)]

    def git_worktree(self, call: Call) -> str:
        """`worktree add [-b <branch>|--detach] <path> [<commit>]`, `worktree list [--porcelain]`,
        `worktree remove [--force] <path>`: a linked worktree shares its repository's refs."""
        repository = self.find(call.where)
        verb, *args = call.args
        if verb == "list" and not args:  # `<path> <short commit> [<branch>]`, the main one first
            return "".join(
                f"{tree.path.as_posix()} (bare)\n" if tree.bare else
                f"{tree.path.as_posix()} {(self.head_commit(tree) or '0' * 40)[:7]} "
                + (f"[{tree.head.removeprefix('refs/heads/')}]\n" if tree.head.startswith("refs/")
                   else "(detached HEAD)\n")
                for tree in self.worktrees(repository))
        if verb == "list" and args == ["--porcelain"]:
            out = []
            for tree in self.worktrees(repository):
                out.append(f"worktree {tree.path.as_posix()}\n")
                if tree.bare:
                    out.append("bare\n\n")
                    continue
                head = self.head_commit(tree)
                out.append(f"HEAD {head or '0' * 40}\n")
                out.append(f"branch {tree.head}\n\n" if tree.head.startswith("refs/") else "detached\n\n")
            return "".join(out)
        if verb == "add":
            branch, detach, positional, index = None, "--detach" in args, [], 0
            while index < len(args):
                if args[index] in ("-b", "-B"):
                    branch, index = args[index + 1], index + 2
                    continue
                if not args[index].startswith("-"):
                    positional.append(args[index])
                index += 1
            path = (call.where / positional[0]).resolve()
            if path.exists() and any(path.iterdir()):
                raise Refusal(128, f"fatal: '{positional[0]}' already exists")
            main = repository.main or repository
            start = positional[1] if len(positional) > 1 else "HEAD"
            if branch is None and not detach and len(positional) > 1 and f"refs/heads/{start}" in main.refs:
                head = f"refs/heads/{start}"
            elif branch is None and not detach:
                head = f"refs/heads/{path.name}"
            else:
                head = None if detach else f"refs/heads/{branch}"
            sha = self.resolve(repository, start)
            if head is not None and head != f"refs/heads/{start}":
                if head in main.refs:
                    raise Refusal(128, f"fatal: a branch named '{head.removeprefix('refs/heads/')}' already exists")
                main.refs[head] = sha
            if head is not None and any(tree.head == head for tree in self.worktrees(main)):
                raise Refusal(128, f"fatal: '{head.removeprefix('refs/heads/')}' is already used by worktree")
            path.mkdir(parents=True, exist_ok=True)
            tree = Repository(path, False, head=head or sha, refs=main.refs, config=main.config, main=main)
            tree.git_dir.mkdir(parents=True, exist_ok=True)
            (path / ".git").write_text(f"gitdir: {tree.git_dir.as_posix()}\n", encoding="utf-8")
            self.repositories[path] = tree
            self.check_out(tree, self.commits[sha].tree)
            return ""
        if verb == "remove":
            named = [a for a in args if not a.startswith("-")][0]
            path = (call.where / named).resolve()
            tree = self.repositories.get(path)
            if tree is None or tree.main is None:
                raise Refusal(128, f"fatal: '{named}' is not a working tree")
            if "--force" not in args and self.git_status(Call(path, {}, call.env, ["--porcelain"])):
                raise Refusal(128, f"fatal: '{named}' contains modified or untracked files, use --force to delete it")
            del self.repositories[path]
            shutil.rmtree(tree.git_dir, ignore_errors=True)
            shutil.rmtree(path)
            return ""
        raise Refusal(129, f"fake git: no `worktree {' '.join(call.args)}`")

    def git_merge(self, call: Call) -> str:
        repository = self.find(call.where)
        if "--abort" in call.args:
            repository.conflicts = []
            return ""
        messages = [call.args[i + 1] for i, a in enumerate(call.args) if a == "-m"]
        message = "\n\n".join(messages) if messages else "Merge"
        theirs_rev = [a for i, a in enumerate(call.args)
                      if not a.startswith("-") and (i == 0 or call.args[i - 1] != "-m")][-1]
        ours, theirs = self.commit_of(repository, "HEAD"), self.resolve(repository, theirs_rev)
        if theirs in self.ancestors(ours):
            return "Already up to date.\n"
        if "--ff-only" in call.args and ours not in self.ancestors(theirs):
            raise Refusal(128, "fatal: Not possible to fast-forward, aborting.")
        base = self.merge_base(ours, theirs)
        trees = [self.trees[self.commits[sha].tree] if sha else {} for sha in (base, ours, theirs)]
        merged, conflicts = {}, []
        for path in sorted(set().union(*trees)):
            old, mine, other = (tree.get(path) for tree in trees)
            if mine == other or other == old or mine == old:  # one side's change, a deletion too
                result = mine if mine == other or other == old else other
            elif (result := self.merge_driver(repository, path, old, mine, other)) is None:
                conflicts.append(path)
                continue
            if result is not None:
                merged[path] = result
        if conflicts:
            repository.conflicts = conflicts
            raise Refusal(1, "\n".join(f"CONFLICT (content): Merge conflict in {path}" for path in conflicts)
                          + "\nAutomatic merge failed; fix conflicts and then commit the result.")
        before, present = trees[1], self.on_disk(repository)
        local = [path for path in sorted(set(before) | set(merged)) if before.get(path) != merged.get(path)
                 and (present.get(path) != before.get(path) or repository.index.get(path) != before.get(path))]
        if local:
            raise Refusal(1, "error: Your local changes to the following files would be overwritten by merge:\n"
                          + "".join(f"\t{path}\n" for path in local)
                          + "Please commit your changes or stash them before you merge.\nAborting")
        if "--no-ff" not in call.args and base == ours:
            repository.refs[repository.head] = theirs
        else:
            self.commit_tree(call, repository, self.store_tree(merged), (ours, theirs), message)
        self.move_to(repository, self.commits[ours].tree, self.commits[self.commit_of(repository, "HEAD")].tree)
        return ""

    def merge_driver(self, repository: Repository, path: str, old: bytes | None, mine: bytes | None,
                     other: bytes | None) -> bytes | None:
        """What a merge makes of a path both sides changed: the merge driver the working tree's
        `.gitattributes` gives it (`merge=<name>`) where the config names its command
        (`merge.<name>.driver`), of which the fake knows `true`, keeping ours; else git's own line
        merge, None on a conflict. A driver runs only on a file both sides hold."""
        import generated

        name = generated.attributes_of(path, generated.attributes(repository.path)).get(generated.MERGE)
        command = repository.config.get(f"merge.{name}.driver".lower()) if name else None
        if command is None or mine is None or other is None:
            return merged_lines(old, mine, other)
        if command != "true":
            raise Refusal(129, f"fake git: no merge driver `{command}`, only `true`")
        return mine

    def move_to(self, repository: Repository, old: str, new: str) -> None:
        """Bring the working tree and the index from tree `old` to tree `new` as a merge does: only
        the paths that differ change, so an uncommitted change elsewhere stays."""
        before, after = self.trees[old], self.trees[new]
        for path in set(before) | set(after):
            if before.get(path) == after.get(path):
                continue
            target = repository.path / path
            if path in after:
                target.parent.mkdir(parents=True, exist_ok=True)
                target.write_bytes(after[path])
                repository.index[path] = after[path]
            else:
                target.unlink(missing_ok=True)
                repository.index.pop(path, None)

    def walk(self, repository: Repository, args: list[str]) -> list[str]:
        """The commits `log` and `rev-list` list for `args`: those reachable from the revisions named
        (`<rev>`, the right side of `<a>..<b>`, `<rev>^!` without its parents, every ref with
        `--all`; HEAD where none is)
        and from none excluded (`^<rev>`,
        the left side of `<a>..<b>`, the revisions after `--not`, `--remotes` and `--tags` among
        them their refs), down to a shallow clone's boundary, newest first as they
        were made, or along the first parents with `--first-parent`; `--no-merges` drops merges and
        `--max-count=<n>`, `-n <n>` or `-<n>` keeps the first n. Paths after `--` keep the commits
        that change one of them against their first parent (only with `--first-parent`, whose
        history git simplifies no further)."""
        args, paths = (args[:args.index("--")], args[args.index("--") + 1:]) if "--" in args else (args, [])
        if paths and "--first-parent" not in args:
            raise Refusal(129, "fake git: a pathspec only with --first-parent")
        included, excluded, limit = [], set(), None
        options = {"--format", "--pretty", "--max-count"}
        for index, argument in enumerate(args):
            if argument == "--not":
                negated = args[index + 1:]
                scoped = [a.partition("=")[2] for a in negated if a.startswith("--remotes=")]
                for name, sha in repository.refs.items():
                    if ("--remotes" in negated and name.startswith("refs/remotes/")) \
                            or any(name.startswith(f"refs/remotes/{remote}/") for remote in scoped) \
                            or ("--tags" in negated and name.startswith("refs/tags/")):
                        excluded |= self.ancestors(sha)
                for rev in negated:
                    if not rev.startswith("-"):
                        excluded |= self.ancestors(self.resolve(repository, rev))
                break
            if argument.startswith("--max-count="):
                limit = int(argument.partition("=")[2])
            elif argument == "-n":
                limit = int(args[index + 1])
            elif argument.startswith("-") and argument[1:].isdigit():
                limit = int(argument[1:])
            elif argument.startswith("-") or argument.partition("=")[0] in options \
                    or (index and args[index - 1] == "-n"):
                continue
            elif argument.startswith("^"):
                excluded |= self.ancestors(self.resolve(repository, argument[1:]))
            elif argument.endswith("^!"):  # the commit alone, without its parents
                sha = self.resolve(repository, argument[:-2])
                included.append(sha)
                for parent in self.commits[sha].parents:
                    excluded |= self.ancestors(parent)
            elif ".." in argument:
                left, _, right = argument.partition("..")
                excluded |= self.ancestors(self.resolve(repository, left or "HEAD"))
                included.append(self.resolve(repository, right or "HEAD"))
            else:
                included.append(self.resolve(repository, argument))
        if "--all" in args:  # every ref and HEAD; none in a repository without a commit
            included += [sha for name, sha in repository.refs.items() if name != "FETCH_HEAD"]
            included += [head for head in [self.head_commit(repository)] if head]
            if not included:
                return []
        included = included or [self.commit_of(repository, "HEAD")]
        if "--first-parent" in args:
            line = [sha for start in included for sha in self.first_parents(start)]
            line = list(dict.fromkeys(line))
        else:
            reachable = set().union(*(self.reachable(repository, sha) for sha in included))
            line = [sha for sha in reversed(self.commits) if sha in reachable]
        line = [sha for sha in line if sha not in excluded
                and ("--no-merges" not in args or len(self.commits[sha].parents) < 2)
                and (not paths or within(self.changed(sha), paths))]
        return line[:limit] if limit is not None else line

    def git_rev_list(self, call: Call) -> str:
        """`rev-list [--count] [--parents] [--reverse] <revisions>`, as `walk` selects them."""
        repository = self.find(call.where)
        if "--left-right" in call.args:  # `--left-right --count <a>...<b>`: only in a, only in b
            left, _, right = [a for a in call.args if "..." in a][0].partition("...")
            ours, theirs = (self.ancestors(self.resolve(repository, side or "HEAD")) for side in (left, right))
            return f"{len(ours - theirs)}\t{len(theirs - ours)}\n"
        line = self.walk(repository, list(call.args))
        if "--reverse" in call.args:
            line.reverse()
        if "--count" in call.args:
            return f"{len(line)}\n"
        if "--parents" in call.args:
            return "".join(" ".join((sha, *self.commits[sha].parents)) + "\n" for sha in line)
        return "".join(f"{sha}\n" for sha in line)

    def git_show(self, call: Call) -> str | bytes:
        """`show <rev>:<path>`, a file at a commit; `show -s --format=<f> <rev>`, the commit formatted;
        `show --no-textconv <blob or rev:path>...`, each file's bytes one after the other, as the
        template engine reads a commit's templates in one call (components/template `gitFilesAt`)."""
        repository = self.find(call.where)
        if unknown := [a for a in call.args if a.startswith("-") and a not in ("-s", "--no-textconv")
                       and not a.startswith(("--format=", "--pretty="))]:
            raise Refusal(129, f"fake git: no `show {' '.join(unknown)}`")
        if "--no-textconv" in call.args:
            return b"".join(self.shown(repository, spec) for spec in call.args if not spec.startswith("-"))
        spec = [a for a in call.args if not a.startswith("-")][0]
        form = next((a.split("=", 1)[1] for a in call.args if a.startswith(("--format=", "--pretty="))), None)
        if form is not None:
            form = form.removeprefix("format:").removeprefix("tformat:")
            return self.formatted(self.resolve(repository, spec), form) + "\n"
        return self.shown(repository, spec)

    def shown(self, repository: Repository, spec: str) -> bytes:
        """The bytes of `<rev>:<path>` or of a blob by its id."""
        if ":" not in spec:
            found = next((data for files in self.trees.values() for data in files.values()
                          if blob_id(data) == spec), None)
            if found is None:
                raise Refusal(128, f"fatal: bad object {spec}")
            return found
        rev, _, path = spec.partition(":")
        files = self.trees[self.commits[self.resolve(repository, rev)].tree]
        if path not in files:
            raise Refusal(128, f"fatal: path '{path}' does not exist in '{rev}'")
        return files[path]

    def git_log(self, call: Call) -> str:
        """`log [--first-parent] [--no-merges] [--name-only] [--reverse] [-<n>|-n <n>|--max-count=<n>]
        [-z] --format=<f> [<revisions>] [-- <path>...]`, as `walk` selects them (oldest first with
        `--reverse`), each ended by a newline (NUL with -z)."""
        repository = self.find(call.where)
        args = list(call.args)
        form = next(a.split("=", 1)[1] for a in args if a.startswith(("--format=", "--pretty=")))
        form = form.removeprefix("format:").removeprefix("tformat:")
        out, end = [], "\0" if "-z" in args else "\n"
        line = self.walk(repository, args)
        for sha in reversed(line) if "--reverse" in args else line:
            out.append(self.formatted(sha, form) + end)
            if "--name-only" in args:
                out.append("\n" + "".join(f"{path}\n" for path in self.changed(sha)))
        return "".join(out)

    def formatted(self, sha: str, form: str) -> str:
        commit = self.commits[sha]
        fields = {"H": sha, "h": sha[:7], "T": commit.tree, "P": " ".join(commit.parents),
                  "an": commit.author[0], "ae": commit.author[1],
                  "cn": commit.committer[0], "ce": commit.committer[1],
                  "aI": commit.author_date.isoformat(), "cI": commit.committer_date.isoformat(),
                  "at": str(int(commit.author_date.timestamp())),
                  "ct": str(int(commit.committer_date.timestamp())),
                  "s": commit.message.splitlines()[0], "B": commit.message,
                  "n": "\n"}
        out, index = [], 0
        while index < len(form):
            if form.startswith("%x", index) and len(form) >= index + 4:  # %xNN, the byte NN in hex
                out.append(chr(int(form[index + 2:index + 4], 16)))
                index += 4
            elif form[index] == "%":
                key = next((k for k in sorted(fields, key=len, reverse=True) if form.startswith(k, index + 1)), None)
                if key is None:
                    raise Refusal(129, f"fake git: no log placeholder at {form[index:]!r}")
                out.append(fields[key])
                index += 1 + len(key)
            else:
                out.append(form[index])
                index += 1
        return "".join(out)

    def changed(self, sha: str) -> list[str]:
        """The paths commit `sha` changes against its first parent."""
        commit = self.commits[sha]
        new = self.trees[commit.tree]
        old = self.trees[self.commits[commit.parents[0]].tree] if commit.parents else {}
        return sorted(path for path in set(old) | set(new) if old.get(path) != new.get(path))

    def git_cat_file(self, call: Call) -> str | bytes:
        """`cat-file -e <rev>` and `cat-file -e <rev>:<path>`: whether the object exists;
        `cat-file --batch` and `--batch-check`, for each line of stdin (a blob, or `<rev>:<path>`)
        `<blob> blob <size>` and with `--batch` its content and a newline, or `<line> missing`."""
        repository = self.find(call.where)
        if call.args[0] in ("--batch", "--batch-check"):
            return self.batch(repository, (call.stdin or b"").decode("utf-8").splitlines(),
                              call.args[0] == "--batch")
        if call.args[0] != "-e":
            raise Refusal(129, f"fake git: no `cat-file {call.args[0]}`")
        rev, colon, path = call.args[1].partition(":")
        try:
            sha = self.resolve(repository, rev)
        except (Refusal, KeyError):
            raise Refusal(128 if colon else 1, "")
        if not self.holds(repository, sha):
            raise Refusal(128 if colon else 1, "")
        if colon and path not in self.trees[self.commits[sha].tree]:
            raise Refusal(128, f"fatal: path '{path}' does not exist in '{rev}'")
        return ""

    def batch(self, repository: Repository, lines: list[str], content: bool) -> bytes:
        blobs = {blob_id(data): data for files in [*self.trees.values(), repository.index]
                 for data in files.values()}
        out = []
        for line in lines:
            data = blobs.get(line)
            rev, colon, path = line.partition(":")
            if data is None and colon:
                try:
                    sha = self.resolve(repository, rev)
                    data = self.trees[self.commits[sha].tree].get(path) if self.holds(repository, sha) else None
                except (Refusal, KeyError):
                    data = None
            if data is None:
                out.append(f"{line} missing\n".encode())
                continue
            out.append(f"{blob_id(data)} blob {len(data)}\n".encode())
            if content:
                out.append(data + b"\n")
        return b"".join(out)

    def holds(self, repository: Repository, sha: str) -> bool:
        """Whether `repository` has the commit: its refs or HEAD reach it, or no other repository's
        refs do (a commit made here that no ref names yet). The fake keeps one object store, so a
        commit made elsewhere is here only once a clone, fetch or push brought a ref to it."""
        mine = [*repository.refs.values(), self.head_commit(repository)]
        if any(start and sha in self.ancestors(start) for start in mine):
            return True
        return not any(sha in self.ancestors(start) for other in self.repositories.values()
                       if other.common_dir != repository.common_dir for start in other.refs.values())

    def git_merge_base(self, call: Call) -> str:
        """`merge-base <a> <b>...` (with more than one `<b>`, the base of `<a>` and a merge of
        them all), and `merge-base --is-ancestor <a> <b>`: exit 0 or 1."""
        repository = self.find(call.where)
        revs = [a for a in call.args if not a.startswith("-")]
        ours, theirs = (self.resolve(repository, rev) for rev in revs[:2])
        if "--is-ancestor" in call.args:
            if ours not in self.ancestors(theirs):
                raise Refusal(1, "")
            return ""
        others = set().union(*(self.ancestors(self.resolve(repository, rev)) for rev in revs[1:]))
        base = self.best_common(ours, others)
        if base is None:
            raise Refusal(1, "")
        return base + "\n"

    def merge_base(self, ours: str, theirs: str) -> str | None:
        return self.best_common(ours, self.ancestors(theirs))

    def best_common(self, ours: str, reachable: set[str]) -> str | None:
        """The best common ancestor of `ours` and the commits `reachable` holds: a common one that
        no other common one descends from (the newest made, where several are)."""
        common = self.ancestors(ours) & reachable
        below = set().union(*(self.ancestors(sha) - {sha} for sha in common))
        best = [sha for sha in reversed(self.commits) if sha in common and sha not in below]
        return best[0] if best else None

    def git_diff(self, call: Call) -> str:
        """`diff [--unified=<n>|-U<n>] <a>..<b>` (or `<a>...<b>`, from their merge base): git's
        unified diff of the two commits' files; `--name-status [-z]` the changed paths, a file moved
        unchanged as `R100`; `--name-only --diff-filter=U` the paths a failed merge left conflicted;
        `--name-only [--no-renames] <rev>` the tracked paths whose working tree differs from it."""
        repository = self.find(call.where)
        if "--diff-filter=U" in call.args:
            return "".join(f"{path}\n" for path in repository.conflicts)
        specs = [a for a in call.args if not a.startswith("-")]
        if "--name-only" in call.args and len(specs) == 1 and ".." not in specs[0]:
            committed = self.trees[self.commits[self.resolve(repository, specs[0])].tree]
            present = self.on_disk(repository)
            work = {path: present.get(path) for path in repository.index}
            return "".join(f"{path}\n" for path in sorted(set(committed) | set(work))
                           if committed.get(path) != work.get(path))
        if len(specs) != 1 or ".." not in specs[0] or "--name-only" in call.args:
            raise Refusal(129, f"fake git: no `diff {' '.join(call.args)}`; it answers a range "
                               "`<a>..<b>` and `--name-only --diff-filter=U`")
        spec = specs[0]
        old_rev, dots, new_rev = spec.partition("...")
        if not dots:
            old_rev, _, new_rev = spec.partition("..")
        old_sha, new_sha = (self.resolve(repository, rev) for rev in (old_rev, new_rev))
        if dots:
            old_sha = self.merge_base(new_sha, old_sha) or old_sha
        old, new = (self.trees[self.commits[sha].tree] for sha in (old_sha, new_sha))
        changed = [path for path in sorted(set(old) | set(new)) if old.get(path) != new.get(path)]
        if "--name-status" in call.args:
            return self.name_status(old, new, changed, "\0" if "-z" in call.args else "\n")
        context = next((int(a.split("=")[1]) for a in call.args if a.startswith("--unified=")),
                       next((int(a[2:]) for a in call.args if a.startswith("-U") and a[2:].isdigit()), 3))
        out = []
        for path in changed:
            before = old.get(path, b"").decode("utf-8", "replace").splitlines(keepends=True)
            after = new.get(path, b"").decode("utf-8", "replace").splitlines(keepends=True)
            out.append(f"diff --git a/{path} b/{path}\n")
            if path not in old:
                out.append("new file mode 100644\n")
            elif path not in new:
                out.append("deleted file mode 100644\n")
            out.extend(difflib.unified_diff(before, after, "/dev/null" if path not in old else f"a/{path}",
                                            "/dev/null" if path not in new else f"b/{path}", n=context))
        return "".join(out)

    def name_status(self, old: dict[str, bytes], new: dict[str, bytes], changed: list[str], end: str) -> str:
        """`--name-status` lines (`-z`: status and paths each ended by NUL); a deleted file whose
        content an added file has unchanged is a rename, `R100`. Git also finds renames of similar
        content; the fake only exact ones."""
        added = [path for path in changed if path not in old]
        deleted = [path for path in changed if path not in new]
        renamed = {}
        for gone in deleted:
            twin = next((path for path in added if new[path] == old[gone] and path not in renamed.values()), None)
            if twin is not None:
                renamed[gone] = twin
        out = []
        for path in changed:
            if path in renamed.values():
                continue
            if path in renamed:
                fields = ["R100", path, renamed[path]]
            else:
                fields = ["A" if path in added else "D" if path in deleted else "M", path]
            out.append(end.join(fields) + end if end == "\0" else "\t".join(fields) + end)
        return "".join(out)

    def git_ls_files(self, call: Call) -> str:
        """`ls-files [-z] [-s] [-- <path>...]`, the tracked files (`-s` as `<mode> <blob> <stage>\t<path>`);
        `ls-files --others --exclude-standard [--full-name] [-- <path>...]`, the files under the
        folder that git neither tracks nor ignores."""
        repository = self.find(call.where)
        end = "\0" if "-z" in call.args else "\n"
        if "--ignored" in call.args or "-i" in call.args:
            raise Refusal(129, "fake git: no `ls-files --ignored`; the fake lists no ignored files")
        if "--others" not in call.args and "-o" not in call.args:
            paths = within(sorted(repository.index), self.pathspecs(repository, call))
            if "-s" in call.args or "--stage" in call.args:
                return "".join(f"100644 {blob_id(repository.index[path])} 0\t{path}{end}" for path in paths)
            return "".join(f"{path}{end}" for path in paths)
        prefix = call.where.resolve().relative_to(repository.path).as_posix().removeprefix(".")
        specs = [a for a in call.args if not a.startswith("-")] or ["."]
        scopes = [(repository.path / prefix / spec).resolve().relative_to(repository.path).as_posix() for spec in specs]
        found = sorted(name for name in self.on_disk(repository) if name not in repository.index
                       and any(scope == "." or name == scope or name.startswith(scope + "/") for scope in scopes))
        if prefix and "--full-name" not in call.args:
            found = [name.removeprefix(prefix + "/") for name in found]
        return "".join(f"{name}{end}" for name in found)

    def pathspecs(self, repository: Repository, call: Call) -> list[str]:
        """The paths after `--`, from the repository's root, slash-separated."""
        if "--" not in call.args:
            return []
        return [(call.where / spec).resolve().relative_to(repository.path).as_posix()
                for spec in call.args[call.args.index("--") + 1:]]

    def git_ls_tree(self, call: Call) -> str:
        """`ls-tree -r [-z] [--full-tree] <rev>`, a commit's files as `<mode> blob <blob>\t<path>`;
        `ls-tree --name-only <rev> [-- <path>...]`, their paths. The fake's trees hold files only,
        so it answers a whole tree (`-r`) or the paths asked."""
        repository = self.find(call.where)
        arguments = call.args[:call.args.index("--")] if "--" in call.args else call.args
        rev = [a for a in arguments if not a.startswith("-")][0]
        files = self.trees[self.commits[self.resolve(repository, rev)].tree]
        specs = self.pathspecs(repository, call)
        if "-r" not in call.args and not specs:
            raise Refusal(129, "fake git: no `ls-tree` of a tree's top level; ask -r or for paths")
        end = "\0" if "-z" in call.args else "\n"
        paths = within(sorted(files), specs)
        if "--name-only" in call.args:
            return "".join(f"{path}{end}" for path in paths)
        if "-l" in call.args or "--long" in call.args:  # each blob's size, right-aligned as git pads it
            return "".join(f"100644 blob {blob_id(files[path])} {len(files[path]):>7}\t{path}{end}" for path in paths)
        return "".join(f"100644 blob {blob_id(files[path])}\t{path}{end}" for path in paths)

    def git_var(self, call: Call) -> str:
        """`var GIT_AUTHOR_IDENT` and `var GIT_COMMITTER_IDENT`: `<name> <<email>> <time> <zone>`,
        refused without an identity as a commit is."""
        role = {"GIT_AUTHOR_IDENT": "AUTHOR", "GIT_COMMITTER_IDENT": "COMMITTER"}.get(call.args[0])
        if role is None:
            raise Refusal(129, f"fake git: no `var {call.args[0]}`")
        name, email = self.identity(call, self.find(call.where), role)
        when = date(call, role)
        return f"{name} <{email}> {int(when.timestamp())} {when.strftime('%z')}\n"

    def git_status(self, call: Call) -> str:
        """`status --porcelain`: the working tree's changes against the index and HEAD."""
        repository = self.find(call.where)
        head = self.head_commit(repository)
        committed = self.trees[self.commits[head].tree] if head else {}
        present = self.on_disk(repository)
        end = "\0" if "-z" in call.args else "\n"
        untracked = "--untracked-files=no" not in call.args and "-uno" not in call.args
        out = []
        for path in sorted(set(committed) | set(repository.index) | set(present)):
            staged, work = repository.index.get(path), present.get(path)
            if path not in repository.index and path not in committed:
                if untracked:
                    out.append(f"?? {path}{end}")
                continue
            x = " " if staged == committed.get(path) else "A" if path not in committed else \
                "D" if staged is None else "M"
            y = " " if work == staged else "D" if work is None else "M"
            if x + y != "  ":
                out.append(f"{x}{y} {path}{end}")
        return "".join(out)

    def git_archive(self, call: Call) -> bytes:
        """`archive --format=tar <rev> [<path>...]`: the commit's files as a tar."""
        repository = self.find(call.where)
        rev, *paths = [a for a in call.args if not a.startswith("-")]
        files = self.trees[self.commits[self.resolve(repository, rev)].tree]
        buffer = io.BytesIO()
        with tarfile.open(fileobj=buffer, mode="w") as tar:
            for path in sorted(files):
                if paths and not any(path == p or path.startswith(p.rstrip("/") + "/") for p in paths):
                    continue
                member = tarfile.TarInfo(path)
                member.size, member.mode = len(files[path]), 0o644
                tar.addfile(member, io.BytesIO(files[path]))
        return buffer.getvalue()

    def git_clone(self, call: Call) -> str:
        """`clone [-b <branch>] [--depth <n>] [--no-local] [--single-branch] <source> <destination>`:
        origin's branches as remote-tracking refs (with `--single-branch` only the one checked out),
        its tags, and the branch (`-b`, else origin's HEAD) checked out.
        `--depth <n>` from a `file:` URL (git ignores it for a plain path) makes it shallow: only
        the n newest commits of the checked-out line are fetched (`shallow`)."""
        args, branch, positional, depth = list(call.args), None, [], None
        index = 0
        while index < len(args):
            argument = args[index]
            if argument in ("-b", "--branch", "--depth"):
                if argument == "--depth":
                    depth = int(args[index + 1])
                else:
                    branch = args[index + 1]
                index += 2
                continue
            if not argument.startswith("-"):
                positional.append(argument)
            index += 1
        source, destination = positional
        try:
            origin = self.remote(Repository(Path(), False), str(call.where / source)
                                 if not source.startswith("file:") else source)
        except Refusal:
            raise Refusal(128, f"fatal: repository '{source}' does not exist")
        path = (call.where / destination).resolve()
        path.mkdir(parents=True, exist_ok=True)
        head = f"refs/heads/{branch}" if branch else origin.head
        if branch and head not in origin.refs and f"refs/tags/{branch}" in origin.refs:
            head = origin.refs[f"refs/tags/{branch}"]  # a tag: HEAD detached at its commit
        elif branch and head not in origin.refs:
            raise Refusal(128, f"fatal: Remote branch {branch} not found in upstream origin")
        repository = Repository(path, False, head=head)
        repository.git_dir.mkdir(exist_ok=True)
        repository.config["remote.origin.url"] = str(origin.path)
        self.repositories[path] = repository
        for ref, sha in origin.refs.items():
            if ref.startswith("refs/heads/"):
                if "--single-branch" in args and ref != head:
                    continue
                repository.refs[f"refs/remotes/origin/{ref.removeprefix('refs/heads/')}"] = sha
            elif ref.startswith("refs/tags/"):
                repository.refs[ref] = sha
        if head in origin.refs:
            repository.refs[head] = origin.refs[head]
        start = origin.refs.get(head, head if head in self.commits else None)
        if start is not None and "--no-checkout" not in args and "-n" not in args:
            self.check_out(repository, self.commits[start].tree)
        if depth is not None and start is not None and source.startswith("file:"):
            self.shallow(repository, start, depth)
        return ""

    def shallow(self, repository: Repository, tip: str, depth: int) -> None:
        """Make `repository` hold the `depth` newest commits from `tip` only: git's `shallow` file
        names the commits whose parents it lacks, and a walk stops at them."""
        line, edge = {tip}, {tip}
        for _ in range(depth - 1):
            edge = {parent for sha in edge for parent in self.commits[sha].parents} - line
            line |= edge
        boundary = sorted(sha for sha in line if any(parent not in line for parent in self.commits[sha].parents))
        if boundary:
            (repository.common_dir / "shallow").write_text("".join(f"{sha}\n" for sha in boundary), encoding="utf-8")

    def reachable(self, repository: Repository, sha: str) -> set[str]:
        """The commits `repository` reaches from `sha`: its ancestors, a shallow clone's only down
        to its boundary (`shallow`)."""
        marker = repository.common_dir / "shallow"
        if not marker.is_file():
            return self.ancestors(sha)
        boundary = set(marker.read_text(encoding="utf-8").split())
        seen, todo = set(), [sha]
        while todo:
            current = todo.pop()
            if current not in seen:
                seen.add(current)
                if current not in boundary:
                    todo.extend(self.commits[current].parents)
        return seen

    def git_ls_remote(self, call: Call) -> str:
        """`ls-remote [--heads] [--tags] [--refs] <remote> [<pattern>...]`: a remote's refs, the
        remote a URL, a path or a remote of the repository in the working directory; a pattern
        matches a ref's name whole or its last components."""
        url, *patterns = [a for a in call.args if not a.startswith("-")]
        try:
            try:
                remote = self.remote(self.find(call.where), url)
            except Refusal:
                remote = self.remote(Repository(Path(), False), url)
        except Refusal:
            raise Refusal(128, f"fatal: '{url}' does not appear to be a git repository")
        kinds = [prefix for flag, prefix in (("--heads", "refs/heads/"), ("--tags", "refs/tags/"))
                 if flag in call.args]
        refs = sorted(name for name in remote.refs if not kinds or name.startswith(tuple(kinds)))
        if patterns:
            refs = [name for name in refs if any(name == p or name.endswith("/" + p) for p in patterns)]
        return "".join(f"{remote.refs[name]}\t{name}\n" for name in refs)

    def git_push(self, call: Call) -> str:
        """`push [-q] [-u] [--force] [--force-with-lease=<ref>:<sha>] <remote> <spec>...`: `[+]<src>[:<dst>]`
        moves the remote's branch or tag (a non-fast-forward, or a tag that exists, refused unless
        forced: `--force`, a `+` spec), `:<dst>` deletes it; a lease that
        does not hold (`<ref>:` with no sha: the ref must not exist), or the remote's pre-receive
        hook (`declining`), refuses the push. A branch already at the pushed commit is up to date,
        before any lease is checked, as git judges it. `--porcelain` prints each ref's line,
        `<flag>\t<src>:<dst>\t<summary>` (`*` new, `=` up to date, ` ` fast-forward, `+` forced,
        `-` deleted)."""
        repository = self.find(call.where)
        name, *specs = [a for a in call.args if not a.startswith("-")]
        remote = self.remote(repository, name)
        leases = dict(a.partition("=")[2].split(":", 1) for a in call.args if a.startswith("--force-with-lease="))
        lines = []
        for spec in specs:
            source, destination = self.push_refs(repository, spec)
            short = destination.removeprefix("refs/heads/")
            old = remote.refs.get(destination)
            if source and old is not None and old == self.resolve(repository, source):
                lines.append(f"=\t{source}:{destination}\t[up to date]")
                continue
            if destination in leases and old != (self.resolve(repository, leases[destination])
                                                  if leases[destination] else None):
                raise Refusal(1, f"To {name}\n ! [rejected]        {spec} (stale info)\n"
                                 f"error: failed to push some refs to '{name}'")
            if remote.path in self.declining:
                raise Refusal(1, f"remote: {self.declining[remote.path]}\nTo {name}\n"
                                 f" ! [remote rejected] {spec} (pre-receive hook declined)\n"
                                 f"error: failed to push some refs to '{name}'")
            if not source:
                if old is None:
                    raise Refusal(1, f"error: unable to delete '{short}': remote ref does not exist\n"
                                     f"error: failed to push some refs to '{name}'")
                del remote.refs[destination]
                repository.refs.pop(f"refs/remotes/{name}/{short}", None)
                lines.append(f"-\t:{destination}\t[deleted]")
                continue
            sha = self.resolve(repository, source)
            forced = "--force" in call.args or spec.startswith("+")
            if old is not None and old != sha and destination.startswith("refs/tags/") and not forced:
                raise Refusal(1, f"To {name}\n ! [rejected]        {short} -> {short} (already exists)\n"
                                 f"error: failed to push some refs to '{name}'")
            if old is not None and old not in self.ancestors(sha) and not forced \
                    and destination not in leases:
                raise Refusal(1, f"To {name}\n ! [rejected]        {source} -> {short} (non-fast-forward)\n"
                                 f"error: failed to push some refs to '{name}'")
            remote.refs[destination] = sha
            if f"remote.{name}.url" in repository.config and destination.startswith("refs/heads/"):
                repository.refs[f"refs/remotes/{name}/{destination.removeprefix('refs/heads/')}"] = sha
            lines.append("*\t{0}:{1}\t[new branch]".format(source, destination) if old is None else
                         f"{' ' if old in self.ancestors(sha) else '+'}\t{source}:{destination}\t"
                         f"{old[:7]}..{sha[:7]}")
        if "--porcelain" not in call.args:
            return ""
        return f"To {name}\n" + "".join(f"{line}\n" for line in lines) + "Done\n"

    def git_fetch(self, call: Call) -> str:
        """`fetch [--prune] [--unshallow] <remote> [<refspec>...]`; `--unshallow` refuses a
        complete clone, as git does, and makes a shallow one whole (its `shallow` file gone)."""
        repository = self.find(call.where)
        name, *specs = [a for a in call.args if not a.startswith("-")]
        remote = self.remote(repository, name)
        if "--unshallow" in call.args:
            marker = repository.common_dir / "shallow"
            if not marker.is_file():
                raise Refusal(128, "fatal: --unshallow on a complete repository does not make sense")
            marker.unlink()
        if not specs:
            if "--prune" in call.args:
                for ref in [ref for ref in repository.refs if ref.startswith(f"refs/remotes/{name}/")]:
                    if f"refs/heads/{ref.removeprefix(f'refs/remotes/{name}/')}" not in remote.refs:
                        del repository.refs[ref]
            for ref, sha in remote.refs.items():
                if ref.startswith("refs/heads/"):
                    repository.refs[f"refs/remotes/{name}/{ref.removeprefix('refs/heads/')}"] = sha
                elif ref.startswith("refs/tags/"):
                    repository.refs[ref] = sha
        for spec in specs:
            source, _, destination = spec.removeprefix("+").partition(":")
            if source.endswith("/*") and destination.endswith("/*"):
                source, destination = source[:-1], destination[:-1]
                if "--prune" in call.args:
                    for ref in [ref for ref in repository.refs if ref.startswith(destination)]:
                        if source + ref.removeprefix(destination) not in remote.refs:
                            del repository.refs[ref]
                for ref, sha in remote.refs.items():
                    if ref.startswith(source):
                        repository.refs[destination + ref.removeprefix(source)] = sha
                continue
            full = source if source in remote.refs else f"refs/heads/{source}"
            if full not in remote.refs and re.fullmatch(r"[0-9a-f]{40}", source) \
                    and any(source in self.ancestors(sha) for sha in remote.refs.values()):
                repository.refs["FETCH_HEAD"] = source  # a commit the remote reaches, by its id
                continue
            if full not in remote.refs:
                raise Refusal(128, f"fatal: couldn't find remote ref {source}")
            if destination:
                repository.refs[destination] = remote.refs[full]
            elif f"remote.{name}.url" in repository.config and full.startswith("refs/heads/"):
                repository.refs[f"refs/remotes/{name}/{full.removeprefix('refs/heads/')}"] = remote.refs[full]
            repository.refs["FETCH_HEAD"] = remote.refs[full]
        return ""

    def git_pull(self, call: Call) -> str:
        """`pull [-q] [--ff-only] <remote> <branch>`: fetch the branch, then merge it."""
        name, branch = [a for a in call.args if not a.startswith("-")]
        self.git_fetch(Call(call.where, call.options, call.env, [name, branch]))
        flags = [a for a in call.args if a == "--ff-only"]
        return self.git_merge(Call(call.where, call.options, call.env, [*flags, "FETCH_HEAD"]))

    def git_show_ref(self, call: Call) -> str:
        """`show-ref --verify [--quiet] <ref>...`: each ref with its commit; a missing one fails."""
        repository = self.find(call.where)
        out = []
        for ref in (a for a in call.args if not a.startswith("-")):
            if ref not in repository.refs:
                if "--quiet" in call.args or "-q" in call.args:
                    raise Refusal(1, "")
                raise Refusal(128, f"fatal: '{ref}' - not a valid ref")
            out.append(f"{repository.refs[ref]} {ref}\n")
        return "" if "--quiet" in call.args or "-q" in call.args else "".join(out)

    def git_commit_tree(self, call: Call) -> str:
        """`commit-tree <tree> [-p <parent>]... [-m <message>]...`: a new commit, no ref moved."""
        repository = self.find(call.where)
        args, parents, messages, tree = list(call.args), [], [], None
        index = 0
        while index < len(args):
            if args[index] in ("-p", "-m"):
                (parents if args[index] == "-p" else messages).append(args[index + 1])
                index += 2
                continue
            tree = args[index]
            index += 1
        tree_id = self.resolve(repository, tree)
        author, committer = (self.identity(call, repository, role) for role in ("AUTHOR", "COMMITTER"))
        return self.store_commit(Commit(
            tree_id, tuple(self.resolve(repository, parent) for parent in parents),
            "\n\n".join(messages).strip() + "\n", author, committer,
            date(call, "AUTHOR"), date(call, "COMMITTER"))) + "\n"

    def git_for_each_ref(self, call: Call) -> str:
        """`for-each-ref --format=<f> [<prefix>...]` with `%(refname)`, `%(refname:lstrip=<n>)` (or
        `strip=<n>`), `%(objectname)`, `%(*objectname)` (empty: the fake's tags are lightweight) and
        `%(committerdate:iso-strict)`, the refs in name order."""
        repository = self.find(call.where)
        form = next(a.split("=", 1)[1] for a in call.args if a.startswith("--format="))
        prefixes = [a for a in call.args if not a.startswith("-")]
        out = []
        for ref in sorted(repository.refs):
            if prefixes and not any(ref.startswith(prefix) for prefix in prefixes) or ref == "FETCH_HEAD":
                continue
            sha = repository.refs[ref]

            def atom(match: re.Match) -> str:
                key = match[1]
                if key == "refname":
                    return ref
                if key.startswith(("refname:lstrip=", "refname:strip=")):
                    return "/".join(ref.split("/")[int(key.partition("=")[2]):])
                if key == "objectname":
                    return sha
                if key == "*objectname":  # what an annotated tag peels to; a lightweight one has none
                    return ""
                if key == "committerdate:iso-strict":
                    return self.commits[sha].committer_date.isoformat()
                raise Refusal(129, f"fake git: no for-each-ref atom %({key})")
            line = re.sub(r"%\((.*?)\)", atom, form)
            out.append(re.sub(r"%([0-9a-f]{2})", lambda m: chr(int(m[1], 16)), line) + "\n")
        return "".join(out)


def merged_lines(base: bytes | None, mine: bytes | None, theirs: bytes | None) -> bytes | None:
    """Both sides' line changes to one file, or None where they overlap or touch (git conflicts on
    adjacent changes too), or where one side deleted the file."""
    if base is None or mine is None or theirs is None:
        return None
    old = base.splitlines(keepends=True)
    changes = []
    for side in (mine, theirs):
        lines = side.splitlines(keepends=True)
        matcher = difflib.SequenceMatcher(None, old, lines, autojunk=False)
        changes += [(i1, i2, lines[j1:j2]) for tag, i1, i2, j1, j2 in matcher.get_opcodes() if tag != "equal"]
    changes.sort(key=lambda change: (change[0], change[1]))
    out, at = [], 0
    for index, (start, end, lines) in enumerate(changes):
        if index and start <= changes[index - 1][1]:
            return None
        out += old[at:start] + lines
        at = end
    return b"".join(out + old[at:])


def blob_id(data: bytes) -> str:
    """The id git gives a file's content."""
    return hashlib.sha1(b"blob %d\0" % len(data) + data).hexdigest()


def within(paths: list[str], specs: list[str]) -> list[str]:
    """The paths a pathspec names, whole or as a folder above them; all of them without one."""
    if not specs:
        return paths
    return [path for path in paths if any(spec in (".", path) or path.startswith(spec.rstrip("/") + "/")
                                          for spec in specs)]


def ignore_patterns(root: Path, git_dir: Path | None = None) -> list[str]:
    """The patterns of the repository's root .gitignore and of `<git dir>/info/exclude` (the fake
    reads no other ignore file)."""
    lines = []
    for ignore in (root / ".gitignore", *([git_dir / "info" / "exclude"] if git_dir else [])):
        lines += ignore.read_text(encoding="utf-8").splitlines() if ignore.is_file() else []
    patterns = [line.strip() for line in lines if line.strip() and not line.startswith("#")]
    if any(pattern.startswith("!") for pattern in patterns):
        raise Refusal(129, "fake git: no negated .gitignore patterns")
    return patterns


def ignored(path: str, patterns: list[str]) -> bool:
    """Whether `path` (slash-separated, from the root) matches one of `patterns` as git matches
    them: `dir/` only directories, a pattern with an inner or leading slash only from the root,
    any other at any depth; `*` and `?` stay within one name."""
    parts = path.split("/")
    for pattern in patterns:
        directory = pattern.endswith("/")
        body = pattern.rstrip("/")
        anchored = "/" in body
        body = body.lstrip("/")
        for depth in range(1, len(parts) + 1):
            if directory and depth == len(parts):
                continue  # the file itself is no directory
            candidate = "/".join(parts[:depth]) if anchored else parts[depth - 1]
            if fnmatch.fnmatchcase(candidate, body):
                return True
    return False


def date(call: Call, role: str) -> datetime:
    """The commit's author or committer date: GIT_<role>_DATE (ISO 8601), else now."""
    given = call.env.get(f"GIT_{role}_DATE")
    if not given:
        return datetime.now(timezone.utc).astimezone().replace(microsecond=0)
    when = datetime.fromisoformat(given.replace("Z", "+00:00"))
    return when if when.tzinfo else when.astimezone()


def environment_options(env: dict[str, str]) -> dict[str, str]:
    """The configuration `env` passes git, lowercased keys to values: GIT_CONFIG_COUNT entries of
    GIT_CONFIG_KEY_<n> and GIT_CONFIG_VALUE_<n>, a later one winning, as git reads them; git
    refuses a count that is no number or names a missing entry, and so does the fake."""
    given = env.get("GIT_CONFIG_COUNT", "").strip()
    if not given:
        return {}
    if not given.isdigit():
        raise Refusal(128, f"fatal: bogus count in GIT_CONFIG_COUNT: {given}")
    options = {}
    for n in range(int(given)):
        if f"GIT_CONFIG_KEY_{n}" not in env:
            raise Refusal(128, f"fatal: missing config key GIT_CONFIG_KEY_{n}")
        if f"GIT_CONFIG_VALUE_{n}" not in env:
            raise Refusal(128, f"fatal: missing config value GIT_CONFIG_VALUE_{n}")
        options[env[f"GIT_CONFIG_KEY_{n}"].lower()] = env[f"GIT_CONFIG_VALUE_{n}"]
    return options


def executable(path: Path) -> bool:
    """Whether git runs `path` as a hook: a file, executable where the platform marks it."""
    return path.is_file() and (os.name == "nt" or os.access(path, os.X_OK))


@dataclass(frozen=True)
class Hook:
    path: Path
    args: list[str]
    stdin: bytes
    cwd: Path

    def run(self, env: dict[str, str], timeout: float | None) -> subprocess.CompletedProcess[bytes]:
        """The hook as git runs it: in the working tree's root, through the shell git ships where
        the platform cannot start a script itself (Windows), by the path with forward slashes git
        gives it, so a hook finds its folder as `${0%/*}`."""
        shell = [] if os.name != "nt" else [shutil.which("sh") or str(
            Path(shutil.which("git")).parents[1] / "bin" / "sh.exe")]
        return process_door.run([*shell, self.path.as_posix(), *self.args], cwd=self.cwd, env=env,
                                input=self.stdin, capture_output=True, timeout=timeout, check=False)


@dataclass(frozen=True)
class Call:
    where: Path
    options: dict[str, str]
    env: dict[str, str]
    args: list[str]
    stdin: bytes | None = None


def _bytes(data: str | bytes) -> bytes:
    return data if isinstance(data, bytes) else data.encode("utf-8")


# The suite's repositories, made through the door (the fake, or real git in the contract suite)


def git(*arguments: str) -> None:
    """`git <arguments>` through the door; a refusal raises, naming the command and git's answer."""
    result = git_door.run(*arguments)
    if result.returncode != 0:
        raise RuntimeError(f"git {' '.join(arguments)} failed: {result.stderr.strip()}")


def init(repository: Path, *options: str) -> Path:
    """`git init -q <options> <repository>`: a checkout, or a bare one with `--bare`."""
    git("init", "-q", *options, str(repository))
    return repository


def clone(source: str | Path, destination: Path, *options: str) -> Path:
    """`git clone -q <options> <source> <destination>`."""
    git("clone", "-q", *options, str(source), str(destination))
    return destination


# The state file: the fake shared with child processes (scripts/git_door.py's SE_GIT_DOOR)

STATE_FORMAT = "se-git-door-state/1"


def _blob(data: bytes) -> str:
    return base64.b64encode(data).decode("ascii")


def _place(path: Path, folder: Path) -> str:
    """`path` as the state file names it: relative to the file's folder where it lies inside it,
    so a state and its working trees move together; else absolute. Slash-separated either way."""
    return path.relative_to(folder).as_posix() if path.is_relative_to(folder) else path.as_posix()


def _path(place: str, folder: Path) -> Path:
    path = Path(place)
    return (path if path.is_absolute() else folder / path).resolve()


def to_state(fake: FakeGit, folder: Path) -> dict:
    """The fake as the state file holds it (kern/git/gitfake reads the same format)."""
    folder = folder.resolve()
    repositories = []
    for path, repository in sorted(fake.repositories.items()):
        entry = {"path": _place(path, folder), "bare": repository.bare, "head": repository.head,
                 "index": {name: _blob(data) for name, data in sorted(repository.index.items())},
                 "conflicts": list(repository.conflicts)}
        if repository.main is not None:
            entry["main"] = _place(repository.main.path, folder)
        else:
            entry["refs"], entry["config"] = dict(sorted(repository.refs.items())), dict(sorted(repository.config.items()))
        repositories.append(entry)
    commits = {sha: {"tree": commit.tree, "parents": list(commit.parents), "message": commit.message,
                     "author": list(commit.author), "committer": list(commit.committer),
                     "author_date": commit.author_date.isoformat(),
                     "committer_date": commit.committer_date.isoformat()}
               for sha, commit in fake.commits.items()}  # insertion order: a new commit's id counts them
    return {"format": STATE_FORMAT, "repositories": repositories,
            "trees": {tree: {name: _blob(data) for name, data in sorted(files.items())}
                      for tree, files in sorted(fake.trees.items())},
            "commits": commits,
            "declining": {_place(path, folder): message for path, message in sorted(fake.declining.items())},
            "calls": fake.calls, "fake": Path(__file__).resolve().as_posix()}


def from_state(state: dict, folder: Path) -> FakeGit:
    """The fake a state file holds; a file of another format is refused, naming both."""
    if state.get("format") != STATE_FORMAT:
        raise ValueError(f"git door state is {state.get('format')!r}, not {STATE_FORMAT!r}")
    folder, fake = folder.resolve(), FakeGit()
    fake.trees = {tree: {name: base64.b64decode(data) for name, data in files.items()}
                  for tree, files in state["trees"].items()}
    for sha, entry in state["commits"].items():
        fake.commits[sha] = Commit(entry["tree"], tuple(entry["parents"]), entry["message"],
                                   tuple(entry["author"]), tuple(entry["committer"]),
                                   datetime.fromisoformat(entry["author_date"]),
                                   datetime.fromisoformat(entry["committer_date"]))
    linked = []
    for entry in state["repositories"]:
        path = _path(entry["path"], folder)
        repository = Repository(path, entry["bare"], head=entry["head"],
                                refs=dict(entry.get("refs", {})), config=dict(entry.get("config", {})),
                                index={name: base64.b64decode(data) for name, data in entry["index"].items()},
                                conflicts=list(entry["conflicts"]))
        fake.repositories[path] = repository
        if "main" in entry:
            linked.append((repository, _path(entry["main"], folder)))
    for repository, main in linked:
        repository.main = fake.repositories[main]
        repository.refs, repository.config = repository.main.refs, repository.main.config
    fake.declining = {_path(place, folder): message for place, message in state["declining"].items()}
    fake.calls = [list(call) for call in state.get("calls", [])]
    return fake


def _as_parsed(fake: FakeGit, folder: Path) -> FakeGit:
    """`fake`, which only the caller holds, rearranged as from_state reads what to_state wrote:
    paths as a parse resolves them, and every dict to_state sorts in its sorted order, so the
    fake prints `git remote` or `git worktree list` as a fresh parse of the file would."""
    folder = folder.resolve()
    repositories = {}
    for path, repository in sorted(fake.repositories.items()):
        repository.path = _path(_place(path, folder), folder)
        repository.index = dict(sorted(repository.index.items()))
        if repository.main is None:
            repository.refs, repository.config = dict(sorted(repository.refs.items())), dict(sorted(repository.config.items()))
        repositories[repository.path] = repository
    for repository in repositories.values():
        if repository.main is not None:
            repository.refs, repository.config = repository.main.refs, repository.main.config
    fake.repositories = repositories
    fake.trees = {tree: dict(sorted(files.items())) for tree, files in sorted(fake.trees.items())}
    fake.declining = {_path(_place(path, folder), folder): message for path, message in sorted(fake.declining.items())}
    return fake


# Per process and per state file: the text this process last loaded or saved, and a fake that
# only StateFile holds, answering as a parse of that text would (StateFile.load hands out copies).
_KEPT: dict[Path, tuple[str, FakeGit]] = {}

#: How long a save tries to replace a state file another program holds open.
REPLACE_SECONDS = 10.0


def _replace(source: Path, target: Path) -> None:
    """`os.replace(source, target)`, tried again while Windows refuses it because another program
    (a virus scanner, an indexer) holds `target` open for a moment, as scripts/go_door.py `go_build`
    does; the event awaited is the replace itself, and the deadline fires only where the holder
    never lets go."""
    deadline = time.monotonic() + REPLACE_SECONDS
    while True:
        try:
            os.replace(source, target)
            return
        except PermissionError:
            if os.name != "nt" or time.monotonic() > deadline:
                raise


class StateFile:
    """The fake behind a state file, for this process and every child that the door's variable
    (`SE_GIT_DOOR=fake:<file>`) points at it: each command loads the state, runs and writes it
    back, under a lock, so a test, a script it starts and a kern binary see one git."""

    def __init__(self, path: Path) -> None:
        self.path = Path(path).resolve()
        self.lock = self.path.with_name(self.path.name + ".flock")
        self.hooks_run = 0  # the hooks this process's commands ran, in-process or as a child
        if not self.path.exists():
            self.save(FakeGit())

    def load(self) -> FakeGit:
        """The fake the file holds, always a fresh copy: where the file's text is the one this
        process last loaded or saved, a copy of the fake kept with it, else a parse of the text,
        kept in turn. The whole text is compared, so another process's write is always read."""
        text = self.path.read_text(encoding="utf-8")
        kept = _KEPT.get(self.path)
        if kept is not None and kept[0] == text:
            return copy.deepcopy(kept[1])
        fake = from_state(json.loads(text), self.path.parent)
        _KEPT[self.path] = (text, copy.deepcopy(fake))
        return fake

    def save(self, fake: FakeGit) -> None:
        text = json.dumps(to_state(fake, self.path.parent), indent=1)
        temporary = self.path.with_name(self.path.name + f".{os.getpid()}.tmp")
        temporary.write_text(text, encoding="utf-8")
        _replace(temporary, self.path)
        _KEPT[self.path] = (text, _as_parsed(copy.deepcopy(fake), self.path.parent))

    @contextmanager
    def locked(self) -> Iterator[None]:
        with waiting.exclusive(self.lock):
            yield

    @contextmanager
    def edit(self) -> Iterator[FakeGit]:
        """The fake to read or change directly (a declining remote), written back after."""
        with self.locked():
            fake = self.load()
            yield fake
            self.save(fake)

    @property
    def calls(self) -> list[list[str]]:
        with self.locked():
            return self.load().calls

    def popen(self, argv: list[str], **options) -> subprocess.Popen:
        return FakeGit().popen(argv, **options)

    def run(self, argv: list[str], *, cwd: Path | None = None, env: dict[str, str] | None = None,
            stdin: bytes | None = None, timeout: float | None = None) -> subprocess.CompletedProcess[bytes]:
        """One command under the lock; the hooks it runs (FakeGit.hooks) run first, outside the
        lock and pointed at this file, so their own git reaches this fake. A hook that fails
        refuses the command with exit code 1. What a commit's hooks print goes to its stderr, a
        pre-push hook's output to stdout and stderr as it printed it, as git 2.43 does."""
        with self.locked():
            fake = self.load()
            try:
                call, command = fake.parse(argv, cwd, env, stdin)
                hooks = fake.hooks(call, command)
            except Refusal as refusal:
                return subprocess.CompletedProcess(["git", *argv], refusal.code, b"", _bytes(refusal.message + "\n"))
        environment = {**(os.environ if env is None else env), git_door.VARIABLE: f"fake:{self.path}"}
        out = err = b""
        for hook in hooks:
            self.hooks_run += 1
            ran = hook.run(environment, timeout)
            if hook.path.name == "pre-push":
                out, err = out + ran.stdout, err + ran.stderr
            else:
                err += ran.stdout + ran.stderr
            if ran.returncode != 0:
                with self.edit() as fake:
                    fake.calls.append(list(argv))
                return subprocess.CompletedProcess(["git", *argv], 1, out, err)
        with self.locked():
            fake = self.load()
            done = fake.run(argv, cwd=cwd, env=env, stdin=stdin, timeout=timeout, hooked=True)
            self.save(fake)
        return subprocess.CompletedProcess(done.args, done.returncode, out + done.stdout, err + done.stderr)
