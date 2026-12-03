# se:template se/python-test 1.0.0
"""Impact-based test selection (scripts/impact_selection.py, docs/tests.md "Selected runs")."""

from __future__ import annotations

import sys
from pathlib import Path

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "scripts"))
import impact_selection as ts  # noqa: E402

FILES = {
    "tests/conftest.py": "import fake_git\n",
    "tests/fake_git.py": "import git_door\n",
    "scripts/git_door.py": "",
    "scripts/hub.py": "import se_script\nsibling = se_script.loader(__file__)\n"
                      "def run():\n    return sibling('page').go()\n",
    "scripts/se_script.py": "",
    "scripts/page.py": "PAGE = 'docs/page.md'\n",
    "scripts/other.py": "NOTES = 'rules'\n",
    "tests/test_hub.py": "import hub\n",
    "tests/test_other.py": "import other\n",
    "tests/test_notes.py": "ROOT = None\nNOTES = ['guidance']\n",
    "tests/test_binary.py": "def test_runs(se_binary):\n    pass\n",
    "tests/beside_app.py": "import page\n",
}
SOURCES = {path: ts.python_source(path, text) for path, text in FILES.items()}
GO = {"components/checks": frozenset({"..", "scripts/hub.py"}), "components/render": frozenset({"x"})}
RULES = ts.Rules(everything=("pyproject.toml", "components/go.mod"),
                 map={"templates/": ("tests/test_other.py", "components/render")},
                 fixtures={"se_binary": ("components/",)})


def select(*changed: str, settings_changed: bool = False, full: str = ""):
    return ts.select("origin/main (abc1234)", set(changed), SOURCES, GO, RULES,
                     settings_changed=settings_changed, full=full)


@pytest.mark.parametrize(("changed", "tests", "go"), [
    # a module loaded through sibling() reaches the test, and the Go package, that name its loader
    ("scripts/page.py", ["tests/beside_app.py", "tests/test_hub.py"], ["components/checks"]),
    ("tests/test_other.py", ["tests/test_other.py"], []),
    # a data file by its path in a script, a folder above it only in the test file itself
    ("docs/page.md", ["tests/test_hub.py", "tests/beside_app.py"], ["components/checks"]),
    ("guidance/rules/a.md", ["tests/test_notes.py"], []),
    # a Go file selects its package, a fixture's inputs the tests that use it
    ("components/render/testdata/a.txt", ["tests/test_binary.py"], ["components/render"]),
    ("templates/work.md", ["tests/test_other.py"], ["components/render"]),
    ("README.md", [], []),
])
def test_selects_what_the_change_reaches(changed, tests, go):
    selection = select(changed)
    assert not selection.everything
    assert sorted(selection.tests) == sorted(tests)
    assert list(selection.go) == go


@pytest.mark.parametrize(("changed", "why"), [
    ("tests/conftest.py", "conftest.py"),
    ("tests/fake_git.py", "harness"),
    ("pyproject.toml", "everything in se.toml"),
    (ts.SELF, "the selector"),
])
def test_selects_everything_where_it_cannot_decide(changed, why):
    assert why in select(changed).everything


def test_selects_everything_without_a_change_settings_or_a_parse():
    assert "cannot be read" in ts.select("origin/main is not fetched here", None, SOURCES, GO,
                                         RULES).everything
    assert select("se.toml", settings_changed=True).everything == "se.toml [tests] changed"
    broken = {**SOURCES, "scripts/broken.py": ts.python_source("scripts/broken.py", "def (")}
    assert "does not parse" in ts.select("b", {"scripts/broken.py"}, broken, GO, RULES).everything
    assert select("README.md", full="nightly").everything == "nightly"


def test_a_scripts_folder_name_selects_no_data_file():
    # scripts/other.py names "rules", but only a test file's own folder names select by folder
    assert "tests/test_other.py" not in select("guidance/rules/a.md").tests


def test_go_dependents_add_the_packages_that_import_a_seed():
    rows = [("components/a", "se/a", ""), ("components/b", "se/b", "se/a fmt"),
            ("components/c", "se/c", "fmt")]
    assert ts.go_dependents(["components/a"], rows) == ["components/a", "components/b"]


@pytest.mark.parametrize("changed", ["docs/a-new-note.md", "docs.md"])
def test_a_docs_note_or_the_chapter_list_selects_the_documentation_tests(changed):
    """A new docs note that is neither a chapter nor left out fails test_doc_coverage, so SE's own
    se.toml map selects it and the build for any change to docs/ or docs.md."""
    import tomllib
    table = tomllib.loads((Path(__file__).resolve().parents[1] / "se.toml").read_text(encoding="utf-8"))
    rules = ts.Rules(map={k: tuple(v) for k, v in table["tests"]["selection"]["map"].items()})
    owned = {"tests/test_docs.py": "", "tests/test_doc_coverage.py": ""}
    sources = {path: ts.python_source(path, text) for path, text in owned.items()}
    assert set(ts.select("b", {changed}, sources, {}, rules).tests) == set(owned)


def test_record_names_the_base_and_the_tests_of_a_selected_run():
    assert select("tests/test_other.py").record() == {
        "base": "origin/main (abc1234)", "changed": ["tests/test_other.py"],
        "tests": ["tests/test_other.py"], "go": []}
    assert select("pyproject.toml").record()["everything"]
