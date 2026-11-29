"""scripts/version_control.py: the doors' block list of raw version-control writes, and the PreToolUse
command layer that refuses each before it runs, naming the command that replaces it.

One contract test per write path: git and gh typed in an agent's shell, the REST endpoints and the
GraphQL mutations `gh api` writes, the GitHub tools, and, in code, git and gh started by Python or Go
(scripts/door_report.py). The words that would make this file a reach of SE's own doors are spelled
in halves, as tests/test_door_report.py spells them.
"""

from __future__ import annotations

import json
import re
import tomllib
from pathlib import Path

import pytest

import door_report
import version_control
from version_control import Refused, entries, parse

ROOT = Path(__file__).resolve().parents[1]
TRIGGERS = ROOT / "components" / "hook" / "triggers.toml"
GIT, GH = "gi" + "t", "g" + "h"
BLOCK = entries()


def payload(command: str, tool: str = "Bash", key: str = "command") -> dict:
    return {"hook_event_name": "PreToolUse", "cwd": "/w", "tool_name": tool, "tool_input": {key: command}}


def refused(command: str, tool: str = "Bash") -> str:
    return version_control.refusal(payload(command, tool))


def hook_list(name: str) -> list[str]:
    """A list of the session hook's triggers (components/hook/triggers.toml)."""
    return tomllib.loads(TRIGGERS.read_text(encoding="utf-8"))[name]


# The block list


def test_the_block_list_is_collected_from_every_door_that_declares_one():
    doors = {entry.door for entry in BLOCK}
    declared = {door.door for door in door_report.load_all(version_control.DOORS) if door.refused}
    assert doors == declared and {"git", "github"} <= doors


def test_every_entry_names_the_command_that_replaces_its_write():
    for entry in BLOCK:
        assert "work_tickets.py" in entry.use or "pub-006" in entry.use, entry


@pytest.mark.parametrize("table, said", [
    ({"shell": ["x"]}, "key 'use'"),
    ({"use": "y"}, "exactly one of"),
    ({"use": "y", "shell": ["x"], "tool": "t"}, "exactly one of"),
    ({"use": "y", "api": "pulls"}, "needs 'methods'"),
    ({"use": "y", "api": "pulls", "methods": ["SEND"]}, "needs 'methods'"),
    ({"use": "y", "api": "(", "methods": ["POST"]}, "no regex"),
    ({"use": "y", "tool": "t", "options": ["-n"]}, "belongs to a 'shell' entry"),
    ({"use": "y", "tool": "t", "methods": ["POST"]}, "belongs to an 'api' entry"),
    ({"use": "y", "shell": []}, "the command's words"),
    ({"use": "y", "shell": ["x"], "via": "z"}, "unknown key 'via'"),
])
def test_a_bad_entry_is_refused_naming_its_number_and_key(table, said):
    with pytest.raises(ValueError, match=re.escape(said)) as error:
        parse("d", [{"use": "ok", "tool": "t"}, table])
    assert str(error.value).startswith("refused #2: ")


def test_door_report_refuses_a_declaration_whose_block_list_is_bad():
    with pytest.raises(door_report.DeclarationError, match=r"x\.toml: refused #1: key 'use'"):
        door_report.declaration("x.toml", {"door": "x", "level": "error", "refused": [{"shell": ["x"]}]})


# The shell paths: one sample per entry, so every entry of the block list is held


SAMPLES = {  # an `api` entry's regex: an endpoint it refuses
    "git/refs(/.*)?": "git/refs/heads/x",
    "git/(commits|trees|blobs|tags)": "git/commits",
    "contents/.+": "contents/docs/a.md",
    "merges|merge-upstream|pulls/\\d+/merge": "pulls/5/merge",
    "pulls/\\d+/update-branch": "pulls/5/update-branch",
    "pulls": "pulls",
    "issues": "issues",
    "releases": "releases",
}


def sample(entry: Refused) -> str:
    """A command or tool name the entry refuses, built from the entry itself."""
    if entry.shell:
        words = ["status" if word == "*" else word for word in entry.shell]
        return " ".join([*words, *entry.options[:1], "x"])
    if entry.api:
        assert entry.api in SAMPLES, f"name a sample endpoint for the api entry {entry.api!r}"
        return f"{GH} api repos/o/r/{SAMPLES[entry.api]} -X {entry.methods[0]}"
    if entry.graphql:
        return f"{GH} api graphql -f query='mutation {{ {entry.graphql[0]}(input: {{}}) {{ x }} }}'"
    return entry.tool


@pytest.mark.parametrize("entry", BLOCK, ids=lambda entry: f"{entry.door}:{sample(entry)}")
def test_each_entry_of_the_block_list_refuses_its_write_naming_its_replacement_and_declaration(entry):
    if entry.tool:
        said = refused("", tool=f"mcp__github__{entry.tool}")
    else:
        said = refused(sample(entry))
    assert said.startswith("`") and "raw version-control write, refused before it runs" in said
    assert f"Use instead: {entry.use}" in said and f"scripts/doors/{entry.door}.toml" in said


def test_every_sample_endpoint_names_an_api_entry():
    assert set(SAMPLES) == {entry.api for entry in BLOCK if entry.api}


@pytest.mark.parametrize("command, typed", [
    (f"{GIT} push -u origin work", f"{GIT} push"),
    (f"{GIT} -C /w -c core.x=1 --no-pager push", f"{GIT} push"),
    (f"FOO=1 env -u BAR /usr/bin/{GIT} push", f"{GIT} push"),
    (f"cd /w && {GIT} status && {GIT} push", f"{GIT} push"),
    (f"bash -c 'cd /w; {GIT} push'", f"{GIT} push"),
    (f"{GIT} merge main --no-verify", f"{GIT} merge --no-verify"),
    (f"{GIT} commit -nm wip", f"{GIT} commit -nm"),
    (f"timeout 60 {GH} pr merge 5 --squash", f"{GH} pr merge"),
    (f"{GH} pr update-branch 5 --rebase", f"{GH} pr update-branch"),
    (f"{GH} issue create -t x -b y", f"{GH} issue create"),
    (f"{GH} api -XPUT repos/{{owner}}/{{repo}}/pulls/5/update-branch", f"{GH} api -X PUT repos/{{owner}}/{{repo}}/pulls/5/update-branch"),
    (f"{GH} api --method=PATCH /repos/o/r/git/refs/heads/x -f sha=1", f"{GH} api -X PATCH /repos/o/r/git/refs/heads/x"),
    (f"{GH} api repos/o/r/git/refs -f ref=refs/heads/x", f"{GH} api -X POST repos/o/r/git/refs"),
    (f"{GH} api repos/o/r/issues --input issue.json", f"{GH} api -X POST repos/o/r/issues"),
])
def test_a_raw_write_is_refused_however_it_is_typed(command, typed):
    assert refused(command).startswith(f"`{typed}` is a raw version-control write")


def test_a_powershell_call_reads_a_windows_path_whole():
    command = f"& 'C:\\Program Files\\Git\\cmd\\{GIT}.exe' push"  # PowerShell's call operator
    assert refused(command, tool="powershell").startswith(f"`{GIT} push`")


def test_copilots_tool_args_are_read_as_claudes_input():
    copilot = {"toolName": "bash", "toolArgs": json.dumps({"command": f"{GIT} push"})}
    assert version_control.refusal(copilot).startswith(f"`{GIT} push`")


@pytest.mark.parametrize("command", [
    f"{GIT} status", f"{GIT} commit -m 'push the fix'", f"{GIT} commit -am wip", f"{GIT} log --grep push",
    f"{GIT} fetch origin main", f"{GIT} merge --no-edit FETCH_HEAD",
    "uv run --no-project python /se/scripts/work_tickets.py push --worktree /w", f"echo {GIT} push", f"echo '{GIT} push'",
    f"{GH} pr view 5", f"{GH} issue comment 7 -F body.md", f"{GH} api repos/o/r/pulls/5",
    f"{GH} api repos/o/r/issues/7/comments -f body=x", f"{GH} api graphql -f query='query {{ viewer {{ login }} }}'",
    f"{GH} api repos/o/r/issues -X GET", "printf 'unclosed",
])
def test_reads_and_the_commands_that_replace_a_write_pass(command):
    assert refused(command) == ""


def test_a_github_tool_is_refused_only_on_a_github_server():
    assert refused("", tool="mcp__github__update_pull_request_branch")
    assert refused("", tool="github/update_pull_request_branch")
    assert refused("", tool="mcp__other__update_pull_request_branch") == ""
    assert refused("", tool="mcp__github__pull_request_read") == ""


# The hook's filter: it hands the gate every write the block list refuses


def test_every_git_entry_holds_a_word_the_hooks_filter_hands_on():
    words = hook_list("git_writes")
    for entry in (entry for entry in BLOCK if entry.shell and entry.shell[0] == GIT):
        spelled = " ".join([*entry.shell, *entry.options])
        assert any(word in spelled for word in words), f"the hook's git_writes misses {spelled!r}"


def test_every_tool_entry_is_one_the_hooks_filter_hands_on():
    assert {entry.tool for entry in BLOCK if entry.tool} <= set(hook_list("vc_tools"))


def test_every_shell_entry_runs_git_or_gh_the_two_words_the_hook_reads():
    assert {entry.shell[0] for entry in BLOCK if entry.shell} <= {GIT, GH}


# The composition, the command layer before the template layer, is held in
# tests/test_se_templates.py, beside the template layer's own tests.


# The code paths: SE's own scripts and components start git and gh as child processes, which no
# hook sees; the doors' declarations refuse them in code (scripts/door_report.py).


def door(name: str) -> door_report.Declaration:
    return next(door for door in door_report.load_all(version_control.DOORS) if door.door == name)


@pytest.mark.parametrize("path, text, name", [
    ("scripts/x.py", f"import subprocess\nsubprocess.run(['{GIT}', 'push'])\n", "git"),
    ("components/x/x.go", f'package x\ncmd := exec.Command("{GIT}", "push")\n', "git"),
    ("scripts/x.py", f"import subprocess\nsubprocess.run(['{GH}', 'pr', 'merge', '5'])\n", "github"),
    ("scripts/x.py", f"import subprocess\nsubprocess.run(['{GH}', 'api', '-X', 'PUT', 'repos/o/r/pulls/5/merge'])\n",
     "github"),
    ("components/x/x.go", f'package x\ncmd := exec.CommandContext(ctx, "{GH}", "issue", "create")\n', "github"),
    ("components/x/x.go", 'package x\nconst u = "https://api.git" + "hub.com/x"\nvar v = "https://api.git' + 'hub.com/repos"\n',
     "github"),
])
def test_a_version_control_write_in_code_is_a_reach_of_its_door(path, text, name):
    assert door_report.reaches(path, text, door(name)), f"{name} misses {text!r}"


def test_a_powershell_command_keeps_the_backslashes_of_a_windows_path():
    command = r"gh issue create -t x --body-file C:\Users\me\body.md; gh pr create -F 'D:\a b\r.md'"
    assert [words for words, _ in version_control.shell_parts(command, powershell=True)] == [
        ["gh", "issue", "create", "-t", "x", "--body-file", r"C:\Users\me\body.md"],
        ["gh", "pr", "create", "-F", r"D:\a b\r.md"]]
    assert version_control.shell_parts(command)[0][0][-1] == "C:Usersmebody.md", "bash drops them"


def test_the_hooks_shell_keys_are_the_shell_readers():
    """The session hook hands the layers the strings of exactly the shell reader's input keys
    (components/hook/triggers.toml)."""
    triggers = tomllib.loads(TRIGGERS.read_text(encoding="utf-8"))
    assert triggers["shell_keys"] == list(version_control.SHELL_KEYS)
