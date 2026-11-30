"""The dispatcher (docs/fleet.md "Dispatcher"): `work_tickets.py dispatch` routes to the Go dispatcher,
`se starts dispatch` (components/delegation/dispatch.go), whose recording of the Python original's
answers holds what it reads and fires (testdata/python-answers/starts-dispatch.json); here, the
workflow that runs it."""
import re
from pathlib import Path

PROJECT = Path(__file__).resolve().parents[1]
WORKFLOW = PROJECT / ".github" / "workflows" / "dispatch.yml"
DISPATCHER = PROJECT / "components" / "delegation" / "dispatch.go"


def test_the_workflow_runs_dispatch_on_a_four_hourly_cron_with_no_model():
    text = WORKFLOW.read_text(encoding="utf-8")
    assert 'cron: "' in text and "*/4 * * *" in text
    assert "work_tickets.py dispatch" in text
    variables = re.findall(r'(?:trigger|token)Variable\s*=\s*"([A-Z_]+)"', DISPATCHER.read_text(encoding="utf-8"))
    assert len(variables) == 2  # the fire URL's and the token's, the secrets the Go dispatcher reads
    for name in variables:
        assert f"secrets.{name}" in text
    assert "--dry-run" in text and "--fire" in text
    # No model: the workflow calls no Claude action and holds no host but GitHub's own.
    assert "claude" not in text.lower() and "anthropic" not in text.lower()
    assert "http" not in text.lower()
