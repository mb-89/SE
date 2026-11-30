"""The settings SE records against the live ones (scripts/fleet_settings.py):
`work_tickets.py settings-check`, advisory, over fakes of its doors, and `work_tickets.py
settings-apply`, which the workflow repo-settings runs, applying SE's GitHub settings to every
repository of the owner that holds an se.toml.

Each session tool's contract is the answer the real door gave on 14 Nov 2026, kept under
tests/fixtures/fleet-settings/ with its private values replaced: the REST rules of main, and the
claude-code-remote tools list_triggers and get_environment, which only a session can call. The
contract tests read it and the fake alike; every other test uses the fake. GitHub is
tests/fake_rest_github.py behind the process door."""
import importlib.util
import json
import re
import shutil
import sys
import tomllib
from pathlib import Path

import pytest

from fake_rest_github import RestGitHub

PROJECT = Path(__file__).resolve().parents[1]
SPEC = importlib.util.spec_from_file_location("work_tickets", PROJECT / "scripts" / "work_tickets.py")
work_tickets = importlib.util.module_from_spec(SPEC)
sys.modules.setdefault("work_tickets", work_tickets)
SPEC.loader.exec_module(work_tickets)
fleet_settings = work_tickets.sibling("fleet_settings")
RECORDED = PROJECT / "tests" / "fixtures" / "fleet-settings"
WORKFLOW = PROJECT / ".github" / "workflows" / "repo-settings.yml"

pytestmark = pytest.mark.usefixtures("fake_git_door")

SCRIPT = "#!/bin/bash\nexit 0\n#nov14"
SETTINGS = f"""
[repository]
has_wiki = false
allow_merge_commit = false
allow_rebase_merge = false

[actions]
default_workflow_permissions = "read"
can_approve_pull_request_reviews = false

[ruleset]
name = "main"
branch = "main"
required_checks = ["check"]
strict = false
merge_methods = ["squash"]
linear_history = true
block_force_push = true
block_deletion = true

[labels."repo:<name>"]
color = "ededed"
description = "Work for <name>"

[labels.work]
color = "ededed"
description = "A work issue"

[[scheduled_tasks]]
name = "Issue intake check"
schedule = "15 * * * *"
model = ""
target = "persistent session"
enabled = true
prompt = "unchecked: not publishable"

[environment]
name = "general"
network = "unrestricted"
setup_script = '''
{SCRIPT}'''
"""
OWNER = "owner"
REPO = f"git.example/{OWNER}/SE"
TOKEN = "github_pat_11EXAMPLE0token0never0printed"


def fake_rules(checks=("check",), strict=False, methods=("squash",), linear=True,
               force_push_blocked=True, deletion_blocked=True) -> list[dict]:
    """The rules GitHub applies to a branch, as GET repos/<o>/<r>/rules/branches/<b> answers."""
    rules = [{"type": "deletion"}] if deletion_blocked else []
    rules += [{"type": "non_fast_forward"}] if force_push_blocked else []
    rules += [{"type": "required_linear_history"}] if linear else []
    rules += [{"type": "pull_request", "parameters": {"allowed_merge_methods": list(methods)}},
              {"type": "required_status_checks", "parameters": {
                  "strict_required_status_checks_policy": strict,
                  "required_status_checks": [{"context": check} for check in checks]}}]
    return rules


def fake_task(name="Issue intake check", cron="15 * * * *", model="", persist=True,
              enabled=True, prompt="any") -> dict:
    """One scheduled task as list_triggers lists it."""
    return {"name": name, "cron_expression": cron, "enabled": enabled, "persist_session": persist,
            "derived_state": {"prompt": prompt, "model": model}}


def fake_triggers(*tasks: dict, more=False) -> dict:
    return {"data": list(tasks) or [fake_task()], "has_more": more}


def fake_environment(name="general", network="unrestricted", script=SCRIPT) -> dict:
    """The environment as get_environment answers; script None as where it is withheld."""
    answer = {"name": name, "network": {"type": network}, "has_setup_script": True}
    return {**answer, "setup_script": script} if script is not None else answer


@pytest.fixture
def worktree(tmp_path: Path) -> Path:
    root = tmp_path / "worktree"
    (root / "fleet").mkdir(parents=True)
    (root / "fleet" / "settings.toml").write_text(SETTINGS, encoding="utf-8")
    return root


@pytest.fixture
def no_gh(monkeypatch):
    monkeypatch.setattr(work_tickets, "hand_off", lambda: True)


@pytest.fixture
def github(monkeypatch, fake_processes) -> RestGitHub:
    """A signed-in gh whose GitHub holds the owner's repositories: `alpha` and `beta` hold an
    se.toml, `gamma` none, `old` is archived and `delta` is another owner's."""
    which = shutil.which
    monkeypatch.setattr(work_tickets, "_gh_backend", {})
    monkeypatch.setattr(work_tickets.shutil, "which",
                        lambda name, *rest: "gh" if name == "gh" else which(name, *rest))
    fake = RestGitHub(signed_in=True)
    for slug, files, archived in ((f"{OWNER}/alpha", ("se.toml",), False),
                                  (f"{OWNER}/beta", ("se.toml", "README.md"), False),
                                  (f"{OWNER}/gamma", ("README.md",), False),
                                  (f"{OWNER}/old", ("se.toml",), True),
                                  ("other/delta", ("se.toml",), False)):
        fake.repository(slug, files, archived=archived)
    fake_processes.on("gh", fake)
    return fake


def answers(tmp_path: Path, triggers=None, environment=None) -> list[str]:
    """The settings-check options for each session tool's answer given, saved as a JSON file."""
    options = []
    for flag, data in (("--scheduled-tasks", triggers), ("--environment", environment)):
        if data is not None:
            path = tmp_path / f"{flag.strip('-')}.json"
            path.write_text(json.dumps(data), encoding="utf-8")
            options += [flag, str(path)]
    return options


def run(worktree: Path, *arguments: str, command: str = "settings-check") -> int:
    return work_tickets.main([command, "--worktree", str(worktree), "--repo", REPO, *arguments])


def recorded(name: str) -> object:
    return json.loads((RECORDED / name).read_text(encoding="utf-8"))


def session_settings() -> int:
    """How many session settings the fixture compares: the task's keys and the environment's,
    less the one recorded as unchecked."""
    task = tomllib.loads(SETTINGS)["scheduled_tasks"][0]
    return (sum(fleet_settings.unchecked(task[key]) is None for key in fleet_settings.TASK_KEYS)
            + len(fleet_settings.ENVIRONMENT_KEYS))


def holds_ses_settings(github: RestGitHub, slug: str) -> None:
    """`slug` holds every GitHub setting of SETTINGS, its `repo:<name>` label derived."""
    settings = fleet_settings.for_repository(tomllib.loads(SETTINGS), slug.split("/")[1])
    repository = github.repositories[slug]
    assert {key: repository[key] for key in settings["repository"]} == settings["repository"]
    assert github.workflow_permissions[slug] == settings["actions"]
    [ruleset] = github.rulesets[slug]
    assert ruleset["name"] == "main" and ruleset["enforcement"] == "active"
    assert ruleset["conditions"]["ref_name"]["include"] == ["refs/heads/main"]
    live = fleet_settings.live_ruleset(ruleset["rules"])
    assert {key: live[key] for key in fleet_settings.RULESET_KEYS} == \
        {key: settings["ruleset"][key] for key in fleet_settings.RULESET_KEYS}
    labels = {label["name"]: label for label in github.labels[slug]}
    for name, label in settings["labels"].items():
        assert {key: labels[name][key] for key in ("color", "description")} == label
    assert labels[f"repo:{slug.split('/')[1]}"]["description"] == f"Work for {slug.split('/')[1]}"


# The contract of each session tool's door: the real answer and the fake read alike.

def test_the_rules_door_reads_the_real_answer_as_it_reads_the_fake():
    assert fleet_settings.live_ruleset(recorded("rules-branches-main.json")) == \
        fleet_settings.live_ruleset(fake_rules())


def test_the_ruleset_ses_settings_write_reads_back_as_the_recorded_one():
    """The body a POST or PUT of main's ruleset carries reads back, through the rules door, as the
    recorded answer of a main with every rule."""
    ruleset = tomllib.loads(SETTINGS)["ruleset"]
    assert fleet_settings.live_ruleset(fleet_settings.ruleset_body(ruleset)["rules"]) == \
        fleet_settings.live_ruleset(recorded("rules-branches-main.json"))


def test_the_list_triggers_door_reads_the_real_answer_as_it_reads_the_fake():
    real, more = fleet_settings.live_tasks(recorded("list-triggers.json"))
    fake, _ = fleet_settings.live_tasks(fake_triggers(fake_task(prompt=real[0]["prompt"])))
    assert (real, more) == (fake, False)


def test_the_get_environment_door_reads_the_real_answer_as_it_reads_the_fake():
    real = recorded("get-environment.json")
    assert fleet_settings.live_environment(real) == \
        fleet_settings.live_environment(fake_environment(script=real["setup_script"]))


# The apply, as the workflow runs it.

def test_the_apply_sets_ses_settings_on_each_repository_that_holds_an_se_toml_and_no_other(
        worktree, github, tmp_path, capsys):
    summary = tmp_path / "summary.md"
    before = {slug: json.dumps([github.repositories[slug], github.labels[slug],
                                github.rulesets[slug], github.workflow_permissions[slug]])
              for slug in (f"{OWNER}/gamma", f"{OWNER}/old", "other/delta")}
    assert run(worktree, "--summary", str(summary), command="settings-apply") == 0
    for slug in (f"{OWNER}/alpha", f"{OWNER}/beta"):
        holds_ses_settings(github, slug)
    for slug, state in before.items():
        assert json.dumps([github.repositories[slug], github.labels[slug], github.rulesets[slug],
                           github.workflow_permissions[slug]]) == state, slug
    out = capsys.readouterr().out.splitlines()
    assert f'changed: {OWNER}/alpha: labels."repo:alpha": created \'repo:alpha\'' in out
    assert f"changed: {OWNER}/beta: ruleset: created 'main'" in out
    assert f"changed: {OWNER}/alpha: repository.has_wiki: set false, was true" in out
    assert not any(line.startswith("refused") for line in out)
    assert ", 0 could not be applied, " in out[-1] and out[-1].endswith("in 2 repositories, 1 outside the token")
    assert f"outside: {OWNER}/gamma: outside the token: its se.toml answers HTTP 404" in out
    text = summary.read_text(encoding="utf-8")
    assert text.startswith("## SE's GitHub settings\n") and f"`{OWNER}/alpha`, `{OWNER}/beta`" in text

    writes = len(github.writes)
    assert run(worktree, command="settings-apply") == 0
    assert len(github.writes) == writes
    assert capsys.readouterr().out.splitlines()[-1].startswith("0 setting(s) changed, ")


def test_a_setting_the_apply_cannot_reach_is_in_the_summary_and_fails_the_run(
        worktree, github, tmp_path, capsys):
    github.refused.add(f"{OWNER}/alpha/actions")
    summary = tmp_path / "summary.md"
    assert run(worktree, "--summary", str(summary), command="settings-apply") == 1
    out = capsys.readouterr().out
    text = summary.read_text(encoding="utf-8")
    for key in tomllib.loads(SETTINGS)["actions"]:
        line = f"{OWNER}/alpha: actions.{key}"
        assert f"refused: {line}: could not read or apply it" in out
        assert f"- **refused** `{line}`" in text and "Workflow permissions" in text
    # The rest is applied all the same.
    holds_ses_settings(github, f"{OWNER}/beta")
    assert github.repositories[f"{OWNER}/alpha"]["has_wiki"] is False


def test_a_repository_whose_se_toml_the_token_cannot_read_is_listed_outside_it_and_the_rest_applied(
        worktree, github, tmp_path, capsys):
    """The workflow's first run (actions run 46359694352) aborted on one repository's se.toml
    answering HTTP 403: the token's own access is the list of managed repositories, so one it
    cannot read is listed as outside the token and the others are applied (SE#2293)."""
    github.repository(f"{OWNER}/epsilon", ("se.toml",))
    github.refused.add(f"{OWNER}/beta/contents")
    before = json.dumps([github.repositories[f"{OWNER}/beta"], github.labels[f"{OWNER}/beta"]])
    summary = tmp_path / "summary.md"
    assert run(worktree, "--summary", str(summary), command="settings-apply") == 0
    for slug in (f"{OWNER}/alpha", f"{OWNER}/epsilon"):
        holds_ses_settings(github, slug)
    assert json.dumps([github.repositories[f"{OWNER}/beta"], github.labels[f"{OWNER}/beta"]]) == before
    out = capsys.readouterr().out.splitlines()
    assert f"outside: {OWNER}/beta: outside the token: its se.toml answers HTTP 403" in out
    assert f"outside: {OWNER}/gamma: outside the token: its se.toml answers HTTP 404" in out
    assert out[-1].endswith("in 2 repositories, 2 outside the token")
    text = summary.read_text(encoding="utf-8")
    assert f"Outside the token: `{OWNER}/beta`, `{OWNER}/gamma`" in text

    # A refused setting of a reachable repository still fails the run, naming it.
    github.refused.add(f"{OWNER}/alpha/actions")
    assert run(worktree, command="settings-apply") == 1
    out = capsys.readouterr().out
    assert f"refused: {OWNER}/alpha: actions." in out and f"refused: {OWNER}/beta" not in out


def test_the_token_reaches_gh_only_from_its_environment_and_no_output_holds_it(
        worktree, github, tmp_path, monkeypatch, capsys, fake_processes):
    monkeypatch.setenv("GH_TOKEN", TOKEN)
    github.refused.add(f"{OWNER}/beta/rulesets")
    summary = tmp_path / "summary.md"
    assert run(worktree, "--summary", str(summary), command="settings-apply") == 1
    captured = capsys.readouterr()
    for said in (captured.out, captured.err, summary.read_text(encoding="utf-8")):
        assert TOKEN not in said
    calls = [call for call in fake_processes.calls if call.words[:1] == ["gh"]]
    assert calls and all(TOKEN not in " ".join(call.words) for call in calls)
    assert all((call.env or {}).get("GH_TOKEN") == TOKEN for call in calls)


def test_the_apply_refuses_where_no_gh_reaches_github_naming_the_secret(worktree, no_gh, capsys):
    assert run(worktree, command="settings-apply") != 0
    assert "GH_TOKEN is the secret SE_SETTINGS_TOKEN: set it" in capsys.readouterr().err


def test_the_workflow_runs_the_apply_on_a_push_to_main_daily_and_by_hand_with_the_secret():
    text = WORKFLOW.read_text(encoding="utf-8")
    triggers = text.split("\non:\n", 1)[1].split("\npermissions:", 1)[0]
    assert re.search(r"^  push:\n    branches: \[main\]$", triggers, re.MULTILINE)
    assert re.search(r'^  schedule:\n    - cron: "\d+ \d+ \* \* \*"$', triggers, re.MULTILINE)
    assert re.search(r"^  workflow_dispatch:$", triggers, re.MULTILINE)
    # The secret is read once, into gh's environment; no command line names it or the token.
    assert re.findall(r"\$\{\{ *secrets\.(\w+) *\}\}", text) == ["SE_SETTINGS_TOKEN"]
    assert "GH_TOKEN: ${{ secrets.SE_SETTINGS_TOKEN }}" in text
    [command] = re.findall(r"^\s+run: (.*)$", text, re.MULTILINE)
    assert "settings-apply" in command and '--summary "$GITHUB_STEP_SUMMARY"' in command
    assert "TOKEN" not in command and "secrets" not in command
    assert "claude" not in text.lower() and "anthropic" not in text.lower()


# The check.

def test_the_check_compares_every_repository_that_holds_an_se_toml_and_changes_nothing(
        worktree, github, tmp_path, capsys):
    assert run(worktree, command="settings-apply") == 0
    capsys.readouterr()
    github.repositories[f"{OWNER}/beta"]["allow_merge_commit"] = True
    github.labels[f"{OWNER}/alpha"] = [label for label in github.labels[f"{OWNER}/alpha"]
                                       if label["name"] != "work"]
    writes = len(github.writes)
    options = answers(tmp_path, fake_triggers(), fake_environment())
    assert run(worktree, *options) == 0
    advisory = capsys.readouterr().out.splitlines()
    assert run(worktree, *options, "--strict") == 1
    lines = capsys.readouterr().out.splitlines()
    assert lines == advisory and len(github.writes) == writes
    assert [line for line in lines if line.startswith("difference")] == [
        f"difference: {OWNER}/alpha: labels.\"work\": recorded 'work', not live",
        f"difference: {OWNER}/beta: repository.allow_merge_commit: recorded false, live true"]
    assert not any("delta" in line or "/old" in line for line in lines)
    # gamma holds no se.toml: listed outside the token, never compared.
    assert [line for line in lines if "gamma" in line] == [
        f"outside: {OWNER}/gamma: outside the token: its se.toml answers HTTP 404"]


def test_the_check_reports_no_difference_where_every_door_reads_the_recorded_values(
        worktree, tmp_path, no_gh, capsys):
    code = run(worktree, *answers(tmp_path, fake_triggers(), fake_environment()))
    out = capsys.readouterr().out
    assert code == 0
    assert out.splitlines() == [
        "unchecked: repositories: no door: gh reaches no GitHub here; run it where gh is signed in",
        'unchecked: scheduled_tasks."Issue intake check".prompt: not publishable',
        f"no difference in {session_settings()} checked settings, 2 unchecked"]


def test_each_difference_is_one_line_and_fails_the_check_only_with_strict(
        worktree, tmp_path, no_gh, capsys):
    drifted = answers(
        tmp_path, fake_triggers(fake_task(cron="0 * * * *", model="claude-example")),
        fake_environment(network="limited", script="#!/bin/bash\nexit 1\n#nov14"))
    assert run(worktree, *drifted) == 0
    advisory = capsys.readouterr().out
    assert run(worktree, *drifted, "--strict") == 1
    lines = capsys.readouterr().out.splitlines()
    assert advisory.splitlines() == lines
    differences = [line for line in lines if line.startswith("difference")]
    assert differences == [
        'difference: scheduled_tasks."Issue intake check".schedule: recorded "15 * * * *", '
        'live "0 * * * *"',
        'difference: scheduled_tasks."Issue intake check".model: recorded "", '
        'live "claude-example"',
        'difference: environment.network: recorded "unrestricted", live "limited"',
        "difference: environment.setup_script: line 2 differs"]
    assert lines[-1] == (f"{len(differences)} difference(s) in {session_settings()} checked "
                         "settings, 2 unchecked")


def test_a_recorded_task_not_live_is_a_difference_unless_the_list_was_cut_short(
        worktree, tmp_path, no_gh, capsys):
    other = fake_task(name="Another task")
    assert run(worktree, *answers(tmp_path, triggers=fake_triggers(other)), "--strict") == 1
    assert 'difference: scheduled_tasks."Issue intake check": recorded, not live' in \
        capsys.readouterr().out
    assert run(worktree, *answers(tmp_path, triggers=fake_triggers(other, more=True)),
               "--strict") == 0
    assert 'unchecked: scheduled_tasks."Issue intake check": not in the first page' in \
        capsys.readouterr().out


def test_a_missing_door_is_unchecked_and_never_fails_the_check(worktree, no_gh, capsys):
    assert run(worktree, "--strict") == 0
    assert capsys.readouterr().out.splitlines() == [
        "unchecked: repositories: no door: gh reaches no GitHub here; run it where gh is signed in",
        "unchecked: scheduled_tasks: no door: pass the session's list_triggers answer as "
        "--scheduled-tasks <file>",
        "unchecked: environment: no door: pass the session's get_environment answer as "
        "--environment <file>",
        "no difference in 0 checked settings, 3 unchecked"]


def test_a_part_the_check_cannot_read_is_unchecked(worktree, github, capsys):
    github.refused.add(f"{OWNER}/alpha/actions")
    assert run(worktree, "--strict") == 1  # alpha and beta differ from SE's settings
    out = capsys.readouterr().out
    assert f"unchecked: {OWNER}/alpha: actions: could not read it: " in out
    assert f"difference: {OWNER}/beta: actions.default_workflow_permissions" in out


def test_a_withheld_setup_script_is_unchecked(worktree, tmp_path, no_gh, capsys):
    assert run(worktree, *answers(tmp_path, environment=fake_environment(script=None))) == 0
    assert "unchecked: environment.setup_script: get_environment withheld it" in \
        capsys.readouterr().out


@pytest.mark.distinct("asserts the recorded settings")
def test_the_repository_records_the_settings_it_checks_and_applies():
    """SE's own file loads, and every part the check compares and the apply writes is recorded."""
    settings = fleet_settings.load(PROJECT)
    assert set(fleet_settings.RULESET_KEYS) <= set(settings["ruleset"])
    for part in fleet_settings.PLACES:
        assert settings[part], part
    labels = fleet_settings.for_repository(settings, "example")["labels"]
    assert labels["repo:example"]["description"] == "Work for example"
    assert [task["name"] for task in settings["scheduled_tasks"]] == ["Issue intake check"]
    assert settings["environment"]["setup_script"].rstrip().endswith("#nov14")


def test_every_label_se_reads_is_one_ses_settings_set():
    """SE's settings are the one list of labels a repository gets: each label constant SE's
    scripts read is in it (the `repo:` label is the repository's own)."""
    recorded_labels = set(fleet_settings.load(PROJECT)["labels"])
    constants = set()
    for script in (PROJECT / "scripts").glob("*.py"):
        constants |= set(re.findall(r"^[A-Z_]*LABELS? = \"([a-z-]+)\"$",
                                    script.read_text(encoding="utf-8"), re.MULTILINE))
    assert constants and constants <= recorded_labels, sorted(constants - recorded_labels)


def test_the_recorded_setup_script_names_ses_home_by_a_placeholder_the_check_fills(worktree, tmp_path):
    (worktree / "fleet" / "settings.toml").write_text(
        SETTINGS.replace(SCRIPT, "#!/bin/bash\ngit clone <se-home> ~/se\n#nov14"), encoding="utf-8")
    assert fleet_settings.load(worktree)["environment"]["setup_script"].count("<se-home>") == 1
    filled = fleet_settings.load(worktree, "https://example.com/alice/SE")["environment"]["setup_script"]
    assert "git clone https://example.com/alice/SE ~/se" in filled
    assert work_tickets.fleet_home(worktree, "git.example/owner/repo") == "https://git.example/owner/repo"
    assert work_tickets.fleet_home(worktree, "owner/repo") == "https://github.com/owner/repo"


def test_ses_own_setup_script_names_no_home():
    script = fleet_settings.load(PROJECT)["environment"]["setup_script"]
    assert "git clone --depth 1 -b main <se-home> ~/.claude/skills/se" in script
