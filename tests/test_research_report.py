"""A researcher's one output (scripts/research_report.py): the research-report template filled by the Go
engine, its recommendation held to the decision template, and laid out as the obs vault a deck builds."""

from __future__ import annotations

import json
from pathlib import Path

import pytest

import research_report

#: A report's fields, the shape of the template's own example: its decision a note with its fence.
FIELDS = {
    "title": "Hand-offs between agent sessions",
    "question": "How do other fleets hand work between agent sessions?",
    "sources": ["https://example.com/handoffs: one queue per role", "docs/fleet.md: free text today"],
    "findings": "Every fleet read passes typed records.",
    "recommendation": ("### Current situation\n\nSessions send free text.\n\n### The problem\n\nNo tool reads "
                       "it.\n\n### What others do\n\nQueues pass typed records.\n\n```pugh\ncriteria:\n  - {key: "
                       "read, label: A tool reads it, weight: 1, better: higher, kind: judged}\ndatum: {prefer: "
                       "[free]}\ncandidates:\n  - {key: typed, label: Typed messages, what: One template per "
                       "message., marks: {read: {mark: 1, because: a tool parses it}}, wins: Read., losses: "
                       "Kept., success: Read by fields.}\n  - {key: free, label: Free text, what: As today., "
                       "marks: {read: 0}, wins: No work., losses: Read by hand., success: Nothing.}\n```"),
    "work_issue": "None",
}


def example() -> dict:
    return dict(FIELDS)


def test_the_report_is_filled_by_the_go_engine_and_laid_out_one_chapter_a_section(fake_processes, tmp_path):
    fields = example()
    document = research_report.document(fields)
    assert "## Recommendation\n\n### Current situation" in document
    assert [call.words[1:3] for call in fake_processes.calls] == [["template", "check"], ["template", "fill"]]
    research_report.vault(fields, tmp_path / "vault", home="~")
    manifest = (tmp_path / "vault" / "manifest.md").read_text(encoding="utf-8")
    assert f'document type: "{research_report.DOCUMENT_TYPE}"' in manifest
    headings = [heading for _, heading in research_report.CHAPTERS]
    assert [line.split("|", 1)[1].rstrip("]") for line in manifest.splitlines() if line.startswith("- [[")] == headings
    notes = sorted((tmp_path / "vault").glob("chapter-*.md"))
    asking = [path.name for path in notes if path.read_text(encoding="utf-8").startswith("---\nobs: {bless: pending}")]
    assert asking == [f"chapter-{headings.index('Recommendation') + 1:02d}.md"]
    recommendation = (tmp_path / "vault" / asking[0]).read_text(encoding="utf-8")
    assert "## Current situation" in recommendation and "```pugh" in recommendation
    sources = notes[headings.index("Sources")].read_text(encoding="utf-8")
    assert sources.count("\n- ") == len(fields["sources"])


def test_a_recommendation_that_is_no_decision_note_is_refused_naming_its_sections(fake_processes):
    with pytest.raises(research_report.ReportError, match="no note of the decision template.*Current situation"):
        research_report.document({**example(), "recommendation": "Use typed messages."})
    # refused at the decision note's check, before the report is filled
    assert [call.words[1:3] for call in fake_processes.calls] == [["template", "check"]]


def test_the_command_refuses_fields_it_lacks_and_builds_through_the_deck(monkeypatch, tmp_path, capsys,
                                                                        fake_processes):
    given = tmp_path / "fields.json"
    given.write_text(json.dumps({"title": "x"}), encoding="utf-8")
    assert research_report.main(["build", "--fields", str(given), "--destination", str(tmp_path / "r.html")]) == 1
    assert "the fields lack question, sources, findings, recommendation, work_issue" in capsys.readouterr().out
    built = []

    def build(folder, destination, answers, host, asks, quoted):
        built.append((sorted(path.name for path in folder.iterdir()), host, asks, quoted))
        destination.write_text("<html></html>", encoding="utf-8")
        return 0

    monkeypatch.setattr(research_report.sibling("retro_deck").deck, "build", build)
    given.write_text(json.dumps(example()), encoding="utf-8")
    destination = tmp_path / "out" / "report.html"
    assert research_report.main(["build", "--fields", str(given), "--destination", str(destination),
                                 "--host", "local"]) == 0
    assert destination.read_text(encoding="utf-8") == "<html></html>"
    names, host, asks, quoted = built[0]
    assert set(names) == {"manifest.md", *(f"chapter-{n:02d}.md" for n in range(1, len(research_report.CHAPTERS) + 1))}
    assert (host, asks, quoted) == ("local", True, True)
    assert capsys.readouterr().out == f"built {destination}\n"
