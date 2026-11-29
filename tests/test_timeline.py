"""The Timeline's page as obs builds it and a browser shows it: the se binary's `se render timeline`
(components/render/timeline), whose Go tests hold its read, its rows and its notes; here the real
build through obs and obs-html, the page in a browser, and the workflow that publishes it."""

from __future__ import annotations

import functools
import os
import json
import shutil
import subprocess
from datetime import datetime, timezone
from pathlib import Path

import pytest

import child_environment

from conftest import obs_environment

ROOT = Path(__file__).resolve().parents[1]
NOW = datetime(2026, 11, 11, 15, 0, tzinfo=timezone.utc)
REPORT = "<!-- se:field-report -->\nThe report.\n<!-- se:field-report:end -->\n"
OBS_274_GOAL = "## Goal\n\nA block link such as `[[#^name]]` names a block id, and **obs** resolves it.\n"


def issue(number: int, *labels: str, state: str = "open", reason: str | None = None,
          closed: str | None = None, created: str = "2026-11-01T09:00:00Z",
          body: str = "## Goal\n\nThe goal.\n") -> dict:
    return {"number": number, "title": f"issue {number}", "url": f"https://github.com/o/a/issues/{number}",
            "state": state, "state_reason": reason, "created_at": created, "closed_at": closed,
            "labels": sorted(labels), "body": body}


def snapshot(*issues: dict, releases: tuple[dict, ...] = (), other: tuple[dict, ...] = (),
             pulls: tuple[dict, ...] = (), branch: str = "main") -> dict:
    return {"read_at": NOW.isoformat(), "repositories": {
        "o/a": {"issues": list(issues), "releases": list(releases), "integration_branch": branch,
                "pull_requests": list(pulls)},
        "o/b": {"issues": list(other), "releases": []},
    }}


def pull(number: int, names: int | None, base: str = "main", report: bool = True) -> dict:
    """An open pull request of lane `a` as the snapshot keeps it."""
    return {"number": number, "url": f"https://github.com/o/a/pull/{number}", "base": base,
            "work_issue": names, "field_report": report}


def built(se: Path, snap: dict, destination: Path) -> subprocess.CompletedProcess:
    """`se render timeline` of the snapshot `snap`, written beside its page, with no network."""
    snapshot_file = destination.with_suffix(".json")
    snapshot_file.parent.mkdir(parents=True, exist_ok=True)
    snapshot_file.write_text(json.dumps(snap), encoding="utf-8")
    return subprocess.run([str(se), "render", "timeline", "--se", str(ROOT), "--snapshot", str(snapshot_file),
                           "--destination", str(destination)], capture_output=True, text=True, env=child_environment.environment())


def test_the_docs_workflow_still_builds_the_timeline_hourly_and_on_issue_events():
    workflow = (ROOT / ".github" / "workflows" / "docs.yml").read_text(encoding="utf-8")
    assert 'se render timeline --se . --destination "$RUNNER_TEMP/site/timeline.html"' in workflow
    assert "schedule:" in workflow and "issues:" in workflow
    assert workflow.index("Build the documentation") < workflow.index("Build the Timeline")


BROWSER = """
const {chromium} = require("playwright");
(async () => {
    const [file, scenarios] = process.argv.slice(1);
    const browser = await chromium.launch();
    const seen = {};
    try {
      for (const [name, {answer, turn}] of Object.entries(JSON.parse(scenarios))) {
        const page = await browser.newPage({viewport: {width: 390, height: 844}});
        const asked = [];
        const answers = answer || {};
        await page.route("https://api.github.com/**", route => {
            const url = route.request().url();
            asked.push(url);
            const name = url.split("/repos/")[1].split("/issues")[0];
            return route.fulfill({status: 200, contentType: "application/json",
                                  headers: {"access-control-allow-origin": "*"},
                                  body: JSON.stringify(answers[name] || [])});
        });
        await page.goto("file://" + file);
        const rowsOf = 'th[data-column-key="repository"]';
        await page.waitForFunction(sel => !!document.querySelector(sel)?.closest("table").querySelector("tbody tr"), rowsOf);
        if (answer) {
            await page.waitForFunction(() => document.body.innerText.includes("Showing current data"),
                                       null, {timeout: 20000});
        }
        if (turn) {
            await page.click('button[aria-label="Next table page"]');
        }
        await page.waitForTimeout(500);
        const read = await page.evaluate(sel => ({
            rows: [...document.querySelector(sel).closest("table").querySelectorAll("tbody tr")].map(row => row.innerText.split("\\t")
                .map(cell => cell.replace(/^[\\u25be\\u25b8]\\s*/, "").trim()).filter(Boolean)).filter(cells => cells.length),
            text: document.body.innerText,
            width: document.documentElement.scrollWidth,
        }), rowsOf);
        seen[name] = {...read, asked};
        await page.close();
      }
      console.log(JSON.stringify(seen));
    } finally {
        await browser.close();
    }
})();
"""


def large_snapshot() -> dict:
    """25 ready issues of lane a, a backlog idea in each lane, an issue in progress, one delivered in
    pull request 60 and a closed one."""
    done = dict(state="closed", reason="completed")
    ready = [issue(n, "ready", created=f"2026-10-{n:02d}T09:00:00Z") for n in range(1, 26)]
    return snapshot(*ready, issue(40, "backlogged", "se-person", created="2026-11-02T09:00:00Z"),
                    issue(41, "in-progress"), issue(42, closed="2026-11-10T08:00:00Z", **done),
                    issue(43, "in-progress", created="2026-11-03T09:00:00Z"),
                    other=(issue(50, "backlogged", "se-person", created="2026-11-05T09:00:00Z"),),
                    pulls=(pull(60, 43),))


@pytest.mark.spawns("contract: obs, obs-document and its adapter obs-html build the Timeline's notes, quotes "
                    "of obs syntax among them, without a warning")
def test_the_page_builds_through_obs_html_without_a_warning(tmp_path, obs, se_binary):
    """The build itself, through obs and its adapter component obs-html, with no browser: CI's
    runner skips the tests that open one (`page`)."""
    unquoted = issue(4, "ready", body="## Goal\n\nSee [[note]] and [[#^name]].\n") | {"title": "Quote [[#^name]]"}
    snap = snapshot(issue(1, "in-progress"), issue(2, "ready"), issue(3, "ready", body=OBS_274_GOAL), unquoted)
    destination = tmp_path / "timeline.html"
    result = built(se_binary, snap, destination)
    assert result.returncode == 0, result.stderr
    assert "<html" in destination.read_text(encoding="utf-8")
    assert "warning" not in result.stderr.casefold()


@functools.cache
def playwright() -> bool:
    """Whether node has Playwright: probed once per worker, by the first browser test or `page`."""
    return shutil.which("node") is not None and not subprocess.run(
        ["node", "-e", "require('playwright')"], capture_output=True).returncode


def need_browser():
    if not playwright():
        pytest.skip("node with playwright is not installed")


@pytest.fixture(scope="module")
def page(tmp_path_factory, obs, se_binary):
    """The Timeline obs built from `large_snapshot`; every test of it opens a browser, so it skips
    before the build where none is installed. The build runs through the real process door: one
    build for the module, not a test's."""
    need_browser()
    destination = tmp_path_factory.mktemp("timeline") / "timeline.html"
    snap = large_snapshot()
    result = built(se_binary, snap, destination)
    assert result.returncode == 0, result.stderr
    return destination


# What each page test opens: GitHub's answer by repository (None: the page reads no answer) and
# whether it turns to the next table page.
OPENED = {
    "first": (None, False),
    "next page": (None, True),
    "github answers": ({"o/a": [{"number": 3, "title": "issue 3", "state": "open", "state_reason": None,
                                  "labels": [{"name": "in-progress"}, {"name": "ready"}],
                                  "created_at": "2026-10-03T09:00:00Z", "closed_at": None, "body": "Moved."}]},
                       False),
    "delivery read": ({"o/a": [{"number": 60, "title": "delivered", "state": "open", "state_reason": None,
                                 "labels": [], "created_at": "2026-11-10T09:00:00Z", "closed_at": None,
                                 "body": "Refs #43\n" + REPORT,
                                 "pull_request": {"url": "https://api.github.com/repos/o/a/pulls/60"}}]}, False),
    "delivery changed": ({"o/a": [{"number": 43, "title": "issue 43", "state": "open", "state_reason": None,
                                    "labels": [{"name": "in-progress"}], "created_at": "2026-11-03T09:00:00Z",
                                    "closed_at": None, "body": "Commented."}]}, False),
}


@pytest.fixture(scope="module")
def seen(page: Path) -> dict[str, dict]:
    """What a 390 px browser shows of ``page`` in each of OPENED: its table rows, its text, its width
    and the URLs it asked GitHub, which answers each repository's list from the case's answer (an
    empty list where it has none). One browser for the module, each case a page of its own."""
    cases = {name: {"answer": answer, "turn": turn} for name, (answer, turn) in OPENED.items()}
    result = subprocess.run(["node", "-e", BROWSER, str(page), json.dumps(cases)],
                            capture_output=True, text=True, timeout=300)
    assert result.returncode == 0, result.stderr
    return json.loads(result.stdout)


@pytest.mark.spawns("contract: obs-html, --check-rendered renders the built Timeline in a browser of its own and "
                    "counts no console error against the live declaration's saved rows")
def test_obs_proves_the_live_declaration_against_every_saved_row(page, obs):
    adapter = Path(os.environ["OBS_LOCAL_FOLDER"]) / "components" / "obs-html"
    assert (adapter / "adapter.json").is_file()
    result = subprocess.run(["uv", "run", "--quiet", "--project", str(adapter), "obs-html", "--check-rendered",
                             str(page)], capture_output=True, text=True, env=obs_environment(), timeout=300)
    assert result.returncode == 0, result.stdout + result.stderr
    assert "0 console errors" in result.stdout


def test_the_page_opens_on_the_newest_row_of_each_place_and_pages_the_rest(seen):
    rows = seen["first"]["rows"]
    captions = [cells[0] for cells in rows if cells[0].startswith("Place:")]
    assert captions == ["Place: Today (1)", "Place: Waiting for integrator (1)", "Place: Next (25)"]
    first = rows[rows.index(["Place: Next (25)"]) + 1]
    assert first[:5] == ["a", "Next", "2026-10-25", "25", "issue 25"]
    assert "Page 1 of 2" in seen["first"]["text"]
    assert seen["first"]["width"] == 390


def test_a_backlog_row_shows_as_waiting_for_your_input_in_the_page(seen):
    assert "Page 2 of 2" in seen["next page"]["text"]
    rows = seen["next page"]["rows"]
    backlog = rows[rows.index(["Place: Backlog (2)"]) + 1:rows.index(["Place: Backlog (2)"]) + 3]
    assert [cells[:4] for cells in backlog] == [["b", "Backlog", "2026-11-05", "50"], ["a", "Backlog", "2026-11-02", "40"]]
    assert all(cells[5].startswith("waiting for") for cells in backlog)


def test_the_page_shows_what_github_answers_when_it_opens(seen):
    answered = seen["github answers"]
    assert [url.split("?")[0] for url in answered["asked"]] == [
        "https://api.github.com/repos/o/a/issues", "https://api.github.com/repos/o/b/issues"]
    assert all("since=2026-11-11T14%3A00%3A00Z" in url for url in answered["asked"])  # an hour before the read
    rows = answered["rows"]
    today = rows[rows.index(["Place: Today (2)"]) + 1:rows.index(["Place: Today (2)"]) + 3]
    assert [cells[:4] for cells in today] == [["a", "Today", "2026-11-01", "41"],
                                              ["a", "Today", "2026-10-03T09:00:00Z", "3"]]
    assert "Place: Next (24)" in [cells[0] for cells in rows]
    assert "Showing current data" in answered["text"]
    assert "from the snapshot read on 11 Nov 2026" in answered["text"]


def test_a_delivered_issue_shows_under_waiting_for_integrator_through_the_live_read(seen):
    """obs proves the saved delivered row (`test_obs_proves_the_live_declaration_against_every_saved_row`);
    a read that does not return its issue, the open pull request among the answers, keeps it there."""
    rows = seen["delivery read"]["rows"]
    at = rows.index(["Place: Waiting for integrator (1)"])
    assert rows[at + 1][:6] == ["a", "Waiting for integrator", "2026-11-03", "43", "issue 43",
                                "delivered, waiting for the integrator"]
    assert rows[at + 1][6] == "pull request #60"
    assert "Showing current data" in seen["delivery read"]["text"]


def test_a_delivered_issue_the_read_returns_changed_takes_the_place_its_labels_give(seen):
    """The delivery is the build's alone (components/render/timeline, Live): GitHub's issue list cannot say it."""
    captions = [cells[0] for cells in seen["delivery changed"]["rows"] if cells[0].startswith("Place:")]
    assert captions[:2] == ["Place: Today (2)", "Place: Next (25)"]
