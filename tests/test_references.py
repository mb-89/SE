"""Dangling references (`scripts/references.py`): the logic of the check that se's own text names
no missing file and no undefined subcommand, and that every section reference names a section,
which `se hygiene` runs on SE's checkout in CI's `check` job (`references.py check`, `sections`)."""

from __future__ import annotations

import sys
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "scripts"))
import references  # noqa: E402

TOOL = '''import argparse


def main(argv=None):
    parser = argparse.ArgumentParser()
    commands = parser.add_subparsers(dest="command", required=True)
    commands.add_parser("run")
    group = commands.add_parser("group").add_subparsers(dest="action", required=True)
    group.add_parser("leaf")
    return parser.parse_args(argv)
'''


@pytest.fixture
def repository(tmp_path: Path) -> Path:
    (tmp_path / "scripts").mkdir()
    (tmp_path / "scripts" / "tool.py").write_text(TOOL, encoding="utf-8")
    (tmp_path / "src").mkdir()
    (tmp_path / "src" / "real.md").write_text("# Real\n", encoding="utf-8")
    return tmp_path


def test_the_scanned_texts_include_the_rule_notes() -> None:
    assert ROOT / "guidance" / "rules" / "pub" / "pub-001.md" in references.scanned_texts(ROOT)


def test_a_link_to_a_missing_guidance_note_fails(repository: Path) -> None:
    note = repository / "guidance" / "rules" / "gen" / "gen-001.md"
    note.parent.mkdir(parents=True)
    note.write_text("# gen-001 A rule\n", encoding="utf-8")
    source = repository / "AGENTS.md"
    text = ("Read [gen-001](guidance/rules/gen/gen-001.md) and [gen-999](guidance/rules/gen/gen-999.md);\n"
            "the note `guidance/rules/pub/pub-001.md` is gone too.\n")
    found = references.dangling(text, repository, source)
    assert [finding.item for finding in found] == ["guidance/rules/gen/gen-999.md",
                                                    "guidance/rules/pub/pub-001.md"]
    assert repository / "guidance" / "rules" / "gen" / "gen-001.md" in references.scanned_texts(repository)


def test_a_dead_path_and_an_unknown_subcommand_fail(repository: Path) -> None:
    source = repository / "README.md"
    text = ("See [real](src/real.md), [gone](src/gone.md#part) and `src/missing.md`.\n"
            "Run `scripts/tool.py run`, then `scripts/tool.py jump --fast`.\n"
            "\n```sh\nuv run python scripts/tool.py group nothing\n```\n")
    found = references.dangling(text, repository, source)
    assert [(finding.line, finding.item) for finding in found] == [
        (1, "src/gone.md#part"), (1, "src/missing.md"), (2, "tool.py jump"),
        (5, "tool.py group nothing")]
    assert "defines group, run" in str(found[2])


def test_code_spans_wrap_across_lines(repository: Path) -> None:
    found = references.dangling("Run `tool.py\njump` now.\n", repository)
    assert [(finding.line, finding.item) for finding in found] == [(1, "tool.py jump")]


def test_placeholders_anchors_urls_and_flags_pass(repository: Path) -> None:
    text = ("[url](https://example.com/x.md), [anchor](#here), [real](src/real.md#top), "
            "`src/<name>.md`, `tests/*.py`, `scripts/tool.py --help`, `scripts/tool.py <command>`, "
            "`<se>/scripts/tool.py group leaf`, `src/real.md:3`, `scripts/`\n"
            "A link in code is no link: `[x](gone.md)`.\n")
    assert references.dangling(text, repository, repository / "README.md") == []


def test_without_paths_only_commands_and_scripts_are_checked(repository: Path) -> None:
    text = "`src/missing.md`, [gone](gone.md), `scripts/gone.py`, `tool.py jump`\n"
    found = references.dangling(text, repository, repository / "README.md", paths=False)
    assert [finding.item for finding in found] == ["scripts/gone.py", "tool.py jump"]


def test_the_parser_is_the_registry_and_its_main_never_runs(tmp_path: Path) -> None:
    script = tmp_path / "loud.py"
    script.write_text(TOOL.replace("    return parser.parse_args(argv)",
                                   "    args = parser.parse_args(argv)\n"
                                   "    raise SystemExit('ran')"), encoding="utf-8")
    assert references.command_tree(script) == {"run": {}, "group": {"leaf": {}}}


def test_a_script_whose_parser_is_se_scripts_is_read_as_go_reads_it(tmp_path: Path) -> None:
    # The Go reading (components/template ScriptTree) reads a script that names se_script but not
    # argparse; the Python one reads the same tree (components/agreement commands_test.go).
    script = tmp_path / "shared.py"
    script.write_text("import se_script\n\n\ndef main(argv=None):\n"
                      "    parser = se_script.parser(prog='shared.py')\n"
                      "    parser.add_subparsers(dest='command').add_parser('check')\n"
                      "    parser.parse_args(argv)\n", encoding="utf-8")
    assert references.command_tree(script) == {"check": {}}


def test_a_script_without_argparse_is_never_run_and_a_parsers_output_is_swallowed(tmp_path: Path, capfd) -> None:
    plain = tmp_path / "plain.py"
    plain.write_text("def main(argv=None):\n    open(__file__ + '.ran', 'w').close()\n", encoding="utf-8")
    assert references.command_tree(plain) == {} and not (tmp_path / "plain.py.ran").exists()
    noisy = tmp_path / "noisy.py"
    noisy.write_text("import argparse, sys\n\n\ndef main(argv=None):\n    print('usage: noisy')\n"
                     "    sys.stderr.write('noise')\n    raise SystemExit(2)\n", encoding="utf-8")
    assert references.command_tree(noisy) == {}
    assert capfd.readouterr() == ("", "")


# Section references (`dangling_sections`): `<page>.md "<section>"` and `README "<section>"` name a
# heading or a bold label of their page, wherever they are written.
PAGE = "# Guide\n\n## Install\n\n**Pinning it.** Pin it.\n\n```sh\n# Not a heading\n```\n"


@pytest.fixture
def documented(tmp_path: Path) -> Path:
    (tmp_path / "docs").mkdir()
    (tmp_path / "docs" / "guide.md").write_text(PAGE, encoding="utf-8")
    (tmp_path / "README.md").write_text("# Tool\n\n## What it is\n", encoding="utf-8")
    return tmp_path


def items(found: list[references.Finding]) -> list[str]:
    return [finding.item for finding in found]


def test_a_section_reference_names_a_heading_or_a_bold_label(documented: Path) -> None:
    text = ('See docs/guide.md "Install", docs/guide.md "Pinning it" and README "What it is".\n'
            'Not docs/guide.md "Remove", README "Gone" or docs/guide.md "Not a heading".\n')
    assert items(references.dangling_sections(text, documented)) == [
        'docs/guide.md "Remove"', 'README "Gone"', 'docs/guide.md "Not a heading"']


@pytest.mark.distinct("asserts a reference wrapped in comments and strings")
def test_a_section_reference_wraps_in_comments_and_python_strings(documented: Path) -> None:
    text = ('# the guide (docs/guide.md\n# "Install"), then (docs/guide.md "Pin"\n'
            'raise Error("... (docs/guide.md \\"Pinning "\n            "it\\")")\n'
            'help = "docs/guide.md \\"Gone\\""\n')
    found = references.dangling_sections(text, documented)
    assert [(finding.line, finding.item) for finding in found] == [
        (2, 'docs/guide.md "Pin"'), (5, 'docs/guide.md "Gone"')]


def test_another_owners_readme_and_a_page_elsewhere_are_not_checked(documented: Path) -> None:
    text = ('kern\'s README "Release", its README "Types", obs\'s\n# README "Forms" and '
            'docs/other.md "Anything".\n')
    assert references.dangling_sections(text, documented) == []


def test_a_page_resolves_from_the_root_then_from_the_texts_folder(documented: Path) -> None:
    source = documented / "docs" / "note.md"
    text = 'guide.md "Install" and guide.md "Gone"\n'
    assert items(references.dangling_sections(text, documented, source)) == ['guide.md "Gone"']


def test_a_stale_sections_entry_fails_and_a_skipped_file_is_not_read(tmp_path: Path, fake_git_door) -> None:
    import fake_git
    import git_door
    repo = tmp_path / "repo"
    for name, text in {"README.md": "# Tool\n\n## Use\n", "notes.md": 'See README "Use" and README "Gone".\n',
                       "record.md": 'It said README "Gone".\n'}.items():
        (repo / name).parent.mkdir(parents=True, exist_ok=True)
        (repo / name).write_text(text, encoding="utf-8")
    fake_git.init(repo)
    assert git_door.run("add", "-A", root=repo).returncode == 0
    assert references.section_findings(repo, {"record.md": "a dated record", "lost.md": "gone"}) == [
        "SECTIONS_SKIPPED lost.md: no such tracked file",
        'notes.md line 1: `README "Gone"` names no section of README.md']


def test_the_command_line_prints_each_finding_and_exits_1(tmp_path: Path, fake_git_door, capsys) -> None:
    (tmp_path / "AGENTS.md").write_text("Run `scripts/gone.py`.\n", encoding="utf-8")
    assert references.main(["check", "--root", str(tmp_path)]) == 1
    assert capsys.readouterr().out == "AGENTS.md line 1: `scripts/gone.py` names a file that does not exist\n"
    (tmp_path / "AGENTS.md").write_text("Nothing named.\n", encoding="utf-8")
    assert references.main(["check", "--root", str(tmp_path)]) == 0
