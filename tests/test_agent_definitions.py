"""The role agent definitions exist, point to the work-model skill and are linked from the skills."""
from pathlib import Path
import posixpath
import re
import tomllib

import pytest
from manual import DOCS_PAGES

ROOT = Path(__file__).resolve().parents[1]
GITHUB = ROOT / ".github"
SOURCE = ROOT / "src"
AGENTS = SOURCE / "agents"
GUIDANCE = ROOT / "guidance"
# The catch-up, the work model and the decision guidance: each a folder of guidance notes.
SKILL = GUIDANCE / "se" / "catch-up"
WORK_MODEL = GUIDANCE / "work"
DECISION = GUIDANCE / "decision"
# Each role's procedure: the notes beside its agent file, which keeps the box.
ROLE_NOTES = {"se": GUIDANCE / "se", **{role: GUIDANCE / "work" / role
                                         for role in ("worker", "integrator", "reviewer", "retro", "researcher")}}
# The rule book is no file: each rule is a guidance note under guidance/rules.
RULES = ROOT / "guidance" / "rules"
ROLES = ("se", "worker", "integrator", "reviewer")
# The authored prose: the agent and skill sources, the issue templates and the pull request template
# (the generated layout excluded).
# The field report's template: the pull request template.
REPORT_TEMPLATE = GITHUB / "pull_request_template.md"
PROSE = sorted([*SOURCE.rglob("*.md"), *GUIDANCE.rglob("*.md"), *(GITHUB / "ISSUE_TEMPLATE").glob("*.md"),
                REPORT_TEMPLATE])
LINK = re.compile(r"\]\(([^)#\s]+)(?:#[^)]*)?\)")


# The work model: its core notes and the notes of its topics, the roles' procedures aside.
WORK_MODEL_PARTS = sorted(path for path in WORK_MODEL.rglob("*.md")
                          if path.parent == WORK_MODEL or path.parent.name not in ROLE_NOTES)


RELATIVE_LINK = re.compile(r"(\]\()(?![a-z][a-z0-9+.-]*:|#|/|<)([^)\s]+)(\))")


def _note_sources() -> dict[str, str]:
    """Each generated skill folder's source: a guidance note's path or a skill's source folder."""
    found = {}
    for note in GUIDANCE.rglob("*.md"):
        head = note.read_text(encoding="utf-8").split("\n---\n", 1)[0]
        name = re.search(r"^name: (.+)$", head, re.MULTILINE)
        if name:
            found[f"skills/{name[1].strip()}/SKILL.md"] = note.relative_to(ROOT).as_posix()
    return found


NOTE_SOURCES = _note_sources()


def rooted(text: str, path: Path) -> str:
    """`text` of the file `path` with each relative link written from the repository's root, a
    generated file's target as its source (an agent's, a skill's, a guidance note's), so a link
    reads the same wherever the text that holds it stands."""
    here = path.parent.relative_to(ROOT).as_posix()

    def replace(match: re.Match) -> str:
        target, _, anchor = match[2].partition("#")
        rooted_path = posixpath.normpath(posixpath.join(here, target))
        rooted_path = NOTE_SOURCES.get(rooted_path, rooted_path)
        if rooted_path.startswith(("agents/", "skills/")):
            rooted_path = "src/" + rooted_path
        return match[1] + rooted_path + ("#" + anchor if anchor else "") + match[3]

    return RELATIVE_LINK.sub(replace, text)


def text_of(path: Path) -> str:
    """A file's text, its links from the root (`rooted`); a folder of notes is its notes' text in
    path order; an agent is its box followed by its procedure's notes."""
    if path.is_dir():
        return "\n".join(text_of(note) for note in sorted(path.glob("*.md")))
    text = rooted(path.read_text(encoding="utf-8"), path)
    if path.parent in (AGENTS, ROOT / "agents") and path.stem in ROLE_NOTES:
        text += "\n" + text_of(ROLE_NOTES[path.stem])
    return text


def normalized(path: Path) -> str:
    return " ".join(text_of(path).split())


def raw(path: Path) -> str:
    """One file's own normalized text, an agent's without its notes (its owner checks count it once)."""
    return " ".join(rooted(path.read_text(encoding="utf-8"), path).split()) if path.is_file() else normalized(path)


def rule(rule_id: str) -> str:
    """The normalized text of the rule `rule_id`'s note."""
    return normalized(RULES / rule_id.rsplit("-", 1)[0] / f"{rule_id}.md")


def rules_text() -> str:
    """Every rule note's normalized text, as one."""
    return " ".join(normalized(path) for path in sorted(RULES.rglob("*.md")))


def model_text(skill: Path = WORK_MODEL) -> str:
    """The work model as written: its notes (WORK_MODEL_PARTS)."""
    return "\n".join(text_of(path) for path in WORK_MODEL_PARTS)


def model(skill: Path = WORK_MODEL) -> str:
    """The work model's normalized text (`model_text`)."""
    return " ".join(model_text(skill).split())


@pytest.mark.parametrize("role", ROLES)
def test_agent_definition_names_its_role_and_points_to_the_work_model(role):
    text = text_of((AGENTS / f"{role}.md"))
    front_matter = text.split("---")[1]
    assert f"name: {role}" in front_matter and "description:" in front_matter
    assert "(guidance/work/00-work-model.md)" in text


def test_without_gh_the_se_agent_runs_the_fleet_checks_plan_at_its_first_turn():
    text = text_of((ROOT / "src" / "agents" / "se.md"))
    greeting = text[text.index("- **Start report**"):text.index("- **Turn-start check**")]
    assert ("Without gh (neither signed in nor answered over REST) it names no retro or fleet: the "
            "turn-start check below prints the fleet check's plan") in " ".join(greeting.split())
    assert "pass the lists back to `work_tickets.py fleet-check` as it says" in " ".join(greeting.split())


def test_every_session_starts_updated_and_the_se_agent_follows_what_the_start_hands_over():
    """The start runs the update for every session (docs/start.md "Start and refresh"): no agent
    file asks for it as a step of its own, and the se agent follows the guide the start hands over."""
    text = text_of((ROOT / "src" / "agents" / "se.md"))
    report, update = text.index("- **Start report**"), text.index("- **Update**")
    step = " ".join(text[update:text.index("- **Under Copilot**")].split())
    assert report < update, "the update comes after the report, never before it"
    assert "opens with SE's start report, as it is, and adds nothing to it" in " ".join(text[report:update].split())
    assert "the skill [update](src/skills/update/SKILL.md)" in step
    assert "Every session's start runs the update before you get control, whatever the agent and the machine" in step
    assert "Follow the update skill by hand only where the start's lines say the update stopped or failed" in step
    assert "first action" not in step
    assert "report once" in step
    skill = (ROOT / "src" / "skills" / "update" / "SKILL.md").read_text(encoding="utf-8")
    assert "`se update --se <se> --root <main checkout>`" in skill
    assert "**Follow the sections** it printed, in order: every step, then its check" in skill
    assert "Every session's start already runs it before the agent gets control" in skill.replace("''", "'")


def test_worker_agent_tools_exclude_input_and_workspace_prompts():
    front_matter = text_of((AGENTS / "worker.md")).split("---")[1]  # both hosts read it
    assert "\ntools:" not in front_matter, "a tools list would take Agent from Claude Code's worker"
    assert "disallowedTools: AskUserQuestion" in front_matter
    assert "ask_user" not in front_matter
    assert "set_workspace" not in front_matter


@pytest.mark.parametrize("role", ("worker", "integrator", "reviewer"))
def test_non_se_agents_remove_workspace_switching_advice(role):
    text = text_of((AGENTS / f"{role}.md"))
    assert "set_workspace if available" not in text


@pytest.mark.parametrize("path", [*(AGENTS / f"{role}.md" for role in ROLES), SKILL, WORK_MODEL, DECISION],
                         ids=lambda path: path.name)
def test_relative_links_resolve(path):
    for source in sorted(path.glob("*.md")) if path.is_dir() else [path]:
        for target in LINK.findall(source.read_text(encoding="utf-8")):
            if "://" not in target:
                assert (source.parent / target).exists(), f"{source.name}: {target}"


def test_skill_links_every_agent_definition():
    text = text_of(SKILL)
    for role in ROLES:
        assert f"(src/agents/{role}.md)" in text


@pytest.mark.parametrize("role", ("worker", "integrator", "reviewer"))
def test_non_se_roles_ban_input_prompts_and_escalate(role):
    text = normalized(AGENTS / f"{role}.md")
    assert "never call `ask_user`" in text.casefold()
    assert "`ask_user`" in text.casefold()
    assert "question, confirmation or approval prompt" in text
    assert "SE" in text


def test_only_se_talks_to_the_human():
    se = normalized(AGENTS / "se.md")
    assert "only session the human talks to" in se
    assert "You never ask with a question dialog" in se
    for role in ("worker", "integrator", "reviewer"):
        assert "ask the human" not in normalized(AGENTS / f"{role}.md")
    rules = model()
    assert "Only SE talks to the human" in rules
    assert "to the human at the top level" not in rules


def test_the_se_agent_asks_with_no_question_dialog_and_decisions_go_only_as_a_deck():
    front = text_of((AGENTS / "se.md")).split("---")[1]
    assert "claude.disallowedTools: AskUserQuestion" in front
    se, catch_up, work_model = normalized(AGENTS / "se.md"), normalized(SKILL), model()
    assert "A decision reaches the person only as a deck" in se
    assert "The other open points go as text at the end of the turn" in se
    for text in (se, catch_up, work_model):
        for asks in ("may ask the human with `ask_user`", "asked with the `ask_user` tool",
                     "where there is no `ask_user`, ask", "If `ask_user` does not reach",
                     "SE asks the person in the chat"):
            assert asks not in text, asks


# #1567's decision: "'dispatcher' then names only the scheduled work check" (docs/fleet.md "Dispatcher").
DISPATCHER_OWNER = ("#dispatcher", 'docs/fleet.md "dispatcher"')
BLOCK_START = re.compile(r"^\s*(?:[-*]|\d+\.)\s|^#")


def dispatcher_misnamed(text: str) -> list[str]:
    """The paragraphs and list items of `text` that say "dispatcher" without naming the
    scheduled work check's owner (a link to docs/fleet.md "Dispatcher", or that name), outside
    docs/fleet.md's own "## Dispatcher" section: there "dispatcher" could name the person's
    session."""
    text = re.sub(r"^#{2,3} Dispatcher\n.*?(?=^#)", "", text, flags=re.MULTILINE | re.DOTALL)
    blocks: list[list[str]] = [[]]
    for line in text.splitlines():
        if not line.strip() or BLOCK_START.match(line):
            blocks.append([])
        if line.strip():
            blocks[-1].append(line)
    return [" ".join(block) for block in blocks
            if "dispatcher" in " ".join(block).casefold()
            and not any(owner in " ".join(block).casefold() for owner in DISPATCHER_OWNER)]


@pytest.mark.parametrize(("text", "misnamed"), [
    ("SE, the dispatcher, talks to the person.\n", True),
    ("- Ask the dispatcher.\n- See [README](README.md#dispatcher).\n", True),
    ("The [dispatcher](README.md#dispatcher) fires the integrator.\n", False),
    ("the dispatcher (docs/fleet.md \"Dispatcher\") lists work\n", False),
    ("### Dispatcher\n\nThe dispatcher runs.\n\n### Next\n", False),
])
def test_dispatcher_may_name_only_the_scheduled_work_check(text, misnamed):
    assert bool(dispatcher_misnamed(text)) is misnamed


def test_no_instruction_calls_the_session_the_person_talks_to_the_dispatcher():
    instructions = [*SOURCE.rglob("*.md"), ROOT / "README.md", ROOT / "AGENTS.md", *DOCS_PAGES]
    named = {path.relative_to(ROOT).as_posix(): found for path in instructions
             if (found := dispatcher_misnamed(path.read_text(encoding="utf-8")))}
    assert named == {}


def test_reviewer_finds_verifies_and_judges_in_order_and_files_one_comment():
    reviewer = normalized(AGENTS / "reviewer.md")
    steps = ["`review.py brief <n>`", "**The riskiest part first.**", "**Find, in two passes**",
             "**Verify each candidate**", "`review.py brief <n> --claims`",
             "**Judge each verified finding**", "`review.py file <n> --report <file>`"]
    positions = [reviewer.find(step) for step in steps]
    assert -1 not in positions and positions == sorted(positions), dict(zip(steps, positions))
    for rule in ("You never write the branch", "never waits for a human", "You file no issue",
                 "Your one output is the review comment `review.py file` posts",
                 "You run a model no weaker than the worker's"):
        assert rule in reviewer, rule
    front_matter = text_of((AGENTS / "reviewer.md")).split("---")[1]
    assert "model: inherit" in front_matter


def test_se_starts_a_reviewer_on_request_and_the_integrator_does_not_wait_for_it():
    dispatcher = normalized(AGENTS / "se.md")
    assert 'on the person\'s request "review PR #n", start one [reviewer](src/agents/reviewer.md) session' in dispatcher
    assert "never a weaker" in dispatcher
    assert "the integrator's procedure does not wait for it" in dispatcher
    assert "reviewer" not in normalized(AGENTS / "integrator.md")


def test_worker_instructions_require_utf8_file_writes_in_windows_powershell():
    worker = normalized(AGENTS / "worker.md")
    assert "powershell 5.1 redirection `>` writes utf-16" in worker.casefold()
    assert "[io.file]::writealltext" in worker.casefold()
    assert "out-file -encoding utf8" in worker.casefold()


def test_worker_requires_evidence_for_every_work_issue_item():
    worker = normalized(AGENTS / "worker.md")
    assert "every numbered requirement and every acceptance line" in worker
    assert "one quoted evidence line" in worker
    assert 'under "not delivered", never as a "decision"' in worker.casefold()


def test_integrator_restarts_only_workers_whose_events_show_a_prompt():
    integrator = normalized(AGENTS / "integrator.md")
    assert "inputneeded" not in integrator.casefold()
    assert 'reads as idle or "review ready" before its first turn' in integrator
    assert "stuck only when its events show it waiting on a prompt" in integrator
    assert "delete it and start it again in its worktree" in integrator


def test_partial_deliveries_define_blockers_and_review_responses():
    rules = model()
    report = normalized(REPORT_TEMPLATE)
    assert "A piece is left only where something outside the worker's issues blocks it" in rules
    assert ("size, convenience, a planned order and tests of the package's own code (failure paths "
            "through the doors' fakes included) never block one") in rules.casefold()
    assert "Deleting or condensing authored content is recorded in the field report" in rules
    assert "## Review responses" in report
    assert "answers every review point" in report
    assert "## Removed behaviour, deleted or weakened tests, and authored prose" in report
    assert "(guidance/work/04-rules-for-all-roles.md)" in report


def test_field_report_template_has_requirement_evidence_table():
    report = normalized(REPORT_TEMPLATE)
    assert "one row per work-issue requirement and acceptance item" in report
    assert 'numbered items under "Changes after filing" are requirements, by their number' in report
    assert "| Work issue item | Result | Commits | Evidence |" in report
    assert "(guidance/work/worker/02-procedure.md)" in report


def test_field_report_template_names_the_integration_branch_it_was_tested_against():
    report = normalized(REPORT_TEMPLATE)
    assert "**Tested against `<integration branch>`:** `<commit>`" in report
    assert "Tested against main" not in report


def test_work_issue_template_asks_for_the_field_reports_reproduction():
    template = normalized(GITHUB / "ISSUE_TEMPLATE" / "work.md")
    assert "## Reproduction" in template
    assert "quote the reproduction command it ran and that command's output" in template


def test_worker_commit_rule_names_its_groupings_and_has_one_owner():
    worker = normalized(AGENTS / "worker.md")
    assert "requirements that change one function together share one commit" in worker
    assert "its test may be a test-only commit" in worker
    assert "The field report names each such grouping" in worker
    owners = [path.relative_to(ROOT).as_posix() for path in PROSE
              if "one commit per" in raw(path).casefold()]
    assert owners == ["guidance/work/worker/02-procedure.md"]


def test_work_issue_template_says_how_to_name_a_design_owner_not_yet_written():
    template = normalized(GITHUB / "ISSUE_TEMPLATE" / "work.md")
    section = template.split("## Design owner", 1)[1].split("## Requirements", 1)[0]
    assert 'write "none yet: create it at <path>", so the worker knows to create it there' in section


def test_work_model_tests_leave_the_worktree_alone_while_the_complete_suite_runs():
    tests = model().split("## Tests", 1)[1].split(" ## ", 1)[0]
    assert "Leave the worktree alone while the complete suite runs" in tests


def test_work_issue_template_assigns_shared_root_file_owners():
    template = normalized(GITHUB / "ISSUE_TEMPLATE" / "work.md")
    assert "pyproject.toml" in template
    assert "lock files" in template
    assert "ci config" in template.casefold()


@pytest.mark.parametrize("rule", (
    "judge native commands by exit code only",
    "never take a default on the user's behalf",
    "Packages are worker-sized",
))
def test_shared_rules_have_one_owner(rule):
    owners = [path.relative_to(ROOT).as_posix() for path in PROSE
              if rule.casefold() in raw(path).casefold()]
    assert len(owners) == 1, owners


def test_se_can_dispatch_anywhere_without_writing_integration_branches():
    rule = "SE never writes an integration branch"
    owners = [path.relative_to(ROOT).as_posix() for path in PROSE
              if rule.casefold() in raw(path).casefold()]
    assert owners == ["guidance/work/01-roles-and-flow.md"]
    rules = model()
    assert "may file work issues for and dispatch into any repository" in rules
    assert "Each repository has exactly one integrator" in rules
    assert "The integrator starts that repository's workers" in rules


def test_catch_up_starts_integrators_not_workers():
    catch_up = normalized(SKILL)
    assert "If none runs, start one as an independent session" in catch_up
    assert ("its prompt the template `templates/integrator-prompt.md` filled, as `work_tickets.py message "
            "write integrator-prompt --fields-json '<fields>'` prints it: the repository, the main checkout "
            "and this SE session") in catch_up
    assert "Never start workers directly" in catch_up


def test_se_and_catch_up_link_to_the_shared_dispatch_rule():
    dispatcher = text_of((AGENTS / "se.md"))
    catch_up = text_of(SKILL)
    assert "(guidance/work/01-roles-and-flow.md)" in dispatcher
    assert "(guidance/work/01-roles-and-flow.md)" in catch_up


def test_outside_issue_routine_and_consistency_item_link_the_rule_book():
    assert "SE's [rule book](guidance/rules/rule-ids.md)" in normalized(
        AGENTS / "se.md")
    assert ("**Consistency:** [dec-009](guidance/rules/dec/dec-009.md)"
            in normalized(DECISION))
    assert "A decision names the rule or earlier decision it contradicts and the one it replaces." in (
        rules_text())


MARKDOWN = PROSE
ANCHOR_LINK = re.compile(r"\]\(([^)\s]*)\)")
HEADING = re.compile(r"^#{1,6}\s+(.+?)\s*$", re.MULTILINE)


def anchors(path: Path) -> set[str]:
    """GitHub's heading anchors: lower case, punctuation dropped, spaces become hyphens."""
    return {re.sub(r"[^\w\- ]", "", heading.strip().casefold()).replace(" ", "-")
            for heading in HEADING.findall(path.read_text(encoding="utf-8"))}


@pytest.mark.parametrize("path", MARKDOWN, ids=lambda path: path.relative_to(ROOT).as_posix())
def test_every_process_link_and_anchor_resolves(path):
    for link in ANCHOR_LINK.findall(path.read_text(encoding="utf-8")):
        if "://" in link or not link:
            continue
        target, _, anchor = link.partition("#")
        resolved = (path.parent / target).resolve() if target else path
        assert resolved.exists(), f"{link}: missing target"
        if anchor:
            assert resolved.is_file() and anchor in anchors(resolved), f"{link}: missing anchor"


# Hosts a project-neutral process may name: public services and reserved example names.
PUBLIC_HOSTS = ("github.com", "anthropic.com", "pypi.org", "pythonhosted.org", "example.com", "example.org",
                "example.net")
RESERVED_SUFFIXES = (".example", ".invalid", ".test", ".localhost")
URL_HOST = re.compile(r"\b[a-z][a-z0-9+.-]*://(?:[^\s/@]*@)?([^\s/:'\"`)>\]]+)", re.IGNORECASE)
BARE_HOST = re.compile(
    r"(?<![\w.-])((?:[a-z0-9-]+\.)+(?:com|net|org|io|dev|de|cloud|corp|internal|intra|lan|local))\b",
    re.IGNORECASE)
LOCAL_PATH = re.compile(r"(?<![\w$%])[a-z]:[\\/]+[\w.~-]|(?<![\w.~-])/(?:home|Users)/[\w.-]",
                        re.IGNORECASE)
CONCRETE_REPO = re.compile(r"--repo\s+(?![<\[{]|REPO\b)\S")


def public_host(host: str) -> bool:
    host = host.casefold().rstrip(".")
    return (host == "example" or host.endswith(RESERVED_SUFFIXES)
            or any(host == public or host.endswith("." + public) for public in PUBLIC_HOSTS))


def neutrality_problems(name: str, text: str) -> list[str]:
    problems = [f"host {host}" for pattern in (URL_HOST, BARE_HOST)
                for host in pattern.findall(text) if not public_host(host)]
    problems += [f"local path at offset {match.start()}" for match in LOCAL_PATH.finditer(text)]
    if name.endswith(".md"):
        problems += [f"concrete --repo at offset {match.start()}"
                     for match in CONCRETE_REPO.finditer(text)]
    return problems


# SE's own repository guidance, what its AGENTS.md held, names SE's own commands and the patterns
# its public check refuses (a profile path among them), as AGENTS.md did: no process file.
# The note on neutral example names shows the profile paths it forbids, as the public check's lists do.
PROCESS_FILES = [*(path for path in MARKDOWN if path.parent != GUIDANCE / "project"
                   and path != GUIDANCE / "neutral-example-names.md"),
                 ROOT / "scripts" / "work_tickets.py",
                 *sorted((ROOT / "tests").glob("test_work_ticket*.py")), Path(__file__).resolve()]


@pytest.mark.parametrize("path", PROCESS_FILES, ids=lambda path: path.relative_to(ROOT).as_posix())
def test_process_files_name_no_project_host_or_local_path(path):
    # Project and person names are the public check's local list; this test
    # covers what can be recognised without one.
    assert neutrality_problems(path.name, path.read_text(encoding="utf-8")) == []


@pytest.mark.parametrize(("name", "text"), [
    # Escaped so that this file, which scans itself, holds no literal sample.
    ("a.md", "gh issue view 5 --repo tracker\u002ecorp\u002enet/team/app"),
    ("a.md", "see https\u003a//git\u002eintra/owner/repo/issues/1"),
    ("a.md", "gh issue list --repo team/app"),
    ("a.py", "ROOT = 'D\u003a\\src\\app'"),
    ("a.py", "HOME = '\u002fhome/someone/app'"),
])
def test_neutrality_check_flags_hosts_paths_and_concrete_repositories(name, text):
    assert neutrality_problems(name, text)


def test_neutrality_check_accepts_public_and_placeholder_names():
    text = ("gh issue create --repo <host>/<owner>/<repo>; https://git.example/owner/repo; "
            "git@git.example:owner/repo; 223556219+Copilot@users.noreply.github.com; "
            "https://pypi.org/simple")
    assert neutrality_problems("a.md", text) == []


@pytest.mark.parametrize("role", ("worker", "integrator"))
def test_roles_say_integration_branch_and_link_its_owner(role):
    text = normalized(AGENTS / f"{role}.md")
    assert "integration branch" in text
    assert "(guidance/work/delivery/01-integration-branch.md)" in text
    assert "`main`" not in text.replace("`main` unless the project names another", "")


def test_work_model_owns_the_integration_branch_setting():
    text = model()
    assert "## Integration branch" in text
    assert 'integration_branch = "next"' in text and "It is `main` unless" in text


def test_messages_travel_only_up_and_down_the_tree():
    rule = model()
    assert "**Messages travel only up and down the tree**" in rule
    assert "news for another repository goes up to SE" in rule
    integrator = normalized(AGENTS / "integrator.md")
    assert "(guidance/work/01-roles-and-flow.md)" in integrator
    assert "never another repository's integrator" in integrator


def test_the_comment_footer_rule_is_said_once():
    assert "**Comments carry the host's footer**" in model()
    for path in (*(AGENTS / f"{role}.md" for role in ROLES), SKILL):
        assert "footer" not in normalized(path), path.name


def test_integrator_leaves_a_branch_the_host_refuses_to_delete():
    integrator = normalized(AGENTS / "integrator.md")
    assert "read back its absence rather than retry" in integrator


def test_the_commit_trailer_is_one_setting_the_roles_point_to():
    assert 'commit_trailer = "<trailer line>" # optional; none by default' in model_text()
    for path in (*(AGENTS / f"{role}.md" for role in ROLES), SKILL):
        text = normalized(path)
        assert "Co-authored-by" not in text, path.name
    for path in (AGENTS / "worker.md", SKILL):
        assert "`commit_trailer`](" in normalized(path), path.name


def test_one_skill_owns_how_a_decision_is_presented():
    assert "name: decision" in text_of(DECISION).split("---")[1]
    pointers = {AGENTS / "se.md": "(guidance/decision/00-decision.md)",
                SKILL: "(guidance/decision/00-decision.md)"}
    for path, link in pointers.items():
        text = normalized(path)
        assert link in text, path.name
        for restated in ("What we gain", "Decision 2 of", "Reply A", "one at a time", "one level up"):
            assert restated.casefold() not in text.casefold(), (path.name, restated)


def test_the_decision_skill_owns_the_shape_of_the_decision_note():
    text = normalized(DECISION)
    for rule in ("## The decision note", "One Obsidian Markdown note per decision", "`obs: {bless: pending}`",
                 "**`## Current situation`:**", "**`## The problem`:**", "Nothing else goes before the fence",
                 "The `pugh` fence", "The datum is what exists today wherever something exists",
                 "never an option not yet built", "Only where nothing exists is the datum the strongest rival",
                 '"Keep what we have" is an option', "the letters of those it fails",
                 "## Tasks for the person", "never an option in a decision", '"Task 1 of 2"'):
        assert rule in text, rule


def test_the_rule_book_puts_the_datum_on_what_exists_today():
    rule_text = rule("dec-003")
    assert "the datum every option is marked against is what exists today" in rule_text
    assert "never an option not yet built" in rule_text
    assert "only where nothing exists is it the strongest rival" in rule_text


def test_a_verdict_given_in_the_chat_answers_its_decision_in_an_open_deck():
    section = normalized(DECISION).split("## Bringing decisions to the person", 1)[1].split("## The record", 1)[0]
    assert "A verdict the person gives in the chat for a decision of an open deck is that decision's answer" in section
    assert "records it as it records a deck answer" in section


def test_effort_is_a_criterion_only_where_it_is_exceptional():
    assert "Effort to build or move is a criterion only where it is exceptional" in normalized(DECISION)
    assert "effort to build or move is a criterion only where it is exceptional" in rule("dec-006")
    note = (ROOT / "docs" / "decision-deck.md").read_text(encoding="utf-8")
    fence = note.split("```pugh\n", 1)[1].split("```", 1)[0]
    criteria = fence.split("criteria:\n", 1)[1].split("datum:", 1)[0]
    assert "Cost to build" not in criteria and "key: cost" not in criteria
    right = fence.split("- item: Right before cheap\n", 1)[1].split("- item:", 1)[0]
    assert "not exceptional" in right


def test_the_decision_skill_points_to_obs_for_the_fence_contract_and_restates_none_of_it():
    text = normalized(DECISION)
    assert "obs's capability note `spec/capabilities/pugh-decisions.md`" in text
    for restated in ("`criteria`", "`candidates`", "`datum`", "`marks`", "`what`", "`wins`", "`item`",
                     "`answer`", "`pass`", "`checklistWeight`", "`-1` worse", "second tab"):
        assert restated not in text, restated


def test_the_agent_decides_its_own_questions_with_the_same_note():
    text = normalized(DECISION)
    assert "## Your own decisions" in text
    for rule in ("same note", "sets `chosen`", "the world that choice needs", "If that world is nonsense"):
        assert rule in text, rule


def test_the_decision_skill_asks_one_level_up_with_the_worked_example():
    text = normalized(DECISION)
    assert "## One level up" in text
    assert "name the class the instance belongs to and decide the general mechanism" in text
    assert '"can queries select the manifest note?"' in text
    assert ('"a note can mark itself ignored, like a Python underscore name; the manifest is one '
            'such note"') in text


def test_the_decision_skill_outputs_the_answered_artifact_and_names_no_storage():
    text = normalized(DECISION)
    assert "## The record" in text
    for rule in ("The skill's output is the answered artifact", "verdict, comments, overrides and vetoes",
                 "That artifact is the decision's record", "an issue may carry it as an attachment",
                 "nothing is required to commit it"):
        assert rule in text, rule
    for storage in ("decisions/", "stored together", "folder", "graft"):
        assert storage not in text, storage


def without_gh_section() -> str:
    text = text_of(WORK_MODEL / "without-gh")
    return text.split("## Without gh", 1)[1]


def commands_that_need_no_gh() -> set[str]:
    """Commands of work_tickets.py whose registered handlers never reach run_gh."""
    import ast
    import importlib.util
    import sys

    script = ROOT / "scripts" / "work_tickets.py"
    spec = importlib.util.spec_from_file_location("work_tickets_commands", script)
    module = importlib.util.module_from_spec(spec)
    sys.modules[spec.name] = module
    spec.loader.exec_module(module)
    tree = ast.parse(script.read_text(encoding="utf-8"))
    functions = {node.name: node for node in tree.body if isinstance(node, ast.FunctionDef)}

    def called(node: ast.AST) -> set[str]:
        return {call.func.id for call in ast.walk(node)
                if isinstance(call, ast.Call) and isinstance(call.func, ast.Name)}

    # A class reaches gh when one of its methods, or a base class, does: calling it opens a door.
    classes = {node.name: node for node in tree.body if isinstance(node, ast.ClassDef)}
    bases = {name: {base.id for base in node.bases if isinstance(base, ast.Name)}
             for name, node in classes.items()}
    callables = {**functions, **classes}
    reaches_gh = {"run_gh"}
    grown = True
    while grown:
        grown = False
        for name, node in callables.items():
            if name not in reaches_gh and (called(node) | bases.get(name, set())) & reaches_gh:
                reaches_gh.add(name)
                grown = True
    commands: set[str] = set()
    needs_gh: set[str] = set()
    for words, command in module.leaf_commands():
        commands.add(words[0])
        handler = functions.get(command.handler.__name__)
        # A route to `se issues` or `se starts` (components/delegation) reaches GitHub in Go, but
        # comments-read (and body-read with --body-file, which the work model names as such) and
        # message write; the filing gate's step `due` reads it through retro.py's door.
        routed = handler is not None and bool({"issues_command", "starts_command"} & called(handler))
        if (command.handler.__name__ in reaches_gh or go_reaches_gh(" ".join(words), module.IN_GO)
                or words[0] == "filing-gate" or (routed and words[0] not in ("comments-read", "message"))):
            needs_gh.add(words[0])
    return commands - needs_gh


def go_reaches_gh(command: str, in_go: frozenset[str]) -> bool:
    """Whether `command`, where its implementation is the Go delivery component's
    (work_tickets.py IN_GO), reaches GitHub: the one file of components/delivery that registers it
    uses the component's gh door (`GitHub{`) or the issues group's through it (`ghDoor(`)."""
    if command not in in_go:
        return False
    for path in (ROOT / "components" / "delivery").glob("*.go"):
        text = path.read_text(encoding="utf-8")
        if not path.name.endswith("_test.go") and f'add("{command}", command{{' in text:
            return "GitHub{" in text or "ghDoor(" in text
    raise AssertionError(f"no file of components/delivery registers {command}")


def test_the_work_model_owns_without_gh_and_lists_the_commands_that_still_run():
    section = without_gh_section()
    line = next(line for line in section.split("\n- ") if line.startswith("**Commands that still run**"))
    listed = set(re.findall(r"`([a-z-]+)`", line.split("Every other command")[0]))
    # push and verified reach gh only for the integrator's status where se.toml sets ci = false,
    # and without gh accept none (docs/tests.md "Landing without CI"): they still run, so they are listed.
    assert listed == commands_that_need_no_gh() | {"push", "verified"}
    assert "the host's GitHub tools" in section
    assert "naming itself, the missing `gh` and this section" in " ".join(section.split())


def test_without_gh_spells_out_the_field_report_draft_with_its_worktree():
    section = " ".join(without_gh_section().split())
    assert ("`field-report --draft .se/work/field-report.md --worktree <worktree> --issue-body "
            "<file>`" in section)


def test_without_gh_names_what_the_session_prompt_still_carries_and_its_template():
    section = " ".join(without_gh_section().split())
    assert ("**The session prompt carries only** the agent, the work issue, the repository, the branch"
            in section)
    assert "the template `templates/worker-prompt.md` filled with `place` `branch`" in section
    assert "```text" not in without_gh_section()  # the template owns the prompt's lines


@pytest.mark.parametrize("role", ("worker", "integrator"))
def test_roles_point_to_without_gh_and_do_not_restate_it(role):
    """The role names SE's MCP tools and points on; the work model's Host procedure under Copilot
    owns the rest (the next test)."""
    text = normalized(AGENTS / f"{role}.md")
    assert "(guidance/work/without-gh/01-without-gh.md)" in text
    for owned in ("Commands that still run", "GitHub tools", "outcome branch",
                  "carries only", "`review-note`, `probe`"):
        assert owned not in text, owned


@pytest.mark.parametrize("role", ("worker", "integrator", "reviewer", "se"))
def test_each_role_names_ses_mcp_tools_and_points_to_the_host_procedure(role):
    text = normalized(ROOT / "agents" / f"{role}.md")
    assert "MCP tools" in text
    assert "(guidance/work/copilot/01-host-procedure-under-copilot.md)" in text


def host_procedure() -> str:
    text = normalized(WORK_MODEL / "copilot")
    return text.split("## Host procedure under Copilot", 1)[1]


def test_the_host_procedure_branches_on_the_tools_the_session_has():
    section = host_procedure()
    assert "It branches on the tools the session has, never on the host's name or its layout." in section
    assert ("**Starting a session, where the host has a session tool** (`create_session`): use it" in section
            and "`send_message` for the one message a role sends" in section)
    assert ("nohup copilot -C <worktree> --agent worker --trust-folder --no-ask-user --allow-tool=<list> "
            "\\ -n <title> -p '<prompt>' > <worktree>/.se/worker.log 2>&1 &") in section
    assert "Windows: `Start-Process copilot -ArgumentList '-C','<worktree>','--agent','worker'," in section
    assert "-RedirectStandardOutput <worktree>\\.se\\worker.log -WindowStyle Hidden`" in section
    assert "give the person that one line to run" in section
    assert "**No message tool**: read the queue at each turn (`work_tickets.py queue`)" in section
    assert "**Ask tool** (`ask_user`): SE never uses it" in section
    assert "Out of scope: the Copilot cloud agent, and VS Code's Claude and Local harnesses." in section


def test_the_host_procedure_uses_the_se_tools_where_present_and_the_scripts_otherwise():
    section = host_procedure()
    for tool in ("se/status", "se/greeting", "se/queue", "se/integration", "se/overhaul"):
        assert f"`{tool}`" in section, tool
    assert "or the session has no `se` tools, run the same command as its script" in section
    assert "A command no tool offers, every one that writes among them, always runs as its script." in section
    assert "the greeting then says `SE runs without kern`, and so does SE in its first message" in section


def test_agents_md_names_the_focused_and_complete_test_commands():
    tests = normalized(ROOT / "guidance" / "project" / "tests.md")
    assert "| Suite | Command | When it runs |" in tests
    assert "| Focused | `uv run pytest -q tests/<file>.py`" in tests
    assert "| Selected and complete | `work_tickets.py suite --worktree <checkout>`" in tests
    assert "run only nightly in CI, at an overhaul and before a major release" in tests


def test_the_work_model_owns_where_the_commit_identity_and_the_public_check_come_from():
    provides = model().split("## What the project provides", 1)[1]
    assert ("**Commit identity and public check** "
            "([pub-002](guidance/rules/pub/pub-002.md)): every role commits as "
            "`public_identity`") in provides
    assert "else as the project's `identity` in its `se.toml`" in provides
    assert "`work_tickets.py sync`, which every role runs at the start, writes whichever applies" in provides
    assert "runs the project's setup command before its first commit" in provides
    assert "else the project's `identity` (`mb <mb>` for se), and never a real e-mail address" in rule(
        "pub-002")
    assert "[pub-002](guidance/rules/pub/pub-002.md)" in normalized(
        ROOT / "guidance" / "project" / "public-safety.md")
    assert "[commit identity](guidance/work/provides/01-what-the-project-provides.md)" in normalized(
        AGENTS / "worker.md")


def test_the_worker_checks_the_identity_of_its_worktree_not_of_the_checkout_it_started_in():
    worker = normalized(AGENTS / "worker.md")
    assert "check the worktree's identity with `work_tickets.py identity --worktree <worktree>`" in worker


def test_a_worker_or_integrator_rereads_its_issue_only_when_it_changed():
    rule = ("checks whether its issue changed, its `updated_at` and comment count (`issue_read` "
            "method `get`, or `gh issue view --json updatedAt,comments`) against the values it last "
            "read. It rereads the body and the comments only when one of them changed")
    assert rule in model()
    for agent in ("worker.md", "integrator.md"):
        text = normalized(AGENTS / agent)
        assert "`updated_at` and comment count against the values you last read" in text, agent
        assert "[Check before rereading](guidance/work/02-issues.md)" in text, agent
    assert rule in normalized(WORK_MODEL)
    for built in (ROOT / "agents" / "worker.md", ROOT / "agents" / "integrator.md"):
        assert "`updated_at` and comment count against the values you last read" in normalized(
            built), built


def test_the_worker_commits_each_requirement_while_working():
    worker = normalized(AGENTS / "worker.md")
    assert "Commit each requirement as soon as it is done, while working; never reconstruct commits at the end." in worker


def test_the_work_template_asks_a_requirement_over_a_set_to_list_each_member_by_file():
    template = normalized(GITHUB / "ISSUE_TEMPLATE" / "work.md")
    assert ('A requirement over a set lists every member by file: each implementation of "both evaluators" '
            'or "all adapters", which ones are in scope (whether an interim implementation counts), and, '
            "in a package that moves code, the source tests it carries, each marked where it needs a "
            "capability outside the package.") in template
    assert '"adapters" or "consumers" must do' not in template


CLOUD_RULES = (
    "**Never `add_repo`**: the host's tool that attaches a repository stops the session at an approval prompt",
    "**Commit trailers**: the project's [`commit_trailer`](guidance/work/provides/01-what-the-project-provides.md) wins over a host's "
    "attribution reminder; with none set, commits carry no trailer.",
    "**Other process files**: where a host loads other instructions (an old plugin, another branch's "
    "`CLAUDE.md`), the role files and the project's `AGENTS.md` on the integration branch are the rules.",
    "**Retries after a server error**: after a 5xx from GitHub, read before retrying any write, not only a "
    "create (the object may exist); where closing with a state reason fails, close without one",
    "**Delivery fallback**: where the pull request cannot be opened with the report as its description after "
    "those retries, open it with the closing line alone, then write the full description (`pr-body`'s output) by "
    "editing the pull request; the delivery notice names the pull request.",
)


@pytest.mark.parametrize("rule", CLOUD_RULES, ids=lambda rule: rule.split("**")[1])
def test_the_cloud_section_holds_each_cloud_rule_once(rule):
    assert " ".join(without_gh_section().split()).count(rule) == 1
    assert model().count(rule.split("**")[1]) == 1
    for path in (*(AGENTS / f"{role}.md" for role in ROLES), SKILL):
        assert rule.split("**")[1] not in normalized(path), path.name


def test_the_worker_installs_the_hooks_before_its_first_commit():
    worker = normalized(AGENTS / "worker.md")
    procedure = worker.split("## Procedure", 1)[1]
    setup = procedure.index("in a fresh clone, first run the project's setup command that installs its hooks")
    assert setup < procedure.index("`work_tickets.py sync`") < procedure.index("commit as the work model's")
    assert "[public check](guidance/work/provides/01-what-the-project-provides.md) runs on every commit and push" in worker
    assert "`scripts/setup.sh`" in normalized(ROOT / "AGENTS.md")


def test_the_worker_runs_what_the_acceptance_names_including_the_suite():
    worker = normalized(AGENTS / "worker.md")
    assert "`work_tickets.py suite` runs the impact-selected tests delivery needs" in worker
    rules = model()
    assert "The full battery is an antipattern" in rules
    assert "put that change on its own small branch" in rules
    assert "Stop an already running full battery" in rules


def test_the_work_template_checks_that_acceptance_on_existing_content_is_measurable():
    template = normalized(GITHUB / "ISSUE_TEMPLATE" / "work.md")
    assert ("An item that measures something that exists already (the project's own content, a figure, a count) "
            "is checked against that content and the pinned versions before it is written, so it can be "
            "measured at all.") in template


def test_the_field_report_has_a_fixed_line_for_commit_groupings_under_delivered():
    report = normalized(REPORT_TEMPLATE)
    delivered = report.split("## Delivered", 1)[1].split("## Not delivered", 1)[0]
    assert "**Commit groupings:** None <!-- or, per grouping the worker's commit rule allows" in delivered


def test_the_field_report_replaces_evidence_the_host_cannot_carry_with_its_command():
    report = normalized(REPORT_TEMPLATE)
    assert ("Evidence the host cannot carry is replaced by the command that reproduces it: where images cannot "
            "be attached, each screenshot's row names the command that takes it again.") in report


def test_the_work_model_prefers_completion_events_and_bounds_process_id_fallback():
    shell = model().split("## Commands and shell", 1)[1]
    assert "Use a background process's completion notification, not a polling loop." in shell
    assert "With no event interface, a bounded fallback queries only its process id" in shell
    assert "never a name pattern that might match the waiting shell" in shell
    assert "record the reason, impact and outcome" in shell


def test_the_worker_builds_an_acceptance_build_at_the_new_pin_before_code():
    worker = normalized(AGENTS / "worker.md")
    assert "where the acceptance names a real build" in worker
    assert "build it at that pin before writing code" in worker


def test_the_worker_may_work_without_the_ticket_queue_where_the_host_refuses_it():
    worker = normalized(AGENTS / "worker.md")
    assert ("Where the host refuses the local ticket queue (`work_tickets.py init`, `create`, `move`, "
            "`status`), it is optional: work without it and say so in the field report.") in worker


def test_the_worker_runs_the_affected_real_command_once_against_the_real_service():
    worker = normalized(AGENTS / "worker.md")
    procedure = worker.split("## Procedure", 1)[1]
    step = procedure.split("4. **Work the ticket**", 1)[1].split("5. **Deliver", 1)[0]
    assert ("Where the container allows it, run the affected real command once against the real outside "
            "service, not only against its fake: only the real call shows what the service refuses.") in step


def test_the_suite_runs_at_a_moved_pin_before_the_change_for_worker_and_integrator():
    rule = ("When a dependency pin moves, the impact-selected suite runs at the new pin before the change, "
            "so failures that exist already are told apart from the change's own.")
    assert model().count(rule) == 1
    for role in ("worker", "integrator"):
        text = normalized(AGENTS / f"{role}.md")
        assert rule not in text
        assert "[suite at a moved pin](guidance/work/delivery/03-suite-at-a-moved-pin.md)" in text


def test_the_integrator_requires_exact_tree_evidence_without_running_the_suite():
    role = normalized(AGENTS / "integrator.md")
    procedure = normalized(ROLE_NOTES["integrator"] / "01-procedure.md")
    assert "requires exact-tree suite evidence without running the suite" in role
    assert "requires passing suite evidence on the exact landing tree or a matching CI result" in procedure
    assert "it never starts a suite" in procedure


def test_the_work_model_tells_issue_writers_what_renames_and_docs_issues_name():
    rules = model().split("## Rules for all roles", 1)[1]
    assert ("**Writing work issues**: - an issue that renames an identifier says whether the code emits it or "
            "only documents it; - a docs issue that asks to point instead of restating quotes the text to "
            "replace and names each note by its repository path; - a docs requirement names the test file "
            "its regression test belongs in; - each requirement is one checkable statement, one sentence "
            "without a word nobody can check (`templates/requirement.md`); filing refuses one that is not, "
            "naming it; - content a worker needs from another repository (a list, a "
            "decision, a spec passage) is quoted inline with its source named, because a cloud worker reads "
            "only its own repository: a cross-repository link is never the only copy (`intake` warns on one "
            "with no quoted block next to it).") in rules


def test_the_integrator_reconciles_from_github_and_treats_a_missing_message_as_late():
    integrator = normalized(AGENTS / "integrator.md")
    assert ("A worker's delivery message can arrive minutes late, or never where the worker's prompt named no "
            "integrator: reconcile from GitHub first (`queue`) and treat a missing message as late, not lost."
            ) in integrator


TEST_RULES = (
    "at the outermost interface",
    "on fakes",
    "No sleeping",
    "no wall clock",
    "in parallel",
    "fixtures are built once",
    "Browser checks are batched",
)


def test_the_work_model_states_the_test_rules_once_and_issues_point_to_it():
    section = model().split("## Tests", 1)[1].split(" ## ", 1)[0]
    for rule in TEST_RULES:
        assert rule in section, rule
    for path in PROSE:
        if path not in WORK_MODEL_PARTS:
            assert "Browser checks are batched" not in normalized(path), path
    template = normalized(GITHUB / "ISSUE_TEMPLATE" / "work.md")
    assert "(guidance/work/06-tests.md)" in template


def test_the_worker_names_slow_new_tests_without_timing_the_suite():
    worker = normalized(AGENTS / "worker.md")
    assert "(guidance/work/06-tests.md)" in worker
    assert "never runs the suite to time it" in worker
    assert "A new test over 2 s in the focused run gets its own row" in normalized(REPORT_TEMPLATE)


def test_the_worker_delivery_measures_not_slower_with_one_command():
    delivery = normalized(AGENTS / "worker.md").split("6. **Deliver", 1)[1].split("\n7. ", 1)[0]
    assert ('Where the issue asks for "not slower", run `work_tickets.py suite --compare <integration '
            'branch>` and quote its verdict line in the evidence table.') in delivery
    assert "interleav" not in delivery

CHECKLIST = ("Class or case", "Is the problem real", "Keep what we have", "A named loser", "Fair criteria",
             "Right before cheap", "What if", "Undo cost", "Consistency")
LADDER = ("worker, then integrator", "One rank at a time", "One level per loop",
          "Marked for the person", "as a deck, not as issues")
POINTERS = {AGENTS / "se.md": "(guidance/work/03-escalation-ladder.md)",
            AGENTS / "worker.md": "(guidance/work/03-escalation-ladder.md)",
            AGENTS / "integrator.md": "(guidance/work/03-escalation-ladder.md)",
            SKILL: "(guidance/work/03-escalation-ladder.md)"}


def test_the_decision_skill_names_the_nine_checklist_items():
    text = text_of(DECISION)
    checklist = text.split("## The checklist", 1)[1].split(" ## ", 1)[0]
    items = re.findall(r"^\d+\. \*\*(.+?):\*\*", checklist, re.MULTILINE)
    assert items == list(CHECKLIST)


def test_the_worked_example_is_a_chapter_of_the_documentation_obs_builds():
    manifest = (ROOT / "docs.md").read_text(encoding="utf-8")
    assert "[[docs/decision-deck|" in manifest


def test_the_worked_example_answers_every_checklist_item_in_its_fence():
    note = (ROOT / "docs" / "decision-deck.md").read_text(encoding="utf-8")
    assert note.startswith("---\nobs: {bless: pending}\n---\n")
    fence = note.split("```pugh\n", 1)[1].split("```", 1)[0]
    assert re.findall(r"^  - item: (.+)$", fence, re.MULTILINE) == list(CHECKLIST)
    assert "datum: {prefer: [chat]}" in fence and "(keep what we have)" in fence
    for key in ("candidates:", "label:", "what:", "marks:", "wins:", "losses:", "answer:", "pass:"):
        assert key in fence, key
    candidates = fence.split("candidates:\n", 1)[1].split("checklist:", 1)[0]
    shorts = re.findall(r"^    short: (.+)$", candidates, re.MULTILINE)
    assert len(shorts) == len(re.findall(r"^  - key: ", candidates, re.MULTILINE)) == 3
    assert all(len(short.split()) == 1 for short in shorts), shorts


def test_the_decision_skill_asks_every_option_for_a_short_name_and_points_to_obs_for_the_field():
    text = normalized(DECISION)
    assert "Every option carries `short`" in text and "one word where possible, at most five" in text
    assert "owned by obs's `spec/capabilities/pugh-decisions.md`" in text


@pytest.mark.parametrize("path", POINTERS, ids=lambda path: path.name)
def test_roles_point_to_the_checklist_and_the_ladder_rather_than_restating_them(path):
    text = normalized(path)
    assert POINTERS[path] in text
    for restated in (*(f"**{item}:**" for item in CHECKLIST), "named loser", "tripwire", *LADDER):
        assert restated.casefold() not in text.casefold(), restated


def test_the_work_model_owns_the_escalation_ladder():
    text = model()
    assert "## Escalation ladder" in text
    for rule in ("Issues carry work between boxes", "worker, then integrator (integrators may nest",
                 "then SE, then person", *LADDER[1:], "allowed, not preferred",
                 "(guidance/decision/00-decision.md)"):
        assert rule in text, rule
    assert "one table per message" not in text.casefold()


def test_the_outside_issue_routine_is_stated_once_in_the_se_agent():
    se = AGENTS / "se.md"
    owners = [path for path in PROSE if "<!-- se:handled -->" in path.read_text(encoding="utf-8")]
    # the routine, and the work model's definition of the mark
    assert owners == [GUIDANCE / "se" / "05-outside-issues.md",
                      WORK_MODEL / "other-repositories" / "01-outside-issues.md"]
    routine = normalized(se).split("## Outside issues", 1)[1]
    assert "intake --outside" in routine and "decision note in the deck" in routine
    assert "never as an issue" in routine
    outside = normalized(WORK_MODEL / "other-repositories")
    outside = outside.split("## Outside issues", 1)[1].split("## ", 1)[0]
    assert "(guidance/se/05-outside-issues.md)" in outside and "Something contradicted" not in outside
    assert sum("Something contradicted" in " ".join(path.read_text(encoding="utf-8").split())
               for path in PROSE) == 1


def test_no_prose_files_finds_or_closes_a_field_report_issue():
    """One issue per piece of work: the field report is the pull request's description."""
    for path in PROSE:
        text = raw(path)
        for phrase in ("--label field-report", "label `field-report`", "field report #<n>",
                       "integrate <field-report>", "--field-report <file>", "field-report: <branch>"):
            assert phrase not in text, (path, phrase)
        for sentence in re.findall(r"[^.]*field-report issue[^.]*\.", text, re.IGNORECASE):
            assert path in WORK_MODEL_PARTS and ("No field-report issue is filed" in sentence
                                           or "history" in sentence or "old field-report" in sentence
                                           ), (path, sentence)
    rules = model()
    assert "a pull request to the integration branch whose description is the field report" in rules
    assert "between its `<!-- se:field-report -->` and `<!-- se:field-report:end -->` lines" in rules
    assert ("Field-report issues filed before this are history: they keep their `field-report` label "
            "and are not migrated; nothing new gets that label.") in rules
    assert "`integrate` closes the work issue with a comment that links the pull request and the release" in rules
    assert "read the field reports in the pull request descriptions of the window's closed work issues" in rules
    for role in ("worker", "integrator", "se"):
        assert "field-report issue" not in normalized(AGENTS / f"{role}.md").casefold(), role


# Only SE asks the person (rule-book dec-012): no other role's file sends the person to its session.
# SE's files, and the retro agent's, which dec-012 counts as SE: it runs a retro with the person.
SE_FILES = {AGENTS / "se.md", AGENTS / "retro.md", *(SOURCE / "skills" / "catch-up").rglob("*.md")}
NON_SE_FILES = sorted({*AGENTS.glob("*.md"), *(SOURCE / "skills").rglob("*.md")} - SE_FILES)
PERSON = re.compile(r"\b(?:person|owner|human|user)(?:'s)?\b", re.IGNORECASE)
OWN_SESSION = re.compile(
    r"\b(?:this|its|your|my|their|own|(?:the|a|an) (?:worker|integrator)'s) session\b"
    r"|\bhere\b", re.IGNORECASE)
ACTS = re.compile(r"\b(?:approv\w*|yes|confirm\w*|ask\w*|answer\w*|act|acts|consent\w*|decid\w*|"
                  r"accept\w*|send\w*|go|goes|come|comes|open\w*|switch\w*|type\w*|give\w*)\b",
                  re.IGNORECASE)
NEGATED = re.compile(r"\b(?:never|not|no|nor)\b|n't\b", re.IGNORECASE)


def sends_the_person_here(text: str) -> list[str]:
    """The sentences that tell or ask the person to act in the writing role's own session."""
    sentences = re.split(r"(?<=[.!?:;])\s+", " ".join(text.split()))
    return [sentence for sentence in sentences
            if PERSON.search(sentence) and OWN_SESSION.search(sentence)
            and ACTS.search(sentence) and not NEGATED.search(sentence)]


@pytest.mark.parametrize("path", NON_SE_FILES, ids=lambda path: path.relative_to(SOURCE).as_posix())
def test_no_role_but_se_sends_the_person_to_its_session(path):
    assert sends_the_person_here(path.read_text(encoding="utf-8")) == []


@pytest.mark.parametrize("text", [
    "The owner's yes counts only when given in this session.",
    "Ask the person to approve the force-push in your session.",
    "Wait until the human confirms here, then push.",
    "Send the user to the integrator's session to switch the setting.",
])
def test_the_own_session_check_flags_a_step_that_needs_the_person_there(text):
    assert sends_the_person_here(text) == [text]


@pytest.mark.parametrize("text", [
    "Never send the person to this session.",
    "SE runs it on the person's yes, or names the one setting the person changes.",
    "A host counts a person's approval only in the session it was given.",
    "Do not judge a worker by its session status right after starting it.",
])
def test_the_own_session_check_passes_pointers_to_se(text):
    assert sends_the_person_here(text) == []


def test_se_runs_the_steps_only_the_person_approves():
    rules = model()
    assert "### Steps only the person approves" in model_text()
    for step in ("`work_tickets.py refs request <issue> --triples-file <file>`",
                 "`work_tickets.py refs apply <issue>`", "SE runs it on the person's yes"):
        assert step in rules, step
    for role in ("integrator", "worker", "se"):
        assert "(guidance/work/03-escalation-ladder.md#steps-only-the-person-approves)" in normalized(
            AGENTS / f"{role}.md"), role
    assert "on the person's yes in this session run it yourself" in normalized(AGENTS / "se.md")


def test_se_lists_and_interrupts_the_live_sessions_on_a_pause_and_says_how_to_resume():
    se = normalized(AGENTS / "se.md")
    pause = se[se.index("## Pause"):se.index("## Outside issues")]
    steps = ["Start, dispatch, route and release nothing", "List every live session",
             "when it last wrote", "`list_sessions`", "`list_triggers`", "`last_run.session_id`",
             "Interrupt every working one with `interrupt_session`",
             "Report the list to the owner", "close the pause issue"]
    positions = [pause.find(step) for step in steps]
    assert -1 not in positions and positions == sorted(positions), dict(zip(steps, positions))
    assert "(guidance/work/scheduling/01-pause.md)" in pause
    turn_start = se[se.index("**Turn-start check**"):se.index("**Work issues**")]
    # One call reads the pause state with the rest; a pause is acted on before anything it lists.
    assert "run `work_tickets.py turn-start --worktree <main checkout>`, one call" in turn_start
    assert turn_start.index("While it says `Paused: yes` (exit code 1), do as [Pause](guidance/se/04-pause.md) says") < \
        turn_start.index("Stale claims")


def test_the_work_model_states_the_pause_switch_once_and_the_roles_link_it():
    rules = model()
    assert rules.count("## Pause") == 1
    assert "an issue labelled `pause` is open in the repository" in rules
    for command in ("`queue`, `start`, `integrate` and `route` refuse while paused",
                    "`work_tickets.py paused` reads it"):
        assert command in rules
    for role in ("se", "integrator"):
        text = normalized(AGENTS / f"{role}.md")
        assert "labelled `pause`" not in text  # the switch is stated once, in the work model
        assert "guidance/work/scheduling/01-pause.md)" in text
    integrator = normalized(AGENTS / "integrator.md")
    assert integrator.index("`work_tickets.py paused`") < integrator.index("`work_tickets.py queue`")


def between(path: Path, start: str, end: str) -> str:
    """The normalized text of `path` from `start` up to `end`."""
    text = model() if path == WORK_MODEL else normalized(path)
    assert start in text, start
    return text.split(start, 1)[1].split(end, 1)[0]


SESSION_STARTS = {
    "se.md Sessions": (AGENTS / "se.md", "- **Sessions**:", "- **Escalations**"),
    "se.md Reviews": (AGENTS / "se.md", "- **Reviews**:", "- It is advisory"),
    "integrator.md step 7": (AGENTS / "integrator.md", "7. **Start what is unblocked**",
                             "## Escalate and improve"),
    "catch-up step 6": (SKILL, "6. **Dispatch repositories**", "7. **Present decisions**"),
    "Without gh start": (WORK_MODEL, "| `start` | start the worker session", "| `integrate`,"),
    "Copilot session tool": (WORK_MODEL, "- **Starting a session, where the host has a session tool**",
                             "- **Where it has none**"),
    "Copilot start lines": (WORK_MODEL, "- **Where it has none**", "- `<list>` holds"),
}


@pytest.mark.parametrize("start", SESSION_STARTS)
def test_every_session_start_titles_it_by_session_title_and_tags_it_se_alone(start):
    path, begin, end = SESSION_STARTS[start]
    text = between(path, begin, end)
    assert "session-title" in text
    if start != "Copilot start lines":
        tags = re.findall(r"\btag(?:ged| it)? `([^`]+)`", text)
        assert tags and set(tags) == {"SE"}, tags
    assert not re.search(r"`se:(?:worker|issue|integrator):|se-track-b", text)


def test_both_copilot_start_lines_name_the_session_by_its_title():
    text = between(WORK_MODEL, "- **Where it has none**", "- `<list>` holds")
    assert "-n <title> -p '<prompt>'" in text
    assert "'-n','<title>','-p','<prompt>'" in text
    assert "`<title>` is the worker's title, `session-title worker <project> <branch> --number <issue>`" in text


def test_visible_sessions_states_the_scheme_and_how_sessions_are_named_found_and_renamed():
    text = between(WORK_MODEL / "sessions", "## Visible sessions", "\0")
    for rule in ("`work_tickets.py session-title <role> [<project>] [<topic>] [--number <number>]`",
                 "the SE agent's own session is `SE`", "`SE/<project>/integrator`",
                 "`SE/<project>/worker/<number>/<ticket name>`", "`SE/<project>/integrator/<area>`",
                 "`SE/<project>/reviewer/<number>/<pr-branch-name>`", "`SE/<project>/researcher/<topic>`",
                 "`SE/<project>/retro/<number>/<run's issue name>`",
                 "`SE/<project>/spike/<topic>`", "no other tag of its own",
                 "`set_session_tags` with `add: [\"SE\"]`", "It removes no tag.",
                 "`children: true`", "Never by tag", "never another, such as the host's `config:*`",
                 "It cannot move a session under another parent"):
        assert rule in text, rule
    assert "`session-title`" in between(WORK_MODEL, "- **Commands that still run**",
                                        "- **Commands that hand off**")


def test_accepted_sessions_have_one_immediate_cleanup_rule_and_role_references():
    text = between(WORK_MODEL / "sessions", "## Visible sessions", "\0")
    for rule in ("integrator that lands", "archives its session", "local and remote branch at once",
                 "SE archives a reviewer's session once its review is posted",
                 "retro's session once the person has answered", 'Never keep a session "in case"'):
        assert rule in text
    for path in (AGENTS / "se.md", AGENTS / "integrator.md", SKILL):
        assert "immediate cleanup rule" in normalized(path)


def test_done_work_leaves_nothing_behind_is_one_rule_the_roles_follow():
    text = between(WORK_MODEL, "### Done work leaves nothing behind", "### Suite at a moved pin")
    for rule in ("**A worktree** goes after integration", "**A branch** goes when its pull request closes",
                 "`branch-cleanup` workflow", "Nothing unmerged is deleted on its own",
                 "**A session** goes when its work has landed or it is drained",
                 "SE archives each session it started",
                 "an integrator archives each worker it landed, right after the landing",
                 "`Leftovers:` line", "**A branch** is the claim: the claim pushes it",
                 "`work_tickets.py leftovers --sessions`"):
        assert rule in text, rule
    assert ("save `list_sessions`'s answer to a file and run `work_tickets.py leftovers --sessions "
            "<file> --worktree <main checkout>`") in normalized(AGENTS / "se.md")
    for path in (AGENTS / "se.md", AGENTS / "integrator.md"):
        assert "#done-work-leaves-nothing-behind" in normalized(path), path
    assert "archiving the accepted worker's session right after the landing" in normalized(
        AGENTS / "integrator.md")


def test_worker_acknowledges_refreshed_comments_and_quotes_replaced_sentences():
    text = normalized(AGENTS / "worker.md")
    assert "comments-read --count <current count> --newest <current newest id> --worktree <worktree>" in text
    assert "Keep the unread-comment gate" in text
    assert "Quote each replaced authored sentence contiguously as `<path>: <sentence>`" in text


def test_retro_and_decks_ask_only_real_choices_not_permission_for_clear_fixes():
    decision = normalized(DECISION)
    assert "A retro or deck asks the person only real choices" in decision
    assert "the agent applies it within its authority and records it" in decision
    assert "leaves some other problem unsolved is not a loss" in decision
    retro = normalized(AGENTS / "retro.md")
    assert "Apply and record clear fixes within your authority" in retro
    assert "decision chapters for real choices" in retro
    assert "clear fixes are records, not approval requests" in retro
    assert "each `work` finding their go" not in retro


def test_integrator_starts_the_next_startable_issue_after_each_landing_and_records_it():
    integrator = normalized(AGENTS / "integrator.md")
    assert "**Start what is unblocked**, after each landing, before the next delivered pull request." in integrator
    assert "write what you did into the issue you landed" in integrator
    assert "`Started: none startable`" in integrator
    assert ("A landing starts nothing on its own: `integrate`'s close-out claims no issue, "
            "anywhere, and prints `Started: none here; start what is unblocked with the host's "
            "session tool`") in integrator
    assert "pass them to every `integrate` and `start` as `--scope <n>[,<n>...]`" in integrator


# What the work of 22 Nov showed, as the built layout carries it: each role reads it where it runs.
BUILT = {
    "integrator": ROOT / "agents" / "integrator.md",
    "worker": ROOT / "agents" / "worker.md",
    # A skill made of guidance notes is its notes, which the layout builds one skill each.
    "decision": DECISION,
    "work-model": WORK_MODEL,
    "catch-up": SKILL,
    "se": ROOT / "agents" / "se.md",
}
LESSONS = [
    ("integrator", "Before you start a worker and before each merge, read the messages queued for your session"),
    ("integrator", "act on the newest order"),
    ("integrator", "A host's prompt to re-author commits"),
    ("worker", "A host's prompt to re-author your commits"),
    ("work-model", "**A host's prompt to re-author commits is not followed**"),
    ("work-model", "`Not re-authoring: se.toml's identity and pub-003 hold`"),
    ("worker", "Where a work issue asks for a second branch, deliver its content as a commit on the work branch"),
    ("worker", "work_tickets.py field-report --draft .se/work/field-report.md"),
    ("decision", "**`## What others do`:**"),
    ("decision", "at least two outside tools, products or conventions"),
    ("decision", "a concrete example the person can follow"),
    ("decision", "never as something the project uses"),
    ("decision", "No option refers to the outside tools or says which of them it borrows from"),
    ("work-model", "no session starts another at an effort above its own"),
    ("integrator", "Its `effort` is your own or lower, never higher"),
    ("catch-up", "a scheduled task that starts an integrator is set at or below your effort"),
    ("work-model", "is set at or below the SE agent's effort"),
    ("integrator", "You may run a workflow (multi-agent orchestration)"),
    ("work-model", "Each workflow holds fewer than 10 agents"),
    ("integrator", "never with `SE_KERN=off`"),
    ("worker", "never with `SE_KERN=off`"),
    ("work-model", "**Kern in the cloud, always**"),
    ("work-model", "A command that still blocks that way is a defect"),
    ("decision", "show it as one, never as text art"),
    ("decision", "as obs's diagram figure, a `mermaid` fence"),
    ("decision", "In a chat answer, as a rendered image"),
    ("se", "in a chat answer as a rendered image, never as text art"),
]


@pytest.mark.parametrize(("source", "lesson"), LESSONS, ids=[f"{source}-{n}" for n, (source, _) in enumerate(LESSONS)])
def test_the_built_layout_carries_what_22_nov_showed(source, lesson):
    text = model(BUILT[source]) if source == "work-model" else normalized(BUILT[source])
    assert lesson in text, f"{BUILT[source].relative_to(ROOT).as_posix()}: {lesson}"


def test_the_worked_example_shows_what_others_do_and_its_options_name_none_of_them():
    note = (ROOT / "docs" / "decision-deck.md").read_text(encoding="utf-8")
    before, fence = note.split("```pugh\n", 1)
    others = before.split("## What others do\n", 1)[1]
    assert others.count("\n- **") >= 2 and others.count("For example") >= 2
    options = fence.split("candidates:\n", 1)[1].split("checklist:\n", 1)[0]
    for outside in ("ADR", "RFC", "PEP", "Nygard", "required review", "decision record"):
        assert outside not in options, outside


def test_the_worked_example_draws_its_current_situation_as_a_diagram():
    note = (ROOT / "docs" / "decision-deck.md").read_text(encoding="utf-8")
    situation = note.split("## Current situation\n", 1)[1].split("## The problem", 1)[0]
    assert "```mermaid\n" in situation


# The guidance the person settled on 22 Nov (SE#1672): each pair keeps one text, its winner, in one
# owner, and none of its losing texts. The search covers the authored prose, the guidance notes,
# the template notes, the README and the pages its manual moved to.
SETTLED = sorted({*PROSE, *(ROOT / "guidance").rglob("*.md"), *(ROOT / "templates").glob("*.md"),
                  ROOT / "README.md", *DOCS_PAGES})


@pytest.mark.parametrize(("winner", "owner", "losers"), [
    pytest.param("you make a very small change yourself, on its own branch", "src/agents/se.md",
                 ("never implements", "You do not implement", "do not implement it yourself",
                  "SE never writes any repository"), id="se-own-changes"),
    pytest.param("Workers never open issues.", "guidance/work/worktrees/02-local-tickets-and-notes.md",
                 ("throw-away tracker issues", "never copied into tracked files or reports",
                  "create a framework work issue"), id="workers-open-no-issues"),
    pytest.param("A release's kind follows what changed, never the branch name",
                 "guidance/work/delivery/02-release-kind.md",
                 ("the branch prefix sets the bump", "proposes the branch prefix's",
                  "The branch prefix only proposes"), id="release-kind"),
    pytest.param("runs as a visible session, never inside a chat or a workflow",
                 "guidance/work/sessions/02-visible-sessions.md",
                 ("as a sub-agent you inherit", "such as reviews and checks", "its sub-agents are"),
                 id="reviewers-visible"),
    pytest.param("should take two to four sentences and shall stay within 120 words",
                 "templates/work.md", ("in two to four sentences.",), id="goal-length"),
    pytest.param("`go test -count=500 -run <test>`",
                 "guidance/pull-request/field-report/flake-at-base.md", (), id="go-repeat-count"),
    pytest.param("compares paths as `filepath.ToSlash` or `as_posix` writes them",
                 "guidance/pull-request/field-report/test-paths-on-windows.md", (),
                 id="go-test-paths"),
    pytest.param("is tested only by the CI job `kern-platforms`",
                 "guidance/pull-request/field-report/platform-code-legs.md",
                 ("worker step \"Platform code\"",), id="kern-platform-legs"),
    pytest.param("the person's decision wins, otherwise the newer, more specific text, otherwise "
                 "the note that owns the rule", "guidance/work/04-rules-for-all-roles.md", (),
                 id="later-contradictions"),
])
def test_a_settled_contradiction_leaves_one_text(winner, owner, losers):
    def holding(text):
        return [path.relative_to(ROOT).as_posix() for path in SETTLED
                if text.casefold() in " ".join(path.read_text(encoding="utf-8").split()).casefold()]

    assert holding(winner) == [owner]
    assert {loser: holding(loser) for loser in losers} == {loser: [] for loser in losers}


def test_the_worker_definition_names_the_guidance_notes_of_kern_and_go():
    worker = normalized(AGENTS / "worker.md")
    for note in ("flake-at-base", "test-paths-on-windows", "platform-code-legs"):
        assert f"[`{note}`](guidance/pull-request/field-report/{note}.md)" in worker, note
    for rule in ("go test -count", "filepath.ToSlash", "*_windows.go", "green leg"):
        assert rule not in worker, rule


# A release follows the work (the work model's "Roles and flow", rule-book dec-011, the person's
# decision of 24 Nov 2026): SE asks the integrator for it and never the person.
RELEASE = re.compile(r"\breleas\w*", re.IGNORECASE)
ASKS = re.compile(r"\b(?:approv\w*|ask\w*|confirm\w*|consent\w*|wait\w*|yes)\b", re.IGNORECASE)
NOT = re.compile(r"\b(?:never|not|no|nor|without)\b|n't\b", re.IGNORECASE)
BUILT_PROSE = sorted([*(ROOT / "agents").glob("*.md"), *(ROOT / "skills").rglob("*.md")])


def asks_the_person_to_release(text: str) -> list[str]:
    """The sentences that have a release wait on the person's approval or answer."""
    sentences = re.split(r"(?<=[.!?:;])\s+", " ".join(text.split()))
    return [sentence for sentence in sentences
            if RELEASE.search(sentence) and PERSON.search(sentence) and ASKS.search(sentence)
            and not NOT.search(sentence)]


@pytest.mark.parametrize("path", BUILT_PROSE, ids=lambda path: path.relative_to(ROOT).as_posix())
def test_no_agent_or_skill_asks_the_person_before_a_release(path):
    assert asks_the_person_to_release(path.read_text(encoding="utf-8")) == []


@pytest.mark.parametrize("text", [
    "When everything is integrated, ask the user to approve the release.",
    "A release needs the human's approval, obtained by SE.",
    "Something only the person can do (grant access, approve a release, sign in) is a task.",
])
def test_the_release_check_flags_a_release_that_waits_on_the_person(text):
    assert asks_the_person_to_release(text) == [text]


@pytest.mark.parametrize("text", [
    "Send the integrator `release` without asking the user.",
    "It is never a question to the person, and no one asks the person.",
    "SE asks the integrator for a release.",
])
def test_the_release_check_passes_a_release_that_follows_the_work(text):
    assert asks_the_person_to_release(text) == []


def test_releases_follow_the_work_in_the_work_model_se_and_the_integrator():
    assert "**Releases follow the work**: a release is SE's call to the integrator" in model()
    steps = model().split("### Steps only the person approves", 1)[1].split("## Pause", 1)[0]
    assert "never a release, which [follows the work](guidance/work/01-roles-and-flow.md)" in steps
    assert "never ask the person whether to release" in normalized(AGENTS / "se.md")
    assert "never waiting for the person" in normalized(AGENTS / "integrator.md")
    dec_011 = rule("dec-011")
    assert "the person's decision of 24 Nov 2026" in dec_011


# kern's retro of 24 Nov (SE#1934): the person's four decisions, as the built agents and skills carry them.


def test_a_red_integration_branch_is_the_integrators_to_fix_or_file():
    integrator = normalized(BUILT["integrator"])
    assert "**A red integration branch is yours**" in integrator
    assert "too big" in integrator and "`work_tickets.py file`" in integrator
    assert "a red integration branch" in normalized(ROOT / "skills" / "wrk-007" / "SKILL.md")


def test_no_worker_step_times_the_suite():
    built = [*BUILT_PROSE, REPORT_TEMPLATE]
    for path in built:
        text = normalized(path)
        for asked in ("`work_tickets.py suite` before and after", "measures the suite", "**Suite time:**"):
            assert asked not in text, (path.relative_to(ROOT).as_posix(), asked)


def test_the_decision_skill_asks_for_plain_english_and_names_no_stock_opening():
    decision = normalized(BUILT["decision"])
    assert "plain technical English" in decision
    assert "no stock first sentence" in decision
    for stock in ("This is one case of", "one case of …", "first sentence names the class"):
        assert stock not in decision, stock
    for path in [*(ROOT / "skills" / "decision").rglob("*.md"), ROOT / "templates" / "decision.md"]:
        assert "one case of" not in normalized(path).lower(), path.relative_to(ROOT).as_posix()


#: A text that names a handover kept on GitHub: an issue, its label or its filing.
HANDOVER_ISSUE = re.compile(r"handover`?\s+(issue|label)|labell?ed\s+`?handover|"
                            r"file[sd]?\s+(the|a)\s+handover", re.IGNORECASE)


def test_no_built_agent_or_skill_names_a_handover_issue():
    """The handover is the local file .se/handover.md (guidance/se/catch-up/02-procedure.md "Close"); no
    agent or skill the build writes files or reads one on GitHub."""
    built = sorted([*(ROOT / "agents").glob("*.md"), *(ROOT / "skills").rglob("*.md")])
    assert built
    named = [f"{path.relative_to(ROOT).as_posix()}: {match.group(0)}" for path in built
             for match in HANDOVER_ISSUE.finditer(" ".join(path.read_text(encoding="utf-8").split()))]
    assert named == []
    assert ".se/handover.md" in normalized(SKILL)


def test_the_se_agent_opens_every_first_message_after_a_start_with_the_live_report():
    """The person may not see hook output (a Claude Code cloud session): SE runs the report live
    after every start, restart and compaction and never shows a copy."""
    se = normalized(AGENTS / "se.md")
    assert ("your first message after every start, restart and compaction opens with SE's start "
            "report, as it is, and adds nothing to it, without exception") in se
    assert "Run `se start-status --se <se> --greeting` first" in se
    assert ("Show never a report you did not just produce, neither the copy the start hook handed you nor one "
            "from an earlier start") in se


@pytest.mark.parametrize("agent", sorted(path.stem for path in AGENTS.glob("*.md")))
def test_every_agent_ends_its_turn_with_what_the_person_is_needed_for(agent):
    """SE#2006: the work model states the rule once, and every agent definition carries it, the
    agents that report to another agent among them, so SE passes their needs on."""
    rules = model()
    assert "**Every turn ends with what the person is needed for.**" in rules
    assert "`Nothing from you right now.`" in rules
    text = normalized(AGENTS / f"{agent}.md")
    assert ("[Every turn ends with what the person is needed for]"
            "(guidance/work/04-rules-for-all-roles.md)") in text
    assert "`Nothing from you right now.`" in text


BUILT_AGENTS = ROOT / "agents"
BUILT_MODEL = ROOT / "skills" / "work-model"


def test_the_built_plugin_carries_the_expectation_rules_for_worker_integrator_and_work_model():
    """#1656 requirements 1 to 3, in the plugin the build writes: the work model's four rules, the
    worker stopping at its box, the integrator escalating without deciding."""
    model = normalized(WORK_MODEL / "scheduling")
    section = model.split("## Expectations between modules", 1)[1]
    for rule in ("**Planned:**", "**Gated:**", "**Found mid-work:**", "**Counted:**"):
        assert rule in section
    assert "(guidance/work/scheduling/03-expectations-between-modules.md)" in model_text()
    worker = normalized(AGENTS / "worker.md")
    assert "never add an expectation it does not meet yet" in worker
    assert 'under "Not delivered" write one item opening with `Expectation:`' in worker
    integrator = normalized(AGENTS / "integrator.md")
    assert "A need from another module is escalated to SE, never decided by you" in integrator


def test_the_worker_learns_from_its_run_before_delivering_and_may_fix_small_things():
    """#1862 requirement 4: the learnings step comes before delivery, and the box allows small fixes."""
    worker = normalized(AGENTS / "worker.md")
    assert worker.index("5. **Learn from the run**") < worker.index("6. **Deliver**")
    assert "Small fixes are inside the box" in worker.split("## Environment", 1)[0]
    for role in ("worker", "integrator", "se"):
        text = normalized(AGENTS / f"{role}.md")
        assert "(guidance/rules/wrk/wrk-012.md)" in text
        assert "(guidance/rules/wrk/wrk-013.md)" in text


def test_the_rules_for_all_roles_hold_the_29_nov_riders_with_the_person_s_words():
    """#1656's riders: quality before speed, fix before retry, what another issue owns, and
    unblock others first with the split of scope; nothing names the withdrawn mechanisms."""
    model = normalized(WORK_MODEL)
    rules = model.split("## Rules for all roles", 1)[1].split("\n## ", 1)[0]
    for rule in ("**Quality before speed**", "I'm more interested in quality than in speed",
                 "**Analyze, fix, then retry**", "we always analyze, fix, and then retry",
                 "a second identical failure stops the work", "**What another issue owns**",
                 "**Unblock others first**"):
        assert rule in rules, rule
    unblock = normalized(WORK_MODEL / "scheduling").split(
        "## Unblock others first", 1)[1]
    assert "the scope of a worker is its own work, not the whole system" in unblock
    assert "make sure you are not blocking anybody else" in unblock
    for role in ("worker", "se"):
        assert "(guidance/work/scheduling/05-unblock-others-first.md)" in normalized(AGENTS / f"{role}.md")
    withdrawn = re.compile(r"Needed by|--part-of|`Part of|First, for #")
    assert [path.relative_to(ROOT).as_posix() for path in PROSE if withdrawn.search(normalized(path))] == []
