"""The git door's contract (scripts/git_door.py): what SE's code relies on git to do, held once
against real git and against the fake every other test uses (tests/fake_git.py). This file is the
only test that runs real git on purpose; its real run sets its own home, global config and
identity, so a runner's bare git config cannot change what it sees (rule book des-004, tst-001).
"""

from __future__ import annotations

import json
import os
import re
import subprocess
import sys
from datetime import datetime, timezone
from pathlib import Path

import pytest

import child_environment
from conftest import passed_git_config
import fake_git
import git_door
import se_modules
import work_tickets  # scripts/ is on the path (tests/conftest.py)

# The git door's contract runs real git, and child processes that reach the fake through its state
# file, as SE's code relies on both (the spawn guard, scripts/spawn_guard.py).
pytestmark = pytest.mark.spawns("contract: git, real git and the state file's child processes")

ROOT = Path(__file__).resolve().parents[1]
SHA = re.compile(r"[0-9a-f]{40}")
IDENTITY = ("alice", "alice@example.com")
RUNNER_VARIABLES = ("GIT_AUTHOR_NAME", "GIT_AUTHOR_EMAIL", "GIT_COMMITTER_NAME",
                    "GIT_COMMITTER_EMAIL", "EMAIL", "GIT_DIR", "GIT_WORK_TREE")


def isolated_git(home: Path) -> git_door.RealGit:
    """Real git with nothing of the machine's configuration: like CI's bare runner, it knows no
    identity, and it may not guess one. Configuration the environment passes (`GIT_CONFIG_COUNT`
    and its keys and values, `GIT_CONFIG_PARAMETERS`) is dropped with the rest."""
    home.mkdir(parents=True, exist_ok=True)
    config = home / "gitconfig"
    config.write_text("[user]\n\tuseConfigOnly = true\n[maintenance]\n\tauto = false\n[gc]\n\tauto = 0\n", encoding="utf-8")
    return git_door.RealGit({"HOME": str(home), "XDG_CONFIG_HOME": str(home),
                             "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_GLOBAL": str(config),
                             **{name: None for name in RUNNER_VARIABLES},
                             **{name: None for name in passed_git_config(os.environ)}})


def test_the_isolated_git_drops_configuration_the_environment_passes(tmp_path, monkeypatch):
    """A host that passes git configuration through the environment (`GIT_CONFIG_COUNT` with its
    keys and values, or `GIT_CONFIG_PARAMETERS`), such as `safe.bareRepository=explicit`, which
    refuses the contract's bare remotes, reaches no contract run."""
    monkeypatch.setenv("GIT_CONFIG_COUNT", "1")
    monkeypatch.setenv("GIT_CONFIG_KEY_0", "safe.bareRepository")
    monkeypatch.setenv("GIT_CONFIG_VALUE_0", "explicit")
    monkeypatch.setenv("GIT_CONFIG_PARAMETERS", "'safe.bareRepository'='explicit'")
    environment = isolated_git(tmp_path / "home").environment(None)
    assert not [name for name in environment if name.startswith("GIT_CONFIG_")
                and name not in ("GIT_CONFIG_NOSYSTEM", "GIT_CONFIG_GLOBAL")]


@pytest.fixture(params=["fake", "state", "real"])
def door(request, tmp_path: Path):
    """The door's backend for one contract case: the fake in memory, the fake behind a state file
    as the door's variable names it (what a child process gets), or real git."""
    if request.param == "fake":
        backend = fake_git.FakeGit()
    elif request.param == "state":
        backend = git_door.from_environment({git_door.VARIABLE: f"fake:{tmp_path / 'git-door.json'}"})
        assert isinstance(backend, fake_git.StateFile)
    else:
        backend = isolated_git(tmp_path / "home")
    with git_door.use(backend):
        yield request.param


def git(root: Path, *arguments: str) -> str:
    result = git_door.run(*arguments, root=root)
    assert result.returncode == 0, f"git {' '.join(arguments)}: {result.stderr.strip()}"
    return result.stdout.strip()


def commit(root: Path, files: dict[str, str], message: str = "change") -> str:
    for name, text in files.items():
        (root / name).parent.mkdir(parents=True, exist_ok=True)
        (root / name).write_text(text, encoding="utf-8", newline="\n")
    git(root, "add", "-A")
    git(root, "commit", "-q", "-m", message)
    return git(root, "rev-parse", "HEAD")


def project(tmp_path: Path) -> Path:
    root = fake_git.init(tmp_path / "project", "-b", "main")
    assert git_door.set_identity(root, IDENTITY) is None
    return root


# The identity a commit carries


def test_a_commit_and_a_merge_without_an_identity_are_refused(door, tmp_path: Path) -> None:
    root = fake_git.init(tmp_path / "project", "-b", "main")
    (root / "a.txt").write_text("a\n", encoding="utf-8")
    git(root, "add", "-A")
    refused = git_door.run("commit", "-q", "-m", "first", root=root)
    assert refused.returncode != 0 and "identity" in refused.stderr.lower()
    git(root, "-c", f"user.name={IDENTITY[0]}", "-c", f"user.email={IDENTITY[1]}", "commit", "-q", "-m", "first")
    git(root, "switch", "-q", "-c", "side")
    (root / "b.txt").write_text("b\n", encoding="utf-8")
    git(root, "add", "-A")
    git(root, "-c", f"user.name={IDENTITY[0]}", "-c", f"user.email={IDENTITY[1]}", "commit", "-q", "-m", "side")
    git(root, "switch", "-q", "main")
    merged = git_door.run("merge", "-q", "--no-ff", "-m", "merge", "side", root=root)
    assert merged.returncode != 0 and "identity" in merged.stderr.lower()


def test_a_commit_carries_the_identity_the_door_sets_or_the_environment_names(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    commit(root, {"a.txt": "a\n"})
    assert git(root, "log", "-1", "--format=%an <%ae>") == "alice <alice@example.com>"
    (root / "b.txt").write_text("b\n", encoding="utf-8")
    git(root, "add", "-A")
    environment = git_door.identity_environment(("bob", "bob@example.com"))
    assert git_door.run("commit", "-q", "-m", "by bob", root=root, env=environment).returncode == 0
    assert git(root, "log", "-1", "--format=%an <%ae> %cn <%ce>") == "bob <bob@example.com> bob <bob@example.com>"


# Reading a repository


def test_a_tree_has_the_id_git_gives_it_folders_and_their_sort_order_included(door, tmp_path: Path) -> None:
    """The fake gives a tree git's own id, as kern's git fake does, so a verdict a Python script
    records on a tree is the one a Go command reads of the same commit; `sub.txt` sorts before the
    folder `sub`, as git sorts a folder's name with a trailing "/"."""
    root = project(tmp_path)
    commit(root, {"a.txt": "a\n"})
    assert git(root, "rev-parse", "HEAD^{tree}") == "08585692ce06452da6f82ae66b90d98b55536fca"
    commit(root, {"b.txt": "b\n", "sub/c.txt": "c\n", "sub/deep/d.txt": "d\n", "sub.txt": "e\n"})
    assert git(root, "rev-parse", "HEAD^{tree}") == "0ab89b1542097a0abbd3664ae2f4629ff1308b65"


def test_rev_parse_names_commits_trees_branches_and_the_git_directory(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    first = commit(root, {"a.txt": "a\n"})
    assert SHA.fullmatch(first)
    missing = git_door.run("rev-parse", "--verify", "--quiet", "refs/tags/v9^{commit}", root=root)
    assert (missing.returncode, missing.stdout) == (1, "")
    tree = git(root, "rev-parse", "--verify", "--quiet", "HEAD^{tree}")
    second = commit(root, {"b.txt": "b\n"})
    assert git(root, "rev-parse", "HEAD~1") == first and git(root, "rev-parse", "--short=12", second) == second[:12]
    assert git(root, "rev-parse", f"{second}^{{tree}}") != tree
    (root / "b.txt").unlink()
    git(root, "add", "-A")
    git(root, "commit", "-q", "-m", "back")
    assert git(root, "rev-parse", "HEAD^{tree}") == tree, "the same files are the same tree"
    assert git(root, "rev-parse", "--abbrev-ref", "HEAD") == "main" == git(root, "branch", "--show-current")
    common = Path(git(root, "rev-parse", "--git-common-dir"))
    assert (common if common.is_absolute() else root / common).resolve() == (root / ".git").resolve()


def test_show_reads_a_file_at_a_commit_and_refuses_a_missing_one(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    first = commit(root, {"se.toml": "[tests]\n", "dir/b.txt": "b\n"})
    commit(root, {"se.toml": "[project]\n"})
    assert git_door.run("show", f"{first}:se.toml", root=root).stdout == "[tests]\n"
    assert git_door.run("show", "HEAD:dir/b.txt", root=root, binary=True).stdout == b"b\n"
    assert git_door.run("show", "HEAD:none.txt", root=root).returncode != 0


def test_config_sets_and_gets_and_a_missing_key_fails(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    assert git(root, "config", "--get", "user.name") == "alice"
    assert git_door.run("config", "--get", "se.none", root=root).returncode != 0
    assert git_door.run("remote", "get-url", "origin", root=root).returncode != 0
    assert git(root, "remote") == ""
    git(root, "remote", "add", "origin", "https://github.com/alice/project.git")
    assert git(root, "remote", "get-url", "origin") == "https://github.com/alice/project.git"
    assert git(root, "remote") == "origin"


# Branches, merges and the main line


def test_switch_brings_the_branch_files_and_a_no_ff_merge_makes_the_main_line(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    first = commit(root, {"a.txt": "a\n"}, "first landing")
    git(root, "update-ref", "refs/remotes/origin/main", "main")
    git(root, "switch", "-q", "-c", "land/b")
    head = commit(root, {"b.txt": "b\n", "a.txt": "a2\n"}, "land b")
    git(root, "switch", "-q", "main")
    assert (root / "a.txt").read_text(encoding="utf-8") == "a\n" and not (root / "b.txt").exists()
    git(root, "merge", "-q", "--no-ff", "-m", "merge", head)
    assert (root / "b.txt").read_text(encoding="utf-8") == "b\n"
    merge = git(root, "rev-parse", "HEAD")
    assert git(root, "rev-list", "--count", "--first-parent", "main") == "2"
    assert git(root, "rev-list", "--first-parent", "--max-count=5", "main").split() == [merge, first]
    assert git(root, "rev-parse", "refs/remotes/origin/main") == first
    assert git(root, "rev-list", "--count", "HEAD", "--not", "--remotes", "--tags") == "2"


def test_a_conflicting_merge_fails_naming_the_file(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    commit(root, {"a.txt": "a\n"})
    git(root, "switch", "-q", "-c", "side")
    side = commit(root, {"a.txt": "side\n"})
    git(root, "switch", "-q", "main")
    commit(root, {"a.txt": "main\n"})
    conflict = git_door.run("merge", "-q", "-m", "merge", side, root=root)
    assert conflict.returncode != 0 and "a.txt" in conflict.stdout + conflict.stderr
    git(root, "merge", "--abort")



def test_a_merge_takes_a_file_one_side_deleted_and_the_other_left_alone(door, tmp_path: Path) -> None:
    """A file one side deletes and the other leaves as it was is deleted by the merge, without a
    conflict, on either side: a branch that moves a file lands (SE#2236)."""
    root = project(tmp_path)
    commit(root, {"kept.txt": "kept\n", "moved.txt": "moved\n", "ours.txt": "ours\n"})
    git(root, "switch", "-q", "-c", "move")
    git(root, "rm", "-q", "moved.txt")
    side = commit(root, {"there/moved.txt": "moved\n"}, "move it")
    git(root, "switch", "-q", "main")
    git(root, "rm", "-q", "ours.txt")
    commit(root, {"kept.txt": "kept\nmore\n"}, "drop ours")
    git(root, "merge", "-q", "--no-ff", "-m", "merge", side)
    assert sorted(git(root, "ls-files").split()) == ["kept.txt", "there/moved.txt"]
    assert not (root / "moved.txt").exists() and not (root / "ours.txt").exists()

# Remotes


def test_push_fetch_and_ls_remote_against_a_bare_origin(door, tmp_path: Path) -> None:
    origin = fake_git.init(tmp_path / "origin.git", "--bare", "-b", "main")
    root = project(tmp_path)
    git(root, "remote", "add", "origin", str(origin))
    first = commit(root, {"a.txt": "a\n"})
    git(root, "tag", "v1.0.0")
    assert work_tickets.run_git_push(root, ["-q", "origin", "main", "refs/tags/v1.0.0"]).returncode == 0
    listed = git_door.run("ls-remote", "--tags", "--refs", origin.as_uri(), no_prompt=True).stdout
    assert listed.splitlines() == [f"{first}\trefs/tags/v1.0.0"]
    other = project(tmp_path / "other")
    git(other, "remote", "add", "origin", str(origin))
    git(other, "fetch", "-q", "origin", "refs/tags/v1.0.0:refs/tags/v1.0.0")
    assert git(other, "rev-parse", "v1.0.0^{commit}") == first
    commit(other, {"x.txt": "x\n"})
    refused = git_door.push(other, ["-q", "origin", "HEAD:refs/heads/main"])
    assert refused.returncode != 0
    assert work_tickets.push_refusal(refused.stderr + refused.stdout) == ("non-fast-forward", False)


def test_a_clone_has_a_commit_made_upstream_only_once_it_fetches_it(door, tmp_path: Path) -> None:
    origin = fake_git.init(tmp_path / "origin.git", "--bare", "-b", "main")
    root = project(tmp_path)
    git(root, "remote", "add", "origin", str(origin))
    commit(root, {"a.txt": "a\n"})
    git(root, "push", "-q", "origin", "main")
    other = fake_git.clone(origin, tmp_path / "other", "--no-checkout")
    assert not (other / ".git" / "index").exists(), "a clone without checkout has no index yet"
    git(other, "-c", "advice.detachedHead=false", "checkout", "--quiet", "--detach", "origin/main")
    assert (other / ".git" / "index").is_file() and (other / "a.txt").is_file()
    newer = commit(root, {"b.txt": "b\n"})
    git(root, "push", "-q", "origin", "main")
    assert git_door.run("cat-file", "-e", f"{newer}^{{commit}}", root=other).returncode != 0
    git(other, "fetch", "--quiet", "--force", "--prune", "--tags", "origin")
    assert git_door.run("cat-file", "-e", f"{newer}^{{commit}}", root=other).returncode == 0
    git(root, "push", "-q", "origin", f"{newer}:refs/heads/topic")
    git(root, "tag", "v1.0.0", newer)
    git(root, "push", "-q", "origin", "v1.0.0")
    git(other, "fetch", "--quiet", "--force", "--prune", "--tags", "origin")
    assert git(other, "rev-parse", "refs/remotes/origin/topic") == newer
    assert git(other, "tag", "--list", "v*") == "v1.0.0" == git(other, "tag", "--points-at", newer, "--list", "v*")
    assert git(other, "tag", "--points-at", "HEAD", "--list", "v*") == ""
    git(root, "push", "-q", "origin", ":refs/heads/topic")
    git(other, "fetch", "--quiet", "--force", "--prune", "--tags", "origin")
    assert git_door.run("rev-parse", "--verify", "--quiet", "refs/remotes/origin/topic", root=other).returncode != 0
    assert git(other, "rev-list", "--left-right", "--count", f"{newer}...HEAD").split() == ["1", "0"]
    git(other, "remote", "set-url", "origin", str(tmp_path / "elsewhere.git"))
    assert git(other, "remote", "get-url", "origin") == str(tmp_path / "elsewhere.git")
    tagged = fake_git.clone(origin, tmp_path / "tagged", "--branch", "v1.0.0")
    assert git(tagged, "rev-parse", "HEAD") == newer and git(tagged, "branch", "--show-current") == ""
    named = Path(git(tagged, "rev-parse", "--git-dir"))
    assert (named if named.is_absolute() else tagged / named).resolve() == (tagged / ".git").resolve()
    git(origin, "symbolic-ref", "HEAD", "refs/heads/release")
    assert git(origin, "symbolic-ref", "HEAD") == "refs/heads/release"
    assert git_door.run("gc", "-q", "--prune=now", root=origin).returncode == 0
    assert git(origin, "rev-parse", "refs/heads/main") == newer


def test_ls_remote_of_a_missing_remote_fails(door, tmp_path: Path) -> None:
    missing = git_door.run("ls-remote", "--tags", "--refs", (tmp_path / "none.git").as_uri(), no_prompt=True)
    assert missing.returncode != 0 and missing.stdout == ""


def test_clone_brings_the_branches_and_tags_and_checks_out_the_branch_asked(door, tmp_path: Path) -> None:
    origin = fake_git.init(tmp_path / "origin.git", "--bare", "-b", "main")
    empty = fake_git.clone(origin, tmp_path / "empty")
    assert git_door.set_identity(empty, IDENTITY) is None
    first = commit(empty, {"a.txt": "a\n"})
    git(empty, "push", "-q", "origin", "main")
    assert git(empty, "rev-parse", "refs/remotes/origin/main") == first, "a push moves the tracking ref"
    git(empty, "switch", "-q", "-c", "feat/x")
    feature = commit(empty, {"b.txt": "b\n"})
    git(empty, "tag", "v1.0.0")
    git(empty, "push", "-q", "origin", "feat/x", "refs/tags/v1.0.0")
    clone = fake_git.clone(origin, tmp_path / "clone", "-b", "main")
    assert (clone / "a.txt").read_text(encoding="utf-8") == "a\n" and not (clone / "b.txt").exists()
    assert git(clone, "rev-parse", "--abbrev-ref", "HEAD") == "main"
    assert git(clone, "rev-parse", "refs/remotes/origin/feat/x") == feature
    assert git(clone, "rev-parse", "v1.0.0^{commit}") == feature
    git(clone, "fetch", "-q", "origin", "+refs/heads/feat/x:refs/remotes/origin/feat/x")
    assert git_door.run("clone", "-q", str(tmp_path / "none.git"), str(tmp_path / "nothing")).returncode != 0


def test_log_formats_the_dates_subjects_and_changed_paths(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    when = {"GIT_AUTHOR_DATE": "2026-11-02T10:00:00Z", "GIT_COMMITTER_DATE": "2026-11-02T10:00:00+00:00"}
    commit(root, {"a.txt": "a\n", "b.txt": "b\n"}, "first")
    (root / "a.txt").write_text("a2\n", encoding="utf-8")
    git(root, "add", "-A")
    environment = {**git_door.identity_environment(IDENTITY), **when}
    assert git_door.run("commit", "-q", "-m", "second", root=root, env=environment).returncode == 0
    second = git(root, "rev-parse", "HEAD")
    sha, date, subject = git(root, "log", "-1", "--format=%H%x09%cI%x09%s").split("\t")
    # git prints a UTC %cI as +00:00 (2.43) or Z (2.56.1, CI's runner): the instant is the contract.
    when = datetime.fromisoformat(date.replace("Z", "+00:00"))
    assert (sha, when, subject) == (second, datetime(2026, 11, 2, 10, tzinfo=timezone.utc), "second")
    assert git(root, "log", "--first-parent", "--format=%s", "HEAD").splitlines() == ["second", "first"]
    names = git_door.run("log", "--format=%x00%ct", "--name-only", "HEAD", root=root).stdout
    assert names.startswith("\0" + "1793613600\n\na.txt\n\0"), names
    assert names.endswith("\n\na.txt\nb.txt\n")


def test_cat_file_merge_base_and_diff_compare_two_commits(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    base = commit(root, {"a.txt": "a\n", "gone.txt": "g\n"})
    assert git_door.run("cat-file", "-e", f"{base}^{{commit}}", root=root).returncode == 0
    assert git_door.run("cat-file", "-e", f"{'0' * 40}^{{commit}}", root=root).returncode != 0
    git(root, "switch", "-q", "-c", "feat/x")
    (root / "gone.txt").unlink()
    head = commit(root, {"a.txt": "a2\n", "new.py": "def feature():\n    return 42\n"})
    git(root, "switch", "-q", "main")
    commit(root, {"main.txt": "m\n"})
    assert git(root, "merge-base", "main", head) == base
    diff = git(root, "diff", f"{base}..{head}").splitlines()
    assert [line for line in diff if line.startswith("diff --git")] == [
        "diff --git a/a.txt b/a.txt", "diff --git a/gone.txt b/gone.txt", "diff --git a/new.py b/new.py"]
    assert {"-a", "+a2", "-g", "+    return 42", "--- /dev/null", "+++ /dev/null"} <= set(diff)


def test_output_and_blobs_answer_or_raise_the_callers_error(door, tmp_path: Path) -> None:
    """`output` is a command's stdout, raising the caller's own error type on a failure, naming
    the command; `blobs` reads blobs in one batch, in their order; `same_commit` compares
    abbreviated names."""
    root = project(tmp_path)
    commit(root, {"a.txt": "first\n", "b.txt": "second\n"})
    staged = {line.split("\t")[1]: line.split()[1] for line in git(root, "ls-files", "-s").splitlines()}
    ids = [staged["b.txt"], staged["a.txt"]]
    assert git_door.blobs(root, ids) == [b"second\n", b"first\n"] and git_door.blobs(root, []) == []
    assert git_door.output("rev-parse", "HEAD", root=root, binary=False).strip() == git(root, "rev-parse", "HEAD")
    with pytest.raises(LookupError, match=r"git show HEAD:gone\.txt failed in .*: \S"):
        git_door.output("show", "HEAD:gone.txt", root=root, error=LookupError)
    assert git_door.same_commit(ids[0][:7], ids[0]) and not git_door.same_commit("", ids[0])


def test_ls_files_status_and_archive_read_the_tracked_files(door, tmp_path: Path) -> None:
    import io
    import tarfile
    root = project(tmp_path)
    first = commit(root, {"a.txt": "a\n", "kern/x.go": "package x\n", "kern/t/y.go": "package y\n"})
    assert git_door.run("ls-files", "-z", root=root).stdout.split("\0") == ["a.txt", "kern/t/y.go", "kern/x.go", ""]
    assert git(root, "status", "--porcelain") == ""
    (root / "a.txt").write_text("changed\n", encoding="utf-8")
    (root / "new.txt").write_text("new\n", encoding="utf-8")
    assert git_door.run("status", "--porcelain", root=root).stdout.splitlines() == [" M a.txt", "?? new.txt"]
    (root / "kern" / "t" / "new.go").write_text("package t\n", encoding="utf-8")
    (root / ".gitignore").write_text("*.log\n", encoding="utf-8")
    (root / "kern" / "out.log").write_text("log\n", encoding="utf-8")
    others = ("ls-files", "--others", "--exclude-standard")
    assert git(root, *others).splitlines() == [".gitignore", "kern/t/new.go", "new.txt"]
    assert git(root / "kern", *others).splitlines() == ["t/new.go"]
    assert git(root / "kern", *others, "--full-name", "--", "t").splitlines() == ["kern/t/new.go"]
    assert git(root, *others, "--", "kern/x.go") == ""
    archive = git_door.run("archive", "--format=tar", first, "kern", root=root, binary=True).stdout
    with tarfile.open(fileobj=io.BytesIO(archive)) as tar:
        files = {member.name: tar.extractfile(member).read() for member in tar.getmembers() if member.isfile()}
    assert files == {"kern/x.go": b"package x\n", "kern/t/y.go": b"package y\n"}


def test_show_prefix_and_a_diff_against_a_commit_read_the_working_tree(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    first = commit(root, {"a.txt": "a\n", "b.txt": "b\n", "kern/x.go": "package x\n"})
    assert git_door.run("rev-parse", "--show-prefix", root=root).stdout == "\n"
    assert git_door.run("rev-parse", "--show-prefix", root=root / "kern").stdout == "kern/\n"
    (root / "a.txt").write_text("changed\n", encoding="utf-8")
    (root / "b.txt").unlink()
    (root / "kern" / "staged.go").write_text("package x\n", encoding="utf-8")
    git(root, "add", "kern/staged.go")
    (root / "new.txt").write_text("untracked\n", encoding="utf-8")
    edited = ("diff", "--name-only", "--no-renames")
    assert git(root, *edited, "HEAD").splitlines() == ["a.txt", "b.txt", "kern/staged.go"]
    assert git(root / "kern", *edited, first).splitlines() == ["a.txt", "b.txt", "kern/staged.go"]


def test_checkout_detach_and_reset_hard_move_head_and_the_files_to_a_commit(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    first = commit(root, {"a.txt": "a\n"})
    second = commit(root, {"a.txt": "a2\n", "b.txt": "b\n"})
    git(root, "-c", "advice.detachedHead=false", "checkout", "--quiet", "--detach", first)
    assert git(root, "rev-parse", "HEAD") == first and git(root, "branch", "--show-current") == ""
    assert (root / "a.txt").read_text(encoding="utf-8") == "a\n" and not (root / "b.txt").exists()
    assert git(root, "rev-parse", "main") == second, "a detached checkout leaves the branch"
    git(root, "switch", "-q", "main")
    (root / "a.txt").write_text("changed\n", encoding="utf-8")
    git(root, "reset", "-q", "--hard", first)
    assert git(root, "rev-parse", "main") == first and git(root, "status", "--porcelain") == ""
    assert (root / "a.txt").read_text(encoding="utf-8") == "a\n" and not (root / "b.txt").exists()
    git(root, "reset", "-q", "--hard", second)
    assert git(root, "rev-parse", "HEAD") == second and (root / "b.txt").is_file()


def test_commit_all_takes_the_tracked_files_and_leaves_new_ones(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    commit(root, {"a.txt": "a\n", "b.txt": "b\n"})
    (root / "a.txt").write_text("a2\n", encoding="utf-8", newline="\n")
    (root / "b.txt").unlink()
    (root / "new.txt").write_text("new\n", encoding="utf-8")
    git(root, "commit", "-qam", "all")
    assert git_door.run("show", "HEAD:a.txt", root=root).stdout == "a2\n"
    assert git_door.run("show", "HEAD:b.txt", root=root).returncode != 0
    assert git_door.run("show", "HEAD:new.txt", root=root).returncode != 0
    assert git(root, "status", "--porcelain") == "?? new.txt"


def test_init_without_a_path_makes_the_working_directory_a_repository(door, tmp_path: Path) -> None:
    place = tmp_path / "app"
    place.mkdir()
    assert git_door.run("init", "-q", "-b", "main", cwd=place).returncode == 0
    assert git_door.run("config", "user.name", IDENTITY[0], cwd=place).returncode == 0
    assert git_door.run("branch", "--show-current", cwd=place).stdout.strip() == "main"


# Worktrees, branches and the landing guard's reads


def test_checkout_and_switch_start_a_branch_at_a_commit_and_rm_and_add_stage_paths(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    first = commit(root, {"a.txt": "a\n", "b.txt": "b\n"})
    commit(root, {"a.txt": "a2\n"})
    git(root, "checkout", "-q", "-b", "old", first)
    assert (root / "a.txt").read_text(encoding="utf-8") == "a\n" and git(root, "branch", "--show-current") == "old"
    git(root, "checkout", "-q", "main")
    assert (root / "a.txt").read_text(encoding="utf-8") == "a2\n"
    git(root, "switch", "-q", "-c", "older", first)
    assert git(root, "rev-parse", "HEAD") == first
    assert git_door.run("checkout", "-q", "-b", "old", root=root).returncode != 0, "the branch exists"
    git(root, "rm", "-q", "b.txt")
    assert not (root / "b.txt").exists()
    (root / "a.txt").write_text("staged\n", encoding="utf-8")
    (root / "c.txt").write_text("not staged\n", encoding="utf-8")
    git(root, "add", "a.txt")
    assert git_door.run("status", "--porcelain", root=root).stdout.splitlines() == ["M  a.txt", "D  b.txt", "?? c.txt"]
    assert git_door.run("status", "--porcelain=v1", "-z", "--untracked-files=no", root=root).stdout == "M  a.txt\0D  b.txt\0"
    assert git_door.run("rm", "-q", "none.txt", root=root).returncode != 0


def test_a_worktree_shares_the_branches_and_is_listed_until_it_is_removed(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    base = commit(root, {"a.txt": "a\n"})
    worker = tmp_path / "worker"
    git(root, "worktree", "add", "-q", "-b", "worker", str(worker))
    assert (worker / ".git").is_file() and (worker / "a.txt").read_text(encoding="utf-8") == "a\n"
    assert git(worker, "rev-parse", "--show-toplevel") == worker.resolve().as_posix()
    common = Path(git(worker, "rev-parse", "--git-common-dir"))
    assert (common if common.is_absolute() else worker / common).resolve() == (root / ".git").resolve()
    head = commit(worker, {"b.txt": "b\n"})
    assert git(root, "rev-parse", "worker") == head, "a worktree's commit moves the shared branch"
    detached = tmp_path / "detached"
    git(root, "worktree", "add", "-q", "--detach", str(detached), base)
    listing = git(root, "worktree", "list", "--porcelain").split("\n\n")
    entries = [dict(line.partition(" ")[::2] for line in entry.splitlines()) for entry in listing]
    assert Path(entries[0]["worktree"]).resolve() == root.resolve(), "the main worktree first"
    by_path = {Path(entry["worktree"]).resolve(): entry for entry in entries}
    assert set(by_path) == {root.resolve(), worker.resolve(), detached.resolve()}
    assert by_path[root.resolve()]["branch"] == "refs/heads/main"
    assert (by_path[worker.resolve()]["branch"], by_path[worker.resolve()]["HEAD"]) == ("refs/heads/worker", head)
    assert "branch" not in by_path[detached.resolve()] and "detached" in by_path[detached.resolve()]
    assert by_path[detached.resolve()]["HEAD"] == base
    assert git_door.run("branch", "-D", "worker", root=root).returncode != 0, "a worktree has it out"
    (worker / "untracked.txt").write_text("u\n", encoding="utf-8")
    assert git_door.run("worktree", "remove", str(worker), root=root).returncode != 0, "untracked files"
    git(root, "worktree", "remove", "--force", str(worker))
    git(root, "worktree", "remove", str(detached))
    assert not worker.exists() and not detached.exists()
    assert len(git(root, "worktree", "list", "--porcelain").split("\n\n")) == 1
    git(root, "branch", "-D", "worker")
    assert git_door.run("rev-parse", "--verify", "--quiet", "refs/heads/worker", root=root).returncode != 0


def test_a_three_dot_diff_names_the_branch_changes_since_the_merge_base(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    base = commit(root, {"keep.txt": "same\n", "move.txt": "moved unchanged\n", "drop.txt": "d\n", "edit.txt": "e\n"})
    git(root, "switch", "-q", "-c", "feat/x")
    (root / "move.txt").rename(root / "moved.txt")
    (root / "drop.txt").unlink()
    commit(root, {"edit.txt": "e2\n", "add.txt": "new\n"})
    git(root, "switch", "-q", "main")
    commit(root, {"keep.txt": "main changed it\n"})
    assert git_door.run("merge-base", "--is-ancestor", base, "feat/x", root=root).returncode == 0
    assert git_door.run("merge-base", "--is-ancestor", "feat/x", "main", root=root).returncode == 1
    fields = git_door.run("diff", "--name-status", "-z", "main...feat/x", root=root).stdout.split("\0")
    assert fields == ["A", "add.txt", "D", "drop.txt", "M", "edit.txt", "R100", "move.txt", "moved.txt", ""]
    lines = git(root, "diff", "--unified=0", "main...feat/x").splitlines()
    assert {"-e", "+e2", "-d", "+new"} <= set(lines) and "keep.txt" not in "\n".join(lines)
    assert not [line for line in lines if line[:1] == " "], "no context lines"


def test_a_merge_takes_both_sides_line_changes_and_lists_a_conflict_until_aborted(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    commit(root, {"guide.md": "First.\nMiddle one.\nMiddle two.\nLast.\n", "other.txt": "o\n"})
    git(root, "switch", "-q", "-c", "side")
    side = commit(root, {"guide.md": "First, reworded.\nMiddle one.\nMiddle two.\nLast.\n", "other.txt": "side\n"})
    git(root, "switch", "-q", "main")
    commit(root, {"guide.md": "First.\nMiddle one.\nMiddle two.\nLast, as main has it.\n"})
    git(root, "merge", "-q", "--no-ff", "-m", "Title", "-m", "Body.", side)
    assert (root / "guide.md").read_text(encoding="utf-8") == "First, reworded.\nMiddle one.\nMiddle two.\nLast, as main has it.\n"
    assert git(root, "log", "-1", "--format=%B") == "Title\n\nBody."
    git(root, "switch", "-q", "-c", "again")
    again = commit(root, {"other.txt": "again\n"})
    git(root, "switch", "-q", "main")
    commit(root, {"other.txt": "main\n"})
    assert git_door.run("merge", "-q", "-m", "merge", again, root=root).returncode != 0
    assert git(root, "diff", "--name-only", "--diff-filter=U") == "other.txt"
    git(root, "merge", "--abort")
    assert git(root, "diff", "--name-only", "--diff-filter=U") == ""
    assert (root / "other.txt").read_text(encoding="utf-8") == "main\n"


def test_a_merge_keeps_our_side_of_a_generated_file_once_its_driver_is_set_where_missing(
        door, tmp_path: Path) -> None:
    """Two branches that both regenerate a case file conflict on it in a checkout without the merge
    driver's config, as one restored from a cloud snapshot; `install_driver`, which sync and so
    integrate run, sets it, and the same merge keeps our side for the merge's commit hooks to
    regenerate (scripts/generated.py "The merge"). A driver already set stays."""
    import generated

    case = "components/template/testdata/cases/work.json"
    root = project(tmp_path)
    commit(root, {".gitattributes": f"/components/template/testdata/cases/*.json merge={generated.DRIVER}\n",
                  case: '{"version": "1.3.0"}\n'})
    git(root, "switch", "-q", "-c", "side")
    side = commit(root, {case: '{"version": "1.3.1"}\n'})
    git(root, "switch", "-q", "main")
    commit(root, {case: '{"version": "1.4.0"}\n'})
    assert git_door.run("config", "--get", f"merge.{generated.DRIVER}.driver", root=root).returncode != 0
    assert git_door.run("merge", "-q", "--no-ff", "-m", "merge", side, root=root).returncode != 0
    assert git(root, "diff", "--name-only", "--diff-filter=U") == case
    git(root, "merge", "--abort")
    assert generated.install_driver(root) is True
    assert generated.install_driver(root) is False, "a set driver stays"
    git(root, "merge", "-q", "--no-ff", "-m", "merge", side)
    assert git(root, "diff", "--name-only", "--diff-filter=U") == ""
    assert (root / case).read_text(encoding="utf-8") == '{"version": "1.4.0"}\n'
    git(root, "config", f"merge.{generated.DRIVER}.driver", "custom")
    assert generated.install_driver(root) is False
    assert git(root, "config", "--get", f"merge.{generated.DRIVER}.driver") == "custom"
    assert generated.install_driver(root, replace=True) is True
    assert git(root, "config", "--get", f"merge.{generated.DRIVER}.driver") == generated.DRIVER_COMMAND


def test_update_ref_moves_and_deletes_a_ref_only_from_the_old_value_named(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    first = commit(root, {"a.txt": "a\n"})
    second = commit(root, {"a.txt": "a2\n"})
    zero = "0" * 40
    git(root, "update-ref", "refs/heads/next", first, zero)
    assert git_door.run("update-ref", "refs/heads/next", second, zero, root=root).returncode != 0, "it exists"
    assert git_door.run("update-ref", "refs/heads/next", second, second, root=root).returncode != 0, "not there"
    git(root, "update-ref", "refs/heads/next", second, first)
    assert git(root, "rev-parse", "refs/heads/next") == second
    git(root, "update-ref", "refs/heads/next", zero, second)
    assert git_door.run("rev-parse", "--verify", "--quiet", "refs/heads/next", root=root).returncode != 0


def test_ls_remote_reads_a_named_remote_by_pattern(door, tmp_path: Path) -> None:
    origin = fake_git.init(tmp_path / "origin.git", "--bare", "-b", "main")
    root = project(tmp_path)
    git(root, "remote", "add", "origin", str(origin))
    first = commit(root, {"a.txt": "a\n"})
    git(root, "tag", "v1")
    git(root, "push", "-q", "origin", "main", f"{first}:refs/heads/feat/main", "refs/tags/v1")
    assert git(root, "ls-remote", "origin", "refs/heads/main").splitlines() == [f"{first}\trefs/heads/main"]
    assert git(root, "ls-remote", "--heads", "origin", "main").splitlines() == [
        f"{first}\trefs/heads/feat/main", f"{first}\trefs/heads/main"]
    assert git(root, "ls-remote", "--heads", "origin", "none") == ""


def test_check_ignore_and_add_follow_the_root_gitignore(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    (root / ".gitignore").write_text("/.se/\nbuild/\n*.pyc\n", encoding="utf-8")
    for name in (".se/work/notes/private.txt", "src/build/out.txt", "src/x.pyc", "src/x.py", "build.txt"):
        (root / name).parent.mkdir(parents=True, exist_ok=True)
        (root / name).write_text("x\n", encoding="utf-8")
    for name in (".se/work/notes/private.txt", "src/build/out.txt", "src/x.pyc"):
        assert git_door.run("check-ignore", "-q", name, root=root).returncode == 0, name
    for name in ("src/x.py", "build.txt"):
        assert git_door.run("check-ignore", "-q", name, root=root).returncode == 1, name
    git(root, "add", "-A")
    assert git_door.run("ls-files", "-z", root=root).stdout.split("\0") == [".gitignore", "build.txt", "src/x.py", ""]


# What `integrate`, `sync` and `start` ask of git (tests/test_work_ticket_issues.py)


def test_log_and_rev_list_leave_out_excluded_revisions_and_merges(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    base = commit(root, {"a.txt": "a\n"}, "base")
    git(root, "switch", "-q", "-c", "side")
    side = commit(root, {"b.txt": "b\n"}, "side work")
    git(root, "switch", "-q", "main")
    ahead = commit(root, {"c.txt": "c\n"}, "main work")
    git(root, "switch", "-q", "side")
    git(root, "merge", "-q", "--no-edit", "main")
    merge = git(root, "rev-parse", "HEAD")
    late = commit(root, {"d.txt": "d\n"}, "late work")
    assert git(root, "log", "--no-merges", "--format=%h %s", "side", f"^{side}", "^main").splitlines() == [
        f"{late[:7]} late work"]
    assert git(root, "log", "--format=%s", f"{side}..side").splitlines()[-1] == "main work"
    assert set(git(root, "rev-list", f"{base}..side").split()) == {side, ahead, merge, late}
    parents = dict(line.split(" ", 1) for line in git(root, "rev-list", "--parents", "-1", merge).splitlines())
    assert set(parents[merge].split()) == {side, ahead}
    assert git(root, "rev-list", "--first-parent", "--reverse", "side").split() == [base, side, merge, late]
    assert git_door.run("log", "-1", "--format=%H%x00%s%x1e", late, root=root).stdout == f"{late}\0late work\x1e\n"
    shown = git(root, "show", "-s", "--format=%B%x00%an%x00%ce", late).split("\0")
    assert [shown[0].strip(), *shown[1:]] == ["late work", IDENTITY[0], IDENTITY[1]]


def test_merge_base_of_several_commits_and_a_fast_forward_only_merge(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    base = commit(root, {"a.txt": "a\n"})
    git(root, "branch", "one")
    git(root, "branch", "stale", base)
    middle = commit(root, {"b.txt": "b\n"})
    git(root, "switch", "-q", "-c", "two")
    commit(root, {"c.txt": "c\n"})
    git(root, "switch", "-q", "main")
    tip = commit(root, {"d.txt": "d\n"})
    assert git(root, "merge-base", "HEAD", "one") == base
    assert git(root, "merge-base", "HEAD", "one", "two") == middle, "the base of HEAD and a merge of both"
    assert git(root, "rev-parse", "stale") == base
    assert git_door.run("branch", "stale", root=root).returncode != 0, "it exists"
    git(root, "switch", "-q", "one")
    assert git_door.run("merge", "-q", "--ff-only", "two", root=root).returncode == 0
    assert git_door.run("merge", "-q", "--ff-only", tip, root=root).returncode != 0, "diverged"
    assert git(root, "rev-parse", "HEAD") == git(root, "rev-parse", "two")


def test_a_merge_keeps_an_uncommitted_change_it_does_not_touch_and_refuses_one_it_does(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    commit(root, {"a.txt": "a\n", "b.txt": "b\n"})
    git(root, "switch", "-q", "-c", "side")
    side = commit(root, {"a.txt": "a2\n"})
    git(root, "switch", "-q", "main")
    (root / "b.txt").write_text("local\n", encoding="utf-8")
    git(root, "merge", "-q", "--ff-only", side)
    assert (root / "a.txt").read_text(encoding="utf-8") == "a2\n"
    assert (root / "b.txt").read_text(encoding="utf-8") == "local\n"
    git(root, "checkout", "HEAD", "--", "b.txt")
    assert (root / "b.txt").read_text(encoding="utf-8") == "b\n" and git(root, "status", "--porcelain") == ""
    git(root, "switch", "-q", "-c", "other", "HEAD~1")
    git(root, "switch", "-q", "-C", "other", side)
    newer = commit(root, {"a.txt": "a3\n"})
    git(root, "switch", "-q", "main")
    (root / "a.txt").write_text("mine\n", encoding="utf-8")
    assert git_door.run("merge", "-q", newer, root=root).returncode != 0
    assert (root / "a.txt").read_text(encoding="utf-8") == "mine\n" and git(root, "rev-parse", "HEAD") == side


def test_push_under_an_empty_lease_creates_a_branch_only_where_it_does_not_exist(door, tmp_path: Path) -> None:
    origin = fake_git.init(tmp_path / "origin.git", "--bare", "-b", "main")
    root = project(tmp_path)
    git(root, "remote", "add", "origin", str(origin))
    first = commit(root, {"a.txt": "a\n"})
    second = commit(root, {"a.txt": "a2\n"})
    created = git(root, "push", "--porcelain", "--force-with-lease=refs/heads/claimed:", "origin",
                  f"{first}:refs/heads/claimed")
    assert [line.split("\t")[0] for line in created.splitlines() if "\t" in line] == ["*"]
    assert git(origin, "rev-parse", "refs/heads/claimed") == first
    again = git_door.run("push", "--force-with-lease=refs/heads/claimed:", "origin",
                         f"{second}:refs/heads/claimed", root=root)
    assert again.returncode != 0 and git(origin, "rev-parse", "refs/heads/claimed") == first
    # The same commit again is up to date, which git judges before the lease: it passes, unchanged.
    same = git(root, "push", "--porcelain", "--force-with-lease=refs/heads/claimed:", "origin",
               f"{first}:refs/heads/claimed")
    assert [line.split("\t")[0] for line in same.splitlines() if "\t" in line] == ["="]


def test_push_deletes_a_branch_under_a_lease_and_a_declining_remote_keeps_it(door, tmp_path: Path) -> None:
    origin = fake_git.init(tmp_path / "origin.git", "--bare", "-b", "main")
    root = project(tmp_path)
    git(root, "remote", "add", "origin", str(origin))
    first = commit(root, {"a.txt": "a\n"})
    second = commit(root, {"a.txt": "a2\n"})
    git(root, "push", "-q", "origin", "main", f"{first}:refs/heads/done", f"{first}:refs/heads/kept")
    stale = git_door.run("push", f"--force-with-lease=refs/heads/done:{second}", "origin", ":refs/heads/done", root=root)
    assert stale.returncode != 0 and git(origin, "rev-parse", "refs/heads/done") == first
    git(root, "push", "-q", f"--force-with-lease=refs/heads/done:{first}", "origin", ":refs/heads/done")
    assert git_door.run("show-ref", "--verify", "--quiet", "refs/heads/done", root=origin).returncode == 1
    assert git_door.run("show-ref", "--verify", "refs/heads/done", root=origin).returncode == 128
    assert git(origin, "show-ref", "--verify", "refs/heads/kept") == f"{first} refs/heads/kept"
    hook = origin / "hooks" / "pre-receive"
    hook.parent.mkdir(exist_ok=True)
    hook.write_text("#!/bin/sh\necho 'deletion refused' >&2\nexit 1\n", encoding="utf-8", newline="\n")
    hook.chmod(0o755)
    if isinstance(git_door.BACKEND, fake_git.FakeGit):
        git_door.BACKEND.declining[origin.resolve()] = "deletion refused"
    elif isinstance(git_door.BACKEND, fake_git.StateFile):
        with git_door.BACKEND.edit() as fake:
            fake.declining[origin.resolve()] = "deletion refused"
    declined = git_door.run("push", "origin", ":refs/heads/kept", root=root)
    assert declined.returncode != 0 and "pre-receive hook declined" in declined.stderr
    assert git(origin, "rev-parse", "refs/heads/kept") == first


def test_fetch_mirrors_the_remote_branches_with_prune_and_pull_merges_one(door, tmp_path: Path) -> None:
    origin = fake_git.init(tmp_path / "origin.git", "--bare", "-b", "main")
    root = project(tmp_path)
    git(root, "remote", "add", "origin", str(origin))
    first = commit(root, {"a.txt": "a\n"})
    git(root, "push", "-q", "origin", "main", f"{first}:refs/heads/gone")
    git(root, "fetch", "-q", "--prune", "origin", "+refs/heads/*:refs/remotes/origin/*")
    assert git(root, "rev-parse", "refs/remotes/origin/gone") == first
    git(root, "push", "-q", "origin", ":refs/heads/gone")
    git(root, "update-ref", "refs/remotes/origin/gone", first)
    git(root, "fetch", "-q", "--prune", "origin", "+refs/heads/*:refs/remotes/origin/*")
    assert git_door.run("rev-parse", "--verify", "--quiet", "refs/remotes/origin/gone", root=root).returncode != 0
    other = fake_git.clone(origin, tmp_path / "other")
    assert git_door.set_identity(other, IDENTITY) is None
    newer = commit(other, {"b.txt": "b\n"})
    git(other, "push", "-q", "origin", "main")
    git(root, "pull", "-q", "--ff-only", "origin", "main")
    assert git(root, "rev-parse", "HEAD") == newer and (root / "b.txt").is_file()


def test_commit_tree_for_each_ref_and_plain_worktree_list(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    first = commit(root, {"a.txt": "a\n"})
    second = commit(root, {"a.txt": "a2\n"})
    env = git_door.identity_environment(("bob", "bob@example.com"))
    made = git_door.run("commit-tree", f"{second}^{{tree}}", "-p", first, "-m", "Title", "-m", "Body.",
                        root=root, env=env)
    squash = made.stdout.strip()
    assert made.returncode == 0 and SHA.fullmatch(squash) and git(root, "rev-parse", "HEAD") == second
    assert git(root, "log", "-1", "--format=%P|%B|%an", squash) == f"{first}|Title\n\nBody.\n|bob"
    assert git(root, "rev-parse", f"{squash}^{{tree}}") == git(root, "rev-parse", f"{second}^{{tree}}")
    assert git_door.run("cat-file", "-e", f"{squash}:a.txt", root=root).returncode == 0
    assert git_door.run("cat-file", "-e", f"{squash}:none.txt", root=root).returncode != 0
    git(root, "update-ref", "refs/remotes/origin/feat/x", squash)
    git(root, "update-ref", "refs/remotes/origin/main", first)
    listed = git(root, "for-each-ref", "--format=%(refname:lstrip=3)%09%(committerdate:iso-strict)",
                 "refs/remotes/origin/").splitlines()
    assert [line.split("\t")[0] for line in listed] == ["feat/x", "main"]
    assert all(datetime.fromisoformat(line.split("\t")[1]).tzinfo for line in listed)
    git(root, "worktree", "add", "-q", "-b", "worker", str(tmp_path / "worker"))
    lines = git(root, "worktree", "list").splitlines()
    assert len(lines) == 2 and Path(lines[1].split()[0]).resolve() == (tmp_path / "worker").resolve()
    assert lines[1].split()[1] == second[:len(lines[1].split()[1])] and lines[1].endswith("[worker]")


# What releases and their workflow ask of git (tests/test_releases.py)


def test_a_second_merge_of_a_branch_merges_from_its_last_merged_tip(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    commit(root, {"a.txt": "a\n"})
    git(root, "switch", "-q", "-c", "side")
    first = commit(root, {"side.txt": "one\n"})
    git(root, "switch", "-q", "main")
    git(root, "merge", "-q", "--no-ff", "-m", "merge one", "side")
    git(root, "switch", "-q", "side")
    commit(root, {"side.txt": "two\n"})
    git(root, "switch", "-q", "main")
    assert git(root, "merge-base", "main", "side") == first
    git(root, "merge", "-q", "--no-ff", "-m", "merge two", "side")
    assert (root / "side.txt").read_text(encoding="utf-8") == "two\n"


def test_commit_amend_replaces_head_on_its_parents(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    first = commit(root, {"a.txt": "a\n"})
    second = commit(root, {"a.txt": "a2\n"}, "old message")
    git(root, "commit", "-q", "--amend", "-m", "new message")
    amended = git(root, "rev-parse", "HEAD")
    assert amended != second
    assert git(root, "log", "-1", "--format=%P|%s", amended) == f"{first}|new message"
    assert git(root, "rev-parse", f"{amended}^{{tree}}") == git(root, "rev-parse", f"{second}^{{tree}}")


def test_a_tag_moves_only_with_force_locally_and_on_the_remote(door, tmp_path: Path) -> None:
    origin = fake_git.init(tmp_path / "origin.git", "--bare", "-b", "main")
    root = project(tmp_path)
    git(root, "remote", "add", "origin", str(origin))
    first = commit(root, {"a.txt": "a\n"})
    second = commit(root, {"a.txt": "a2\n"})
    git(root, "tag", "v1", first)
    assert git_door.run("tag", "v1", second, root=root).returncode != 0
    assert git(root, "rev-parse", "v1^{commit}") == first
    git(root, "push", "-q", "origin", "main", "refs/tags/v1")
    git(root, "tag", "--force", "v1", second)
    assert git(root, "rev-parse", "v1^{commit}") == second
    assert git_door.run("push", "origin", "refs/tags/v1", root=root).returncode != 0
    assert git(origin, "rev-parse", "v1^{commit}") == first
    git(root, "push", "-q", "origin", "+refs/tags/v1")
    assert git(origin, "rev-parse", "v1^{commit}") == second
    git(root, "tag", "-d", "v1")
    assert git(root, "tag", "--list") == ""
    assert git_door.run("tag", "-d", "v1", root=root).returncode != 0
    git(root, "branch", "-q", "gone")
    git(root, "branch", "-q", "-D", "gone")
    assert git_door.run("show-ref", "--verify", "--quiet", "refs/heads/gone", root=root).returncode == 1
    listed = git(origin, "for-each-ref", "--format=%(refname:strip=2) %(objectname) %(*objectname)", "refs/tags")
    assert listed.split() == ["v1", second], "a lightweight tag peels to nothing"


def test_log_with_a_path_lists_the_main_line_commits_that_change_it_oldest_first(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    created = commit(root, {"se.toml": "1\n", "a.txt": "a\n"})
    commit(root, {"a.txt": "a2\n"})
    git(root, "switch", "-q", "-c", "side")
    commit(root, {"se.toml": "2\n"})
    git(root, "switch", "-q", "main")
    git(root, "merge", "-q", "--no-ff", "-m", "merge side", "side")
    merge = git(root, "rev-parse", "HEAD")
    commit(root, {"a.txt": "a3\n"})
    changed = commit(root, {"se.toml": "3\n"})
    assert git(root, "log", "--first-parent", "--reverse", "--format=%H", "HEAD", "--", "se.toml").split() == [
        created, merge, changed]


def test_an_orphan_branch_starts_without_files_or_parents_and_takes_another_branch_files(
        door, tmp_path: Path) -> None:
    root = project(tmp_path)
    commit(root, {"a.txt": "a\n", "sub/b.txt": "b\n"})
    git(root, "switch", "-q", "--orphan", "fresh")
    assert not (root / "a.txt").exists() and git(root, "status", "--porcelain", "--untracked-files=no") == ""
    alone = commit(root, {"go.mod": "go\n"})
    assert git(root, "log", "-1", "--format=%P", alone) == ""
    git(root, "rm", "-q", "go.mod")
    git(root, "checkout", "-q", "main", "--", ".")
    assert (root / "sub" / "b.txt").read_text(encoding="utf-8") == "b\n"
    joined = commit(root, {})
    assert git(root, "rev-parse", f"{joined}^{{tree}}") == git(root, "rev-parse", "main^{tree}")


# What the history rewrite asks of git (components/public-check rewrite.go): its checks of a clone,
# and the commits and tags it writes, which only real git writes


def test_rev_parse_names_a_bare_repository_and_a_checkout(door, tmp_path: Path) -> None:
    origin = fake_git.init(tmp_path / "origin.git", "--bare")
    root = project(tmp_path)
    assert git(origin, "rev-parse", "--is-bare-repository") == "true"
    assert git(root, "rev-parse", "--is-bare-repository") == "false"



CLAUDE = ("Claude", "noreply" + "@anthropic.com")
WEB_FLOW = ("GitHub", "noreply" + "@github.com")
OWNER = ("mb", "mb")
ALICE = ("alice", "alice" + "@corp.example.org")
ACCOUNT = ("alice", "1+alice" + "@users.noreply.github.com")


def written_by(author: tuple[str, str], committer: tuple[str, str]) -> dict[str, str]:
    """The environment of a commit by `author`, committed by `committer`."""
    return {**git_door.identity_environment(author), "GIT_COMMITTER_NAME": committer[0],
            "GIT_COMMITTER_EMAIL": committer[1]}


def history_commit(root: Path, name: str, message: str, author=OWNER, committer=OWNER) -> str:
    """Commit the file `name`, written with its name where it is missing."""
    if not (root / name).exists():
        (root / name).write_text(f"{name}\n", encoding="utf-8")
    git(root, "add", name)
    assert git_door.run("commit", "-q", "-m", message, root=root, env=written_by(author, committer)).returncode == 0
    return git(root, "rev-parse", "HEAD")


def se_like_history(origin: Path) -> None:
    """An se-like history: a clean root, a release by Claude with its session trailers, a commit with
    tracker references, a co-author line and an address line, a merge GitHub committed for an
    account, lightweight tags and an annotated one by another tagger, a branch only origin has,
    and a published commit's allow entry."""
    fake_git.init(origin, "-b", "main")
    (origin / "se.toml").write_text('[project]\nidentity = "mb <mb>"\n', encoding="utf-8")
    history_commit(origin, "se.toml", "Start")
    git(origin, "tag", "v0.1.0")
    released = history_commit(origin, "release.txt", "Release v1.0.1\n\nCo-Authored-By: Claude <"
                              + CLAUDE[1] + ">\nClaude-Session: https://claude.ai/code/session_x\n",
                              author=CLAUDE, committer=CLAUDE)
    git(origin, "tag", "v1.0.1")
    git(origin, "switch", "-q", "-c", "feature")
    history_commit(origin, "feature.txt", "Add the feature (#593, requirement 3)\n\nIt follows #12, as "
                   "asked (#7).\n\nco-authored-by: Copilot <copilot@example.com>\n"
                   "Signed-off-by: " + ALICE[0] + " <" + ALICE[1] + ">\n", author=ALICE)
    git(origin, "switch", "-q", "-c", "side")
    history_commit(origin, "side.txt", "Side work")
    git(origin, "switch", "-q", "main")
    assert git_door.run("merge", "-q", "--no-ff", "-m", "Merge feature", "feature", root=origin,
                        env=written_by(ACCOUNT, WEB_FLOW)).returncode == 0
    (origin / ".public-check-allow").write_text(
        f"commit:{released} author  # published before the identity rule\n", encoding="utf-8")
    history_commit(origin, ".public-check-allow", "Allow the published release")
    assert git_door.run("tag", "-a", "-m", "Release v1.0.2", "v1.0.2", root=origin,
                        env=written_by(OWNER, ALICE)).returncode == 0
    git(origin, "tag", "v1")


def rewritten(se_binary: Path, home: Path, clone: Path, *options: str) -> subprocess.CompletedProcess[str]:
    """`se public-check rewrite --repo <clone>` (components/public-check rewrite.go) on real git
    with nothing of the machine's configuration, as `isolated_git` runs it."""
    config = home / "gitconfig"
    passed = passed_git_config(os.environ)
    env = child_environment.environment(home=home, unset=[*RUNNER_VARIABLES, *passed], XDG_CONFIG_HOME=home,
                                        GIT_CONFIG_NOSYSTEM="1", GIT_CONFIG_GLOBAL=config, SE_GIT_DOOR="real")
    return subprocess.run([str(se_binary), "public-check", "rewrite", "--repo", str(clone), *options], env=env,
                          capture_output=True, text=True, check=False)


def census(clone: Path) -> tuple[int, int]:
    """The addresses in every identity and message of the clone's branches and tags, and its
    identities other than the project's `mb <mb>`, read apart from the rewrite's own census."""
    identities = git(clone, "log", "--format=%an <%ae>%n%cn <%ce>", "--branches", "--tags").splitlines()
    identities += git(clone, "for-each-ref", "--format=%(taggername) %(taggeremail)", "refs/tags").splitlines()
    texts = git(clone, "log", "--format=%an %ae %cn %ce %B", "--branches", "--tags")
    texts += git(clone, "for-each-ref", "--format=%(taggername) %(taggeremail) %(contents)", "refs/tags")
    foreign = sum(line.strip() not in ("mb <mb>", "") for line in identities)
    return texts.count("@"), foreign


@pytest.mark.spawns("contract: git, the history rewrite of components/public-check on real git, run as the se binary")
def test_the_history_rewrite_rewrites_every_branch_and_tag_commit_by_commit(tmp_path: Path, se_binary: Path) -> None:
    """The history rewrite of a fresh clone, end to end: it writes commits and tags, which only real
    git does, so this case of the door's contract suite holds the whole against real git, its parts
    the component's Go tests (components/public-check rewrite_test.go)."""
    home = tmp_path / "home"
    with git_door.use(isolated_git(home)):
        se_like_history(tmp_path / "origin")
        clone = fake_git.clone(tmp_path / "origin", tmp_path / "clone", "--no-local")
        git(clone, "branch", "-q", "feature", "origin/feature")
        before = census(clone)
        assert before[0] and before[1]  # the history as published carries both
        old_head, old_tree = git(clone, "rev-parse", "main"), git(clone, "rev-parse", "main^{tree}")
        old_side_tree = git(clone, "rev-parse", "origin/side^{tree}")
        old_tags = {name: git(clone, "rev-parse", f"{name}^{{commit}}") for name in git(clone, "tag").split()}
        done = rewritten(se_binary, home, clone)
        assert done.returncode == 0, done.stdout + done.stderr
        out = done.stdout

        assert census(clone) == (0, 0), out
        messages = [m.lstrip("\n") for m in git(clone, "log", "--format=%B%x00", "main").split("\x00")]
        assert not any("co-authored-by" in m.lower() or "claude-session" in m.lower() for m in messages)
        assert "Add the feature (requirement 3)\n\nIt follows as asked.\n" in messages
        everyone = git(clone, "log", "--format=%an <%ae>|%cn <%ce>|%B", "--branches", "--tags")
        everyone += git(clone, "for-each-ref", "--format=%(taggername) <%(taggeremail)>|%(contents)", "refs/tags")
        assert "@" not in everyone
        assert set(git(clone, "log", "--format=%an <%ae>|%cn <%ce>", "--branches").splitlines()) == {"mb <mb>|mb <mb>"}
        assert git(clone, "for-each-ref", "--format=%(taggername) %(taggeremail)", "refs/tags/v1.0.2") == "mb <mb>"
        assert git(clone, "rev-parse", "main^{tree}") == old_tree  # same content, new history
        assert git(clone, "rev-parse", "side^{tree}") == old_side_tree
        assert git(clone, "status", "--porcelain") == ""
        mapping = dict(line.split() for line in
                       (clone / ".git" / "rewrite-commit-map").read_text().splitlines())
        new_tags = {name: git(clone, "rev-parse", f"{name}^{{commit}}") for name in git(clone, "tag").split()}
        assert new_tags == {name: mapping[old] for name, old in old_tags.items()}
        assert new_tags["v0.1.0"] == old_tags["v0.1.0"]  # the clean root keeps its id
        assert new_tags["v1.0.1"] != old_tags["v1.0.1"]
        assert git(clone, "cat-file", "-t", "v1.0.2") == "tag"  # an annotated tag stays annotated
        assert git(clone, "rev-parse", "main") == mapping[old_head]

    assert "1 branches of origin given a local branch: side" in out
    assert "6 commits and 1 annotated tags rewritten, 5 commits with a new id; 3 trailer lines " \
           "dropped from 2 commits, 3 tracker references from 1, 3 addresses from 2 messages, the " \
           "identity 'mb <mb>' set on 4" in out
    assert "before: 6 commits, 1 annotated tags; 9 addresses in 4 of them; 6 identities other" in out
    assert "after: 6 commits, 1 annotated tags; 0 addresses in 0 of them; 0 identities other" in out
    assert "before: addresses by place and kind: author github-noreply 1, author other 2, committer " \
           "other 2, tagger other 1, commit-message other 3" in out
    assert "after: addresses by place and kind: none" in out
    assert ALICE[1] not in out and ACCOUNT[1] not in out
    assert f"main {old_head[:12]} -> {mapping[old_head][:12]} (same tree)" in out
    assert "3 of 4 tags moved to their rewritten commits" in out
    assert "main: .public-check-allow line 1: commit:" in out and "delete it" in out

@pytest.mark.spawns("contract: git, the history rewrite's refusals on real git, run as the se binary")
def test_the_history_rewrite_refuses_a_shallow_a_bare_or_a_changed_clone_and_moves_nothing(
        tmp_path: Path, se_binary: Path) -> None:
    home = tmp_path / "home"
    with git_door.use(isolated_git(home)):
        se_like_history(tmp_path / "origin")
        clone = fake_git.clone(tmp_path / "origin", tmp_path / "clone", "--no-local")
        shallow = fake_git.clone((tmp_path / "origin").as_uri(), tmp_path / "shallow", "--depth", "1")
        fake_git.init(tmp_path / "bare.git", "--bare")
        (clone / "se.toml").write_text("changed\n", encoding="utf-8")
        head = git(clone, "rev-parse", "main")
    for repo, said in ((shallow, "fetch --unshallow"), (tmp_path / "bare.git", "is a bare repository"),
                       (clone, "has local changes")):
        done = rewritten(se_binary, home, repo)
        assert done.returncode == 2 and said in done.stderr, done.stderr
    with git_door.use(isolated_git(home)):
        assert git(clone, "rev-parse", "main") == head
        git(clone, "checkout", "-q", "--", "se.toml")
    done = rewritten(se_binary, home, clone, "--identity", "alice")
    assert done.returncode == 2 and "no project identity" in done.stderr


# What the public check and se's hooks ask of git (tests/test_public_check.py, tests/test_push_guard.py)


def test_ls_files_ls_tree_and_cat_file_read_the_index_and_a_commit_by_blob(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    first = commit(root, {"a.txt": "a\n", "dir/b.txt": "b\n"})
    (root / "a.txt").write_text("staged\n", encoding="utf-8", newline="\n")
    git(root, "add", "a.txt")
    staged = [line.split("\t") for line in git_door.run("ls-files", "-s", "-z", root=root).stdout.split("\0") if line]
    assert [(meta.split()[0], meta.split()[2], path) for meta, path in staged] == \
        [("100644", "0", "a.txt"), ("100644", "0", "dir/b.txt")]
    listed = [line.split("\t") for line in
              git_door.run("ls-tree", "-r", "-z", "--full-tree", first, root=root).stdout.split("\0") if line]
    assert [(meta.split()[:2], path) for meta, path in listed] == [(["100644", "blob"], "a.txt"),
                                                                   (["100644", "blob"], "dir/b.txt")]
    blobs = [staged[0][0].split()[1], listed[0][0].split()[2]]
    batch = git_door.run("cat-file", "--batch", root=root, stdin="".join(f"{b}\n" for b in blobs).encode(),
                         binary=True).stdout
    assert batch == f"{blobs[0]} blob 7\n".encode() + b"staged\n\n" + f"{blobs[1]} blob 2\n".encode() + b"a\n\n"
    check = git_door.run("cat-file", "--batch-check", root=root,
                         stdin=f"{first}:dir/b.txt\n{first}:none.txt\n".encode()).stdout.splitlines()
    assert check[0].split()[1:] == ["blob", "2"] and check[1] == f"{first}:none.txt missing"
    assert git(root, "ls-files", "--", "dir/b.txt") == "dir/b.txt" and git(root, "ls-files", "--", "none.txt") == ""
    assert git(root, "ls-tree", "--name-only", first, "--", "a.txt") == "a.txt"
    assert git(root, "ls-tree", "--name-only", first, "--", "none.txt") == ""


def test_add_force_takes_an_excluded_file_and_rm_cached_untracks_it(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    commit(root, {"a.txt": "a\n"})
    (root / ".git" / "info").mkdir(exist_ok=True)
    (root / ".git" / "info" / "exclude").write_text("local.txt\n", encoding="utf-8")
    (root / "local.txt").write_text("private\n", encoding="utf-8")
    git(root, "add", "-A")
    assert git(root, "ls-files") == "a.txt", "info/exclude ignores the file"
    git(root, "add", "-f", "local.txt")
    git(root, "commit", "-q", "-m", "track it")
    assert git(root, "ls-files", "--", "local.txt") == "local.txt"
    git(root, "rm", "-q", "--cached", "local.txt")
    assert git(root, "ls-files", "--", "local.txt") == "" and (root / "local.txt").is_file()
    assert git(root, "ls-tree", "--name-only", "HEAD", "--", "local.txt") == "local.txt"


def test_var_names_the_identity_a_commit_would_carry(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    author = git(root, "var", "GIT_AUTHOR_IDENT")
    assert re.fullmatch(r"alice <alice@example\.com> \d+ [+-]\d{4}", author), author
    env = git_door.identity_environment(("bob", "bob@example.com"))
    assert git_door.run("var", "GIT_COMMITTER_IDENT", root=root, env=env).stdout.startswith("bob <bob@example.com> ")


def test_a_shallow_clone_names_its_boundary_and_lists_no_commit_below_it(door, tmp_path: Path) -> None:
    root = project(tmp_path)
    assert git(root, "rev-list", "--all", "--count") == "0"
    shas = [commit(root, {"a.txt": f"{index}\n"}, f"change {index}") for index in range(4)]
    full = fake_git.clone(root, tmp_path / "full")
    assert git(full, "rev-parse", "--is-shallow-repository") == "false"
    clone = fake_git.clone(root.as_uri(), tmp_path / "shallow", "--depth", "2")
    assert git(clone, "rev-parse", "--is-shallow-repository") == "true"
    marker = Path(git(clone, "rev-parse", "--git-path", "shallow"))
    marker = marker if marker.is_absolute() else clone / marker
    assert marker.read_text(encoding="utf-8").split() == [shas[2]]
    assert git(clone, "rev-list", "HEAD", "--").split() == [shas[3], shas[2]]
    assert git(clone, "rev-list", "HEAD", "--not", shas[2], "--").split() == [shas[3]]
    assert git(root, "rev-list", "HEAD", "--not", shas[1], "--").split() == [shas[3], shas[2]]
    git(clone, "fetch", "-q", "--unshallow", "origin")  # a shallow clone made whole
    assert git(clone, "rev-parse", "--is-shallow-repository") == "false"
    assert git(clone, "rev-list", "HEAD", "--").split() == shas[::-1]
    refused = git_door.run("fetch", "-q", "--unshallow", "origin", root=full)
    assert refused.returncode != 0 and "--unshallow on a complete repository" in refused.stderr
    git(root, "branch", "side", shas[0])
    assert git(root, "rev-list", "--all", "--count") == "4"
    assert git(root, "log", "--format=%H", "HEAD^!", "--").split() == [shas[3]]
    assert git_door.run("log", "-z", "--format=%s%x1f%B", "-2", root=root).stdout == \
        "change 3\x1fchange 3\n\0change 2\x1fchange 2\n\0"


HOOK = """#!/bin/sh
# Notes what git hands the hook, and fails where the test leaves a file named after it. Where git
# shows a hook's output differs across versions, so the case reads stdout and stderr together.
name=$(basename "$0")
log='{log}'
echo "$name" >> "$log"
case "$name" in
    pre-commit) '{python}' '{door}' ls-files >> "$log" ;;
    commit-msg) cat "$1" >> "$log" ;;
    pre-push) echo "$*" >> "$log"; cat >> "$log" ;;
esac
if [ -f "$(dirname "$0")/refuse-$name" ]; then
    echo "$name refuses"
    exit 1
fi
"""


@pytest.mark.spawns("contract: shell, a hooks path's hooks run as git runs them, through the shell git ships "
                    "on Windows (tests/fake_git.py Hook), behind the state file and in real git")
def test_git_runs_the_hooks_paths_hooks_with_their_arguments_and_stdin_and_a_refusal_stops_the_command(
        door, tmp_path: Path) -> None:
    root = project(tmp_path)
    hooks, log = tmp_path / "hooks", tmp_path / "hooks.log"
    hooks.mkdir()
    for name in ("pre-commit", "commit-msg", "pre-push"):
        (hooks / name).write_text(HOOK.format(log=log.as_posix(), python=Path(sys.executable).as_posix(),
                                              door=(ROOT / "scripts" / "git_door.py").as_posix()),
                                  encoding="utf-8", newline="\n")
        (hooks / name).chmod(0o755)
    git(root, "config", "core.hooksPath", str(hooks))
    (root / "a.txt").write_text("a\n", encoding="utf-8")
    git(root, "add", "-A")
    if door == "fake":  # the fake in memory starts no process: hooks run behind the state file only
        refused = git_door.run("commit", "-q", "-m", "first", root=root)
        assert refused.returncode == 129 and "shared_fake_git" in refused.stderr
        return
    git(root, "commit", "-q", "-m", "first")
    assert log.read_text(encoding="utf-8").splitlines() == ["pre-commit", "a.txt", "commit-msg", "first"]
    first = git(root, "rev-parse", "HEAD")

    log.unlink()
    (hooks / "refuse-commit-msg").touch()
    (root / "b.txt").write_text("b\n", encoding="utf-8")
    git(root, "add", "-A")
    refused = git_door.run("commit", "-q", "-m", "second", root=root)
    assert refused.returncode != 0 and "commit-msg refuses" in refused.stdout + refused.stderr
    assert git(root, "rev-parse", "HEAD") == first
    assert git_door.run("commit", "-q", "--no-verify", "-m", "second", root=root).returncode == 0
    assert log.read_text(encoding="utf-8").splitlines() == ["pre-commit", "a.txt", "b.txt", "commit-msg", "second"]
    second = git(root, "rev-parse", "HEAD")

    origin = fake_git.init(tmp_path / "origin.git", "--bare")
    git(root, "remote", "add", "origin", str(origin))
    log.unlink()
    git(root, "push", "-q", "origin", "HEAD~1:refs/heads/main")
    assert log.read_text(encoding="utf-8").splitlines() == [
        "pre-push", f"origin {origin}", f"HEAD~1 {first} refs/heads/main {'0' * 40}"]
    log.unlink()
    (hooks / "refuse-pre-push").touch()
    refused = git_door.run("push", "-q", "origin", "main", root=root)
    assert refused.returncode != 0 and "pre-push refuses" in refused.stdout + refused.stderr
    assert log.read_text(encoding="utf-8").splitlines() == [
        "pre-push", f"origin {origin}", f"refs/heads/main {second} refs/heads/main {first}"]
    assert git(origin, "rev-parse", "main") == first

    # A hooks path the environment passes wins over the clone's: its pre-push runs, and accepts.
    accepting = tmp_path / "accepting"
    accepting.mkdir()
    (accepting / "pre-push").write_bytes((hooks / "pre-push").read_bytes())
    (accepting / "pre-push").chmod(0o755)
    log.unlink()
    passed = git_door.configured_environment({"core.hooksPath": str(accepting)})
    assert git_door.run("push", "-q", "origin", "main", root=root, env=passed).returncode == 0
    assert log.read_text(encoding="utf-8").splitlines() == [
        "pre-push", f"origin {origin}", f"refs/heads/main {second} refs/heads/main {first}"]
    assert git(origin, "rev-parse", "main") == second
    assert git(root, "config", "--get", "core.hooksPath") == str(hooks)
    git(origin, "update-ref", "refs/heads/main", first)
    assert git_door.run("push", "-q", "--no-verify", "origin", "main", root=root).returncode == 0
    assert git(origin, "rev-parse", "main") == second


def test_configuration_the_environment_passes_wins_over_the_clones_and_writes_none(door, tmp_path: Path) -> None:
    """git's environment configuration (GIT_CONFIG_COUNT with its keys and values, git_door
    `configured_environment`) is the command line's: a read answers it over the clone's config, a
    `--local` read the clone's, which nothing wrote; an entry it appends after one the environment
    passes already wins, and a count git cannot read refuses the command."""
    root = project(tmp_path)
    git(root, "config", "core.hooksPath", ".githooks")
    passed = git_door.configured_environment(
        {"core.hooksPath": "elsewhere/hooks"},
        child_environment.environment(GIT_CONFIG_COUNT="1", GIT_CONFIG_KEY_0="core.hooksPath",
                                      GIT_CONFIG_VALUE_0="first"))
    assert passed["GIT_CONFIG_COUNT"] == "2" and passed["GIT_CONFIG_KEY_0"] == "core.hooksPath"
    assert git_door.run("config", "--get", "core.hooksPath", root=root, env=passed).stdout.strip() == "elsewhere/hooks"
    assert git_door.run("config", "--local", "--get", "core.hooksPath", root=root, env=passed).stdout.strip() == ".githooks"
    assert git(root, "config", "--get", "core.hooksPath") == ".githooks"
    bogus = child_environment.environment(GIT_CONFIG_COUNT="2", GIT_CONFIG_KEY_0="core.hooksPath",
                                          GIT_CONFIG_VALUE_0="x")
    assert git_door.run("config", "--get", "core.hooksPath", root=root, env=bogus).returncode == 128
    with pytest.raises(ValueError, match="GIT_CONFIG_COUNT is 'two'"):
        git_door.configured_environment({"core.hooksPath": "x"}, {"GIT_CONFIG_COUNT": "two"})


# The door's variable: one fake for a test and the processes it starts

STATE_TESTDATA = se_modules.kern_dir(ROOT) / "git" / "gitfake" / "testdata" / "state"  # kern at its pin
STATE_ANSWERS = [  # what kern's door asks of a state file, in the repository `repo`
    ["for-each-ref", "--format=%(refname)%09%(objectname)", "refs/"],
    ["ls-files", "--others", "--exclude-standard"],
    ["rev-parse", "HEAD"],
    ["config", "--get", "remote.origin.url"],
]


def build_state(folder: Path) -> fake_git.StateFile:
    """The testdata state: a repository with two commits, a tag, a remote branch and a file it
    does not track, with fixed identities and dates, so the Python fake writes it byte for byte."""
    state = fake_git.StateFile(folder / "git-door.json")
    env = {**git_door.identity_environment(IDENTITY), "GIT_AUTHOR_DATE": "2026-01-02T03:04:05+00:00",
           "GIT_COMMITTER_DATE": "2026-01-02T03:04:05+00:00"}
    with git_door.use(state):
        root = folder / "repo"
        git_door.run("init", "-q", "-b", "main", str(root))
        for name, text in {"a.txt": "a\n", "dir/b.txt": "b\n"}.items():
            (root / name).parent.mkdir(parents=True, exist_ok=True)
            (root / name).write_text(text, encoding="utf-8", newline="\n")
            git(root, "add", "-A")
            assert git_door.run("commit", "-q", "-m", f"add {name}", root=root, env=env).returncode == 0
        git(root, "tag", "v1")
        git(root, "remote", "add", "origin", "https://example.com/alice/repo.git")
        git(root, "update-ref", "refs/remotes/origin/main", "HEAD~1")
        (root / "notes.txt").write_text("not tracked\n", encoding="utf-8", newline="\n")
    return state


def state_answers(folder: Path) -> list[dict]:
    return [{"args": args, "out": git(folder / "repo", *args) + "\n"} for args in STATE_ANSWERS]


def state_json(path: Path) -> dict:
    state = json.loads(path.read_text(encoding="utf-8"))
    state.pop("calls", None), state.pop("fake", None)
    return state


def test_the_state_file_is_the_format_kern_reads(tmp_path: Path) -> None:
    """kern's git/gitfake reads the state file the Python fake writes: the testdata state is what
    the Python fake writes for build_state, and both fakes answer answers.json from it (the Go side
    is kern's git/gitfake/state_test.go)."""
    state = build_state(tmp_path)
    with git_door.use(state):
        answers = state_answers(tmp_path)
    remedy = (f"rewrite kern's {STATE_TESTDATA.relative_to(se_modules.kern_dir(ROOT)).as_posix()} from "
              f"build_state ({tmp_path}) in kern's repository")
    assert state_json(state.path) == state_json(STATE_TESTDATA / "git-door.json"), remedy
    assert sorted(p.relative_to(tmp_path).as_posix() for p in (tmp_path / "repo").rglob("*")
                  if p.is_file() and ".git" not in p.parts) == \
        sorted(p.relative_to(STATE_TESTDATA).as_posix() for p in (STATE_TESTDATA / "repo").rglob("*") if p.is_file())
    assert answers == json.loads((STATE_TESTDATA / "answers.json").read_text(encoding="utf-8")), remedy


def test_a_child_process_reaches_the_fake_its_test_names_and_is_refused_without_it(tmp_path: Path) -> None:
    state = fake_git.StateFile(tmp_path / "git-door.json")
    root = tmp_path / "project"
    child = ("import sys, git_door; done = git_door.run(*sys.argv[1:]); "
             "sys.stdout.write(done.stdout); sys.exit(done.returncode)")

    def run_child(variable: str, *arguments: str) -> subprocess.CompletedProcess[str]:
        env = child_environment.environment({git_door.VARIABLE: variable, "PYTHONPATH": str(ROOT / "scripts")})
        return subprocess.run([sys.executable, "-c", child, *arguments], env=env, capture_output=True,
                              text=True, check=False)

    assert run_child(f"fake:{state.path}", "init", "-q", "-b", "main", str(root)).returncode == 0
    with git_door.use(state):
        assert git(root, "rev-parse", "--abbrev-ref", "HEAD") == "main", "the child's init reached the test's fake"
        git(root, "config", "user.name", "alice")
    assert run_child(f"fake:{state.path}", "-C", str(root), "config", "user.name").stdout == "alice\n"
    refused = run_child("refused", "-C", str(root), "status")
    assert refused.returncode == 1 and f"git -C {root} status" in refused.stderr and "SE_GIT_DOOR" in refused.stderr
    unknown = run_child("other", "status")
    assert unknown.returncode == 1 and "none of real, refused or fake" in unknown.stderr


def test_a_state_file_load_is_a_fresh_copy_and_sees_another_process(tmp_path: Path) -> None:
    """StateFile keeps the fake of the text it last loaded or saved and hands out copies only: a
    change made in place to a loaded fake, or to an edited one after `edit` returns, reaches no
    later load; the kept fake prints `git remote` in the order a fresh parse of the file does; and
    another process's write is read by the next load."""
    state = fake_git.StateFile(tmp_path / "git-door.json")
    root = tmp_path / "project"

    def child(*arguments: str) -> str:
        script = ("import sys, git_door; done = git_door.run(*sys.argv[1:]); "
                  "sys.stdout.write(done.stdout); sys.exit(done.returncode)")
        env = child_environment.environment({git_door.VARIABLE: f"fake:{state.path}", "PYTHONPATH": str(ROOT / "scripts")})
        done = subprocess.run([sys.executable, "-c", script, "-C", str(root), *arguments], env=env,
                              capture_output=True, text=True, check=False)
        assert done.returncode == 0, done.stderr
        return done.stdout.strip()

    with git_door.use(state):
        git_door.run("init", "-q", "-b", "main", str(root))
        key = next(iter(state.load().repositories))
        state.load().repositories[key].config["user.name"] = "changed in place"
        assert "user.name" not in state.load().repositories[key].config
        with state.edit() as fake:
            fake.repositories[key].config["user.name"] = "alice"
        fake.repositories[key].config["user.name"] = "changed after edit"
        assert state.load().repositories[key].config["user.name"] == "alice"

        git(root, "remote", "add", "zeta", "https://example.com/zeta.git")
        git(root, "remote", "add", "alpha", "https://example.com/alpha.git")
        remotes = git(root, "remote")
        assert sorted(remotes.splitlines()) == ["alpha", "zeta"]
        assert remotes == child("remote"), "this process's kept fake and a fresh parse print alike"

        child("remote", "add", "beta", "https://example.com/beta.git")
        assert sorted(git(root, "remote").splitlines()) == ["alpha", "beta", "zeta"]
        assert state.load().repositories[key].config["remote.beta.url"] == "https://example.com/beta.git"


PLANTED_STATE_FILE_TESTS = """\
import subprocess
import sys

import git_door
import pytest


def test_runs_git_in_process(shared_fake_git, tmp_path):
    assert git_door.run("init", "-q", str(tmp_path / "r"), root=tmp_path).returncode == 0


@pytest.mark.spawns("contract: git, its child process is what the state file is for")
def test_runs_git_and_a_child(shared_fake_git, tmp_path):
    assert git_door.run("init", "-q", str(tmp_path / "r"), root=tmp_path).returncode == 0
    subprocess.run([sys.executable, "-c", "pass"], check=True)
"""


@pytest.mark.spawns("entry: tests/conftest.py as the plugin of a planted suite, whose refusal fires at a "
                    "fixture's teardown in a session of its own")
def test_a_test_that_runs_git_through_the_state_file_and_starts_no_child_is_refused(tmp_path: Path, monkeypatch) -> None:
    """tests/conftest.py `shared_fake_git`: the state file is for a test whose child processes run
    git; one that ran git through it and started none fails at its teardown, naming the test and
    the fake in memory, while one that also starts a child passes."""
    (tmp_path / "pytest.ini").write_text("[pytest]\n", encoding="utf-8")
    (tmp_path / "test_planted.py").write_text(PLANTED_STATE_FILE_TESTS, encoding="utf-8")
    tests = ROOT / "tests"
    monkeypatch.delenv("SE_TEST_DOOR", raising=False)
    environment = child_environment.environment({
        "PYTHONPATH": os.pathsep.join([str(tests), os.environ.get("PYTHONPATH", "")]),
        "SE_TEST_DOOR": ROOT,
    })
    result = subprocess.run([sys.executable, "-m", "pytest", "-q", "-p", "no:cacheprovider", "-p", "conftest",
                             "test_planted.py"], cwd=tmp_path, env=environment, capture_output=True,
                            text=True, check=False, timeout=60)
    output = result.stdout + result.stderr
    assert result.returncode == 1, output
    assert "2 passed, 1 error" in output, output
    refused = [line for line in output.splitlines() if line.startswith("ERROR ")]
    assert len(refused) == 1 and "test_planted.py::test_runs_git_in_process" in refused[0], output
    assert "fake_git_door" in output and "IN_PROCESS_STATE_FILE" in output
    assert "test_runs_git_and_a_child" not in output


@pytest.mark.parametrize("args", [
    ("show", "--name-only", "--format=", "HEAD"),
    ("diff", "--name-only", "HEAD~1", "HEAD"),
    ("diff", "HEAD~1", "HEAD"),
])
def test_the_fake_refuses_a_show_or_diff_form_it_does_not_answer_naming_it(fake_git_door, tmp_path, args):
    """The fake answers only what the tests use and names the rest (tests/fake_git.py), never an
    empty or misleading answer a test would read as git's."""
    root = tmp_path / "repo"
    fake_git.init(root, "-b", "main")
    for text in ("one", "two"):
        (root / "a.txt").write_text(text, encoding="utf-8")
        assert git_door.run("add", "a.txt", root=root).returncode == 0
        assert git_door.run("-c", "user.name=alice", "-c", "user.email=alice", "commit", "-q", "-m", text,
                            root=root).returncode == 0
    refused = git_door.run(*args, root=root)
    assert refused.returncode == 129 and refused.stderr.startswith(f"fake git: no `{args[0]} "), refused.stderr
