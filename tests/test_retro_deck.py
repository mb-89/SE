"""The retro's and the overhaul's one output, its deck, built for real: the se binary's `se render
run-deck` (components/render/report, whose Go tests hold the template's text, the vault and the
refusals) fills the retro-deck template and builds it with obs into the one file it writes."""

from __future__ import annotations

import html
import json
import re
import subprocess
from pathlib import Path

import pytest

import child_environment

ROOT = Path(__file__).resolve().parents[1]
RETRO = {"noun": "a retro", "document_type": "Retro report", "anything_else": True}
STEPS = [["2. Table of what happened", "| chapter | steps |\n|---|---|\n| 1 | #11 |"]]
DECISION = ("## Current situation\n\n#14 closed without a field report.\n\n## The problem\n\nReports get lost.\n\n"
            "## What others do\n\nGerrit and GitHub both gate merges on checks.\n\n```pugh\ncriteria:\n"
            '  - {"key": "cause", "label": "Removes the cause", "weight": 1, "better": "higher", "kind": "judged"}\n'
            'candidates:\n  - {"key": "a", "label": "Refuse it", "what": "integrate refuses it.", "wins": "No lost report.", '
            '"losses": "One more check.", "success": "No landing lacks one.", "marks": {"cause": {"mark": 1, "because": '
            '"it removes the cause"}}}\n  - {"key": "b", "label": "Keep what we have", "what": "Nothing changes.", '
            '"wins": "No work.", "losses": "Reports stay lost.", "success": "Nothing to check.", "marks": {"cause": 0}}\n'
            'datum: {"prefer": ["b"]}\n```')


def run_deck(se: Path, destination: Path, title: str, steps: list, host: str = "copilot") -> subprocess.CompletedProcess:
    parts = {"kind": RETRO, "title": title, "subtitle": "", "steps": steps,
             "decisions": [["1. Refuse a landing without a field report", DECISION]]}
    return subprocess.run([str(se), "render", "run-deck", "--destination", str(destination), "--host", host,
                           "--se", str(ROOT)], input=json.dumps(parts), capture_output=True, text=True,
                          env=child_environment.environment())


@pytest.mark.spawns("contract: obs, the se binary's render run-deck builds the retro's deck with a cover of the "
                    "title and one Retro report")
def test_the_built_cover_is_exactly_the_title_and_retro_report_once(tmp_path, obs, se_binary):
    """Retro #20's cover: the title and one "Retro report", nothing else."""
    destination = tmp_path / "retro-30.html"
    result = run_deck(se_binary, destination, "example: Retro #30", STEPS)
    assert result.returncode == 0, result.stderr
    page = destination.read_text(encoding="utf-8")
    cover = json.loads(html.unescape(re.search(r'id="running-header-script" data-header-metadata="([^"]*)"', page)[1]))
    assert cover == {"title": "example: Retro #30", "document type": "Retro report"}  # no subtitle element


@pytest.mark.spawns("contract: obs, the se binary's render run-deck builds a quoted deck with a long paragraph and "
                    "an ISO time into its one file")
def test_the_real_build_writes_one_file_and_its_data_names_the_host_and_the_decisions(tmp_path, obs, se_binary):
    destination = tmp_path / "report" / "retro-30.html"
    long = " ".join(["A finding the judge wrote in one long paragraph."] * 40)
    steps = [*STEPS, ["5. Classes and homes", f"{long}\n\nThe chapter from 2026-11-02T10:00:00Z."]]
    result = run_deck(se_binary, destination, "Retro #30", steps)
    assert result.returncode == 0, result.stderr
    assert [path.name for path in destination.parent.iterdir()] == ["retro-30.html"]
    page = destination.read_text(encoding="utf-8")
    data = json.loads(re.search(r"globalThis\.seDeck = Object\.freeze\((\{.*?\})\);", page)[1])
    assert data["host"] == "copilot" and data["title"] == "Retro #30" and len(data["decisions"]) == 2
