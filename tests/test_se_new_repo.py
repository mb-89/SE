"""`se new repo` (docs/applications.md "New repository"): an empty GitHub repository filled from the
templates `software` and `software-<kind>`, its settings applied through the GitHub door; run again,
it changes nothing and names what differs.

The repository is a bare one in the fake git (tests/fake_git.py); GitHub is tests/fake_rest_github.py,
which answers the REST calls SE's settings code makes as GitHub's REST API does. The templates are
SE's own, scaffolded by the Go engine; the settings are SE's, fleet/settings.toml.
"""

from __future__ import annotations

import tomllib
from pathlib import Path

import pytest

import git_door
import se
import se_new
from fake_rest_github import RestGitHub

ROOT = Path(__file__).resolve().parents[1]
FULL = "alice/se-pylib"
fleet_settings = se_new._sibling("fleet_settings")


def door(github: RestGitHub):
    """The GitHub door `se_new.repo` calls, answered by `github` as gh's REST calls are."""
    def api(method: str, path: str, data: dict | None = None) -> object:
        try:
            return github.route(method, path, data)
        except PermissionError as error:
            raise fleet_settings.Refused(f"gh: Resource not accessible (HTTP 403): {error}") from None
        except LookupError as error:
            raise fleet_settings.Refused(f"gh: Not Found (HTTP 404): {error}") from None
    return api


def fake_github(refused: tuple[str, ...] = ()) -> RestGitHub:
    github = RestGitHub(refused=set(refused))
    github.repository(FULL, files=())
    return github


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
    github = fake_github()
    lines, code = se_new.repo(FULL, kind, se_root=ROOT, api=door(github))
    assert code == 0, lines
    assert lines[0].startswith("se new repo: alice/se-pylib filled from the templates software and "
                               f"software-{kind}")
    files = se_new.repository_files("se-pylib", kind, se_new.KINDS[kind], ROOT,
                                    se_new._sibling("work_tickets").commit_identity(ROOT)[:2])
    assert main_files(remote) == set(files)
    for path in ("README.md", "RUNME.sh", "RUNME.ps1", "LICENSE", "AGENTS.md", "se.toml",
                 ".github/ISSUE_TEMPLATE/work.md", "docs/upgrading.md", "release.toml",
                 *(f".github/workflows/{flow}.yml" for flow in ("check", "hot", "release", "clean-branches"))):
        assert path in files, path
    assert ".github/settings.toml" not in files  # SE's fleet/settings.toml owns the settings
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
    settings = fleet_settings.for_repository(fleet_settings.load(ROOT), "se-pylib")
    assert {key: github.repositories[FULL][key] for key in settings["repository"]} == settings["repository"]
    labels = {label["name"]: label for label in github.labels[FULL]}
    for name, label in settings["labels"].items():
        assert {key: labels[name][key] for key in ("color", "description")} == label
    assert labels["repo:se-pylib"]["description"] == "Work for se-pylib"
    assert [r["name"] for r in github.rulesets[FULL]] == [settings["ruleset"]["name"]]
    assert github.workflow_permissions[FULL] == settings["actions"]

    writes = list(github.writes)
    again, code = se_new.repo(FULL, kind, se_root=ROOT, api=door(github))
    assert code == 0, again
    assert again == ["se new repo: alice/se-pylib is set up: every file is the templates' and every "
                     "setting SE's; nothing changed"]
    assert github.writes == writes


def test_a_second_run_names_each_setting_that_differs_and_changes_none(remote: Path):
    github = fake_github()
    se_new.repo(FULL, "python-library", se_root=ROOT, api=door(github))
    github.repositories[FULL]["allow_merge_commit"] = True
    github.labels[FULL] = [label for label in github.labels[FULL] if label["name"] != "se-person"]
    next(label for label in github.labels[FULL] if label["name"] == "work")["color"] = "ffffff"
    ruleset = github.rulesets[FULL][0]
    ruleset["rules"] = [rule for rule in ruleset["rules"] if rule["type"] != "deletion"]
    writes = list(github.writes)
    lines, code = se_new.repo(FULL, "python-library", se_root=ROOT, api=door(github))
    assert code == 1
    assert "differs: repository.allow_merge_commit: recorded false, live true" in lines
    assert "differs: labels.\"se-person\": recorded 'se-person', not live" in lines
    assert 'differs: labels."work".color: recorded "ededed", live "ffffff"' in lines
    assert "differs: ruleset.block_deletion: recorded true, live false" in lines
    assert github.writes == writes


def test_a_setting_the_door_cannot_reach_is_an_owners_step(remote: Path):
    github = fake_github(refused=(f"{FULL}/actions",))
    lines, code = se_new.repo(FULL, "go-library", se_root=ROOT, api=door(github))
    assert code == 0
    steps = [line for line in lines if line.startswith("Owner's step:")]
    actions = fleet_settings.load(ROOT)["actions"]
    assert len(steps) == len(actions) and all("Workflow permissions" in step for step in steps)
    assert any("actions.default_workflow_permissions" in step for step in steps)
    assert lines[-len(steps):] == steps  # the owner's steps come last


def test_it_refuses_a_repository_that_is_no_owner_and_name():
    with pytest.raises(se_new.NewError, match="no repository"):
        se_new.repo("se-pylib", "python-library", se_root=ROOT, api=door(fake_github()))
    with pytest.raises(se_new.NewError, match="no kind"):
        se_new.repo(FULL, "rust-library", se_root=ROOT, api=door(fake_github()))


def test_the_command_line_says_a_refusal_and_exits_1(capsys):
    assert se.main(["new", "repo", "se-pylib", "--kind", "python-library"]) == 1
    assert capsys.readouterr().err.startswith("se new repo: 'se-pylib' is no repository")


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
