"""The person's one page of the work queue (scripts/work_queue_page.py): the head item first with its
step, guidance and templates, then the queue, then the read, built under the temporary folder."""

from __future__ import annotations

import io
import json

import work_queue_page

QUEUE = {"since": "2026-11-29T12:00:00Z", "complete": True, "issues": 2, "pulls": 0,
         "repositories": ["alice/app"],
         "entries": [
             {"role": "se", "place": "Next", "repo": "alice/app", "number": 3, "title": "not the person's",
              "step": "dispatch", "why": "ready"},
             {"role": "person", "place": "Needs you", "repo": "alice/app", "number": 12, "title": "decide the layout",
              "link": "https://example.com/alice/app/issues/12", "step": "decide it with SE", "guidance": [],
              "templates": ["decision"], "why": "labelled se-person"},
             {"role": "person", "place": "Owner steps", "repo": "alice/app", "number": 14,
              "title": "rotate the token", "step": "rotate it", "why": "its Owner step"}]}


def test_the_head_comes_first_with_its_step_then_the_queue_then_the_read():
    fields = work_queue_page.fields(QUEUE, "person")
    assert fields["head"] == ("Needs you: alice/app#12 decide the layout. Step: decide it with SE. "
                              "Link: <https://example.com/alice/app/issues/12>. Templates: decision. "
                              "Why: labelled se-person.")
    assert fields["queue"] == ["Owner steps: alice/app#14 rotate the token"]
    assert fields["read"] == "Complete: 2 issues and 0 pull requests open in alice/app, since 2026-11-29T12:00:00Z."


def test_the_page_goes_under_the_folder_it_is_given_and_opens_nowhere_without_a_display(tmp_path, monkeypatch, capsys):
    """One page, built from the filled template; on a box without a display it is only printed."""
    built = {}

    def build(files, destination, read_at):
        built.update(files=files, destination=destination, read_at=read_at)
        destination.parent.mkdir(parents=True, exist_ok=True)
        destination.write_text("<html/>", encoding="utf-8")
        return 0

    monkeypatch.setattr(work_queue_page.sibling("timeline"), "build", build)
    monkeypatch.delenv("DISPLAY", raising=False)
    monkeypatch.delenv("WAYLAND_DISPLAY", raising=False)
    monkeypatch.setattr("sys.stdin", io.StringIO(json.dumps({"queue": QUEUE, "role": "person"})))
    assert work_queue_page.main(["--folder", str(tmp_path / "pages")]) == 0
    answer = json.loads(capsys.readouterr().out)
    assert answer == {"path": str(tmp_path / "pages" / "work-queue.html"), "opened": False}
    manifest = built["files"]["manifest.md"]
    assert list(built["files"]) == ["manifest.md"] and manifest.startswith('---\ntitle: "Work queue"\n---\n')
    assert manifest.index("## Next") < manifest.index("decide the layout") < manifest.index("## The queue") \
        < manifest.index("rotate the token") < manifest.index("## Read")
    assert "derived_from" not in manifest and "not the person's" not in manifest
