# se:template se/python-test 1.0.0
"""The version's copies (scripts/work_tickets.py copied_versions, docs/settings.md "Version
copies"): beside the file that owns a project's version, pyproject.toml, uv.lock's entry of the
project and package.json copy it for a package manager. A release writes the new version into each
in its own commit, every landing writes the owner's version into each, and a release whose files
still disagree is refused, naming each file and its version."""

from __future__ import annotations

from pathlib import Path

import pytest

from test_push_guard import IDENTITY, checkout, commit, git, work_tickets  # noqa: F401  (the fixture)

PYPROJECT = '[project]\nname = "Alice_Lib"\nversion = "{version}"\n\n[tool.uv]\npackage = false\n'
UV_LOCK = ('version = 1\nrequires-python = ">=3.11"\n\n[[package]]\nname = "alice-lib"\n'
           'version = "{version}"\nsource = {{ virtual = "." }}\n\n[[package]]\nname = "pytest"\n'
           'version = "8.4.0"\nsource = {{ registry = "https://pypi.example/simple" }}\n')
PACKAGE_JSON = '{{\n  "name": "alice-lib",\n  "version": "{version}",\n  "dependencies": {{\n    "x": "1.0.0"\n  }}\n}}\n'


def released_project(root: Path, *, se: str = "1.0.0", copies: str = "1.0.0") -> None:
    """main at se.toml's version `se`, tagged, with pyproject.toml, uv.lock and package.json at
    `copies`, and one patch integration since the tag."""
    (root / "se.toml").write_text(f'{IDENTITY}version = "{se}"\n', encoding="utf-8")
    (root / "pyproject.toml").write_text(PYPROJECT.format(version=copies), encoding="utf-8")
    (root / "uv.lock").write_text(UV_LOCK.format(version=copies), encoding="utf-8")
    (root / "package.json").write_text(PACKAGE_JSON.format(version=copies), encoding="utf-8")
    commit(root, name="base.txt", text="released")
    git(root, "tag", f"v{se}")
    git(root, "switch", "-q", "-c", "fix/topic")
    commit(root, name="fix.txt")
    git(root, "switch", "-q", "main")
    git(root, "merge", "-q", "--no-ff", "-m", "Integrate fix/topic: fix", "-m", "Release-kind: minor",
        "fix/topic")


def test_a_release_raises_se_toml_and_every_copy_in_its_own_commit(checkout):
    released_project(checkout)

    assert work_tickets.release(checkout, "main") == ("v1.1.0", [("fix/topic", "minor")])
    assert git(checkout, "log", "-1", "--format=%s") == "Release v1.1.0"
    for name in ("se.toml", "pyproject.toml", "uv.lock", "package.json"):  # the release commit's
        assert '"1.0.0"' in git(checkout, "show", f"HEAD~1:{name}"), name
        assert '"1.1.0"' in git(checkout, "show", f"HEAD:{name}"), name
    assert (checkout / "pyproject.toml").read_text(encoding="utf-8") == PYPROJECT.format(version="1.1.0")
    # Only the project's own entry moved: pytest's 8.4.0 stays, byte for byte.
    assert (checkout / "uv.lock").read_text(encoding="utf-8") == UV_LOCK.format(version="1.1.0")
    assert (checkout / "package.json").read_text(encoding="utf-8") == PACKAGE_JSON.format(version="1.1.0")
    assert work_tickets.version_problems(checkout) == []


def test_a_release_brings_stale_copies_to_the_new_version_and_says_so(checkout, capsys):
    """obs-html's: se.toml at its release, pyproject.toml left behind; the release writes them all."""
    released_project(checkout, copies="0.1.0")

    assert work_tickets.release(checkout, "main") == ("v1.1.0", [("fix/topic", "minor")])
    for name in ("se.toml", "pyproject.toml", "uv.lock", "package.json"):
        assert '"1.1.0"' in git(checkout, "show", f"HEAD:{name}"), name
    assert "Release: 1.1.0 written into pyproject.toml, uv.lock, package.json beside se.toml" in (
        capsys.readouterr().out)


def test_a_release_whose_version_files_still_disagree_is_refused_naming_each_file(checkout):
    released_project(checkout)
    (checkout / "go.mod").write_text("module alice-lib/v3\n\ngo 1.24\n", encoding="utf-8")
    commit(checkout, name="go.txt")
    before = git(checkout, "rev-parse", "HEAD")

    with pytest.raises(work_tickets.QueueError) as refused:
        work_tickets.release(checkout, "main")
    assert str(refused.value) == (
        "Cannot release v1.1.0: the version files disagree: se.toml 1.1.0 (the owner), go.mod "
        "module alice-lib/v3, whose path names major 3; se.toml, pyproject.toml, uv.lock, "
        "package.json are restored and nothing was committed")
    assert git(checkout, "rev-parse", "HEAD") == before
    assert git(checkout, "status", "--porcelain") == ""
    assert '"1.0.0"' in (checkout / "pyproject.toml").read_text(encoding="utf-8")


def test_a_first_tag_whose_copies_disagree_is_refused_naming_each_file_and_its_version(checkout):
    (checkout / "se.toml").write_text(f'{IDENTITY}version = "0.3.0"\n', encoding="utf-8")
    (checkout / "pyproject.toml").write_text(PYPROJECT.format(version="0.1.0"), encoding="utf-8")
    commit(checkout, name="first.txt")

    with pytest.raises(work_tickets.QueueError) as refused:
        work_tickets.release(checkout, "main")
    assert str(refused.value) == (
        "Cannot release v0.3.0, the first tag of project.version: the version files disagree: "
        "se.toml 0.3.0 (the owner), pyproject.toml 0.1.0; write 0.3.0 into each and push")


def test_a_copy_git_ignores_is_none_and_a_dynamic_version_is_none(checkout):
    (checkout / "se.toml").write_text(f'{IDENTITY}version = "2.0.0"\n', encoding="utf-8")
    (checkout / ".gitignore").write_text("uv.lock\n", encoding="utf-8")
    (checkout / "uv.lock").write_text(UV_LOCK.format(version="0.1.0"), encoding="utf-8")
    (checkout / "pyproject.toml").write_text(
        '[project]\nname = "alice-lib"\ndynamic = ["version"]\n', encoding="utf-8")
    assert work_tickets.copied_versions(checkout) == {}
    assert work_tickets.version_problems(checkout) == []


@pytest.mark.parametrize(("module", "version", "found"), [
    ("alice-lib", "2.0.0", "go.mod module alice-lib, whose path names no major"),
    ("alice-lib/v2", "1.4.0", "go.mod module alice-lib/v2, whose path names major 2"),
    ("alice-lib/v3", "2.0.0", "go.mod module alice-lib/v3, whose path names major 3"),
    ("alice-lib/v2", "2.1.0", None),
    ("alice-lib", "0.9.0", None),
    ("alice-lib/v1", "1.0.0", None),
])
def test_go_mod_s_major_is_checked_against_the_version(tmp_path, fake_git_door, module, version, found):
    (tmp_path / "se.toml").write_text(f'[project]\nversion = "{version}"\n', encoding="utf-8")
    (tmp_path / "go.mod").write_text(f"module {module}\n\ngo 1.24\n", encoding="utf-8")
    assert work_tickets.version_problems(tmp_path) == ([found] if found else [])
    # Nothing writes go.mod: its major moves with the module path and its imports.
    work_tickets.write_version_copies(tmp_path, (9, 0, 0))
    assert (tmp_path / "go.mod").read_text(encoding="utf-8") == f"module {module}\n\ngo 1.24\n"


def test_a_binary_s_root_release_toml_owns_the_copies_where_se_toml_names_no_version(
        tmp_path, fake_git_door):
    """kern's: se.toml names no version, its [binary] release.toml at the root does."""
    (tmp_path / "se.toml").write_text('[project]\n[binary]\nrelease = "release.toml"\n', encoding="utf-8")
    (tmp_path / "release.toml").write_text('version = "4.5.0"\n', encoding="utf-8")
    (tmp_path / "pyproject.toml").write_text(PYPROJECT.format(version="0.0.0"), encoding="utf-8")
    assert work_tickets.owned_version(tmp_path) == ("release.toml", (4, 5, 0))
    assert work_tickets.version_disagreement(tmp_path) == (
        "the version files disagree: release.toml 4.5.0 (the owner), pyproject.toml 0.0.0")
    assert work_tickets.write_version_copies(tmp_path, (4, 5, 0)) == ["pyproject.toml"]
    assert work_tickets.version_disagreement(tmp_path) is None


def test_a_repository_that_names_no_version_has_no_copies_to_check(tmp_path, fake_git_door):
    (tmp_path / "se.toml").write_text("[project]\n", encoding="utf-8")
    (tmp_path / "pyproject.toml").write_text(PYPROJECT.format(version="0.1.0"), encoding="utf-8")
    assert work_tickets.owned_version(tmp_path) is None
    assert work_tickets.version_problems(tmp_path) == []
