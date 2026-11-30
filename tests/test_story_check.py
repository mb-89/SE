"""The story template's vault and its worked example, components/render/story/, build with the real obs
through the se binary's `se render docs`; the checker itself is `se render story-check`, whose Go tests
(components/render/story) hold every case."""

from __future__ import annotations

import subprocess
from pathlib import Path

import pytest

import child_environment

ROOT = Path(__file__).resolve().parents[1]
STORY = ROOT / "components" / "render" / "story"
TEMPLATE = STORY / "template" / "deck.md"
EXAMPLE = STORY / "copilot-install" / "deck.md"


@pytest.mark.spawns("contract: obs, the se binary's render docs builds the story template's vault and its worked "
                    "example without a warning")
def test_both_vaults_build_without_a_warning(tmp_path, obs, se_binary):
    for manifest in (TEMPLATE, EXAMPLE):
        destination = tmp_path / f"{manifest.parent.name}.html"
        result = subprocess.run([str(se_binary), "render", "docs", "--se", str(ROOT), "--source", str(manifest),
                                 "--destination", str(destination)], capture_output=True, text=True,
                                env=child_environment.environment())
        assert result.returncode == 0, result.stderr + result.stdout
        assert "warning" not in (result.stdout + result.stderr).casefold(), result.stderr
        assert destination.stat().st_size > 0
