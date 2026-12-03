"""The door to SE's Go template engine (scripts/template_door.py): each call runs `se template
<verb>` through SE's door to its Go components (scripts/go_door.py), the session's binary first,
and builds the engine from SE's components with `go run` where that binary is older than the verb
or missing."""

from __future__ import annotations

import json
import os
import re
from pathlib import Path

import pytest

import go_door
import template_door
from fake_processes import Answer


@pytest.fixture
def binary(tmp_path: Path, monkeypatch: pytest.MonkeyPatch) -> Path:
    named = tmp_path / "se-9.9.9"
    named.write_text("", encoding="utf-8")
    (tmp_path / ".se" / ".runtime").mkdir(parents=True)
    go_door.session_file(tmp_path).write_text(f"{named}\n", encoding="utf-8")
    monkeypatch.setattr(go_door.shutil, "which", lambda name: None)  # no other se binary is placed
    return named


def test_the_door_runs_the_sessions_binary_with_the_request_on_stdin(tmp_path, binary, fake_processes):
    fake_processes.on(lambda call: call.words[:3] == [str(binary), "template", "check"],
                      lambda call: Answer(0, json.dumps({"template": "work", "refused": False, "findings": [],
                                                         "asked": json.loads(call.stdin)})))
    answer = template_door.check("body", template="work", root=tmp_path)
    assert answer["asked"] == {"template": "work", "action": "", "body": "body"}
    assert fake_processes.calls[-1].words[3:] == ["--root", str(tmp_path)]


def test_a_binary_older_than_the_verb_hands_the_call_to_go_run_in_ses_components(tmp_path, binary, fake_processes):
    fake_processes.on(lambda call: call.words[:2] == [str(binary), "template"],
                      lambda call: Answer(2, "", 'se: no command "template"\n'))
    fake_processes.on("go", lambda call: Answer(0, json.dumps({"document": "# Filled\n"})))
    assert template_door.fill("retro-deck", {"title": "T"}, root=tmp_path) == "# Filled\n"
    ran = fake_processes.calls[-1]
    assert ran.words[:5] == ["go", "run", "./cmd/se", "template", "fill"]
    assert ran.cwd == template_door.ROOT / "components"


def test_a_binary_older_than_the_verb_hands_the_call_to_the_next_placed_binary_first(
        tmp_path, binary, fake_processes, monkeypatch):
    placed = tmp_path / "bin" / "se"
    monkeypatch.setattr(go_door.shutil, "which", lambda name: str(placed) if name == "se" else None)
    fake_processes.on(lambda call: call.words[:2] == [str(binary), "template"],
                      lambda call: Answer(2, "", 'se: no command "template"\n'))
    fake_processes.on(lambda call: call.words[:2] == [str(placed), "template"],
                      lambda call: Answer(0, json.dumps({"document": "# Placed\n"})))
    assert template_door.fill("retro-deck", {"title": "T"}, root=tmp_path) == "# Placed\n"
    assert not any(call.words[:1] == ["go"] for call in fake_processes.calls)


def test_a_binary_older_than_the_checkouts_templates_hands_the_call_to_go_run(tmp_path, binary, fake_processes):
    """A released binary that does not know an action the templates use, such as session.create,
    cannot load them: the engine SE's components build can."""
    fake_processes.on(lambda call: call.words[:2] == [str(binary), "template"],
                      lambda call: Answer(1, "", "se template fill: templates/worker-prompt.md: action "
                                                 "'session.create' is none of issue.create, message.send\n"))
    fake_processes.on("go", lambda call: Answer(0, json.dumps({"document": "# Filled\n"})))
    assert template_door.fill("retro-deck", {"title": "T"}, root=tmp_path) == "# Filled\n"
    assert fake_processes.calls[-1].words[:3] == ["go", "run", "./cmd/se"]
    assert not go_door.older_than_tree("se template fill: templates fill work: refused")


def test_a_binary_older_than_the_checkouts_templates_is_named_with_both_versions_and_the_update(
        tmp_path, binary, fake_processes, capsys):
    """SE#1988: the gate names the template it refused with its version, the binary's version, the
    one the checkout pins and the update, and runs the checkout's own engine; it skips no check."""
    fake_processes.on(lambda call: call.words[:2] == [str(binary), "template"],
                      lambda call: Answer(1, "", "se template check: templates/go-module.md has unknown keys gofile\n"))
    fake_processes.on("go", lambda call: Answer(0, json.dumps({"document": "# Filled\n"})))
    template_door.fill("retro-deck", {"title": "T"}, root=tmp_path)
    said = capsys.readouterr().err
    pinned = go_door.tomllib.loads((go_door.ROOT / "components" / "release.toml").read_text())["version"]
    module = (go_door.ROOT / "templates" / "go-module.md").read_text()
    version = go_door._VERSION.search(module)[1]
    assert f"the se binary 9.9.9 cannot load templates/go-module.md {version}, which needs the se {pinned}" in said
    assert go_door.PINNED_REMEDY in said and "skips no check" in said
    assert fake_processes.calls[-1].words[:3] == ["go", "run", "./cmd/se"]


def test_without_the_checkouts_engine_an_older_binary_refuses_the_gate(tmp_path, binary, fake_processes, monkeypatch):
    monkeypatch.setattr(go_door, "ROOT", tmp_path)
    fake_processes.on(lambda call: call.words[:2] == [str(binary), "template"],
                      lambda call: Answer(1, "", "se template check: templates/go-module.md has unknown keys gofile\n"))
    with pytest.raises(go_door.GoDoorError, match="the gate refuses rather than skip the check"):
        go_door.call(["template", "check"], {}, root=tmp_path)
    assert not [call for call in fake_processes.calls if call.words[0] == "go"]


def test_a_refusal_raises_with_the_engines_reason(tmp_path, binary, fake_processes):
    fake_processes.on(lambda call: call.words[:2] == [str(binary), "template"],
                      lambda call: Answer(1, "", "se template fill: templates fill work: refused\n"))
    with pytest.raises(template_door.TemplateDoorError, match="templates fill work: refused"):
        template_door.fill("work", {}, root=tmp_path)


def test_the_binary_is_the_sessions_else_the_installed_one(tmp_path, binary, monkeypatch):
    assert go_door.binary(tmp_path) == str(binary)
    binary.unlink()
    monkeypatch.setenv("HOME", str(tmp_path))
    monkeypatch.setattr(Path, "home", lambda: tmp_path)
    (tmp_path / ".se" / "bin").mkdir()
    installed = tmp_path / ".se" / "bin" / f"se{'.exe' if os.name == 'nt' else ''}"
    installed.write_text("", encoding="utf-8")
    assert go_door.binary(tmp_path) == str(installed)


def test_the_installed_binary_is_found_by_the_name_the_platform_places(tmp_path, binary, monkeypatch):
    """On Windows the installed binary is `se.exe`; missing it, every routed command built se anew."""
    binary.unlink()
    monkeypatch.setattr(Path, "home", lambda: tmp_path)
    placed = tmp_path / ".se" / "bin" / ("se.exe" if os.name == "nt" else "se")
    placed.parent.mkdir(parents=True)
    placed.write_text("", encoding="utf-8")
    assert go_door.binary(tmp_path) == str(placed)


def test_no_binary_at_all_hands_the_call_to_go_run(tmp_path, binary, fake_processes):
    def missing(call):
        raise FileNotFoundError(call.words[0])
    fake_processes.on(lambda call: call.words[:2] == [str(binary), "template"], missing)
    fake_processes.on("go", lambda call: Answer(0, json.dumps({"template": "", "refused": False, "findings": []})))
    assert template_door.check("free text", root=tmp_path)["refused"] is False


def test_a_binary_without_the_verbs_lead_hands_the_call_to_go_run(tmp_path, binary, fake_processes):
    """A binary that has `se template` but not this lead answers a usage error, exit code 2, as an
    older one does: the door builds the engine from SE's components."""
    fake_processes.on(lambda call: call.words[:2] == [str(binary), "template"],
                      lambda call: Answer(2, "", 'se template show: the verb is fill or check, not "show"\n'))
    fake_processes.on("go", lambda call: Answer(0, json.dumps({"template": "work", "fields": []})))
    assert template_door.show("work", root=tmp_path)["template"] == "work"
    assert fake_processes.calls[-1].words[:5] == ["go", "run", "./cmd/se", "template", "show"]


def test_the_tree_and_a_commit_are_flags_of_the_engines_command_line(tmp_path, binary, fake_processes):
    fake_processes.on(lambda call: call.words[:2] == [str(binary), "template"],
                      lambda call: Answer(0, json.dumps({"template": "work", "fields": {}})))
    template_door.parse("work", "body", root=tmp_path, tree=True)
    assert fake_processes.calls[-1].words[3:] == ["--root", str(tmp_path), "--tree"]
    template_door.parse("work", "body", root=tmp_path, at="abc1234")
    assert fake_processes.calls[-1].words[3:] == ["--root", str(tmp_path), "--at", "abc1234"]


def test_private_findings_name_the_field_and_the_list_never_the_term(tmp_path):
    """The public check's private terms in a templated text: each finding names the field the
    engine's parse puts the line in, and the list, never the term (public_check.private_findings)."""
    (tmp_path / ".public-check.local").write_text("quuxcorp\n", encoding="utf-8")
    shown = template_door.show("work", **template_door.OWN)
    body = template_door.render("work", dict(shown["example"]["fields"], goal="For Quuxcorp."), **template_door.OWN)
    found = template_door.private_findings("work", "feat/quuxcorp-20261116", body, tmp_path, **template_door.OWN)
    assert [(item["field"], item["rule"], item["severity"]) for item in found] == [
        ("title", "private", "refuse"), ("goal", "private", "refuse")]
    assert all("quux" not in item["fix"].lower() and "local list" in item["fix"] for item in found)
    assert template_door.private_findings("work", "feat/x-20261116", body, tmp_path / "none", **template_door.OWN) == []


def released_tree(tmp_path: Path, version: str) -> Path:
    """A release's tree: its components/ declare the se binary's version, beside its own bootstrap."""
    tree = tmp_path / "release"
    (tree / "components").mkdir(parents=True)
    (tree / "components" / "release.toml").write_text(f'version = "{version}"\n', encoding="utf-8")
    (tree / "scripts").mkdir()
    (tree / "scripts" / "bootstrap.sh").write_text("", encoding="utf-8")
    return tree


def installed_old_binary(tmp_path: Path, monkeypatch) -> Path:
    """The machine's `~/.se/bin/se`, an older binary than the release's, also PATH's `se`."""
    monkeypatch.setattr(Path, "home", lambda: tmp_path)
    installed = tmp_path / ".se" / "bin" / "se"
    installed.parent.mkdir(parents=True)
    installed.write_text("old", encoding="utf-8")
    monkeypatch.setattr(go_door.shutil, "which", lambda name: str(installed) if name == "se" else None)
    return installed


def test_a_release_starts_with_its_own_binary_though_an_older_one_is_installed_and_on_path(
        tmp_path, fake_shell, monkeypatch):
    """A trial start of a new release, on a machine whose `~/.se/bin/se` and PATH's `se` are an older
    binary without the release's verbs, runs the release's own binary: its bootstrap places it at
    `~/.se/bin/se-<version>` (`--release-binary`), and `~/.se/bin/se` stays the old one."""
    installed = installed_old_binary(tmp_path, monkeypatch)
    tree = released_tree(tmp_path, "9.9.9")
    placed = tmp_path / ".se" / "bin" / f"se-9.9.9{'.exe' if go_door.os.name == 'nt' else ''}"
    places = []

    def place(invocation):
        places.append(invocation.arguments)
        placed.write_text("new", encoding="utf-8")
        return f"{placed}\n"
    fake_shell.on("bash", place)
    assert go_door.start_binary(tree) == str(placed) and placed.read_text(encoding="utf-8") == "new"
    assert go_door.start_binary(tree) == str(placed) and len(places) == 1  # placed once, then found
    assert places[0][-1] == "--release-binary" and installed.read_text(encoding="utf-8") == "old"


def test_a_release_whose_binary_cannot_be_placed_starts_with_the_installed_one(tmp_path, fake_shell, monkeypatch):
    installed = installed_old_binary(tmp_path, monkeypatch)
    fake_shell.on("bash", lambda invocation: 1)
    assert go_door.start_binary(released_tree(tmp_path, "9.9.9")) == str(installed)
    assert go_door.start_binary(tmp_path / "no-release") == str(installed)


def asked(binary: Path, fake_processes, verb: str, answer: dict) -> list[dict]:
    """The requests the door hands the session's binary for `se template <verb>`, each answered `answer`."""
    requests: list[dict] = []
    fake_processes.on(lambda call: call.words[:3] == [str(binary), "template", verb],
                      lambda call: requests.append(json.loads(call.stdin)) or Answer(0, json.dumps(answer)))
    return requests


def test_a_filings_pieces_are_the_engines_verbs(tmp_path, binary, fake_processes):
    """A filing asks the Go engine its check of the text as given, the refusal's text, the settings
    and the session's count (work_tickets.py `template_check`): each a request the verb takes."""
    checked = asked(binary, fake_processes, "check", {"template": "work", "refused": False, "findings": []})
    template_door.check("body", template="work", recorded="given", bare_scripts=False, root=tmp_path)
    assert checked == [{"template": "work", "action": "", "body": "body", "recorded": "given", "bare_scripts": False}]
    reported = asked(binary, fake_processes, "report", {"template": "work", "text": "file: refused"})
    finding = {"field": "goal", "rule": "required", "severity": "refuse", "fix": "write it"}
    assert template_door.report("work", "file", [finding], refused=True, hold="off-template",
                                root=tmp_path) == "file: refused"
    assert reported == [{"template": "work", "command": "file", "findings": [finding], "refused": True,
                         "hold": "off-template"}]
    settings = {"enforce": "refuse", "refusals": 2, "gate": "off", "where": "origin/main:se.toml"}
    asked(binary, fake_processes, "enforcement", settings)
    assert template_door.enforcement(tmp_path) == settings
    counted = asked(binary, fake_processes, "refusals", {"key": "k", "count": 3})
    assert template_door.refusal_count("work", "o/r", "issue.edit", number=7, count=True, root=tmp_path) == 3
    assert counted == [{"template": "work", "repo": "o/r", "action": "issue.edit", "title": "", "number": 7,
                        "count": True}]
    rendered = asked(binary, fake_processes, "render", {"template": "work", "document": "# Again\n"})
    assert template_door.render_body("work", "# Given\n", root=tmp_path) == "# Again\n"
    assert rendered == [{"template": "work", "body": "# Given\n"}]


@pytest.mark.parametrize(("text", "values"), [('{"goal": "G"}', {"goal": "G"}),
                                              ('{"template": "work", "fields": {"goal": "G"}}', {"goal": "G"})])
def test_a_fields_file_holds_the_values_or_a_drafts_answer(tmp_path, text, values):
    path = tmp_path / "fields.json"
    path.write_text(text, encoding="utf-8")
    assert template_door.fields_file(path, "file") == values


@pytest.mark.parametrize(("text", "said"), [(None, "is no JSON file"), ("{", "is no JSON"),
                                            ("[1]", "must hold an object of field values")])
def test_a_fields_file_that_holds_no_values_is_refused_naming_it(tmp_path, text, said):
    path = tmp_path / "fields.json"
    if text is not None:
        path.write_text(text, encoding="utf-8")
    with pytest.raises(template_door.TemplateDoorError, match=re.escape(f"file: --fields {path} {said}")):
        template_door.fields_file(path, "file")
