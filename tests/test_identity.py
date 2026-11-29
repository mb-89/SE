"""The identity step (`work_tickets.py identity`, as setup, the session start and sync run it) is
the Go delivery component's `se delivery identity` (components/delivery/identity.go, whose tests
hold what it sets): the script command routes to it with its arguments as given and answers its
exit code and output (scripts/go_door.py `route`)."""

from __future__ import annotations

from pathlib import Path

import fake_processes as fake_programs
import work_tickets


def test_the_identity_step_routes_to_the_go_delivery_command_with_its_arguments(
        fake_processes, capsys, tmp_path: Path) -> None:
    said = f"Commit identity of {tmp_path} set to alice from project.identity in {tmp_path / 'se.toml'}\n"
    fake_processes.on(fake_programs.is_se_delivery,
                      fake_programs.se_delivery({"identity": fake_programs.Answer(0, said)}))

    assert work_tickets.main(["identity", "--worktree", str(tmp_path)]) == 0

    asked = [call.words[1:] for call in fake_processes.calls if fake_programs.is_se_delivery(call)]
    assert asked == [["delivery", "identity", "--help"], ["delivery", "identity", "--worktree", str(tmp_path)]]
    assert capsys.readouterr().out == said


def test_a_refusal_of_the_go_command_is_the_script_command_s_exit_code(fake_processes, capsys, tmp_path: Path) -> None:
    fake_processes.on(fake_programs.is_se_delivery, fake_programs.se_delivery(
        {"identity": fake_programs.Answer(1, "", "error: project.identity must have the form\n")}))

    assert work_tickets.main(["identity", "--worktree", str(tmp_path)]) == 1
    assert capsys.readouterr().err == "error: project.identity must have the form\n"
