"""The interface templates' generated schemas, held to their templates, and the code that writes
and reads the texts SE's sessions pass through them (scripts/interfaces.py)."""

from __future__ import annotations

import functools
import json
import shutil
from pathlib import Path

import pytest

import interfaces
import template_door

ROOT = Path(__file__).resolve().parents[1]
#: The interface templates with fields, by their generated files (which the first test holds to the
#: templates), and the one-line messages among them.
INTERFACES = tuple(sorted(path.stem for path in interfaces.GENERATED.glob("*.json")))
MESSAGES = tuple(name for name in INTERFACES
                 if interfaces.generated(name).get("message") and "\n" not in interfaces.generated(name)["message"])
#: The snippets, a message of several lines each.
SNIPPETS = tuple(name for name in INTERFACES if "\n" in interfaces.generated(name).get("message", ""))
OWN = template_door.OWN

pytestmark = pytest.mark.usefixtures("fake_git_door")  # the engine reads a fixture checkout's git


@functools.cache
def template_data(name: str) -> dict:
    """SE's template `name` as its front matter declares it, read by the engine."""
    text = (ROOT / "templates" / f"{name}.md").read_text(encoding="utf-8")
    return template_door.front_data(text.split("---\n", 2)[1], f"templates/{name}.md", 2)


def example(name: str) -> dict:
    return dict(template_data(name)["example"]["fields"])


def field_names(name: str) -> set[str]:
    return {item["name"] for item in template_data(name)["fields"]}


def test_each_generated_schema_is_its_template_s_as_the_engine_generates_it():
    names = sorted(path.stem for path in (ROOT / "templates").glob("*.md") if not path.name.endswith(".overlay.md"))
    assert list(INTERFACES) == [name for name in names
                                if template_data(name).get("kind") == "interface" and template_data(name).get("fields")]
    files = interfaces.wanted()
    assert interfaces.drift(files) == []
    for name in INTERFACES:
        data, declared = interfaces.generated(name), template_data(name)
        assert data == json.loads(files[f"{name}.json"])
        assert (data["template"], data["version"], data["says"]) == (f"se/{name}", declared["version"], declared["says"])
        assert data.get("message", "") == declared.get("message", "")
        assert set(data["schema"]["properties"]) == field_names(name)


def test_the_check_names_a_generated_file_that_differs_is_missing_or_stray_and_the_write_mends_it(tmp_path):
    folder = tmp_path / "interfaces"
    shutil.copytree(interfaces.GENERATED, folder)
    edited = json.loads((folder / "escalation.json").read_text(encoding="utf-8"))
    edited["schema"]["required"] = ["issue"]
    (folder / "escalation.json").write_text(json.dumps(edited), encoding="utf-8")
    (folder / "run-closed.json").unlink()
    (folder / "old.json").write_text("{}", encoding="utf-8")
    files = interfaces.wanted()
    assert interfaces.drift(files, folder) == [
        "interfaces/run-closed.json: missing",
        "interfaces/escalation.json: differs from templates/escalation.md",
        "interfaces/old.json: no interface template makes it"]
    assert interfaces.write_files(files, folder) == ["old.json", "escalation.json", "run-closed.json"]
    assert interfaces.drift(files, folder) == []
    assert interfaces.write_files(files, folder) == []


def test_the_command_checks_the_committed_files(capsys):
    assert interfaces.main(["check"]) == 0
    assert capsys.readouterr().out == "interfaces: every generated schema matches its template\n"


@pytest.mark.parametrize("name", MESSAGES)
def test_a_message_written_through_its_schema_reads_back_and_the_engine_reads_it_alike(name):
    values = example(name)
    line = interfaces.write(name, values)
    assert "\n" not in line and line + "\n" == template_door.render(name, values, **OWN)
    assert interfaces.read(name, f"before\n{line}\nafter") == values
    assert template_door.parse(name, line, **OWN) == values


def test_a_snippet_writes_its_rows_and_its_case_and_reads_back_through_schema_and_engine():
    values = example("boot-details")
    text = interfaces.write("boot-details", values)
    report = text.splitlines()
    versions = report.index("Versions:")
    assert report[versions - 7:versions - 1] == [
        "| SE | 12.0.1 | 13.0.0 |", "| kern | 2.1.0 | 2.2.0 |", "| obs | 10.3.2 | 10.3.2 |",
        "| obs-html | 0.5.2 | 0.5.2 |", "", "To update: /se:update. The next SE release brings kern 2.2.0."]
    assert report[versions + 1:] == [
        "- SE: 12.0.1, from <se>/se.toml",
        "- se binary, running: 2.10.0, from the file name of the binary the start ran, se-2.10.0",
        "- se binary, pinned: 2.11.0, from <se>/components/release.toml",
        "- kern core: 2.1.0, from <se>/se.lock", "- host: Claude Code 2.1.42, from the host's CLAUDE_CODE_VERSION",
        "Mismatch: the se binary runs 2.10.0, SE 12.0.1 pins 2.11.0 (<se>/components/release.toml); restart the "
        "session, whose start places and runs the pinned binary.", "", "Self-tests:",
        "- hooks: pass, core.hooksPath names .githooks, which holds se's 5 hook files",
        "- kern: pass, its core answers running, kern 2.1.0"]
    assert text + "\n" == template_door.render("boot-details", values, **OWN)
    assert interfaces.read("boot-details", text) == values
    assert template_door.parse("boot-details", text, **OWN) == values
    assert template_door.check(text, template="boot-details", **OWN)["findings"] == []
    one = [{"name": "SE", "loaded": "12.0.1", "newest": "12.0.1"}]
    current = interfaces.write("boot-details", {**values, "components": one, "update": "current", "names": ""})
    assert "|---|---|---|\n| SE | 12.0.1 | 12.0.1 |\n\nEverything is current.\n\nVersions:\n" in current
    assert interfaces.read("boot-details", current)["components"] == one
    assert interfaces.read("boot-details", text + "\nmore text") is None


def test_a_snippet_refuses_a_case_it_does_not_hold_and_a_row_without_its_columns():
    values = example("boot-details")
    with pytest.raises(interfaces.InterfaceError, match="update is 'maybe'; one of due, next, due_next, stopped, current, unknown"):
        interfaces.write("boot-details", {**values, "update": "maybe"})
    with pytest.raises(interfaces.InterfaceError, match="components item 1: loaded is required"):
        interfaces.write("boot-details", {**values, "components": [{"name": "SE"}]})


def test_the_start_report_is_its_header_alone_where_the_battery_found_nothing_to_do():
    """SE#1835: the report shows findings only; with none it is its one-line header."""
    values = example("boot-report")
    text = interfaces.write("boot-report", values)
    assert text.splitlines() == ["SE 12.0.1 started",
                                 "- SE release: SE 13.0.0 is out, this session runs 12.0.1. Update now? /se:update",
                                 "- GitHub access: degraded, no gh on PATH; fallback in use: the work model's Without gh"]
    assert interfaces.read("boot-report", text) == values
    assert interfaces.write("boot-report", {"version": "12.0.1", "findings": []}).rstrip("\n") == "SE 12.0.1 started"


def test_the_engine_refuses_a_snippet_that_names_a_field_twice_or_a_rows_field_inside_a_line(tmp_path):
    folder = tmp_path / "templates"
    folder.mkdir()
    head = ("---\nname: s\nversion: 1.0.0\nkind: interface\nreader: owner\nsays: \"S.\"\ntags: [\"message\"]\n"
            "applies:\n  actions: [\"message.send\"]\n")
    rows = ("fields:\n  - name: r\n    kind: rows\n    row: \"- {a}\"\n    says: \"Rows.\"\n"
            "  - name: c\n    kind: case\n    cases:\n      yes: \"Yes.\"\n    says: \"Case.\"\n---\n")
    (folder / "s.md").write_text(head + 'message: "Rows: {r}\\n{c}"\n' + rows, encoding="utf-8")
    with pytest.raises(template_door.TemplateDoorError, match="rows field r stands alone on its line"):
        template_door.show("s", root=tmp_path, tree=True)
    (folder / "s.md").write_text(head + 'message: "{r}\\n{c} {c}"\n' + rows, encoding="utf-8")
    with pytest.raises(template_door.TemplateDoorError, match="names each field once"):
        template_door.show("s", root=tmp_path, tree=True)


@pytest.mark.distinct("asserts the notice and escalation lines")
def test_the_delivery_notice_and_the_escalation_keep_the_lines_the_agents_send():
    assert interfaces.write("delivery-notice", {"pr": "7", "branch": "feat-x"}) == (
        "field report in PR #7 for feat-x")
    assert interfaces.write("escalation", {
        "issue": "9", "question": "Which  side\nwins?", "options": [{"option": "(a) ours"}, {"option": "(b) theirs"}],
        "recommendation": "(a): it is newer", "decides": "person"}) == (
        "escalated #9: Which side wins?\n- (a) ours\n- (b) theirs\nRecommended: (a): it is newer\n"
        "The person decides; SE brings it to them.")
    assert interfaces.read("delivery-notice", "Delivered: something else") is None


@pytest.mark.parametrize("values, problem", [
    ({"pr": "7"}, "branch is required"),
    ({"pr": "", "branch": "b"}, "pr is required"),
    ({"pr": 7, "branch": "b"}, "pr is int; the schema takes a string"),
    ({"pr": "7", "branch": "b", "session": "s"}, "session is no field of the schema"),
])
def test_the_schema_refuses_a_message_it_does_not_describe(values, problem):
    with pytest.raises(interfaces.InterfaceError, match="se/delivery-notice 1.0.0") as raised:
        interfaces.write("delivery-notice", values)
    assert problem in str(raised.value)


def test_the_schema_checks_lists_choices_and_an_interface_without_a_line_is_no_message(tmp_path):
    schema = {"type": "object", "properties": {
        "items": {"type": "array", "items": {"type": "string"}},
        "pick": {"type": "string", "enum": ["a", "b"]}}, "required": [], "additionalProperties": False}
    assert interfaces.problems(schema, {"items": ["x", 2], "pick": "c"}) == [
        "items item 2 is int; the schema takes a string", "pick is 'c'; one of a, b"]
    plain = {key: value for key, value in interfaces.generated("escalation").items() if key != "message"}
    (tmp_path / "plain.json").write_text(json.dumps(plain), encoding="utf-8")
    with pytest.raises(interfaces.InterfaceError, match="plain is no message"):
        interfaces.write("plain", {}, tmp_path)
    with pytest.raises(interfaces.InterfaceError, match="interfaces.py write"):
        interfaces.generated("nope")


def test_the_handover_is_the_local_file_its_template_claims_and_no_issue():
    """The handover is .se/handover.md on the machine (src/skills/catch-up/SKILL.md "Close"): its
    template claims that file alone and shapes no issue."""
    applies = template_data("handover")["applies"]
    assert applies["actions"] == ["file.write"] and applies["paths"] == [".se/handover.md"]
    body = template_door.render("handover", example("handover"), **OWN)
    for action in ("issue.create", "issue.edit"):
        chosen = template_door.check(body, action=action, title="Handover 2026-11-22", labels=["handover"], **OWN)
        assert chosen["template"] != "handover"
    found = template_door.check("## State\n\nAll in.\n", template="handover", **OWN)
    assert {finding["field"] for finding in template_door.refusals(found)} == {
        "open_issues", "branches", "decisions", "resume"}


def test_the_close_on_a_local_device_writes_the_ignored_handover_file_and_files_nothing(
        tmp_path, fake_git_door, fake_processes, capsys, monkeypatch):
    """The catch-up's Close (src/skills/catch-up/SKILL.md) writes .se/handover.md with the fill it
    names, from templates/handover.md (`se templates fill handover --path .se/handover.md` writes
    the document the engine's fill makes): git ignores the file and nothing goes to GitHub; the
    next start names it (components/start/status_test.go)."""
    import git_door
    project = tmp_path / "project"
    project.mkdir()
    assert git_door.run("init", "-q", "-b", "main", str(project)).returncode == 0
    shutil.copyfile(ROOT / ".gitignore", project / ".gitignore")
    monkeypatch.chdir(project)  # the main checkout, where the Close runs
    fields = {"state": "All integrated, 25 Nov.", "open_issues": ["None"], "branches": ["None"],
              "decisions": ["None"], "resume": "Catch up."}
    raw = (ROOT / "templates" / "handover.md").read_text(encoding="utf-8")
    document = template_door.fill("handover", fields, raw, **OWN)
    handover = project / ".se" / "handover.md"
    handover.parent.mkdir()
    handover.write_text(document, encoding="utf-8")
    assert "## How to resume\n\nCatch up.\n" in handover.read_text(encoding="utf-8")
    assert git_door.run("check-ignore", "-q", ".se/handover.md", root=project).returncode == 0
    assert [call.words for call in fake_processes.calls if call.words[1:2] != ["template"]] == []  # no gh, no kern filing


def test_a_message_selects_its_template_by_its_line():
    def selected(text: str) -> str:
        return template_door.check(text, action="message.send", **OWN)["template"]

    assert selected("field report in PR #7 for b") == "delivery-notice"
    assert selected("escalated #7: Which?") == "escalation"
    assert selected("hello") == ""


INTERFACE = """---
name: note
version: 1.0.0
kind: interface
tags: ["test"]
reader: fleet
says: A message.
{extra}applies:
  actions: ["message.send"]
fields:
  - name: pr
    kind: {kind}
    says: The number.
{field}---
{body}"""


@pytest.mark.parametrize("extra, kind, field, body, error", [
    ('message: "PR #{pr}"\n', "line", "", "\n## Text\n", "an interface's body is empty"),
    ('message: "PR #{pr} and {other}"\n', "line", "", "", "message names pr, other"),
    ('message: "PR #{pr}"\n', "text", "", "", "field pr of a message is a line or a choice"),
    ('message: "PR #{pr}"\n', "line", "    heading: PR\n", "", "message line, which has no headings"),
    ("", "line", "", "", "field pr needs a heading"),
    ('message: "PR #{pr}"\nkind_note: x\n', "line", "", "", "unknown keys kind_note"),
])
def test_an_interface_template_that_is_no_message_or_no_data_does_not_load(tmp_path, extra, kind,
                                                                             field, body, error):
    (tmp_path / "templates").mkdir()
    (tmp_path / "templates" / "note.md").write_text(INTERFACE.format(extra=extra, kind=kind, field=field, body=body),
                                                    encoding="utf-8")
    with pytest.raises(template_door.TemplateDoorError, match=error):
        template_door.show("note", root=tmp_path, tree=True)


def test_an_interface_field_says_what_belongs_there_in_its_front_matter(tmp_path):
    text = INTERFACE.format(extra='message: "PR #{pr}"\n', kind="line", field="", body="")
    (tmp_path / "templates").mkdir()
    (tmp_path / "templates" / "note.md").write_text(text.replace("    says: The number.\n", ""), encoding="utf-8")
    with pytest.raises(template_door.TemplateDoorError, match="says what belongs there"):
        template_door.show("note", root=tmp_path, tree=True)


def test_every_comment_syntax_wraps_the_generated_marker_s_words_and_reads_them_back():
    import generated

    words = interfaces.write("generated-marker", {"generator": "se_plugin.py build", "source": "src/a.md"})
    assert words == "Code generated by se_plugin.py build from src/a.md. DO NOT EDIT."
    for syntax, (opening, closing) in generated.SYNTAXES.items():
        line = generated.line("se_plugin.py build", "src/a.md", syntax)
        assert line == opening + words + closing
        assert generated.marker_at(line + "\n", syntax) == generated.Marker("se_plugin.py build", "src/a.md")
    with pytest.raises(interfaces.InterfaceError, match="source is required"):
        generated.line("g", "", "hash")


def test_the_started_and_claim_undone_comments_are_the_lines_start_and_unclaim_wrote_by_hand():
    import work_tickets

    branch, started, commit = "feature/x", "https://example.com/issues/7#issuecomment-1", "0a1b2c3d"
    assert work_tickets.started_comment(branch, commit) == (
        "Started: worker session on branch `{branch}` at `{commit}`\n").format(branch=branch,
                                                                              commit=commit)
    assert interfaces.write("claim-undone", {"started": started, "branch": branch}) + "\n" == (
        "Claim undone: {started} started no worker; `ready`, `claim` and `start` take its branch "
        "`{branch}` again.\n").format(started=started, branch=branch)
    assert work_tickets.started_comment(branch, commit).startswith(work_tickets.STARTED_PREFIX)
    assert interfaces.write("claim-undone", {"started": started, "branch": branch}).startswith(
        work_tickets.UNCLAIMED_MARK)


def test_the_decline_comment_is_the_line_review_wrote_by_hand_and_the_retro_reads_it():
    import retro
    import review

    number, url = 5, "https://example.com/pull/5"
    comment = review.escalation(number, url)
    assert comment == (f"Declined by the review of pull request #{number} ({url}): the change is "
                       "fundamentally wrong and does not land. The review comment there holds the findings; "
                       "SE re-scopes this issue or takes it to the owner.\n")
    assert retro.DECLINED.match(comment).groups() == ("5", url)


def test_the_limit_restart_comment_is_the_line_the_remedy_named_by_hand_and_its_reader_finds_it():
    import limit_restart

    comment = limit_restart.restarted_comment("session_a")
    assert comment == f"{limit_restart.RESTARTED} session session_a"
    assert limit_restart.restarted([{"body": comment}])


def test_the_release_trailer_is_the_line_written_by_hand_its_pattern_reads_and_refuses_other_kinds():
    import work_tickets

    for kind in work_tickets.RELEASE_ORDER:
        trailer = interfaces.write("release-trailer", {"kind": kind})
        assert trailer == f"{work_tickets.RELEASE_TRAILER}: {kind}"
        assert work_tickets.RELEASE_TRAILER_PATTERN.search(f"Integrate x\n\n{trailer}\n")[1] == kind
    with pytest.raises(interfaces.InterfaceError, match="se/release-trailer") as refused:
        interfaces.write("release-trailer", {"kind": "huge"})
    assert "kind" in str(refused.value)


@pytest.mark.parametrize("name, stated, placeholders", [
    ("review-done", "review of PR #<n>: <verdict>, <comment URL>",
     {"pr": "<n>", "verdict": "<verdict>", "url": "<comment URL>"}),
    ("run-closed", "<retro|overhaul> #<n> closed: report and outcomes on its issue, <report link>; <waiting>",
     {"kind": "<retro|overhaul>", "number": "<n>", "link": "<report link>", "waiting": "<waiting>"}),
])
def test_an_agent_s_end_message_is_the_line_its_agent_text_stated_and_its_example_renders_it(
        name, stated, placeholders):
    assert interfaces.line(template_data(name)["message"], placeholders) == stated
    example = template_data(name)["example"]["fields"]
    expected = stated
    for field, mark in placeholders.items():
        expected = expected.replace(mark, example[field])
    rendered = interfaces.write(name, dict(example))
    assert rendered == expected
    assert interfaces.read(name, rendered) == example


@pytest.mark.distinct("asserts the review's verdicts")
def test_the_review_s_end_message_takes_only_the_review_s_verdicts():
    import review

    assert [interfaces.write("review-done", {"pr": "5", "verdict": verdict, "url": "u"})
            for verdict in review.VERDICTS] == [f"review of PR #5: {verdict}, u" for verdict in review.VERDICTS]
    with pytest.raises(interfaces.InterfaceError, match="se/review-done"):
        interfaces.write("review-done", {"pr": "5", "verdict": "fine", "url": "u"})


@pytest.mark.parametrize("name", SNIPPETS)
def test_a_snippet_s_example_written_through_its_schema_reads_back_alike_in_the_engine(name):
    values = {**{item["name"]: [] for item in template_data(name)["fields"] if item["kind"] == "rows"},
              **example(name)}
    text = interfaces.write(name, values)
    assert text + "\n" == template_door.render(name, values, **OWN)
    assert interfaces.read(name, text) == values
    assert interfaces.find(name, f"before\n\n{text}\n\n---\n_a footer_\n") == values
    assert template_door.check(text, template=name, **OWN)["findings"] == []


#: The person's request every worker prompt carries, so a worker whose host allows a push and a pull
#: request only at the person's request delivers without asking anyone (work issue
#: worker-prompt-authorizes-delivery).
WORKER_DELIVERY_REQUEST = ("The person asks this session to push its work branch and open its pull request, "
                           "whose description is its field report, as the work model's delivery says.")

#: The prompt each role's agent file stated before its template (the integrator's worker start, the
#: work model's Without gh, the catch-up skill's integrator prompt, docs/install.md's reviewer line),
#: with the repository every template now adds; the retro's and the researcher's stated no lines.
STATED_PROMPTS = {
    "worker-prompt": ("Act as the worker agent defined in <se>/agents/worker.md (read it first, plus the "
                      "project's AGENTS.md).\nWork issue: <issue URL>\nRepository: <repository>\n"
                      "Branch: <branch>\nIntegrator session to notify at delivery: <integrator session>\n"
                      + WORKER_DELIVERY_REQUEST),
    "integrator-prompt": ("Act as the integrator agent defined in <se>/agents/integrator.md (read it first, "
                          "plus the project's AGENTS.md).\nRepository: <repository>\nMain checkout: <path>\n"
                          "SE session for escalations: <SE session>"),
    "reviewer-prompt": ("Act as the reviewer agent defined in <se>/agents/reviewer.md.\n"
                        "Pull request: <pull request>\nRepository: <repository>\nSE session: <SE session>"),
    "retro-prompt": ("Act as the retro agent defined in <se>/agents/retro.md (read it first, plus the "
                     "project's AGENTS.md).\nRun issue: <issue URL>\nRepository: <repository>\n"
                     "Main checkout: <path>\nSE session: <SE session>"),
    "researcher-prompt": ("Act as the researcher agent defined in <se>/agents/researcher.md (read it first, "
                          "plus the project's AGENTS.md).\nQuestion: <question>\nRepository: <repository>\n"
                          "SE session: <SE session>"),
}
PLACEHOLDERS = {"se": "<se>", "issue": "<issue URL>", "pr": "<pull request>", "question": "<question>",
                "repository": "<repository>", "report_to": None}


def test_every_session_prompt_template_is_one_of_the_stated_prompts():
    names = sorted(path.stem for path in (ROOT / "templates").glob("*.md") if not path.name.endswith(".overlay.md"))
    assert sorted(STATED_PROMPTS) == [name for name in names
                                      if "session.create" in (template_data(name).get("applies") or {}).get("actions", [])]


@pytest.mark.parametrize("name", STATED_PROMPTS)
def test_each_prompt_template_s_example_renders_the_prompt_its_agent_file_stated(name):
    shown_fields = field_names(name)
    example = dict(template_data(name)["example"]["fields"])
    stated = STATED_PROMPTS[name]
    marks = {"report_to": "<integrator session>" if name == "worker-prompt" else "<SE session>",
             "checkout": "<branch>" if name == "worker-prompt" else "<path>"}
    shown = {**{key: mark for key, mark in PLACEHOLDERS.items() if mark}, **marks,
             **({"place": "branch"} if name == "worker-prompt" else {})}
    assert interfaces.write(name, {key: value for key, value in shown.items()
                                   if key in shown_fields}) == stated
    expected = stated
    for field, mark in shown.items():
        if field in example and field != "place":
            expected = expected.replace(mark, str(example[field]), 1)
    rendered = interfaces.write(name, {**example, "scope": [], "notes": []})
    assert rendered == expected
    assert template_data(name)["applies"]["marker_pattern"]
    assert template_door.check(rendered, action="session.create", **OWN)["template"] == name


def test_a_worker_prompt_filled_without_its_repository_or_its_integrator_is_refused_naming_it():
    import work_tickets

    values = example("worker-prompt")
    for missing in ("repository", "report_to"):
        with pytest.raises(work_tickets.QueueError, match=f"worker-prompt .*refuses: {missing} is required"):
            work_tickets.message_text("worker-prompt", {key: value for key, value in values.items()
                                                        if key != missing})
    unrooted = {key: value for key, value in values.items() if key != "se"}
    filled = work_tickets.message_text("worker-prompt", {**unrooted, "place": "worktree"})
    assert filled.startswith(f"Act as the worker agent defined in {work_tickets.SE_ROOT.as_posix()}/agents/worker.md")
    filled = work_tickets.message_text("worker-prompt", {**unrooted, "place": "branch"})  # a cloud session's
    # windows-parity: the cloud's SE root, a Linux path the prompt names as text
    assert filled.startswith(f"Act as the worker agent defined in {work_tickets.CLOUD_SE_ROOT}/agents/worker.md")


def test_a_filled_worker_prompt_carries_the_person_s_request_to_push_and_open_the_pull_request():
    import work_tickets

    values = example("worker-prompt")
    for place in ("worktree", "branch"):
        filled = work_tickets.message_text("worker-prompt", {**values, "place": place})
        assert f"\n{WORKER_DELIVERY_REQUEST}\n" in filled


def test_a_landing_report_filled_without_its_release_kind_is_refused():
    values = example("landing-report")
    del values["kind"]
    with pytest.raises(interfaces.InterfaceError, match="kind is required"):
        interfaces.write("landing-report", values)
    with pytest.raises(interfaces.InterfaceError, match="kind is 'big'; one of patch, minor, major"):
        interfaces.write("landing-report", {**values, "kind": "big"})


def test_a_scope_change_filled_without_the_person_s_quote_is_refused():
    values = example("scope-change")
    for missing in ("quote", "said"):
        with pytest.raises(interfaces.InterfaceError, match=f"{missing} is required"):
            interfaces.write("scope-change", {key: value for key, value in values.items() if key != missing})


#: The fleet's messages between sessions that report and order (the work model's Session messages).
FLEET_MESSAGES = ("landing-report", "stop-report", "escalation", "scope-order", "research-done")


def test_every_fleet_message_is_a_report_that_leaves_the_person_s_decisions_to_the_person():
    def fields(name: str) -> dict:
        return {item["name"]: item for item in template_data(name)["fields"]}

    for name in FLEET_MESSAGES:
        given = fields(name)
        fixed = interfaces.PLACEHOLDER.sub("", template_data(name)["message"])
        # a report: it names where the work is, an issue, a pull request or a link
        assert {"issue", "link", "added"} & set(given), name
        # it never asks: no fixed text of it is a question, and what it needs names the person's part
        assert "?" not in fixed, name
        if "needs" in given:
            assert "the person" in given["needs"]["says"], name
    assert fields("escalation")["decides"]["cases"]["person"] == "The person decides; SE brings it to them."
    assert "the person decides" in template_data("research-done")["message"]
    order = fields("scope-order")
    # a relay of the person's instruction quotes them with the date; a change says how they review it
    assert order["quote"]["required"] and order["said"]["required"] and order["review"]["required"]
    assert "word for word" in order["quote"]["says"] and "field report" in order["review"]["says"]
    assert 'The person, {said}: "{quote}"' in template_data("scope-order")["message"]
