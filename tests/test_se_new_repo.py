"""`se new repo` (docs/applications.md "New repository"): an empty GitHub repository filled from the
templates `software` and `software-<kind>`, its settings applied through the GitHub door; run again,
it changes nothing and names what differs.

The repository is a bare one in the fake git (tests/fake_git.py); GitHub is FakeGitHub below, which
answers the REST calls `se_new.apply_settings` makes as GitHub's REST API does. The templates are
SE's own, scaffolded by the Go engine.
"""

from __future__ import annotations

import tomllib
from pathlib import Path

import pytest

import git_door
import se
import se_new

ROOT = Path(__file__).resolve().parents[1]


class FakeGitHub:
    """GitHub's REST API for one repository, in memory: its settings, labels, rulesets and workflow
    permissions; `refused` names the paths the door may not reach, as the cloud's proxy refuses
    Actions paths."""

    def __init__(self, full: str, refused: tuple[str, ...] = ()) -> None:
        self.full = full
        self.repository = {"full_name": full, "default_branch": "main", "has_wiki": True,
                           "allow_merge_commit": True, "allow_rebase_merge": True}
        self.labels: dict[str, dict] = {"bug": {"name": "bug", "color": "d73a4a", "description": "Something isn't working"}}
        self.rulesets: list[dict] = []
        self.workflow = {"default_workflow_permissions": "write", "can_approve_pull_request_reviews": True}
        self.refused = refused
        self.writes: list[tuple[str, str]] = []

    def __call__(self, method: str, path: str, data: dict | None = None) -> object:
        base = f"repos/{self.full}"
        route = path.split("?")[0].removeprefix(base)
        if any(route.startswith(part) for part in self.refused):
            raise se_new.DoorRefused(f"gh api failed: HTTP 403 for {path}")
        if method != "GET":
            self.writes.append((method, route))
        if route == "" and method == "GET":
            return dict(self.repository)
        if route == "" and method == "PATCH":
            self.repository.update(data)
            return dict(self.repository)
        if route == "/labels" and method == "GET":
            page = int(path.split("page=")[-1]) if "&page=" in path else 1
            return list(self.labels.values()) if page == 1 else []
        if route == "/labels" and method == "POST":
            self.labels[data["name"]] = dict(data)
            return data
        if route.startswith("/labels/") and method == "PATCH":
            from urllib.parse import unquote
            name = unquote(route.removeprefix("/labels/"))
            self.labels[name].update(data)
            return self.labels[name]
        if route == "/rulesets" and method == "GET":
            return [{"id": r["id"], "name": r["name"]} for r in self.rulesets]
        if route == "/rulesets" and method == "POST":
            self.rulesets.append({"id": len(self.rulesets) + 1, **data})
            return self.rulesets[-1]
        if route.startswith("/rulesets/"):
            found = next(r for r in self.rulesets if r["id"] == int(route.rsplit("/", 1)[1]))
            if method == "PUT":
                found.update(data)
            return found
        if route == "/actions/permissions/workflow":
            if method == "PUT":
                self.workflow.update(data)
            return dict(self.workflow)
        raise AssertionError(f"FakeGitHub has no answer for {method} {path}")


@pytest.fixture
def remote(tmp_path: Path, fake_git_door, monkeypatch) -> Path:
    """An empty bare repository in the fake git, the one `se new repo` reaches for any name."""
    bare = tmp_path / "remote" / "se-pylib.git"
    bare.parent.mkdir()
    assert git_door.run("init", "-q", "--bare", str(bare)).returncode == 0
    monkeypatch.setattr(se_new, "repository_url", lambda se_root, owner, name: str(bare))
    monkeypatch.setattr(se_new._sibling("public_check"), "main", lambda argv: 0)
    return bare


def main_files(bare: Path) -> set[str]:
    listed = git_door.run("ls-tree", "-r", "--name-only", "main", cwd=bare)
    assert listed.returncode == 0, listed.stderr
    return set(listed.stdout.split())


def main_text(bare: Path, path: str) -> str:
    shown = git_door.run("show", f"main:{path}", cwd=bare)
    assert shown.returncode == 0, shown.stderr
    return shown.stdout


@pytest.mark.parametrize("kind", ["python-library", "go-library", "templates"])
def test_it_fills_an_empty_repository_and_a_second_run_changes_nothing(remote: Path, kind: str):
    github = FakeGitHub("alice/se-pylib")
    lines, code = se_new.repo("alice/se-pylib", kind, se_root=ROOT, api=github)
    assert code == 0, lines
    assert lines[0].startswith("se new repo: alice/se-pylib filled from the templates software and "
                               f"software-{kind}")
    files = se_new.repository_files("se-pylib", kind, se_new.KINDS[kind], ROOT,
                                    se_new._sibling("work_tickets").commit_identity(ROOT)[:2])
    assert main_files(remote) == set(files)
    for path in ("README.md", "RUNME.sh", "RUNME.ps1", "LICENSE", "AGENTS.md", "se.toml",
                 ".github/ISSUE_TEMPLATE/work.md", ".github/settings.toml", "docs/upgrading.md",
                 *(f".github/workflows/{flow}.yml" for flow in ("check", "hot", "release", "clean-branches"))):
        assert path in files, path
    assert main_text(remote, "RUNME.sh") == (ROOT / "RUNME.sh").read_text(encoding="utf-8")
    assert '<name> <name>' not in main_text(remote, "se.toml")
    # RUNME's entries are se.toml's [runme] lines (RUNME.sh's header): no RUNME.conf beside them.
    assert "RUNME.conf" not in files
    entries = tomllib.loads(main_text(remote, "se.toml"))["runme"]["lines"]
    assert len([line for line in entries if line.startswith("run ")]) == 1, entries
    assert any(line.startswith("get git winget ") for line in entries), "RUNME.ps1 reads Git's winget id there"
    assert {"se.lock", "uv.lock"} <= set(main_text(remote, ".gitignore").split())
    if kind != "templates":
        assert "templates/README.md" in files
    settings = tomllib.loads(files[".github/settings.toml"])
    assert {key: github.repository[key] for key in settings["repository"]} == settings["repository"]
    for name, label in settings["labels"].items():
        assert {key: github.labels[name][key] for key in ("color", "description")} == label
    assert "repo:se-pylib" in github.labels
    assert [r["name"] for r in github.rulesets] == ["main"]
    assert github.workflow == settings["actions"]

    writes = list(github.writes)
    again, code = se_new.repo("alice/se-pylib", kind, se_root=ROOT, api=github)
    assert code == 0, again
    assert again == ["se new repo: alice/se-pylib is set up: every file and setting is the template's; nothing changed"]
    assert github.writes == writes


def test_a_second_run_names_each_setting_that_differs_and_changes_none(remote: Path):
    github = FakeGitHub("alice/se-pylib")
    se_new.repo("alice/se-pylib", "python-library", se_root=ROOT, api=github)
    github.repository["allow_merge_commit"] = True
    del github.labels["se-person"]
    github.labels["work"]["color"] = "ffffff"
    github.rulesets[0]["rules"] = [rule for rule in github.rulesets[0]["rules"] if rule["type"] != "deletion"]
    writes = list(github.writes)
    lines, code = se_new.repo("alice/se-pylib", "python-library", se_root=ROOT, api=github)
    assert code == 1
    assert "differs: repository allow_merge_commit is True, the template says False" in lines
    assert "differs: label se-person is missing" in lines
    assert any(line.startswith("differs: label work is") for line in lines)
    assert any(line.startswith("differs: ruleset main is") for line in lines)
    assert github.writes == writes


def test_a_setting_the_door_cannot_reach_is_an_owners_step(remote: Path):
    github = FakeGitHub("alice/se-pylib", refused=("/actions",))
    lines, code = se_new.repo("alice/se-pylib", "go-library", se_root=ROOT, api=github)
    assert code == 0
    step = [line for line in lines if line.startswith("Owner's step:")]
    assert len(step) == 1 and "Workflow permissions" in step[0] and "default_workflow_permissions" in step[0]


def test_every_label_se_reads_is_one_the_template_sets():
    """The template is the one list of labels a repository gets: each label constant SE's scripts
    read is in it (the `repo:` label is the repository's own)."""
    import re
    text = (ROOT / "templates" / "software.md").read_text(encoding="utf-8")
    template = set(re.findall(r"^\[labels\.\"?([^\]\"]+)\"?\]$", text, re.MULTILINE))
    constants = set()
    for script in (ROOT / "scripts").glob("*.py"):
        constants |= set(re.findall(r"^[A-Z_]*LABELS? = \"([a-z-]+)\"$", script.read_text(encoding="utf-8"), re.MULTILINE))
    assert constants and constants <= template, sorted(constants - template)


def test_it_refuses_a_repository_that_is_no_owner_and_name():
    with pytest.raises(se_new.NewError, match="no repository"):
        se_new.repo("se-pylib", "python-library", se_root=ROOT, api=FakeGitHub("x/y"))
    with pytest.raises(se_new.NewError, match="no kind"):
        se_new.repo("alice/se-pylib", "rust-library", se_root=ROOT, api=FakeGitHub("x/y"))


def test_the_command_line_names_its_kinds(capsys):
    with pytest.raises(SystemExit):
        se.main(["new", "repo", "alice/se-pylib", "--kind", "nothing"])
    assert "python-library" in capsys.readouterr().err


def test_the_go_library_holds_no_version_literal_and_embeds_release_toml(fake_git_door):
    """The version's one owner is release.toml (docs/settings.md "Version copies"): the Go library
    derives its Version from it, embedded, so a landing that raises release.toml moves it too."""
    import re
    files = se_new.repository_files("se-golib", "go-library", se_new.KINDS["go-library"], ROOT,
                                    ("alice", "alice"))
    release = tomllib.loads(files["release.toml"])["version"]
    sources = {path: text for path, text in files.items() if path.endswith(".go")}
    assert sources, sorted(files)
    for path, text in sources.items():
        assert not re.search(r'"v?\d+\.\d+\.\d+"', text), f"{path} holds a version literal"
        assert release not in text, path
    package = next(text for path, text in sources.items() if not path.endswith("_test.go"))
    assert "//go:embed release.toml\nvar release string\n" in package
    assert "var Version = version(release)\n" in package
