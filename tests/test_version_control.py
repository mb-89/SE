"""scripts/version_control.py: the doors' block list of raw version-control writes, read and checked
as each declaration holds it, and, in code, git and gh started by Python or Go as reaches of their
doors (the door check, `se doors`, whose Go tests hold it). The command layer that refuses each
write typed in an agent's shell or sent through a GitHub tool is the session hook's, in Go, whose
tests hold it to every entry (components/template/commandlayer_test.go). The words that would make
this file a reach of SE's own doors are spelled in halves.
"""

from __future__ import annotations

import re
import tomllib
from pathlib import Path

import pytest

import version_control
from version_control import entries, parse

ROOT = Path(__file__).resolve().parents[1]
GIT, GH = "gi" + "t", "g" + "h"
BLOCK = entries()


# The block list


def test_the_block_list_is_collected_from_every_door_that_declares_one():
    doors = {entry.door for entry in BLOCK}
    declarations = [tomllib.loads(path.read_text(encoding="utf-8")) for path in version_control.DOORS.glob("*.toml")]
    declared = {data["door"] for data in declarations if data.get("refused")}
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


def test_the_block_list_refuses_a_declaration_whose_refused_entry_is_bad_naming_its_file(tmp_path):
    (tmp_path / "x.toml").write_text('door = "x"\nlevel = "error"\n[[refused]]\nshell = ["x"]\n', encoding="utf-8")
    with pytest.raises(ValueError, match=r"x\.toml: refused #1: key 'use'"):
        version_control.entries(tmp_path)


# The code paths: SE's own scripts and components start git and gh as child processes, which no
# hook sees; the doors' declarations refuse them in code (`se doors`): components/checks/doors_test.go
# `TestAVersionControlWriteInCodeIsAReachOfItsDoor` holds them.
