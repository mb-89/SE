# se:template se/python-test 1.0.0
"""The version where the repository keeps it (scripts/work_tickets.py version_file, docs/settings.md
"Project settings"): a repository made from the `software` template keeps it in release.toml, each
landing raises it by the field report's Release kind and its own release workflow cuts the tag, so
nothing calls `release` there; se.toml [project].version stays the owner everywhere else."""

from __future__ import annotations

import tomllib
from pathlib import Path

import pytest

import fake_processes as fakes
from test_component_versions import git_run, land, version_on_main, work_branch
from test_work_ticket_issues import (  # noqa: F401  (the landing's fixtures: checkout, GitHub, config)
    git_ok, github, local_config, main_checkout, squashed_onto_origin, work_tickets,
)

pytestmark = pytest.mark.usefixtures("fake_git_door", "issue_rule_passes")

# The software template's release.toml (templates/software.md "release.toml"), its marker aside.
RELEASE = ("# The release: the version the next release carries. A push to main that changes it\n"
           "# cuts the release v<version>; a landing raises it by the kind the field report states.\n"
           'version = "{version}"\n')
RELEASE_YML = "name: release\non:\n  push:\n    branches: [main]\n"


def software_template_on_main(checkout: Path, version: str = "0.1.0", se_toml: str = "") -> None:
    """Origin's main as `se new repo` leaves it: release.toml at `version` beside the release
    workflow that cuts it, and se.toml naming no version."""
    git_ok("-C", str(checkout), "fetch", "-q", "origin")
    git_ok("-C", str(checkout), "reset", "-q", "--hard", "origin/main")
    (checkout / "release.toml").write_text(RELEASE.format(version=version), encoding="utf-8",
                                           newline="\n")
    (checkout / ".github" / "workflows").mkdir(parents=True)
    (checkout / ".github" / "workflows" / "release.yml").write_text(RELEASE_YML, encoding="utf-8",
                                                                    newline="\n")
    if se_toml:
        with (checkout / "se.toml").open("a", encoding="utf-8") as stream:
            stream.write(se_toml)
    git_ok("-C", str(checkout), "add", "-A")
    git_ok("-C", str(checkout), "commit", "-q", "-m", "software template")
    git_ok("-C", str(checkout), "push", "-q", "origin", "HEAD:main")


def no_release(*_arguments, **_options):
    raise AssertionError("a landing in a software-template repository calls no release")


@pytest.mark.distinct("asserts the landed release.toml and that nothing released")
def test_a_minor_landing_raises_release_toml_and_calls_no_release(
        main_checkout, monkeypatch, github, capsys):
    monkeypatch.setattr(work_tickets, "public_check_enabled", lambda root: False)
    for name in ("release", "land_release", "build_release", "set_project_version"):
        monkeypatch.setattr(work_tickets, name, no_release)
    software_template_on_main(main_checkout)
    head = work_branch(main_checkout, "feature/first", {"src.txt": "first\n"})

    commit = land(main_checkout, monkeypatch, "feature/first", head, 7)  # its report: minor
    assert squashed_onto_origin(main_checkout, commit)
    assert version_on_main(main_checkout, "release.toml") == "0.2.0"
    landed = git_run(main_checkout, "show", "origin/main:release.toml", check=True).stdout
    assert landed == RELEASE.format(version="0.2.0")  # only the value moved, byte for byte
    assert ("Version: release.toml 0.1.0 -> 0.2.0 (minor); the push to main cuts v0.2.0 through "
            "the repository's release workflow") in capsys.readouterr().out


@pytest.mark.distinct("asserts the integration branch's number wins over the branch's own")
def test_a_branch_that_raised_release_toml_itself_lands_at_main_s_version_raised_once(
        main_checkout, monkeypatch, github):
    monkeypatch.setattr(work_tickets, "public_check_enabled", lambda root: False)
    software_template_on_main(main_checkout, "0.3.1")
    head = work_branch(main_checkout, "feature/first", {"release.toml": RELEASE.format(version="0.9.0")})

    commit = land(main_checkout, monkeypatch, "feature/first", head, 7)
    assert squashed_onto_origin(main_checkout, commit)
    assert version_on_main(main_checkout, "release.toml") == "0.4.0"


def test_the_landing_regenerates_what_release_build_copies_the_version_into(
        main_checkout, monkeypatch, github, fake_processes, capsys):
    monkeypatch.setattr(work_tickets, "public_check_enabled", lambda root: False)
    software_template_on_main(main_checkout, se_toml='release_build = ["copy-version"]\n')
    copies: list[str] = []

    def copy_version(invocation: fakes.Invocation) -> fakes.Answer:
        root = invocation.cwd
        version = (root / "release.toml").read_text(encoding="utf-8").split('"')[1]
        copies.append(version)
        (root / "VERSION").write_text(version + "\n", encoding="utf-8", newline="\n")
        return fakes.Answer()

    fake_processes.on("copy-version", copy_version)
    head = work_branch(main_checkout, "fix/first", {"src.txt": "first\n"})
    land(main_checkout, monkeypatch, "fix/first", head, 7)

    assert copies[-1] == "0.2.0"  # the build ran on the raised release.toml, last
    assert git_run(main_checkout, "show", "origin/main:VERSION", check=True).stdout == "0.2.0\n"
    assert "Version: release.toml 0.1.0 -> 0.2.0 (minor), release_build regenerated VERSION;" in (
        capsys.readouterr().out)


def test_release_reads_the_version_from_release_toml_and_writes_nothing(
        main_checkout, monkeypatch, capsys):
    software_template_on_main(main_checkout, "0.2.0")
    before = git_run(main_checkout, "rev-parse", "HEAD", check=True).stdout

    assert work_tickets.main(["release", "--worktree", str(main_checkout)]) == 0
    out = capsys.readouterr().out
    assert "Release off" not in out
    assert ("Nothing to release: release.toml owns the version, v0.2.0, which each landing raises "
            "by its Release kind; the repository's release workflow cuts its tag on the push to "
            "main") in out
    assert git_run(main_checkout, "rev-parse", "HEAD", check=True).stdout == before


def test_release_toml_is_the_one_owner_and_se_toml_s_version_beside_it_is_refused(tmp_path):
    (tmp_path / "release.toml").write_text(RELEASE.format(version="0.1.0"), encoding="utf-8")
    (tmp_path / "se.toml").write_text('[project]\nversion = "0.1.0"\n', encoding="utf-8")
    with pytest.raises(work_tickets.QueueError) as refused:
        work_tickets.project_version(tmp_path)
    assert str(refused.value) == (
        f"{tmp_path / 'release.toml'} and project.version in {tmp_path / 'se.toml'} both name the "
        "project's version; release.toml owns it, so remove version from [project] in se.toml")

    (tmp_path / "se.toml").write_text("[project]\n", encoding="utf-8")
    assert work_tickets.project_version(tmp_path) == (0, 1, 0)
    assert work_tickets.releases_by_landing(tmp_path)


@pytest.mark.parametrize("named", ["release.toml", "./release.toml"])
def test_a_release_toml_a_binary_owns_is_no_project_version(tmp_path, named):
    """kern's release.toml is its binary's: the landing's component versions assign it from the
    field report's Component kinds, so the Release kind raises nothing a second time."""
    (tmp_path / "release.toml").write_text(RELEASE.format(version="4.5.0"), encoding="utf-8")
    (tmp_path / "se.toml").write_text(f'[project]\n[binary]\nrelease = "{named}"\n', encoding="utf-8")
    assert work_tickets.version_file(tmp_path) == tmp_path / "se.toml"
    assert work_tickets.project_version(tmp_path) is None
    assert not work_tickets.releases_by_landing(tmp_path)


def test_a_malformed_release_toml_version_is_refused_naming_the_file_and_the_remedy(tmp_path):
    (tmp_path / "release.toml").write_text('version = "v0.1"\n', encoding="utf-8")
    with pytest.raises(work_tickets.QueueError) as refused:
        work_tickets.project_version(tmp_path)
    assert str(refused.value) == (
        f"version in {tmp_path / 'release.toml'} is 'v0.1', not MAJOR.MINOR.PATCH; write it as "
        'version = "MAJOR.MINOR.PATCH" on a line of its own')


def test_the_closing_comment_names_the_release_the_landing_raised():
    assert work_tickets.release_line("https://git.example/owner/repo/pull/7", "minor", [], "v0.2.0") == (
        "Release kind: minor; the landing raised release.toml to v0.2.0, which the push to the "
        "integration branch cuts.")


# The software-python-library template's pyproject.toml (templates/software-python-library.md),
# its marker and most of its tables aside: it copies release.toml's version for the package.
PYPROJECT = '[project]\nname = "se-pylib"\nversion = "{version}"\nrequires-python = ">=3.11"\n'


def landing_suite(monkeypatch, seen: list[tuple[str, str]]) -> None:
    """The landing's suite as the library's own version test runs it on the merge
    (templates/software-python-library.md "tests/test_{{ident}}.py"): release.toml's version is
    pyproject.toml's, or it fails; each pair it read in `seen`."""
    import test_component_versions
    from test_work_ticket_issues import suite_passed

    original = test_component_versions.integration_fakes

    def fakes(monkeypatch_, head, *rest, **options):
        calls = original(monkeypatch_, head, *rest, **options)

        def version_test(root, **_):
            release = tomllib.loads((root / "release.toml").read_text(encoding="utf-8"))["version"]
            project = tomllib.loads((root / "pyproject.toml").read_text(encoding="utf-8"))["project"]
            seen.append((release, project["version"]))
            assert release == project["version"], "the library's version test fails"
            return suite_passed(root, "2 passed")

        monkeypatch_.setattr(work_tickets, "run_suite", version_test)
        return calls

    monkeypatch.setattr(test_component_versions, "integration_fakes", fakes)


@pytest.mark.distinct("asserts both version files on main and the library's version test in the landing suite")
def test_a_minor_landing_in_a_python_library_raises_release_toml_and_pyproject_together(
        main_checkout, monkeypatch, github, capsys):
    """se-pylib's next landing failed its own version test while the landing raised release.toml
    alone (#2194); the same merge now writes the new version into pyproject.toml before the suite."""
    monkeypatch.setattr(work_tickets, "public_check_enabled", lambda root: False)
    software_template_on_main(main_checkout)
    (main_checkout / "pyproject.toml").write_text(PYPROJECT.format(version="0.1.0"), encoding="utf-8",
                                                  newline="\n")
    git_ok("-C", str(main_checkout), "add", "-A")
    git_ok("-C", str(main_checkout), "commit", "-q", "-m", "python-library")
    git_ok("-C", str(main_checkout), "push", "-q", "origin", "HEAD:main")
    seen: list[tuple[str, str]] = []
    landing_suite(monkeypatch, seen)
    head = work_branch(main_checkout, "feature/first", {"src.txt": "first\n"})

    commit = land(main_checkout, monkeypatch, "feature/first", head, 7)  # its report: minor
    assert squashed_onto_origin(main_checkout, commit)
    assert version_on_main(main_checkout, "release.toml") == "0.2.0"
    assert git_run(main_checkout, "show", "origin/main:pyproject.toml", check=True).stdout == (
        PYPROJECT.format(version="0.2.0"))
    assert seen == [("0.2.0", "0.2.0")]  # the suite ran once, on the raised merge, and passed
    assert ("Version: release.toml 0.1.0 -> 0.2.0 (minor), written into pyproject.toml; the push "
            "to main cuts v0.2.0") in capsys.readouterr().out


def test_a_landing_where_se_toml_owns_the_version_brings_a_stale_copy_to_it(
        main_checkout, monkeypatch, github, capsys):
    """obs-html's: se.toml at its release, pyproject.toml left at 0.1.0; the landing raises
    nothing, as SE asks for the release, and writes se.toml's version into the copy."""
    monkeypatch.setattr(work_tickets, "public_check_enabled", lambda root: False)
    git_ok("-C", str(main_checkout), "fetch", "-q", "origin")
    git_ok("-C", str(main_checkout), "reset", "-q", "--hard", "origin/main")
    se_toml = (main_checkout / "se.toml").read_text(encoding="utf-8")
    (main_checkout / "se.toml").write_text(se_toml.replace("[project]\n", '[project]\nversion = "0.6.1"\n', 1),
                                           encoding="utf-8", newline="\n")
    (main_checkout / "pyproject.toml").write_text(PYPROJECT.format(version="0.1.0"), encoding="utf-8",
                                                  newline="\n")
    git_ok("-C", str(main_checkout), "add", "-A")
    git_ok("-C", str(main_checkout), "commit", "-q", "-m", "stale copy")
    git_ok("-C", str(main_checkout), "push", "-q", "origin", "HEAD:main")
    head = work_branch(main_checkout, "fix/first", {"src.txt": "first\n"})

    commit = land(main_checkout, monkeypatch, "fix/first", head, 7)
    assert squashed_onto_origin(main_checkout, commit)
    assert git_run(main_checkout, "show", "origin/main:pyproject.toml", check=True).stdout == (
        PYPROJECT.format(version="0.6.1"))
    assert 'version = "0.6.1"' in git_run(main_checkout, "show", "origin/main:se.toml", check=True).stdout
    assert "Version: se.toml 0.6.1 written into pyproject.toml" in capsys.readouterr().out


def test_a_landing_whose_go_mod_major_disagrees_is_refused_and_merges_nothing(
        main_checkout, monkeypatch, github):
    monkeypatch.setattr(work_tickets, "public_check_enabled", lambda root: False)
    software_template_on_main(main_checkout, "1.4.0")
    before = git_run(main_checkout, "rev-parse", "origin/main", check=True).stdout
    head = work_branch(main_checkout, "feature/break", {"go.mod": "module se-golib\n\ngo 1.24\n"})
    monkeypatch.setattr(work_tickets, "release_trailer", lambda *_: "Release-kind: major")
    monkeypatch.setattr(work_tickets, "major_guide_gate", lambda root, kind: None)

    with pytest.raises(work_tickets.QueueError) as refused:
        land(main_checkout, monkeypatch, "feature/break", head, 7)
    assert str(refused.value) == (
        "Cannot land feature/break: the version files disagree: release.toml 2.0.0 (the owner), "
        "go.mod module se-golib, whose path names no major; nothing was merged")
    assert git_run(main_checkout, "rev-parse", "origin/main", check=True).stdout == before
