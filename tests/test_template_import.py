"""Import adapters (scripts/template_import.py, docs/templates.md "Template repositories"): the
declaration, the interface (changed, then the note, then the overlay), the Markdown adapter, and a
changed source reaching the fill with its overlay applied."""

from __future__ import annotations

import json
import re
from pathlib import Path

import pytest

import fake_git
import git_door
import template_door
import template_import

pytestmark = pytest.mark.usefixtures("fake_git_door")  # the engine reads each fixture checkout's git

#: A Markdown template note as a source tool keeps it: front matter, a page title, sections with
#: comment instructions in both kinds, placeholders, a fenced heading and a section without one.
SOURCE = """---
tags: [obsidian]
---
# {{title}}

Intro text the import leaves out.

## Attendees
<!-- Who was there,
one per line. -->
- 

## Decisions
%% What was decided. %%
<!-- With who decided it. -->
### Details
```md
## Not a section
```

## Next steps
"""

DECLARED = """imports:
  - name: meeting
    adapter: markdown
    source: vault/Meeting.md
    version: {version}
    kind: document
    reader: owner
    says: "A meeting note."
    tags: ["meeting"]
    applies: {{"actions": ["issue.create"]}}
"""

#: The overlay the repository keeps beside the imported note: it tightens and adds.
OVERLAY = """---
extends: meeting
tags: ["decisions"]
rules:
  required: refuse
fields:
  - name: decisions
    required: true
  - name: owner
    kind: line
    required: true
---

## Next steps

<!-- next_steps: Each step with its owner. -->

## Owner

<!-- owner: Who keeps the note. -->
"""


#: The project's origin, on a host SE lists nothing of, so a component is read beside it, at the
#: address the machine's [urls] rewrites to the fake upstreams (as tests/test_se_modules.py's world).
TEMPLATE_ORIGIN = "https://git.example.org/team/project"


def commit_all(repository: Path) -> None:
    fake_git.git("-C", str(repository), "add", "-A")
    fake_git.git("-C", str(repository), "-c", "user.name=t", "-c", "user.email=t@example.com",
                 "commit", "-q", "-m", "templates")


def template_repository(folder: Path) -> None:
    """A fake template repository at `folder`, its templates/ empty."""
    fake_git.init(folder, "-b", "main")
    (folder / "templates").mkdir()


def template_project(tmp_path: Path, pins: dict[str, str], listed: list[str]) -> tuple[Path, Path]:
    """A project whose se.toml pins `pins` as components and lists `listed` as its template
    repositories, and the machine's local.toml that finds them under `tmp_path / "upstream"`."""
    project = fake_git.init(tmp_path / "project")
    fake_git.git("-C", str(project), "remote", "add", "origin", TEMPLATE_ORIGIN)
    tables = "".join(f'[components.{name}]\nref = "{ref}"\n\n' for name, ref in pins.items())
    (project / "se.toml").write_text(f"{tables}[templates]\nrepositories = {json.dumps(listed)}\n",
                                     encoding="utf-8")
    local = tmp_path / "home" / "local.toml"
    local.parent.mkdir(parents=True)
    local.write_text(f'[urls]\n"https://git.example.org/team/" = "{(tmp_path / "upstream").as_posix()}/"\n',
                     encoding="utf-8")
    return project, local


def synced(project: Path, local: Path, capsys) -> None:
    import se_modules
    capsys.readouterr()
    code = se_modules.main(["--root", str(project), "--local", str(local), "sync"])
    assert code == 0, capsys.readouterr()


def meeting_of(root: Path) -> dict:
    """The template `meeting` as the engine loads it for the project `root`, its working tree."""
    return template_door.show("meeting", root=root, tree=True, project=True)


def tags_of(folder: Path) -> list[str]:
    """The tags the engine reads for `meeting` in `folder`, its overlay's added."""
    notes = template_door.ask("notes", {"folder": str(folder), "where": "templates/"})["notes"]
    return next(note["tags"] for note in notes if note["name"] == "meeting")


def repository(root: Path, source: str = SOURCE, version: str = "1.0.0", overlay: str = OVERLAY) -> Path:
    """`root` as a template repository importing `meeting` from its vault; its templates/."""
    (root / "vault").mkdir(parents=True, exist_ok=True)
    (root / "vault" / "Meeting.md").write_text(source, encoding="utf-8")
    folder = root / "templates"
    folder.mkdir(exist_ok=True)
    (folder / "imports.yaml").write_text(DECLARED.format(version=version), encoding="utf-8")
    if overlay:
        (folder / "meeting.overlay.md").write_text(overlay, encoding="utf-8")
    return folder


def test_the_markdown_adapter_makes_headings_sections_and_comments_instructions(tmp_path):
    folder = repository(tmp_path, overlay="")
    assert template_import.refresh(folder) == ["imported meeting from vault/Meeting.md (markdown)"]
    note = (folder / "meeting.md").read_text(encoding="utf-8")
    assert "Intro text" not in note and "Not a section" not in note and "Details" not in note
    assert note.endswith("## Attendees\n\n<!-- attendees: Who was there, one per line. -->\n\n"
                         "## Decisions\n\n<!-- decisions: What was decided. With who decided it. -->\n\n"
                         "## Next steps\n\n<!-- next_steps: -->\n")
    meeting = meeting_of(tmp_path)
    assert [(item["name"], item["kind"], item["heading"]) for item in meeting["fields"]] == [
        ("attendees", "text", "Attendees"), ("decisions", "text", "Decisions"),
        ("next_steps", "text", "Next steps")]
    assert (meeting["version"], tags_of(folder), meeting["says"], meeting["actions"]) == (
        "1.0.0", ["meeting"], "A meeting note.", ["issue.create"])
    assert template_door.field(meeting, "next_steps")["says"] == ""  # a heading alone: its overlay supplies it


def test_the_adapter_says_changed_only_where_the_source_or_its_declaration_changed(tmp_path):
    folder = repository(tmp_path)
    adapter = template_import.ADAPTERS["markdown"]
    entry, = template_import.imports(folder)
    assert adapter.changed(entry, None)
    template_import.refresh(folder)
    written = (folder / "meeting.md").read_text(encoding="utf-8")
    assert not adapter.changed(entry, written) and template_import.refresh(folder) == []
    (tmp_path / "vault" / "Meeting.md").write_text(SOURCE + "\n## Risks\n", encoding="utf-8")
    assert adapter.changed(entry, written)
    repository(tmp_path, version="1.1.0")
    entry, = template_import.imports(folder)
    assert adapter.changed(entry, written)
    assert template_import.refresh(folder) == ["imported meeting from vault/Meeting.md (markdown)"]
    assert 'version: "1.1.0"' in (folder / "meeting.md").read_text(encoding="utf-8")


@pytest.mark.parametrize("change, refusal", [
    (lambda text: text.replace("    adapter: markdown\n", ""), "import 1: give adapter"),
    (lambda text: text.replace("markdown", "notion"), "adapter 'notion' is none of markdown"),
    (lambda text: text.replace("vault/Meeting.md", "/abs/Meeting.md"), "relative to the folder above templates/"),
    (lambda text: text.replace("vault/Meeting.md", "../Meeting.md"), "stays inside it"),
    (lambda text: text.replace("vault/Meeting.md", "vault/Missing.md"), "source vault/Missing.md cannot be read"),
    (lambda text: text + "    owner: alice\n", "owner is no key of an import"),
    (lambda text: text + text.removeprefix("imports:\n"), "imports meeting a second time"),
    (lambda text: text.replace("kind: document", "kind: interface"), "kind interface has no sections"),
])
def test_a_wrong_declaration_refuses_naming_the_entry_and_writes_nothing(tmp_path, change, refusal):
    folder = repository(tmp_path)
    path = folder / "imports.yaml"
    path.write_text(change(path.read_text(encoding="utf-8")), encoding="utf-8")
    with pytest.raises(template_import.TemplateImportError, match=re.escape(refusal)):
        template_import.refresh(folder)
    assert not (folder / "meeting.md").exists()


@pytest.mark.parametrize("source, refusal", [
    ("# Title\n\nNo sections.\n", "no `##` heading"),
    ("## Notes\n\n## notes\n", "heading 'notes' is field notes again, as line 1"),
    ("## ???\n", "heading '???' names no field"),
])
def test_a_source_without_its_sections_refuses(tmp_path, source, refusal):
    folder = repository(tmp_path, source=source, overlay="")
    with pytest.raises(template_import.TemplateImportError, match=re.escape(refusal)):
        template_import.refresh(folder)


def test_refresh_command_names_what_it_wrote(tmp_path, capsys):
    folder = repository(tmp_path)
    assert template_import.main(["refresh", "--templates", str(folder)]) == 0
    assert capsys.readouterr().out == "imported meeting from vault/Meeting.md (markdown)\n"
    assert template_import.main(["refresh", "--templates", str(folder)]) == 0
    assert capsys.readouterr().out == ""


# Acceptance: a changed source template reaches the fill with its overlay applied; a loosening
# overlay is refused.

FIELDS = {"attendees": "Alice", "decisions": "Ship the export.", "next_steps": "Alice ships it.",
          "owner": "Alice"}
RAW = "Alice came. We decided: ship the export. Alice ships it."


def fill(project: Path, fields: dict = FIELDS) -> tuple[str, list[str]]:
    """The fill of `meeting` as `se templates fill meeting --root <project>` composes it
    (components/template commandline.go `refreshImports`): every templates/ that imports, the
    project's own and each template repository its se.toml lists, refreshed through its adapter
    first, then the engine's fill from the working tree; the document and what the refresh said.
    A refusal raises TemplateDoorError, a broken import TemplateImportError."""
    said: list[str] = []
    for folder in [project / "templates", *sorted((project / ".se" / "modules").glob("*/templates"))]:
        if (folder / "imports.yaml").is_file():
            said += template_import.refresh(folder)
    return template_door.fill("meeting", fields, RAW, root=project, tree=True, project=True), said


def test_a_changed_source_reaches_the_fill_with_its_overlay_applied(tmp_path, capsys, fake_git_door):
    """The project's own templates/ imports `meeting`: each fill asks the adapter first, so an edit
    in the source tool reaches the next fill, under the overlay's rules and sections."""
    project = tmp_path / "project"
    repository(project)
    out, said = fill(project)
    assert said == ["imported meeting from vault/Meeting.md (markdown)"]
    assert "## Owner\n\nAlice" in out and "## Risks" not in out
    (project / "vault" / "Meeting.md").write_text(
        SOURCE + "## Risks\n<!-- What could go wrong. -->\n", encoding="utf-8")
    out, said = fill(project, fields={**FIELDS, "risks": "None seen."})
    assert said == ["imported meeting from vault/Meeting.md (markdown)"]
    meeting = meeting_of(project)
    assert meeting["marker"] in out
    assert "## Risks\n\nNone seen." in out and "## Owner\n\nAlice" in out
    assert template_door.field(meeting, "risks")["says"] == "What could go wrong."
    assert tags_of(project / "templates") == ["meeting", "decisions"]
    # The overlay's tightening holds on the refreshed template: the field it made required refuses.
    with pytest.raises(template_door.TemplateDoorError, match=r"(?s)nothing was made.*decisions \[required\]"):
        fill(project, fields={**FIELDS, "decisions": ""})


def test_a_template_repository_s_import_is_refreshed_before_the_fill(tmp_path, capsys, fake_git_door,
                                                                      monkeypatch):
    monkeypatch.setattr(Path, "home", lambda: tmp_path / "nowhere")
    upstream = tmp_path / "upstream" / "shared"
    template_repository(upstream)
    repository(upstream)
    template_import.refresh(upstream / "templates")
    commit_all(upstream)
    ref = git_door.run("-C", str(upstream), "rev-parse", "HEAD").stdout.strip()
    project, local = template_project(tmp_path, {"shared": ref}, ["shared"])
    synced(project, local, capsys)
    placed = project / ".se" / "modules" / "shared"
    (placed / "vault" / "Meeting.md").write_text(SOURCE + "## Risks\n", encoding="utf-8")
    out, said = fill(project, fields={**FIELDS, "risks": "None."})
    assert said == ["imported meeting from vault/Meeting.md (markdown)"]
    assert "<!-- se:template shared/meeting 1.0.0 sha256:" in out and "## Risks\n\nNone." in out


def test_a_loosening_overlay_refuses_the_fill_and_writes_nothing(tmp_path, capsys):
    project = tmp_path / "project"
    repository(project, overlay="---\nextends: meeting\nfields:\n  - name: decisions\n    kind: line\n---\n")
    with pytest.raises(template_door.TemplateDoorError,
                       match=re.escape("the overlay loosens meeting: field decisions: kind changes from 'text' to 'line'")):
        fill(project)
