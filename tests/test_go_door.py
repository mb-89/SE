# se:template se/python-test 1.0.0
"""Which se binary the door to the Go components runs: in SE's own checkout the one built from its tree.

SE's door to its Go components (scripts/go_door.py `binaries`): in SE's own checkout the binary
built from that tree, rebuilt where the tree changed, so a check there runs the checks of the tree
it checks, as CI does; a project keeps the session's binary. Each test calls the door in-process,
its `go build` and its `se` answered by the process door's fake.
"""

from __future__ import annotations

import functools
import os
import shutil
import subprocess
from pathlib import Path

import pytest

import go_door
from child_environment import environment
from fake_processes import Answer

ROOT = Path(__file__).resolve().parents[1]


def fresh_tree_caches(monkeypatch: pytest.MonkeyPatch) -> None:
    """Fresh caches of the door's answers about trees for one test: clearing the process's own would
    leave a later test of this worker to ask the fake git about the suite's checkout, which it
    answers by none, and to build a binary under its fake; the suite's answers, cached through real
    git by tests/conftest.py's pytest_configure, come back after the test."""
    monkeypatch.setattr(go_door, "tree_key", functools.cache(go_door.tree_key.__wrapped__))
    monkeypatch.setattr(go_door, "shared_path", functools.cache(go_door.shared_path.__wrapped__))


@pytest.fixture
def tree(tmp_path: Path, monkeypatch: pytest.MonkeyPatch, fake_git_door) -> Path:
    """A checkout of SE whose session start named a binary older than its tree: the door's root,
    the working directory, with go on the PATH; no repository of the fake git door, so the binary
    is kept by its tree's key (`tree_key`), not in a clone's shared store."""
    root = tmp_path / "se"
    (root / "components" / "cmd" / "se").mkdir(parents=True)
    (root / "components" / "go.mod").write_text("module se/components\n", encoding="utf-8")
    (root / "components" / "cmd" / "se" / "main.go").write_text("package main\n", encoding="utf-8")
    session = tmp_path / "bin" / "se-4.7.0"
    session.parent.mkdir()
    session.write_text("", encoding="utf-8")
    go_door.session_file(root).parent.mkdir(parents=True)
    go_door.session_file(root).write_text(f"{session}\n", encoding="utf-8")
    monkeypatch.setattr(go_door, "ROOT", root)
    monkeypatch.setattr(go_door.shutil, "which", lambda name: "/usr/bin/go" if name == "go" else None)
    monkeypatch.chdir(root)
    fresh_tree_caches(monkeypatch)
    return root


def session_binary(root: Path) -> str:
    return go_door.session_file(root).read_text(encoding="utf-8").strip()


def builds(fake_processes) -> int:
    return len([call for call in fake_processes.calls if call.words[:2] == ["go", "build"]])


def go_builds(fake_processes) -> None:
    """Answer `go build -o <target>` by writing the target, as go does."""
    def build(call) -> Answer:
        Path(call.words[call.words.index("-o") + 1]).write_text("built\n", encoding="utf-8")
        return Answer(0)
    fake_processes.on(lambda call: call.words[:2] == ["go", "build"], build)


def test_the_session_file_is_the_one_the_start_names_its_binary_in() -> None:
    assert go_door.SESSION_FILE.as_posix() == ".se/.runtime/kern.path"  # components/start update.go


def test_in_ses_own_checkout_the_door_runs_the_binary_built_from_its_tree(tree, fake_processes, capsys) -> None:
    """The session's binary refuses the clean tree, as se 4.7.0 did main d21634f8; the tree's
    binary, which the door builds, passes it, and the door runs that one alone."""
    session = session_binary(tree)
    go_builds(fake_processes)
    fake_processes.on(lambda call: call.words[0] == session,
                      lambda call: Answer(1, "hygiene: large: scripts/templates.py\n"))
    fake_processes.on(lambda call: call.words[0] == str(go_door.tree_path(tree)),
                      lambda call: Answer(0, "hygiene: passed\n", "hygiene: warning: one\n"))
    assert go_door.main(["hygiene", "--repo", "."]) == 0
    said = capsys.readouterr()
    assert (said.out, said.err) == ("hygiene: passed\n", "hygiene: warning: one\n")
    ran = [call.words for call in fake_processes.calls]
    assert ran[0][:2] == ["go", "build"] and ran[0][-1] == "./cmd/se"
    assert ran[1:] == [[str(go_door.tree_path(tree)), "hygiene", "--repo", str(tree)]]


def test_the_tree_binary_is_built_once_per_tree_and_anew_where_the_tree_changed(tree, fake_processes) -> None:
    go_builds(fake_processes)
    first = go_door.tree_binary(tree)
    assert go_door.tree_binary(tree) == first and builds(fake_processes) == 1
    (tree / "components" / "cmd" / "se" / "main.go").write_text("package main\n\nfunc main() {}\n", encoding="utf-8")
    go_door.tree_key.cache_clear()  # a later process, on the changed tree
    go_door.shared_path.cache_clear()
    second = go_door.tree_binary(tree)
    assert second != first and Path(second).is_file() and builds(fake_processes) == 2
    assert not Path(first).parent.exists(), "the earlier tree's build is removed"


def test_a_tree_that_go_cannot_build_runs_the_sessions_binary_saying_why(tree, fake_processes, capsys) -> None:
    fake_processes.on(lambda call: call.words[:2] == ["go", "build"], lambda call: Answer(1, "", "syntax error\n"))
    assert go_door.binaries(tree) == [session_binary(tree)]
    assert "could not be built, so the session's runs" in capsys.readouterr().err


def test_route_runs_the_trees_binary_without_probing_it(tree, fake_processes, monkeypatch) -> None:
    monkeypatch.delenv(go_door.TREE_BINARY_ENV, raising=False)
    binary = go_door.tree_path(tree)
    binary.parent.mkdir(parents=True)
    binary.write_text("built\n", encoding="utf-8")
    fake_processes.on(lambda call: call.words[0] == str(binary), lambda call: Answer(0))

    assert go_door.route(["delivery", "deliver", "--worktree", str(tree)], root=tree) == 0
    assert [call.words for call in fake_processes.calls] == [
        [str(binary), "delivery", "deliver", "--worktree", str(tree)]
    ]


def test_route_still_probes_a_binary_named_by_the_environment(tree, fake_processes, monkeypatch) -> None:
    binary = tree / "named-se"
    binary.write_text("built\n", encoding="utf-8")
    monkeypatch.setenv(go_door.TREE_BINARY_ENV, str(binary))
    fake_processes.on(lambda call: call.words[0] == str(binary), lambda call: Answer(0))

    assert go_door.route(["delivery", "deliver", "--worktree", str(tree)], root=tree) == 0
    assert [call.words for call in fake_processes.calls] == [
        [str(binary), "delivery", "deliver", "--help"],
        [str(binary), "delivery", "deliver", "--worktree", str(tree)],
    ]


def test_a_projects_call_keeps_the_sessions_binary(tree, tmp_path, fake_processes, monkeypatch) -> None:
    """A call made in a project, not in SE's checkout, as a project's session makes it with the
    installed SE: the session's binary, and nothing is built."""
    project = tmp_path / "project"
    project.mkdir()
    monkeypatch.chdir(project)
    assert go_door.binaries(tree) == [session_binary(tree)]
    monkeypatch.chdir(tree)
    assert go_door.binaries(project) == ["se"]  # the project's own start named none
    assert not fake_processes.calls


def stub(path: Path, name: str) -> None:
    """A stub `se` at `path` that carries every verb and answers each with its `name` and arguments."""
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(f'#!/bin/sh\n[ "$1" = help ] && exit 0\necho "{name} $*"\n', encoding="utf-8")
    path.chmod(0o755)


@pytest.mark.skipif(os.name == "nt", reason="its stub binaries are shell scripts, which Windows runs only from a shell")
@pytest.mark.spawns("contract: shell, se's hooks' se-check through sh, held to go_door's choice of binary")
def test_the_hooks_check_runs_the_trees_binary_in_ses_own_checkout_and_the_sessions_elsewhere(tmp_path, monkeypatch) -> None:
    """se's hooks run `se-check <verb>` in the repository they serve. In a checkout of se of its own
    (its hooks and scripts copied, so no session of this machine named a binary for it), the door
    runs the binary of its tree; in a project, se-check's order, the machine's `~/.se/bin/se`."""
    se, project, home = tmp_path / "se", tmp_path / "project", tmp_path / "home"
    for folder in (".githooks", "scripts"):
        shutil.copytree(ROOT / folder, se / folder, ignore=shutil.ignore_patterns("__pycache__"))
    (se / "components" / "cmd" / "se").mkdir(parents=True)
    (se / "components" / "go.mod").write_text("module se/components\n", encoding="utf-8")
    fresh_tree_caches(monkeypatch)
    # The copy is no repository, so no clone's shared store holds its binary: the door's answer
    # without asking git, which this test may run only through its hooks.
    monkeypatch.setattr(go_door, "shared_path", lambda root=go_door.ROOT: None)
    stub(go_door.tree_path(se), "tree")
    go_door.tree_key.cache_clear()
    stub(home / ".se" / "bin" / "se", "machine")
    project.mkdir()

    def check(cwd: Path) -> subprocess.CompletedProcess:
        return subprocess.run(["sh", str(se / ".githooks" / "se-check"), "public-check", "--staged"], cwd=cwd,
                              env=environment(home=home), capture_output=True, text=True, timeout=120)

    own, elsewhere = check(se), check(project)
    assert (own.returncode, own.stdout) == (0, f"tree public-check --se {se} --staged\n"), own.stderr
    assert (elsewhere.returncode, elsewhere.stdout) == (0, f"machine public-check --se {se} --staged\n"), elsewhere.stderr
