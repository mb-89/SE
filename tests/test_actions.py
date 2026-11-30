"""SE's composite actions, `kern-at-pin` and its own `release-kind` gate (docs/running.md "Workflows")."""

import re
from pathlib import Path

PROJECT = Path(__file__).resolve().parents[1]
ACTIONS = sorted((PROJECT / ".github" / "actions").glob("*/action.yml"))
# The first major of each action they use that runs on Node 24 (its own action.yml, `using:`).
NODE_24 = {"actions/checkout": 5, "actions/upload-artifact": 6, "actions/download-artifact": 7}


def test_the_actions_are_composite_and_use_only_node_24_actions():
    assert ACTIONS
    for path in ACTIONS:
        text = path.read_text(encoding="utf-8")
        assert "  using: composite\n" in text, path
        for action, major in re.findall(r"uses: ([\w.-]+/[\w.-]+)@v(\d+)", text):
            assert action in NODE_24, f"{path}: {action} is not in NODE_24; add its Node 24 major"
            assert int(major) >= NODE_24[action], f"{path}: {action}@v{major} runs on Node 20"
        assert "node20" not in text, path


def test_the_actions_run_python_unbuffered_so_their_output_stays_in_order():
    """Each action starts Python once, itself (`python3`) or through `bootstrap.sh`, which places
    the released se binary where the caller gives none, and sets PYTHONUNBUFFERED once for it."""
    for path in ACTIONS:
        text = path.read_text(encoding="utf-8")
        starts = text.count("python3 ") + text.count("bootstrap.sh\" --release-binary")
        assert starts == text.count('PYTHONUNBUFFERED: "1"') == 1, path
