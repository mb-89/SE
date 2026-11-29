"""The Python side of the agreement test (agreement_test.go): the countdowns `retro.py due` and
`retro.py collect` give, scripts/retro.py countdowns and window_countdown, which ask SE's one review trigger through
scripts/review_door.py (the real door: the session's `se review-due`, or `go run` of
components/cmd/review-due), run on the GitHub snapshot names a fixture holds, through doors that
read them as the Python reads GitHub, with the fixture's settings (written to a se.toml of their
own) at its `now`.
Prints {"retro": <countdown>, "overhaul": <countdown>,
"collect": <the next retro's window countdown>}. The fleet check has one path, the Go fleet
component (components/ports.toml), so it is not here.

Usage: python python_paths.py <se root> <fixture.json>
"""

import json
import sys
import tempfile
from dataclasses import asdict
from datetime import datetime
from pathlib import Path

sys.path.insert(0, str(Path(sys.argv[1]) / "scripts"))
import retro  # noqa: E402

fixture = json.loads(Path(sys.argv[2]).read_text(encoding="utf-8"))


def data(family: str) -> list[dict]:
    """The family's answers, lowest number first."""
    return [s["data"] for s in sorted(fixture[family].values(), key=lambda s: s["number"])]


def state(item: dict) -> str:
    return str(item.get("state") or "").lower()


class SnapshotRetro:
    """The countdowns' door on the names."""

    missing: list = []

    def closed_issues(self) -> list[dict]:
        return [item for item in data("issues") if state(item) == "closed"]

    def open_issues(self) -> list[dict]:
        return [item for item in data("issues") if state(item) == "open"]

    def pulls(self) -> list[dict]:
        return data("pulls")

    def issue(self, number: int) -> dict:
        return next((item for item in data("issues") if item["number"] == number), {})

    def comments(self, number: int) -> list:
        return []


now = datetime.fromisoformat(fixture["now"].replace("Z", "+00:00"))
door = SnapshotRetro()
settings = tempfile.TemporaryDirectory()
Path(settings.name, "se.toml").write_text(
    f"[retro]\ndue_after = {fixture['due_after']}\nfailure_weight = {fixture['failure_weight']}\n"
    f"days = {fixture['days']}\n[overhaul]\ndue_after = {fixture['overhaul_after']}\n"
    f"days = {fixture['overhaul_days']}\n", encoding="utf-8")
root = Path(settings.name)
countdowns = retro.countdowns(door, fixture["tracker"], fixture["base"], root, now)
read = retro.read_window(door, 0, root, now, tracker=fixture["tracker"], branch=fixture["base"])
print(json.dumps({
    "retro": asdict(countdowns["retro"]),
    "overhaul": asdict(countdowns["overhaul"]),
    "collect": {**asdict(retro.window_countdown(door, read, 0, fixture["tracker"], fixture["base"],
                                                root, now)),
                "window_since": read.since, "window_since_retro": read.since_retro},
}))
settings.cleanup()
