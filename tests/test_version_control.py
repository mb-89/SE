"""scripts/version_control.py: the doors' block list of raw version-control writes, read and checked
as each declaration holds it, and, in code, git and gh started by Python or Go as reaches of their
doors (scripts/door_report.py). The command layer that refuses each write typed in an agent's
shell or sent through a GitHub tool is the session hook's, in Go, whose tests hold it to every
entry (components/template/commandlayer_test.go). The words that would make this file a reach of
SE's own doors are spelled in halves, as tests/test_door_report.py spells them.
"""

from __future__ import annotations

import re
from pathlib import Path

import pytest

import door_report
import version_control
from version_control import entries, parse

ROOT = Path(__file__).resolve().parents[1]
GIT, GH = "gi" + "t", "g" + "h"
BLOCK = entries()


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
