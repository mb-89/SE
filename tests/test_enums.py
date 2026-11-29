"""Enums as notes (scripts/enums.py, docs/templates.md "Enums"): an enum's entries are notes, its
query lists them, and a front matter field named like an enum takes only them. The templates'
side, the scaffold, the gate and a field that names an enum, is tests/test_code_templates.py's."""

from __future__ import annotations

import re
import shutil
from pathlib import Path

import pytest

import enums

ROOT = Path(__file__).resolve().parents[1]


@pytest.fixture
def vault(tmp_path) -> Path:
    """A checkout holding SE's enums and one note that uses the status enum."""
    shutil.copytree(ROOT / enums.ENUMS, tmp_path / enums.ENUMS)
    (tmp_path / "docs").mkdir()
    (tmp_path / "docs" / "risk.md").write_text("---\nstatus: open\n---\n\n# A risk\n", encoding="utf-8")
    return tmp_path


def entry_note(enum: str, value: str, says: str) -> str:
    """An entry note as the template enum-entry scaffolds it (templates/enum-entry.md)."""
    template = (ROOT / "templates" / "enum-entry.md").read_text(encoding="utf-8")
    body = template.split("````markdown\n", 1)[1].split("````", 1)[0]
    return body.replace("{{folder}}", enum).replace("{{name}}", value).replace("{{says}}", says)


def test_ses_own_enums_hold_and_every_field_named_like_one_takes_its_entries():
    assert enums.findings(ROOT) == []
    assert enums.main(["check"]) == 0


def test_a_note_whose_status_is_outside_the_status_enum_is_refused_naming_the_entries(vault, capsys):
    assert enums.findings(vault) == []
    (vault / "docs" / "risk.md").write_text("---\nstatus: done\n---\n", encoding="utf-8")
    assert enums.findings(vault) == [
        "docs/risk.md: status is 'done', none of the status enum's entries: closed, open, watched "
        "(templates/enums/status/); use one, or add an entry with "
        "`se template scaffold < {\"template\": \"enum-entry\", \"path\": \"templates/enums/status/<value>.md\", \"says\": \"<one line>\"}`"]
    assert enums.main(["--root", str(vault), "check"]) == 1
    assert "none of the status enum's entries: closed, open, watched" in capsys.readouterr().out


def test_adding_an_entry_note_lists_it_in_its_enums_query_and_obsidians_suggestions_with_no_other_edit(vault):
    before = enums.listed("status", vault)
    assert before == enums.entries("status", vault)
    assert "blocked" not in enums.suggested("status", vault)
    (vault / enums.ENUMS / "status" / "blocked.md").write_text(
        entry_note("status", "blocked", "Blocked: waiting on another item."), encoding="utf-8")
    assert enums.listed("status", vault) == sorted([*before, "blocked"])
    assert "blocked" in enums.suggested("status", vault)
    (vault / "docs" / "risk.md").write_text("---\nstatus: blocked\n---\n", encoding="utf-8")
    assert enums.findings(vault) == []


def test_the_enum_note_lists_its_entries_by_the_query_that_refers_to_itself_never_by_hand(vault, capsys):
    path = vault / enums.ENUMS / "status" / "status.md"
    note = path.read_text(encoding="utf-8")
    assert enums.QUERY in note and "```base" in note and "dataview" not in note
    for entry in enums.entries("status", vault):
        assert not re.search(rf"\b{entry}\b", note.split("```base", 1)[0].split("---", 2)[2]), entry
    path.write_text(note.replace(enums.QUERY, "- open"), encoding="utf-8")
    assert any("by the template's query" in finding for finding in enums.findings(vault))
    assert enums.main(["--root", str(vault), "list", "status"]) == 0
    assert capsys.readouterr().out.split() == enums.entries("status", vault)


def test_an_entry_off_its_shape_and_an_enum_without_entries_are_refused(vault):
    (vault / enums.ENUMS / "status" / "open.md").write_text(
        entry_note("status", "open", "Open.").replace("status: open\n", ""), encoding="utf-8")
    assert any("`status: open`" in finding for finding in enums.findings(vault))
    (vault / enums.ENUMS / "color").mkdir()
    (vault / enums.ENUMS / "color" / "color.md").write_text(
        (vault / enums.ENUMS / "status" / "status.md").read_text(encoding="utf-8").replace("name: status", "name: color"),
        encoding="utf-8")
    assert any("the enum color has no entry" in finding for finding in enums.findings(vault))


def test_a_template_choice_names_an_enum_by_its_entries_and_go_holds_the_same():
    assert enums.status == enums.entries("status")
    with pytest.raises(AttributeError):
        enums.no_such_enum
    go = (ROOT / "components" / "template" / "references.go").read_text(encoding="utf-8")
    listed = re.search(r'"enums:status":\s*\[\]string\{([^}]*)\}', go)
    assert listed and re.findall(r'"([^"]+)"', listed.group(1)) == enums.entries("status")
