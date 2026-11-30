# se:template se/python-test 1.0.0
"""deliver, field-report --check and push refuse in a session whose SE is older than the newest release, the one landings check with

The SE landings check with (docs/start.md "The SE landings check with"): `work_tickets.py
deliver`, `field-report --check` and `push` ask `se landings-se` first and refuse where the SE that
runs them is older than the newest SE release, naming both versions and the one line that installs
it, before they read GitHub or push anything; with the SE current they go on. What the comparison
finds is its Go tests' (components/start/landings_test.go). A test starts no process: it calls
work_tickets.py's `main` in-process, the comparison answered by the process door's fake.
"""

from __future__ import annotations

from pathlib import Path

import pytest

import fake_git
import fake_processes as fake_processes_module
import work_tickets

COMMANDS = (["deliver"], ["field-report", "--check", "report.md"], ["push"])


@pytest.mark.parametrize("command", COMMANDS, ids=lambda words: " ".join(words))
def test_each_command_refuses_an_se_older_than_the_newest_release_naming_both_and_the_install_line(
        fake_git_door, fake_processes, capsys, tmp_path: Path, command: list[str]) -> None:
    root = fake_git.init(tmp_path / "project", "-b", "main")
    fake_processes.on(fake_processes_module.is_se_verb("landings-se"),
                      fake_processes_module.landings_se(installed="13.2.0", newest="24.0.0"))

    assert work_tickets.main([*command, "--worktree", str(root)]) == 1

    said = capsys.readouterr()
    se = work_tickets.SE_ROOT.as_posix()
    name = " ".join(command[:2]) if command[0] == "field-report" else command[0]
    assert (f"{name}: SE 13.2.0 runs here, older than 24.0.0, the newest release, which every landing "
            "checks with; what passes here can be refused at review, so bring it current first: run: "
            f"git -C {se} fetch --depth 1 origin tag v24.0.0 && git -C {se} checkout v24.0.0 && "
            f"bash {se}/scripts/bootstrap.sh --binary") in said.err + said.out
    asked = [call.words[1:] for call in fake_processes.calls if fake_processes_module.is_se(call)]
    assert asked == [["landings-se", "--se", str(work_tickets.SE_ROOT), "--root", str(root)]]
    assert [call for call in fake_processes.calls if fake_processes_module.program_name(call) == "gh"] == []


def test_with_the_se_current_the_command_goes_on_past_the_comparison(
        fake_git_door, fake_processes, capsys, tmp_path: Path) -> None:
    root = fake_git.init(tmp_path / "project", "-b", "main")
    fake_processes.on(fake_processes_module.is_se_verb("landings-se"),
                      fake_processes_module.landings_se(installed="24.0.0", newest="24.0.0"))

    assert work_tickets.main(["field-report", "--check", str(tmp_path / "missing.md"),
                              "--worktree", str(root)]) == 1

    said = capsys.readouterr()
    assert "runs here" not in said.err + said.out
    assert "missing.md" in said.err + said.out  # the check itself ran, and found no report
