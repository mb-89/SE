"""The retro's and the overhaul's one output, its deck (scripts/retro_deck.py): the retro-deck template
rendered from a run's parts, read back into obs notes, and one real build whose destination is the one
file it writes."""

from __future__ import annotations

import html
import json
import re
from pathlib import Path

import pytest

import issue_kinds
import retro_deck
from fake_processes import Answer
import templates
from test_docs import obs_in_process

STEPS = [("2. Table of what happened", "| chapter | steps |\n|---|---|\n| 1 | #11 |"),
         ("3. The standing questions", "| question | 1 |\n|---|---|\n| Has the process gone stale? | #11 |\n\n"
                                       "## Answers to the standing questions\n\n### Has the process gone stale?\n\nNo.\n\n"
                                       "```sh\n# not a heading\n```")]
CHANGE = {"key": "a", "label": "Refuse it at the landing", "what": "integrate refuses it.",
          "wins": "No lost report.", "losses": "One more check.", "success": "No landing lacks one.",
          "marks": {"cause": {"mark": 1, "because": "it removes the cause"}}}
KEEP = {"key": "b", "label": "Keep what we have", "what": "Nothing changes.", "wins": "No work.",
        "losses": "Reports stay lost.", "success": "Nothing to check.", "marks": {"cause": 0}}
CRITERIA = [{"key": "cause", "label": "Removes the cause", "weight": 1, "better": "higher", "kind": "judged"}]


def note(situation: str) -> str:
    return retro_deck.decision_note(situation, "Reports get lost.", "Gerrit and GitHub both gate merges on checks.",
                                    CRITERIA, [CHANGE, KEEP], "b")


DECISIONS = [("1. Refuse a landing without a field report", note("#14 closed without a field report.")),
             ("2. Make the field report a rule", note("The field report is a habit, not a rule."))]
RETRO, OVERHAUL = issue_kinds.RETRO, issue_kinds.OVERHAUL


def deck_text(decisions=DECISIONS) -> str:
    return retro_deck.text(RETRO, "example: Retro #30", "", STEPS, decisions)


def test_the_cover_names_retro_report_once_as_its_document_type(tmp_path):
    """A project's retro deck: the cover rendered "Retro report" twice, as subtitle and document type."""
    retro_deck.vault(RETRO, deck_text(), tmp_path)
    front = (tmp_path / "manifest.md").read_text(encoding="utf-8").split("---")[1]
    assert front.count("Retro report") == 1
    assert f'document type: "{RETRO.document_type}"' in front and "subtitle" not in front


@pytest.mark.spawns("contract: obs, obs-document builds the retro's deck, its template filled by the se "
                    "binary, with a cover of the title and one Retro report")
def test_the_built_cover_is_exactly_the_title_and_retro_report_once(tmp_path, obs):
    """Retro #20's cover, checked in a browser: the title and one "Retro report", nothing else."""
    destination = tmp_path / "retro-30.html"
    assert retro_deck.build(RETRO, deck_text(), destination, "copilot") == 0
    page = destination.read_text(encoding="utf-8")
    cover = json.loads(html.unescape(re.search(r'id="running-header-script" data-header-metadata="([^"]*)"', page)[1]))
    assert cover == {"title": "example: Retro #30", "document type": "Retro report"}  # no subtitle element


@pytest.mark.parametrize("subtitle", ["Retro report", " example:  Retro #30 ", "retro REPORT"])
def test_a_subtitle_that_repeats_the_title_or_the_document_type_is_left_out(tmp_path, subtitle):
    """The owner, 26 Nov: "If the document type and the title explain everything, then just don't use a subtitle"."""
    retro_deck.vault(RETRO, retro_deck.text(RETRO, "example: Retro #30", subtitle, STEPS, DECISIONS), tmp_path)
    front = (tmp_path / "manifest.md").read_text(encoding="utf-8").split("---")[1]
    assert "subtitle" not in front and front.count("Retro report") == 1


@pytest.mark.parametrize("kind", [RETRO, OVERHAUL], ids=["retro", "overhaul"])
def test_the_run_kind_gives_the_cover_and_the_closing_chapter(tmp_path, kind):
    """Overhaul #1993, finding 2: the overhaul's cover said "Retro report". The person, 27 Nov: the retro
    asks "Anything else?", as it is about field feedback; the overhaul, about drift, does not."""
    asked = retro_deck.vault(kind, retro_deck.text(kind, "Run #31", "", STEPS, DECISIONS), tmp_path)
    front = (tmp_path / "manifest.md").read_text(encoding="utf-8").split("---")[1]
    assert f'document type: "{kind.document_type}"' in front
    last = (tmp_path / f"{asked[-1]}.md").read_text(encoding="utf-8")
    assert ("# Anything else?\n" in last) is (kind is RETRO)
    assert len(asked) == len(DECISIONS) + (kind is RETRO)
    assert (RETRO.document_type, OVERHAUL.document_type) == ("Retro report", "Overhaul report")


def test_a_work_issue_has_no_deck():
    with pytest.raises(retro_deck.DeckError, match="a work issue has no deck"):
        retro_deck.text(issue_kinds.WORK, "Work #3", "", STEPS, DECISIONS)


def test_a_subtitle_that_adds_something_stays(tmp_path):
    retro_deck.vault(OVERHAUL, retro_deck.text(OVERHAUL, "Overhaul #31", "rule gen-002, 3 findings", STEPS, DECISIONS), tmp_path)
    assert 'subtitle: "rule gen-002, 3 findings"' in (tmp_path / "manifest.md").read_text(encoding="utf-8")


def test_a_free_form_decision_chapter_is_refused_naming_it():
    with pytest.raises(retro_deck.DeckError, match=r'decision "1\. Refuse it".*Current situation is missing'):
        deck_text([("1. Refuse it", "**Work, for your go**: Bless sends it to SE.")])
    with pytest.raises(retro_deck.DeckError, match='decision "2. Bare".*What others do is empty'):
        deck_text([("2. Bare", retro_deck.decision_note("A.", "B.", "", CRITERIA, [CHANGE, KEEP], "b"))])


def test_every_decision_page_has_the_same_sections_and_the_pugh_block(tmp_path):
    asked = retro_deck.vault(RETRO, deck_text(), tmp_path)
    shapes = set()
    for name in asked:
        page = (tmp_path / f"{name}.md").read_text(encoding="utf-8")
        before, fence = page.split("```pugh\n", 1)
        shapes.add(tuple(re.findall(r"^## (.+)$", before, re.MULTILINE)))
        assert "\ncandidates:\n" in fence and "\ndatum: " in fence
    assert shapes == {("Current situation", "The problem", "What others do")}


def test_the_deck_is_a_document_of_the_retro_deck_template_steps_first_decisions_last():
    text = deck_text()
    template = retro_deck.template()
    assert templates.select(templates.load(templates.ROOT, tree=True), "deck.build", text).template.name == "retro-deck"
    fields = templates.parse(template, text).fields
    assert (fields["title"], fields.get("subtitle") or "") == ("example: Retro #30", "")
    assert text.index("\n## Steps\n") < text.index("\n### 2. Table of what happened\n") < text.index(
        "\n#### Answers to the standing questions\n") < text.index("\n## Decisions\n") < text.index(
        "\n### 1. Refuse a landing without a field report\n") < text.index("\n### Anything else?\n")
    assert "\n# not a heading\n" in text  # a fence's lines are no headings


def test_the_deck_is_filled_by_the_go_engine_through_its_door(fake_processes):
    # The cut-over's one instance (work issue go-template-engine-only): the deck's text is the Go
    # engine's fill, asked through scripts/template_door.py, never the Python engine's render.
    text = deck_text()
    asked = [call for call in fake_processes.calls if call.words[1:3] == ["template", "fill"]]
    assert len(asked) == 1 and json.loads(asked[0].stdin)["template"] == "retro-deck"
    assert text.startswith("<!-- se:fleet -->\n<!-- se:template se/retro-deck ")


def test_a_refusal_of_the_go_engine_names_the_template_and_the_engines_reason(fake_processes):
    fake_processes.on(lambda call: call.words[1:3] == ["template", "fill"],
                      lambda call: Answer(1, "", "se template fill: templates fill retro-deck: refused\n"))
    with pytest.raises(retro_deck.DeckError, match=r"retro-deck template \(templates/retro-deck.md\): se template "
                                                   r"fill: templates fill retro-deck: refused"):
        deck_text()


def test_the_chapters_read_back_as_the_parts_were_given():
    fields = templates.parse(retro_deck.template(), deck_text()).fields
    assert retro_deck.chapters(fields["steps"]) == [(heading, body) for heading, body in STEPS]
    assert retro_deck.chapters(fields["decisions"]) == [*DECISIONS, retro_deck.ANYTHING_ELSE]


def test_a_run_without_a_step_or_with_an_empty_heading_is_refused():
    with pytest.raises(retro_deck.DeckError, match="the deck has no step"):
        retro_deck.text(RETRO, "Retro #30", "x", [], [])
    with pytest.raises(retro_deck.DeckError, match="has no heading"):
        retro_deck.text(RETRO, "Retro #30", "x", [(" ", "Body.")], [])
    with pytest.raises(retro_deck.DeckError, match="Title"):
        retro_deck.text(RETRO, " ", "", STEPS, [])


def test_the_vault_has_the_title_page_every_step_and_each_decision_last_asking_a_bless(tmp_path):
    asked = retro_deck.vault(RETRO, deck_text(), tmp_path)
    assert asked == ["decision-01", "decision-02", "decision-03"]
    manifest = (tmp_path / "manifest.md").read_text(encoding="utf-8")
    front = manifest.split("---")[1]
    assert 'title: "example: Retro #30"' in front
    assert f'document type: "{RETRO.document_type}"' in front
    assert "obsHtml: {layout: paged, pages: [{page: cover}]}" in front
    assert re.findall(r"^- \[\[([\w-]+)\|", manifest, re.MULTILINE) == [
        "step-01", "step-02", "decision-01", "decision-02", "decision-03"]
    step = (tmp_path / "step-02.md").read_text(encoding="utf-8")
    assert step.startswith("# 3. The standing questions\n\n| question | 1 |")
    assert "\n## Answers to the standing questions\n\n### Has the process gone stale?\n" in step
    decision = (tmp_path / "decision-02.md").read_text(encoding="utf-8")
    assert decision.startswith("---\nobs: {bless: pending}\n---\n# 2. Make the field report a rule\n")
    anything_else = (tmp_path / "decision-03.md").read_text(encoding="utf-8")
    assert anything_else.startswith("---\nobs: {bless: pending}\n---\n# Anything else?\n\n## Current situation\n")
    assert '"label": "Nothing else"' in anything_else and '"fits": false' in anything_else
    assert "obs: {bless: pending}" in anything_else
    assert "bless" not in step


def test_a_run_without_findings_has_no_decision_chapter(tmp_path):
    text = retro_deck.text(OVERHAUL, "Overhaul #31", "", STEPS, [])
    assert templates.parse(retro_deck.template(), text).fields["decisions"] == retro_deck.NONE
    assert retro_deck.vault(OVERHAUL, text, tmp_path) == []
    assert not list(tmp_path.glob("decision-*.md"))


@pytest.mark.parametrize(("text", "home", "written"), [
    ("in `/srv/box/.config/obs` and /srv/box, not /srv/boxes or x/srv/box/y", "/srv/box",
     "in `~/.config/obs` and ~, not /srv/boxes or x/srv/box/y"),
    ("D:\\Data\\box\\SE and D:\\Data\\boxes", "D:\\Data\\box", "~\\SE and D:\\Data\\boxes"),
    ("/ stays", "/", "/ stays"),
], ids=["posix", "windows", "root-folder"])
def test_the_build_machines_home_is_written_as_a_tilde(text, home, written):
    assert retro_deck.homeless(text, home) == written


def test_the_vault_writes_the_home_folder_as_a_tilde(tmp_path):
    text = retro_deck.text(RETRO, "Retro #30", "x", [("1. Collect", "It read /srv/box/.cache.")], [])
    retro_deck.vault(RETRO, text, tmp_path, home="/srv/box")
    assert "It read ~/.cache." in (tmp_path / "step-01.md").read_text(encoding="utf-8")


@pytest.mark.parametrize(("text", "written"), [
    ("from 2026-11-22T20:16:05Z to 2026-11-23 08:05", "from 22 Nov 20:16 to 23 Nov 08:05"),
    ("at 2026-11-22T21:16:00+01:00.", "at 22 Nov 20:16."),
    ("on 2026-11-22 only, version 2026-11-22T20", "on 2026-11-22 only, version 2026-11-22T20"),
], ids=["utc", "offset", "dates-stay"])
def test_iso_times_are_written_as_the_template_states_them(text, written):
    """kern retro #56: obs-html's provenance check refuses an ISO time; the deck writes `22 Nov 20:16`."""
    assert retro_deck.times(text) == written


def test_the_vault_writes_times_as_the_template_states_them(tmp_path):
    text = retro_deck.text(RETRO, "Retro #30", "x", [("Table", "| 1 | 2026-11-02T10:00:00Z | #11 |")], [])
    retro_deck.vault(RETRO, text, tmp_path)
    assert "| 1 | 2 Nov 10:00 | #11 |" in (tmp_path / "step-01.md").read_text(encoding="utf-8")


def test_the_real_build_writes_one_file_and_its_data_names_the_host_and_the_decisions(tmp_path, obs_in_process):
    destination = tmp_path / "report" / "retro-30.html"
    long = " ".join(["A finding the judge wrote in one long paragraph."] * 40)
    steps = [*STEPS, ("5. Classes and homes", f"{long}\n\nThe chapter from 2026-11-02T10:00:00Z.")]
    assert retro_deck.build(RETRO, retro_deck.text(RETRO, "Retro #30", "x", steps, DECISIONS), destination, "copilot") == 0
    assert [path.name for path in destination.parent.iterdir()] == ["retro-30.html"]
    page = destination.read_text(encoding="utf-8")
    data = json.loads(re.search(r"globalThis\.seDeck = Object\.freeze\((\{.*?\})\);", page)[1])
    assert data["host"] == "copilot" and data["title"] == "Retro #30"
