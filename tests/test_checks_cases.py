"""The Go checks' fixture (tests/checks_cases.py): the committed `components/checks/testdata/fixture.json`
is what the generator writes now, so the Go checks read the facts Python's parser gives today
(scripts/python_syntax.py), and the Python originals' record of it names the files it still holds."""

from __future__ import annotations

import io
import json
import sys

import checks_cases
import python_syntax


def test_the_committed_fixture_is_what_the_generator_writes():
    assert checks_cases.FIXTURE.read_text(encoding="utf-8") == checks_cases.text(), \
        "run: uv run python tests/checks_cases.py"


def test_the_python_record_covers_each_check_the_parity_test_holds():
    record = json.loads((checks_cases.FIXTURE.parent / "python-findings.json").read_text(encoding="utf-8"))
    assert record["generated"].startswith("once by scripts/hygiene.py and scripts/door_report.py")
    assert {"binary", "doors", "spot", "door_report", "door_report --list"} <= set(record["findings"])


def test_the_parser_reads_paths_from_stdin_and_names_each_file_it_cannot_parse(tmp_path, monkeypatch, capsys):
    (tmp_path / "a.py").write_text("import os\nos.environ\n", encoding="utf-8")
    (tmp_path / "b.py").write_text("def (:\n", encoding="utf-8")
    monkeypatch.setattr(sys, "stdin", io.StringIO("a.py\nb.py\nmissing.py\n"))
    assert python_syntax.main(["--root", str(tmp_path)]) == 0
    files = json.loads(capsys.readouterr().out)["files"]
    assert ["import", 1, "os", 0] in files["a.py"]["features"]
    assert ["name", 2, "os.environ", ""] in files["a.py"]["features"]
    assert files["b.py"]["error"].startswith("SyntaxError")
    assert files["missing.py"]["error"].startswith("FileNotFoundError")


# The deprecated forwards of SE 24 (docs/upgrading.md "SE 24"): each runs its Go verb, keeping no
# check of its own; the stubs of the reports that left the tree name where they went.

def test_the_deprecated_forwards_run_the_go_verbs(fake_processes, tmp_path, capsys):
    import cold_run
    import door_report
    import fake_processes as fake_programs
    import hygiene
    import session_cost
    fake_processes.on(fake_programs.is_se_verb("hygiene"), lambda invocation: fake_programs.Answer(0, "hygiene: passed\n"))
    fake_processes.on(fake_programs.is_se_verb("doors"), lambda invocation: fake_programs.Answer(1, "doors: refused\n"))
    assert hygiene.main(["--repo", str(tmp_path)]) == 0
    assert door_report.main(["--root", str(tmp_path), "--list"]) == 1
    asked = [call.words[1:] for call in fake_processes.calls if fake_programs.is_se(call)]
    assert asked == [["hygiene", "--repo", str(tmp_path.resolve())], ["doors", "--root", str(tmp_path.resolve()), "--list"]]
    assert capsys.readouterr().out == "hygiene: passed\ndoors: refused\n"
    assert session_cost.main(["--json"]) == 2 and cold_run.main(["report"]) == 2
    assert "left SE's tree" in capsys.readouterr().err
