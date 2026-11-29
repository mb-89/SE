"""The rule book's check (scripts/rule_book.py) and se's own book."""

from __future__ import annotations

import re
from pathlib import Path

import pytest

import rule_book

ROOT = Path(__file__).resolve().parents[1]

RULE = """\
### {id} {name}

{statement}

- **Why:** a reason.
- **Without it:** what we lose.
- **Prevents:** drift between two copies.
- **Implementations:**
  - se: {implementation}
- **Related:** {related}
"""


def rule(rule_id="gen-001", name="A rule", statement="State the rule in one sentence.",
         implementation="[a check](scripts/rule_book.py).", related="none", extra=""):
    return RULE.format(id=rule_id, name=name, statement=statement,
                       implementation=implementation, related=related) + extra


def book(*sections: tuple[str, list[str]], header: str = "# Rules\n") -> dict[str, str]:
    """The rules' notes of `sections` (each its prefix and its rules' texts), each its path in the
    tree and its text: the header note, each section's note and one note per rule, named by its id."""
    notes = {rule_book.HEAD: f"---\nname: rule-ids\ndescription: 'Ids.'\n---\n\n{header}"}
    for prefix, rules in sections:
        notes[f"{prefix}/rules-{prefix}.md"] = (f"---\nname: rules-{prefix}\ndescription: 'A section.'\n---\n\n"
                                                f"# {prefix}: a section\n")
        for text in rules:
            rule_id = text.split()[1]
            notes[f"{prefix}/{rule_id}.md"] = (f"---\nname: {rule_id}\ndescription: 'A rule.'\n---\n\n"
                                               + text.removeprefix("##"))
    return notes


def run(tmp_path, capsys, notes: dict[str, str]) -> tuple[int, str]:
    tree = tmp_path / "rules"
    for path, text in notes.items():
        (tree / path).parent.mkdir(parents=True, exist_ok=True)
        (tree / path).write_text(text, encoding="utf-8")
    code = rule_book.main(["--tree", str(tree)])
    return code, capsys.readouterr().out


def test_a_well_formed_book_passes(tmp_path, capsys):
    code, out = run(tmp_path, capsys, book(
        ("gen", [rule(), rule("gen-1000", "Past nine hundred and ninety-nine", related="gen-001")]),
        ("p-se", [rule("p-se-001", "A project rule", related="gen-001, gen-1000")]),
        ("p-obs2", [rule("p-obs2-001")])))
    assert code == 0, out
    assert "rule_book.py: passed" in out


@pytest.mark.parametrize("rule_id", ["gen-01", "GEN-001", "gen001", "gen-00a", "p--001", "p-Se-001"])
def test_a_malformed_id_is_refused(tmp_path, capsys, rule_id):
    code, out = run(tmp_path, capsys, book(("gen", [rule(rule_id)])))
    assert code == 1
    assert f"malformed id {rule_id!r}" in out


def test_a_project_id_without_p_is_refused_naming_the_p_form(tmp_path, capsys):
    code, out = run(tmp_path, capsys, book(("gen", [rule("se-001")])))
    assert code == 1
    assert "a project rule's id starts with 'p-' (p-se-001)" in out


def test_a_project_section_without_p_is_refused(tmp_path, capsys):
    code, out = run(tmp_path, capsys, book(("se", [rule("p-se-001")])))
    assert code == 1
    assert "section prefix 'se' is neither an area" in out


def test_no_area_prefix_starts_with_p():
    assert rule_book.area_problems() == []
    assert not any(area.startswith("p-") for area in rule_book.AREAS)


def test_a_rule_outside_its_section_is_refused(tmp_path, capsys):
    code, out = run(tmp_path, capsys, book(("gen", [rule("des-001")])))
    assert code == 1
    assert "des-001 stands in section 'gen'" in out


def test_a_duplicate_id_is_refused(tmp_path, capsys):
    code, out = run(tmp_path, capsys, book(("gen", [rule()]), ("des", [rule(name="Another")])))
    assert code == 1
    assert "duplicate id gen-001" in out


def test_a_reused_retired_id_is_refused(tmp_path, capsys):
    retired = rule(extra="- **Retired:** its intent no longer holds.\n")
    code, out = run(tmp_path, capsys, book(("gen", [retired]), ("des", [rule(name="A new rule")])))
    assert code == 1
    assert "gen-001 reuses a retired id" in out


@pytest.mark.parametrize("field", rule_book.FIELDS)
def test_a_rule_missing_a_field_is_refused(tmp_path, capsys, field):
    text = re.sub(rf"^- \*\*{field}:\*\*.*\n(?:  - .*\n)*", "", rule(), flags=re.MULTILINE)
    code, out = run(tmp_path, capsys, book(("gen", [text])))
    assert code == 1
    assert f"gen-001: missing field {field}" in out


def test_a_rule_missing_its_sentence_or_with_two_is_refused(tmp_path, capsys):
    code, out = run(tmp_path, capsys, book(("gen", [
        rule(statement=""), rule("gen-002", statement="One sentence. And another.")])))
    assert code == 1
    assert "gen-001: missing the one sentence stating the rule" in out
    assert "gen-002: the rule is stated in exactly one sentence" in out


def test_a_related_id_and_a_mapped_id_must_exist(tmp_path, capsys):
    notes = book(("gen", [rule(related="gen-002")]),
                 header="# Rules\n\n| Principle | Rule |\n|---|---|\n| 1 | gen-009 |\n")
    code, out = run(tmp_path, capsys, notes)
    assert code == 1
    assert "Related names 'gen-002'" in out
    assert "principle 1 maps to 'gen-009'" in out


@pytest.mark.distinct("asserts the judgment-only list and its count")
def test_rules_followed_only_by_judgment_are_listed_without_failing(tmp_path, capsys):
    code, out = run(tmp_path, capsys, book(("gen", [
        rule(implementation="by judgment."),
        rule("gen-002", implementation="[a check](x.py); otherwise by judgment.")])))
    assert code == 0, out
    assert "by judgment only: gen-001 A rule" in out
    assert "gen-002" not in out
    assert "1 rule(s) followed by judgment only" in out


def test_a_frozen_line_does_not_count_as_a_live_implementation(tmp_path, capsys):
    frozen = rule(implementation="by judgment.\n  - Go line (frozen): the battery's `x` rule.")
    code, out = run(tmp_path, capsys, book(("gen", [frozen]), ("p-go", [
        rule("p-go-001", implementation="x.\n  - Go line (frozen): the battery's `y` rule.")])))
    assert code == 0, out
    assert "by judgment only: gen-001 A rule" in out
    assert "p-go-001" not in out


def test_the_deprecated_book_still_checks_a_one_file_book(tmp_path, capsys):
    book = tmp_path / "rules.md"
    book.write_text("# Rules\n\n## gen: a section\n\n" + rule(statement=""), encoding="utf-8")
    assert rule_book.main(["--book", str(book)]) == 1
    captured = capsys.readouterr()
    assert "--book is deprecated" in captured.err
    assert "gen-001: missing the one sentence stating the rule" in captured.out
    assert rule_book.main(["--book", str(tmp_path / "none.md")]) == 2


def test_a_missing_tree_is_a_setup_error(tmp_path, capsys):
    assert rule_book.main(["--tree", str(tmp_path / "none")]) == 2
    assert "there is no folder of rule notes" in capsys.readouterr().err


def test_a_note_named_unlike_its_file_or_outside_a_section_folder_is_refused(tmp_path, capsys):
    notes = book(("gen", [rule()]))
    notes["gen/gen-001.md"] = notes["gen/gen-001.md"].replace("name: gen-001", "name: mechanize")
    notes["gen/deep/gen-002.md"] = notes["gen/rules-gen.md"]
    code, out = run(tmp_path, capsys, notes)
    assert code == 1
    assert "gen/gen-001.md:1: the note's name 'mechanize' is not its file's 'gen-001'" in out
    assert "gen/deep/gen-002.md:0: a rule note stands in its section's folder" in out


def test_a_section_folder_without_its_note_is_refused(tmp_path, capsys):
    notes = book(("gen", [rule()]))
    del notes["gen/rules-gen.md"]
    code, out = run(tmp_path, capsys, notes)
    assert code == 1
    assert "the section 'gen' has no note rules-gen.md" in out


def test_a_problem_names_the_note_and_its_line(tmp_path, capsys):
    code, out = run(tmp_path, capsys, book(("gen", [rule(statement="")])))
    assert code == 1
    assert "rules/gen/gen-001.md:6: gen-001: missing the one sentence stating the rule" in out


def test_se_rule_book_passes_and_lists_its_judgment_rules(capsys):
    """The command's output owns the list of the rules followed by judgment only: one line per
    rule, counted in its summary; the suite raises no warning for them."""
    code = rule_book.main([])
    out = capsys.readouterr().out
    assert code == 0, out
    listed = [line for line in out.splitlines() if line.startswith("by judgment only:")]
    assert all(re.match(r"by judgment only: [a-z-]+-\d{3} \S", line) for line in listed), listed
    assert f"{len(listed)} rule(s) followed by judgment only" in out
    if listed:
        print("rules followed by judgment only:\n" + "\n".join(listed))


def test_the_documentation_shows_the_book_as_one_table_and_a_note_per_rule():
    retired = rule("pub-001", "An old rule", extra="- **Retired:** its intent no longer holds.\n")
    text = ("# Rules\n\nReader: anyone.\n\n## Ids\n\nAn id is short.\n\n"
            "## gen: everything we do\n\n" + rule() + "\n"
            "## pub: publishing\n\nThe public check enforces these.\n\n" + retired + "\n"
            "## Old principle numbers\n\n| Principle | Rule |\n|---|---|\n| 1 | gen-001 |\n")
    shown = rule_book.documentation(text)
    page = shown.page
    assert page.startswith("# Rules\n\nReader: anyone.\n\n## Ids\n\nAn id is short.\n\n## Rules\n\n")
    assert page.count("```base") == 1
    assert '      groupOrder: ["gen: everything we do", "pub: publishing"]' in page
    assert "      detailFields: []" in page
    # Two columns, the rule's id and name; Why stays each note's property, no column.
    assert "    order: [file.name, name]\n" in page
    assert not re.search(r"^#+ (gen|pub)-\d{3}", page, re.MULTILINE)
    # Only the section with prose before its first rule keeps a heading, one level lower.
    assert "## Sections\n\n### pub: publishing\n\nThe public check enforces these.\n" in page
    assert "gen: everything we do\n\n" not in page.split("## Sections")[1]
    assert page.endswith("## Old principle numbers\n\n| Principle | Rule |\n|---|---|\n| 1 | gen-001 |\n")
    assert sorted(shown.notes) == ["gen-001.md", "pub-001.md"]
    assert shown.notes["gen-001.md"] == (
        '---\ntitle: "gen-001 A rule"\nkind: rule\nname: "A rule"\nsection: "gen: everything we do"\n'
        'why: "a reason."\n---\n\n' + rule().rstrip("\n").split("\n", 2)[2] + "\n")
    assert shown.notes["pub-001.md"].endswith("- **Retired:** its intent no longer holds.\n")
    assert 'section: "pub: publishing"' in shown.notes["pub-001.md"]
    assert shown.anchors == {"gen-001-a-rule": "gen-001", "pub-001-an-old-rule": "pub-001"}


def test_a_heading_anchor_is_the_one_github_gives():
    assert rule_book.anchor("wrk-007 One piece of work, one issue; no command files issues on its own") == (
        "wrk-007-one-piece-of-work-one-issue-no-command-files-issues-on-its-own")
