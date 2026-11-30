"""The finder SE's start runs (docs/components.md "Required and optional at start"): the se
binary's `start-components` runs `se_modules.py sync --quiet`, its boot and update `breaking --json`
and `sync --unlock`, its refresh `lock`; these tests hold them on the fake git's repositories, the
tree resolved from what is placed first, a required component missing refused with the message the
binary opens with "SE cannot start: ", an optional one a line."""

from __future__ import annotations

import json
import shutil
from pathlib import Path

import pytest
import fake_git
import se_modules
import se_runtimes

# Its git is the fake in memory (tests/conftest.py `door_fake`).
pytestmark = pytest.mark.usefixtures("door_fake")

SE_URL = "https://git.example.org/team/se.git"


def write(path: Path, text: str) -> Path:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(text, encoding="utf-8")
    return path


@pytest.fixture
def isolated_git(tmp_path, monkeypatch):
    gitconfig = write(tmp_path / "gitconfig", "[init]\n\tdefaultBranch = main\n")
    for key, value in {
        "GIT_CONFIG_GLOBAL": str(gitconfig), "GIT_CONFIG_NOSYSTEM": "1", "GIT_ALLOW_PROTOCOL": "file",
        "GIT_TERMINAL_PROMPT": "0", "GIT_AUTHOR_NAME": "Test", "GIT_AUTHOR_EMAIL": "test@example.invalid",
        "GIT_COMMITTER_NAME": "Test", "GIT_COMMITTER_EMAIL": "test@example.invalid",
    }.items():
        monkeypatch.setenv(key, value)


def git(repo: Path, *args: str) -> str:
    return se_modules.git(repo, *args)


@pytest.fixture
def tree(tmp_path, isolated_git, monkeypatch):
    """SE's checkout, origin `team/se` on a host its machine's [urls] rewrites to folders, with a fake
    listing of origin's owner (SE_COMPONENT_LISTING=fake:) that marks no repository yet."""
    root = fake_git.init(tmp_path / "se")
    git(root, "remote", "add", "origin", SE_URL)
    folders = tmp_path / "hosts"
    local = write(tmp_path / "home" / ".se" / "local.toml",
                  f'[urls]\n"https://git.example.org/" = "{folders.as_posix()}/"\n')
    listing = tmp_path / "listing.json"

    class Tree:
        def __init__(self) -> None:
            self.root, self.local, self.folders = root, local, folders

        def list(self, owners: dict) -> None:
            listing.write_text(json.dumps(owners), encoding="utf-8")
            monkeypatch.setenv(se_modules.LISTING_VARIABLE, f"fake:{listing}")

        def release(self, name: str, version: str, manifest: str = "") -> str:
            """`team/<name>.git` with one commit, tagged `v<version>`, marked as a component; its
            se.toml holds `manifest` where one is given."""
            repo = folders / "team" / f"{name}.git"
            repo.mkdir(parents=True)
            fake_git.init(repo, "-b", "main")
            write(repo / "version.txt", f"{version}\n")
            if manifest:
                write(repo / "se.toml", manifest)
            git(repo, "add", "-A")
            git(repo, "commit", "-q", "-m", f"{name} {version}")
            git(repo, "tag", f"v{version}")
            return git(repo, "rev-parse", "HEAD")

        def components(self, text: str) -> None:
            write(root / "se.toml", '[project]\nversion = "1.0.0"\n\n' + text)

        def start(self) -> tuple[list[str], bool]:
            """What `sync --quiet` says, and whether it refused: its refusal's lines."""
            try:
                return se_modules.place_tree(root, se_modules.load_local(local))[1], False
            except se_modules.ModuleError as error:
                return str(error).splitlines(), True

        def machine(self, have: dict, get: dict | None = None) -> Path:
            """The fake machine the runtime check reads (SE_RUNTIMES=fake:): what it has, what RUNME gets."""
            file = write(tmp_path / "machine.json", json.dumps({"have": have, "get": get or {}}))
            monkeypatch.setenv(se_runtimes.VARIABLE, f"fake:{file}")
            return file

    found = Tree()
    found.list({"git.example.org/team": []})
    return found


def test_a_required_component_missing_stops_the_start_naming_its_path_the_remotes_read_and_the_remedy(tree):
    tree.components('[components.obs]\nversion = "^4.0"\n')

    lines, stopped = tree.start()

    assert stopped
    assert lines[0] == "the required component obs is missing (se -> obs)."
    assert lines[1] == ("No remote's owner offers a repository obs marked as a component with a release its "
                        "pin ^4.0 admits (read: origin).")
    assert "  origin: git.example.org/team marks no repository obs as a component" in lines
    assert lines[-1] == "Add a remote of an owner that offers it: git remote add <remote> <address>"
    assert not (tree.root / se_modules.MODULES_DIR / "obs").exists(), "nothing half-placed"


def test_a_remote_that_could_not_be_read_is_named_with_gits_message(tree, monkeypatch):
    monkeypatch.setenv(se_modules.LISTING_VARIABLE, "off")  # the repository beside origin, read directly
    tree.components('[components.obs]\nversion = "^4.0"\n')

    lines, stopped = tree.start()

    assert stopped and lines[0] == "the required component obs is missing (se -> obs)."
    unread = [line for line in lines if line.startswith("  origin: ")]
    assert len(unread) == 1 and " could not be read: git ls-remote --tags " in unread[0], lines
    assert unread[0].split(" failed in ", 1)[1].split(": ", 1)[1], "git's own message follows"


def test_an_optional_component_missing_is_one_line_and_the_start_goes_on(tree):
    lib = tree.release("lib", "1.0.0")
    tree.list({"git.example.org/team": ["lib"]})
    tree.components('[components.style]\nversion = "^1"\noptional = true\n\n[components.lib]\nversion = "^1"\n')

    lines, stopped = tree.start()

    assert not stopped
    assert lines == ["optional component se -> style not found on any remote's owner"]
    assert git(tree.root / se_modules.MODULES_DIR / "lib", "rev-parse", "HEAD") == lib
    assert se_modules.read_lock(tree.root) == {"lib": ("1.0.0", lib)}


def test_a_start_with_every_component_placed_at_its_locked_commit_asks_no_remote(tree, door_fake, monkeypatch):
    tree.release("lib", "1.0.0")
    tree.list({"git.example.org/team": ["lib"]})
    tree.components('[components.lib]\nversion = "^1"\n')
    assert tree.start() == ([], False)
    assert any("ls-remote" in call for call in door_fake.calls), "the first start found lib on its remote"
    shutil.rmtree(tree.folders)  # no remote offers anything now
    monkeypatch.setenv(se_modules.LISTING_VARIABLE, "fake:" + (tree.folders / "gone.json").as_posix())
    door_fake.calls.clear()

    assert tree.start() == ([], False)

    asked = [call for call in door_fake.calls if {"ls-remote", "fetch", "clone"} & set(call)]
    assert asked == [], "a placed tree asks no remote"


# The tree's runtimes (docs/components.md "Runtimes"): the union over the tree, checked before any
# component runs, what se.toml's [runme] entries get got through RUNME.


def test_a_tree_needing_two_runtimes_one_missing_stops_the_start_before_any_component_runs_naming_it(tree):
    tree.release("lib", "1.0.0", '[runtimes]\ngo = "^1.22"\n')
    tree.list({"git.example.org/team": ["lib"]})
    tree.components('[runtimes]\nuv = "^0.5"\n\n[components.lib]\nversion = "^1"\n')
    tree.machine({"uv": "0.5.4"})

    lines, stopped = tree.start()

    assert stopped, "the core never starts"
    assert lines[0] == ("the component tree needs 1 runtime this machine lacks; no component "
                        "runs until each is present:")
    assert lines[1:] == ["  go ^1.22 (for se -> lib): missing; se.toml [runme] names no way to get it: add an "
                         "entry get go <way> <what> (RUNME.sh's header), or install go yourself"]
    assert not (tree.root / se_modules.LOCK).exists(), "nothing locked"


def test_a_runtime_the_runme_entries_get_is_got_through_runme_and_the_start_goes_on(tree):
    tree.release("lib", "1.0.0", '[runtimes]\ngo = "^1.22"\n')
    tree.list({"git.example.org/team": ["lib"]})
    tree.components('[components.lib]\nversion = "^1"\n\n' + se_runtimes.runme_settings(
        ["path ~/.local/bin", "get go apt golang", "get go unix ./get-go.sh", "run se"]))
    tree.machine({}, {"go": "1.23.0"})

    lines, stopped = tree.start()

    assert not stopped
    assert lines == ["runtime go 1.23.0: got through RUNME (for se -> lib)"]
    conf = se_runtimes.runme_lines(tree.root / se_runtimes.GET_DIR)
    assert conf[0] == f"path {(Path.home() / '.local' / 'bin').as_posix()}"
    assert conf[1:3] == ["need go command go", "get go apt golang"]
    assert conf[3].startswith("get go unix cd ") and conf[3].endswith(" && ./get-go.sh"), "a command runs in the root"
    assert conf[-1] == "run true"


def test_a_runtime_runme_cannot_get_or_at_a_version_its_range_refuses_is_named_with_the_remedy(tree):
    tree.release("lib", "1.0.0", '[runtimes]\ngo = "^1.22"\npython = "^3.12"\n')
    tree.list({"git.example.org/team": ["lib"]})
    tree.components('[runtimes]\npython = "^3.11"\n\n[components.lib]\nversion = "^1"\n\n'
                    + se_runtimes.runme_settings(["get go apt golang", "run se"]))
    tree.machine({"python": "3.11.4"})

    lines, stopped = tree.start()

    assert stopped
    assert lines[1:] == [
        "  python ^3.11 and ^3.12 (for se, se -> lib): found 3.11.4, outside the range; install a python it admits",
        "  go ^1.22 (for se -> lib): missing; RUNME could not get it: go is missing; run: golang"]


def test_two_ranges_of_one_runtime_that_admit_no_common_version_stop_the_start_naming_both(tree):
    tree.release("lib", "1.0.0", '[runtimes]\npython = "^3.12"\n')
    tree.list({"git.example.org/team": ["lib"]})
    tree.components('[runtimes]\npython = "~3.11.2"\n\n[components.lib]\nversion = "^1"\n')
    tree.machine({"python": "3.12.1"})

    lines, stopped = tree.start()

    assert stopped
    assert lines == ["runtime python: se -> lib needs ^3.12 and se needs ~3.11.2, and no "
                     "version of python admits both; align the two ranges"]


@pytest.mark.parametrize(("table", "refusal"), [
    ('[runtimes]\ncobol = "^1"\n', "se.toml: runtime 'cobol' is none SE knows; known: go, node, "
                                    "python, uv (se_runtimes.py PROBES adds one)"),
    ('[runtimes]\ngo = ">=1.22"\n', "se.toml: runtime go: module go: version must be a semver range "
                                     "such as ^1.4, ~1.4.2, 1.4.2 or >=1.2,<2, got '>=1.22'"),
    ('[[runtimes]]\ngo = "^1"\n', 'se.toml: [runtimes] must be a table of <runtime> = "<version range>"'),
])
def test_a_runtimes_table_it_cannot_read_stops_the_start_naming_it(tree, table, refusal):
    tree.components(table)
    tree.machine({"go": "1.23.0"})

    assert tree.start() == ([refusal], True)


def test_sync_quiet_prints_only_what_the_run_says_and_its_refusal_with_exit_1(tree, capsys):
    tree.components('[components.obs]\nversion = "^4.0"\n')

    code = se_modules.main(["--root", str(tree.root), "--local", str(tree.local), "sync", "--quiet"])

    captured = capsys.readouterr()
    assert code == 1 and captured.out == ""
    assert captured.err.startswith("error: the required component obs is missing (se -> obs).\n")
    lib = tree.release("lib", "1.0.0")
    tree.list({"git.example.org/team": ["lib"]})
    tree.components('[components.lib]\nversion = "^1"\n')
    assert se_modules.main(["--root", str(tree.root), "--local", str(tree.local), "sync", "--quiet"]) == 0
    assert capsys.readouterr().out == "", "a placed component's line is not the start's"
    assert git(tree.root / se_modules.MODULES_DIR / "lib", "rev-parse", "HEAD") == lib


# The boot's and the update's reads and moves of the tree, and the refresh's lock (components/start).


def tag(repo: Path, version: str) -> str:
    """One more commit in `repo`, tagged `v<version>`."""
    write(repo / "version.txt", f"{version}\n")
    git(repo, "add", "-A")
    git(repo, "commit", "-q", "-m", f"{version}")
    git(repo, "tag", f"v{version}")
    return git(repo, "rev-parse", "HEAD")


def test_breaking_json_lists_each_pin_with_what_the_boot_reads_of_it(tree, capsys):
    tree.release("lib", "1.0.0")
    newest = tag(tree.folders / "team" / "lib.git", "2.0.0")
    tree.list({"git.example.org/team": ["lib"]})
    tree.components('[components.lib]\nversion = "^1"\n')
    assert tree.start() == ([], False)
    assert se_modules.main(["--root", str(tree.root), "--local", str(tree.local), "breaking", "--json"]) == 0
    found = json.loads(capsys.readouterr().out)
    assert found == {"pins": [{"path": ["se"], "name": "lib", "version": "^1", "go": None, "ref": found["pins"][0]["ref"],
                               "base": "1.0.0", "newest": "2.0.0", "admitted": "1.0.0", "reasons": [], "beyond": True,
                               "breaking": True, "pin": "^1", "line": "se pins lib ^1, newest 2.0.0",
                               "arrow": "se -> lib"}], "notes": []}
    assert newest


def test_sync_unlock_locks_a_range_at_the_newest_release_it_admits(tree):
    tree.release("lib", "1.0.0")
    tree.list({"git.example.org/team": ["lib"]})
    tree.components('[components.lib]\nversion = "^1"\n')
    assert tree.start() == ([], False)
    newer = tag(tree.folders / "team" / "lib.git", "1.1.0")
    args = ["--root", str(tree.root), "--local", str(tree.local), "sync", "--quiet"]
    assert se_modules.main(args) == 0
    assert se_modules.read_lock(tree.root)["lib"][0] == "1.0.0", "a placed lock stays"
    assert se_modules.main([*args, "--unlock", "lib"]) == 0
    assert se_modules.read_lock(tree.root)["lib"] == ("1.1.0", newer)


def test_lock_sets_one_entry_and_keeps_the_others(tree, capsys):
    tree.components('[components.lib]\nversion = "^1"\n')
    se_modules.write_lock(tree.root, {"tool": ("1.0.0", "b" * 40)})
    assert se_modules.main(["--root", str(tree.root), "lock", "lib", "1.1.0", "A" * 40]) == 0
    assert se_modules.read_lock(tree.root) == {"lib": ("1.1.0", "a" * 40), "tool": ("1.0.0", "b" * 40)}
    assert se_modules.main(["--root", str(tree.root), "lock", "lib", "one", "a" * 40]) == 1
    assert capsys.readouterr().err == "error: lock lib: needs a version MAJOR.MINOR.PATCH and a full commit\n"
