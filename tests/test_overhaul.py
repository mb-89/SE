"""The overhaul's pruning facts (scripts/overhaul.py facts) on a fixture checkout and on se itself."""

from __future__ import annotations

import ast
import json
import os
import re
import shutil
from pathlib import Path

import pytest

import git_door
import overhaul
import retro
import retro_deck
import templates
import fake_git

ROOT = Path(__file__).resolve().parents[1]

# A block written twice, in two scripts: the duplicate the facts must find.
COPIED = """\
    total = 0
    for value in values:
        if value is None:
            continue
        total = total + value * weight
    average = total / max(len(values), 1)
    return round(average, places)
"""

APP = f'''\
"""The fixture's application."""

import argparse

import lib


def used(values, weight, places):
{COPIED}

def tested_only():
    return helper_of_tested()


def helper_of_tested():
    return 1


def nothing_reaches():
    return 2


def documented():
    return 3


def run_ship(args):
    return lib.shared() + used([1], 2, 3)


def main(argv=None):
    parser = argparse.ArgumentParser()
    commands = parser.add_subparsers(dest="command", required=True)
    commands.add_parser("ship").set_defaults(handler=run_ship)
    commands.add_parser("forgotten")
    args = parser.parse_args(argv)
    return args.handler(args)


if __name__ == "__main__":
    main()
'''

LIB = f'''\
"""The fixture's library."""


def shared():
    return used_again([1, 2], 3, 4)


def used_again(values, weight, places):
{COPIED}
'''

TEST = '''\
import app


def test_tested_only():
    assert app.tested_only() == 1
'''

README = """\
# Fixture

Run `uv run python scripts/app.py ship` to ship; `documented` is the library's interface, and
`scripts/lib.py` holds the rest.
"""


def git(root: Path, *arguments: str, when: str = "2026-01-01T00:00:00Z") -> None:
    environment = {**os.environ, "GIT_AUTHOR_DATE": when, "GIT_COMMITTER_DATE": when}
    done = git_door.run("-c", "user.name=alice", "-c", "user.email=alice@example.com", *arguments,
                        root=root, env=environment)
    assert done.returncode == 0, done.stderr


@pytest.fixture
def checkout(tmp_path: Path, fake_git_door) -> Path:
    """The fixture checkout, in the fake git."""
    root = tmp_path / "checkout"
    fake_git.init(root)
    (root / "se.toml").write_text('[project]\nauthored_content = ["README.md"]\n', encoding="utf-8")
    (root / "scripts").mkdir()
    (root / "tests").mkdir()
    (root / "scripts" / "lib.py").write_text(LIB, encoding="utf-8")
    git(root, "add", ".")
    git(root, "commit", "-q", "-m", "The library", when="2026-01-01T00:00:00Z")
    (root / "scripts" / "app.py").write_text(APP, encoding="utf-8")
    (root / "tests" / "test_app.py").write_text(TEST, encoding="utf-8")
    (root / "README.md").write_text(README, encoding="utf-8")
    git(root, "add", ".")
    git(root, "commit", "-q", "-m", "The application", when="2026-03-01T00:00:00Z")
    return root


def facts(root: Path, capsys) -> dict:
    assert overhaul.main(["facts", "--json", "--repo", str(root)]) == 0
    return json.loads(capsys.readouterr().out)


def test_facts_find_unreached_code_duplicates_and_unnamed_commands(checkout, capsys):
    found = facts(checkout, capsys)
    unreached = {item["what"]: item["tests"] for item in found["unreached"]}
    assert unreached == {"function tested_only": True, "function helper_of_tested": True,
                         "function nothing_reaches": False}
    assert [(block["a"].split(":")[0], block["b"].split(":")[0], block["lines"])
            for block in found["duplicates"]] == [("scripts/app.py", "scripts/lib.py", 7)]
    assert [(pair["a"].split()[1], pair["b"].split()[1]) for pair in found["near"]] == [("used", "used_again")]
    assert found["near"][0]["alike"] >= overhaul.NEAR_ALIKE
    assert found["unnamed"] == ["app.py forgotten"]
    assert overhaul.main(["facts", "--repo", str(checkout)]) == 0
    report = capsys.readouterr().out
    assert "- scripts/app.py:26 function nothing_reaches (not even tests)" in report
    assert "- app.py forgotten" in report


def test_facts_measure_sizes_lengths_and_the_untouched_and_change_nothing(checkout, capsys):
    found = facts(checkout, capsys)
    sizes = {row["script"]: (row["lines"], row["test_lines"]) for row in found["sizes"]}
    assert sizes["scripts/app.py"][1] == 3 and sizes["scripts/lib.py"][1] == 0
    assert [(item["what"], item["lines"]) for item in found["long_functions"][:3]] == [
        ("used", 8), ("used_again", 8), ("main", 7)]
    assert found["long_files"][0]["at"] == "scripts/app.py"
    assert [(item["what"], item["parameters"]) for item in found["long_parameters"][:2]] == [
        ("used", 3), ("used_again", 3)]
    assert found["untouched"][0] == {"at": "scripts/lib.py", "last": "2026-01-01"}
    assert git_door.run("status", "--porcelain", root=checkout).stdout == ""


def test_check_refuses_a_block_written_twice_and_code_nothing_reaches_and_warns_at_warn(checkout, capsys):
    """The code check (overhaul.py check) refuses each class at its built-in level error, naming
    every case and the remedy, with no baseline: the fixture's copies and its dead function fail
    from the first. At warn ([overhaul] in se.toml) it names them and passes."""
    assert overhaul.main(["check", "--repo", str(checkout)]) == 1
    refused = capsys.readouterr().err
    assert "error: duplicate_blocks: 1 found; make one helper each place calls (des-005)" in refused
    assert re.search(r"  7 lines: scripts/app\.py:\d+-\d+ and scripts/lib\.py:\d+-\d+", refused)
    assert "error: dead_code: 1 found; delete each" in refused
    assert "  scripts/app.py:26 function nothing_reaches" in refused
    settings = checkout / "se.toml"
    settings.write_text(settings.read_text(encoding="utf-8")
                        + '\n[overhaul]\nduplicate_blocks = "warn"\ndead_code = "warn"\n', encoding="utf-8")
    assert overhaul.main(["check", "--repo", str(checkout)]) == 0
    warned = capsys.readouterr().out
    assert "warn: duplicate_blocks: 1 found" in warned and "warn: dead_code: 1 found" in warned
    settings.write_text('[overhaul]\ndead_code = "off"\n', encoding="utf-8")
    assert overhaul.main(["check", "--repo", str(checkout)]) == 2
    assert "overhaul.dead_code" in capsys.readouterr().err


def test_check_refuses_a_definition_a_later_one_of_the_same_name_shadows(checkout, capsys):
    """A function a later undecorated definition of its name replaces in the same scope is dead,
    however often the name is called: a merge that brings two `checked` keeps only the last."""
    (checkout / "scripts" / "twice.py").write_text(
        "def checked(root):\n    return root\n\n\n"
        "def checked(door, number):\n    return door, number\n\n\n"
        "class Holder:\n    def same(self):\n        return 1\n\n    def same(self):\n        return 2\n\n\n"
        "print(checked(1, 2), Holder().same())\n", encoding="utf-8")
    git(checkout, "add", ".")
    git(checkout, "commit", "-q", "-m", "Two of a name")
    found = {item["at"]: item for item in facts(checkout, capsys)["unreached"]}
    assert found["scripts/twice.py:1"] == {"at": "scripts/twice.py:1", "what": "function checked",
                                            "tests": False}
    assert found["scripts/twice.py:10"]["what"] == "method Holder.same"
    assert "scripts/twice.py:5" not in found and "scripts/twice.py:13" not in found


# Two scripts that write alike only what no helper could share: their imports and the
# python-script template's entry.
SHARED_SHAPE = """\
import argparse
import json
import os
import re
import sys
from pathlib import Path
import se_script


def main(argv=None) -> int:
    return len(sys.argv) + len(json.dumps(os.environ.get("{name}", "")))


if __name__ == "__main__":
    raise SystemExit(se_script.run(main))
"""


def test_check_reads_a_tree_without_git_and_counts_no_imports_or_script_entry_as_a_copy(tmp_path, capsys):
    """A commit check's copy of the index holds no git (commit_checks.py): check reads the files.
    Scripts whose imports and entry are alike hold no duplicate block."""
    (tmp_path / "scripts").mkdir()
    for name in ("one", "two"):
        (tmp_path / "scripts" / f"{name}.py").write_text(SHARED_SHAPE.replace("{name}", name), encoding="utf-8")
    assert not (tmp_path / ".git").exists()
    assert overhaul.main(["check", "--repo", str(tmp_path)]) == 0
    assert capsys.readouterr().out.startswith("overhaul.py check: passed: no duplicate block and no dead code")


PLUGIN = """\
\"\"\"A pytest plugin and the condition a template names.\"\"\"


class Plugin:
    def pytest_configure(self, config):
        return configured()


def configured():
    return 1


def judged(value):
    return isinstance(value, dict)


PLUGIN = Plugin()
"""


def test_a_pytest_hook_and_a_templates_script_reference_reach_their_definitions(tmp_path, capsys):
    """pytest's plugin manager calls a plugin's `pytest_<hook>` by name, and templates.py resolves a
    template's `<script>:<name>`: neither is dead code, nor is what they call."""
    (tmp_path / "scripts").mkdir()
    (tmp_path / "scripts" / "plugin.py").write_text(PLUGIN, encoding="utf-8")
    assert overhaul.main(["check", "--repo", str(tmp_path)]) == 1
    assert capsys.readouterr().err.splitlines()[1:] == ["  scripts/plugin.py:13 function judged"]
    (tmp_path / "templates").mkdir()
    (tmp_path / "templates" / "judged.md").write_text("checks:\n  when: plugin:judged\n", encoding="utf-8")
    assert overhaul.main(["check", "--repo", str(tmp_path)]) == 0


def test_helpers_group_the_places_their_duplicate_blocks_join(checkout, capsys):
    """Each overhaul's duplicate facts become the helpers to make: places one block joins, or
    overlapping spans of one file, are one helper, the most places first."""
    blocks = [{"lines": 6, "a": "scripts/a.py:1-6", "b": "scripts/b.py:3-8"},
              {"lines": 7, "a": "scripts/a.py:2-8", "b": "scripts/c.py:10-16"},
              {"lines": 6, "a": "scripts/d.py:1-6", "b": "scripts/e.py:1-6"}]
    assert overhaul.helpers(blocks) == [
        ["scripts/a.py:1-6", "scripts/a.py:2-8", "scripts/b.py:3-8", "scripts/c.py:10-16"],
        ["scripts/d.py:1-6", "scripts/e.py:1-6"]]
    assert overhaul.main(["facts", "--repo", str(checkout)]) == 0
    assert re.search(r"- one helper for scripts/app\.py:\d+-\d+, scripts/lib\.py:\d+-\d+",
                     capsys.readouterr().out)


def test_facts_collect_the_recorded_overruns_and_the_slowest_test_files(
        checkout, capsys, tmp_path, monkeypatch):
    """No time budget refuses work (rule tst-003): the overhaul collects what is slow, each
    overrun the metrics lines record, newest first and once each, and the slowest test files."""
    lines = tmp_path / "metrics.jsonl"
    lines.write_text("\n".join(json.dumps(line) for line in [
        {"command": "integrate", "start": "2026-11-01T10:00:00Z", "suite_seconds": 130.0,
         "suite_limit_seconds": 120},
        {"command": "suite", "start": "2026-11-02T10:00:00Z", "suite_seconds": 50.0,
         "suite_limit_seconds": 120,
         "measured_over": {"tests.test_app::test_list": [2.5, 1]}},
        {"command": "integrate", "start": "2026-10-01T10:00:00Z", "suite_seconds": 130.0,
         "suite_limit_seconds": 120},
    ]) + "\n", encoding="utf-8")
    monkeypatch.setenv("SE_METRICS", str(lines))
    (checkout / "tests" / "file-seconds.json").write_text(
        json.dumps({"tests/test_app.py": 4.5, "tests/test_lib.py": 9.0, "tests/test_idle.py": 0.0}),
        encoding="utf-8")
    git(checkout, "add", ".")
    git(checkout, "commit", "-q", "-m", "The seconds")

    assert facts(checkout, capsys)["slow"] == [
        "suite 2026-11-02: test tests.test_app::test_list measured 2.50 s over its budget 1 s",
        "integrate 2026-11-01: suite 130.0 s over its budget 120 s",
        "integrate 2026-10-01: suite 130.0 s over its budget 120 s",
        "tests/test_lib.py: 9 s on CI (tests/file-seconds.json)",
        "tests/test_app.py: 4.5 s on CI (tests/file-seconds.json)",
    ]
    assert overhaul.main(["facts", "--repo", str(checkout)]) == 0
    assert "## Slow: recorded overruns and the slowest test files" in capsys.readouterr().out


def cpu_seconds() -> float:
    """This process's CPU time and its waited-for children's (facts' git reads), user and system."""
    now = os.times()
    return now.user + now.system + now.children_user + now.children_system


# What of se facts reads: its code, its tests, its authored content and its templates.
SE_PARTS = ("scripts", "tests", "src", "docs", "templates", "README.md", "AGENTS.md", "se.toml")


def test_facts_on_se_record_their_time_against_the_budget(capsys, tmp_path: Path, fake_git_door,
                                                          measure):
    """The promise is facts' own work on SE in 10 s, measured by CPU time: facts reads no network,
    and a loaded runner stretches the wall clock (11.1 s with 16 busy processes on 4 cores, for
    2.2 s of work, both on a 4-CPU Linux container, Intel Xeon at 2.30 GHz), not the work. SE's
    files are committed once in the fake git. The time is recorded, never asserted
    (tests/conftest.py `measure`, rule tst-003)."""
    root = tmp_path / "se"
    fake_git.init(root)
    for part in SE_PARTS:
        if (ROOT / part).is_dir():
            shutil.copytree(ROOT / part, root / part, ignore=shutil.ignore_patterns("__pycache__"))
        else:
            shutil.copy2(ROOT / part, root / part)
    git(root, "add", "-A")
    git(root, "commit", "-q", "-m", "se")
    started = cpu_seconds()
    found = facts(root, capsys)
    measure(cpu_seconds() - started, 10)
    assert {row["script"] for row in found["sizes"]} >= {"scripts/work_tickets.py"}
    # SE's own scripts hold the code check's two classes at none (overhaul.py check, at error).
    assert (found["duplicates"], found["helpers"]) == ([], [])
    assert [item for item in found["unreached"] if not item["tests"]] == []


# A coverage run (overhaul.py coverage) of the fixture: each case's lines in its call, its seconds
# and whether it started a process, or was skipped. Line 9 every test runs, the harness's, and the text tests
# run no other; case[a] and case[b] are
# one test, whose lines together hold those of only_five.
RUN = {
    "tests/test_app.py::test_first": ({1, 2, 3, 9}, 0.5, False),
    "tests/test_app.py::test_again": ({1, 2, 3, 9}, 0.25, False),
    "tests/test_app.py::test_wider": ({1, 2, 3, 4, 9}, 1.0, False),
    "tests/test_app.py::test_a_child_runs_it": ({1, 2, 3, 9}, 2.0, True),
    "tests/test_app.py::test_skipped": ({1, 2, 3, 9}, 0.0, "skipped"),
    "tests/test_app.py::test_another_answer": ({1, 2, 3, 9}, 0.1, False),
    "tests/test_app.py::test_case[a]": ({5, 9}, 0.2, False),
    "tests/test_app.py::test_case[b]": ({6, 9}, 0.2, False),
    "tests/test_app.py::test_only_five": ({5, 9}, 0.125, False),
    **{f"tests/test_app.py::test_text_{number}": ({9}, 0.1, False) for number in range(6)},
}

MARKED = '''\
import pytest


@pytest.mark.distinct("asserts the other answer")
def test_another_answer():
    pass
'''


def numbits(lines: set[int]) -> bytes:
    found = bytearray(max(lines) // 8 + 1)
    for line in lines:
        found[line // 8] |= 1 << line % 8
    return bytes(found)


def measured(root: Path, run: dict) -> None:
    """Write `run` where overhaul.py coverage keeps its run: coverage's data file with per-test
    contexts and a JUnit report of the xunit1 family."""
    import sqlite3
    folder = root / overhaul.COVERAGE_DIR
    folder.mkdir(parents=True, exist_ok=True)
    database = sqlite3.connect(folder / overhaul.COVERAGE_DATA)
    database.executescript("create table context (id integer primary key, context text);"
                           "create table line_bits (file_id integer, context_id integer, numbits blob);")
    cases = []
    for number, (node, (lines, seconds, spawns)) in enumerate(run.items(), start=1):
        for phase, phase_lines in (("setup", {7}), ("run", lines)):
            database.execute("insert into context values (?, ?)", (2 * number + (phase == "run"), f"{node}|{phase}"))
            database.execute("insert into line_bits values (1, ?, ?)", (2 * number + (phase == "run"), numbits(phase_lines)))
        name = node.split("::", 1)[1]
        cases.append(f'<testcase classname="tests.test_app" name="{name}" file="tests/test_app.py" '
                     f'time="{seconds}"><properties><property name="spawns" '
                     f'value="{1 if spawns is True else 0}:kept:0" /></properties>'
                     f'{"<skipped />" if spawns == "skipped" else ""}</testcase>')
    database.commit()
    database.close()
    (folder / overhaul.JUNIT).write_text(f"<testsuites><testsuite>{''.join(cases)}</testsuite></testsuites>",
                                         encoding="utf-8")


def test_facts_name_the_tests_that_repeat_anothers_lines_with_their_seconds(checkout, capsys):
    assert overhaul.main(["facts", "--repo", str(checkout)]) == 0
    assert "not measured: run `overhaul.py coverage`" in capsys.readouterr().out
    marked = MARKED.split("\n", 2)[2]
    blank = marked.replace('"asserts the other answer"', '" "').replace("test_another_answer", "test_first")
    (checkout / "tests" / "test_app.py").write_text(f"{TEST}\n\n{marked}\n\n{blank}", encoding="utf-8")
    git(checkout, "add", ".")
    git(checkout, "commit", "-q", "-m", "Marked")
    measured(checkout, RUN)
    found = facts(checkout, capsys)["repeats"]
    assert found["groups"] == [{"keep": "tests/test_app.py::test_again",
                                "prune": ["tests/test_app.py::test_first"], "seconds": 0.5}]
    assert found["subsets"] == [
        {"test": "tests/test_app.py::test_first", "within": "tests/test_app.py::test_wider", "seconds": 0.5},
        {"test": "tests/test_app.py::test_again", "within": "tests/test_app.py::test_wider", "seconds": 0.25},
        {"test": "tests/test_app.py::test_only_five", "within": "tests/test_app.py::test_case", "seconds": 0.125}]
    assert found["levels"] == {"repeated_tests": "error", "subset_tests": "warn"}
    assert overhaul.main(["facts", "--repo", str(checkout)]) == 0
    report = capsys.readouterr().out
    assert ("## Tests that run the same lines as another (1 in 1 groups, 0.5 s; repeated_tests: error)\n\n"
            "- 0.50 s: keep tests/test_app.py::test_again, prune tests/test_app.py::test_first") in report
    assert "## Tests whose lines another test runs (3, 0.9 s; subset_tests: warn)\n\n- tests/test_app.py: 3 tests, 0.88 s" in report


def test_coverage_measures_the_suite_once_and_fails_where_a_class_is_at_error(checkout, capsys, fake_processes):
    asked = []

    def suite(invocation):
        asked.append(invocation)
        measured(invocation.cwd, RUN)
        return 0

    fake_processes.on("uv", suite)
    assert overhaul.main(["coverage", "--repo", str(checkout)]) == 1
    printed = capsys.readouterr()
    assert asked[0].words[:5] == ["uv", "run", "--with", "pytest-cov", "pytest"]
    assert "--cov=scripts" in asked[0].words and "--cov-context=test" in asked[0].words
    assert asked[0].env["COVERAGE_FILE"] == str(checkout / overhaul.COVERAGE_DIR / overhaul.COVERAGE_DATA)
    assert ("keep tests/test_app.py::test_again, prune tests/test_app.py::test_another_answer, "
            "tests/test_app.py::test_first") in printed.out
    assert "error: repeated_tests: 2 tests add no line of their own" in printed.err
    assert "warn: subset_tests: 4 tests add no line of their own" in printed.err
    (checkout / "se.toml").write_text('[overhaul]\nrepeated_tests = "warn"\n', encoding="utf-8")
    assert overhaul.main(["coverage", "--repo", str(checkout)]) == 0
    assert "warn: repeated_tests" in capsys.readouterr().err
    (checkout / "se.toml").write_text('[overhaul]\nsubset_tests = "off"\n', encoding="utf-8")
    assert overhaul.main(["coverage", "--repo", str(checkout)]) == 2
    assert "overhaul.subset_tests in" in capsys.readouterr().err
    fake_processes.on("uv", lambda invocation: 1)
    (checkout / "se.toml").unlink()
    assert overhaul.main(["coverage", "--repo", str(checkout)]) == 2
    assert "the suite under coverage exited 1" in capsys.readouterr().err


# Methods, decorators, a string over several lines and a body ending on a closing bracket's line:
# where a function's first and last lines hold tokens of its neighbours.
EDGES = f'''\
import functools


@functools.cache
def decorated(values, weight, places):
{COPIED}
class Holder:
    def method(self, values, weight, places):
        text = """one
        two"""
{COPIED}
    async def waits(self, values, weight, places):
{COPIED.replace("    ", "        ")}

def last(values, weight, places): return [value for value in values
                                          if value is not None and value * weight > places
                                          and len(values) > places + weight + 1 or not values]
'''


def test_near_duplicates_takes_each_functions_tokens_as_its_lines_did(monkeypatch):
    """Each function's shingles are the windows of the tokens on its lines, as the filter over all
    of a file's tokens took them, on the fixture's edges and on two of SE's scripts; so its pairs
    are those the filter gave."""
    scripts = {"edges.py": EDGES, "app.py": APP}
    for path in ("scripts/overhaul.py", "scripts/public_check.py"):
        scripts[path] = (ROOT / path).read_text(encoding="utf-8")
    trees = {path: ast.parse(source) for path, source in scripts.items()}
    expected = []
    for path, source in scripts.items():
        tokens = overhaul.shape_tokens(source)
        for _, node in overhaul.functions(path, trees[path]):
            body = [text for line, text in tokens if node.lineno <= line <= node.end_lineno]
            if len(body) >= overhaul.MIN_TOKENS:
                expected += [tuple(body[start:start + overhaul.SHINGLE])
                             for start in range(len(body) - overhaul.SHINGLE + 1)]
    seen = []
    monkeypatch.setattr(overhaul, "hash", lambda shingle: seen.append(shingle) or hash(shingle),
                        raising=False)
    found = overhaul.near_duplicates(scripts, trees)
    assert len(expected) > 10_000 and seen == expected
    assert ("Holder.waits", "decorated") in {(pair["a"].split()[1], pair["b"].split()[1]) for pair in found}


# The overhaul issue: new, read and file, on a fake door.

import retro  # noqa: E402
import work_tickets  # noqa: E402
from datetime import datetime, timezone  # noqa: E402

REPO = "github.com/owner/repo"
NOW = datetime(2026, 11, 12, 12, 0, tzinfo=timezone.utc)
THIS = 50


def issue(number: int, title: str, closed: str | None, body: str = "", reason: str = "completed",
          labels: tuple[str, ...] = ()) -> dict:
    return {"number": number, "title": title, "state": "closed" if closed else "open",
            "closed_at": closed, "state_reason": reason if closed else None, "body": body,
            "labels": [{"name": name} for name in labels]}


# The retro docs the retro reports link, by (commit, path): what `show` reads.
DOCS: dict[tuple[str, str], str] = {}


def show(sha: str, path: str) -> str | None:
    return DOCS.get((sha, path))


def retro_block(number: int, classes: list[str], broken: bool) -> str:
    """Retro `number`'s report: it links the committed retro doc, whose judged block holds two
    work findings and a decision."""
    def finding(controversial: bool) -> dict:
        return {"title": "Refuse a landing without its report", "body": "b", "class": classes[0],
                "home": "scripts/work_tickets.py", "controversial": controversial,
                **({"why": "unsure"} if controversial else {})}
    block = {"version": 1, "window": {"retro": number},
             "sizes": {"closed": 6, "landed": 5, "duplicates": 0, "escalated": 1},
             "rule_checks": [{"name": "field-report", "kept": not broken},
                             {"name": "check", "kept": True}],
             "classes": [{"name": name, "fix": "f"} for name in classes],
             "findings": [finding(False), finding(False), finding(True)], "went_well": ["w"],
             "previous": {"findings": [{"state": "closed", "recurred": False},
                                       {"state": "none", "recurred": True}]}}
    sha, path = f"{number:040x}", f"docs/retro-{number}.md"
    DOCS[(sha, path)] = f"# Retro draft\n\n{retro.BLOCK_MARKER}\n```yaml\n{json.dumps(block)}\n```\n"
    return f"Report.\n\n{retro.DOC_MARKER.format(sha=sha, path=path)}\n"


def overhaul_block() -> str:
    block = {"version": 1, "overhaul": 40, "facts": {"unreached": 9, "lines": 100},
             "findings": [{"finding": 1, "title": "Prune the unused door", "rule": "des-015",
                           "kind": "work"},
                          {"finding": 2, "title": "Split the long command", "rule": "des-007",
                           "kind": "work"},
                          {"finding": 3, "title": "Add a rule on speed", "rule": "new",
                           "kind": "decision"}]}
    return f"Report.\n\n{overhaul.BLOCK_MARKER}\n```yaml\n{json.dumps(block)}\n```\n"


def answers() -> dict[str, object]:
    """Overhaul #40 closed 1 Oct; since then retros #42 and #43 closed with their blocks and #46
    without one; #41 closed before it. #44 took finding 1 and closed, open #45 takes finding 2."""
    return {
        "issues.json": [
            issue(40, "docs/overhaul-20260930", "2026-10-01T00:00:00Z"),
            issue(41, "docs/retro-20260920", "2026-09-20T00:00:00Z"),
            issue(42, "docs/retro-20261020", "2026-10-20T00:00:00Z"),
            issue(43, "retro: fleet 20261101", "2026-11-01T00:00:00Z", labels=("retro",)),
            issue(44, "feat/prune-20261010", "2026-10-11T00:00:00Z", "Takes overhaul #40 finding 1.",
                  labels=("work",)),
            issue(46, "docs/retro-20261105", "2026-11-05T00:00:00Z"),
            issue(47, "fix/other-20261012", "2026-10-12T00:00:00Z", "Overhaul #39 finding 1.",
                  reason="not_planned"),
        ],
        "open-issues.json": [
            issue(45, "feat/split-20261102", None, "Refs overhaul #40 finding 2."),
            issue(THIS, "docs/overhaul-20261112", None)],
        "comments-40.json": [{"body": overhaul_block()}],
        "comments-42.json": [{"body": retro_block(42, ["Lost reports", "Slow suite"], True)}],
        "comments-43.json": [{"body": "Hello."}, {"body": retro_block(43, ["Lost reports"], False)}],
        "comments-41.json": [], "comments-46.json": [],
    }


class FakeDoor:
    """The read's GitHub reads, recorded, from `given`."""

    def __init__(self, given: dict[str, object]) -> None:
        self.given, self.reads, self.missing = given, [], []

    def read(self, name: str) -> object:
        self.reads.append(name)
        return self.given[name]

    def closed_issues(self):
        return self.read("issues.json")

    def open_issues(self):
        return self.read("open-issues.json")

    def issue(self, number):
        return self.read(f"issue-{number}.json")

    def comments(self, number):
        return self.read(f"comments-{number}.json")


def gathered(checkout: Path, given: dict[str, object] | None = None,
             too_early: bool = False) -> overhaul.Gathered:
    door = FakeDoor(given or answers())
    found = overhaul.gather(THIS, door, overhaul.book_rules(ROOT),
                            overhaul.find(overhaul.read(checkout)), NOW, show, too_early)
    assert found is not None
    return found


class WindowDoor(FakeDoor):
    """The same reads server-side (retro.WINDOW_READS), as GitHub answers them: the closed issues
    by label, or updated (here: closed) since a time; records the issues it hands over."""

    def __init__(self, given: dict[str, object]) -> None:
        super().__init__(given)
        self.handed: list[int] = []

    def closed_issues_labelled(self, label):
        return [item for item in self.given["issues.json"] if label in retro.label_names(item)]

    def closed_issues_since(self, since):
        found = [item for item in self.given["issues.json"]
                 if since is None or retro.when(item["closed_at"]) >= retro.when(since)]
        self.handed += [item["number"] for item in found]
        return found

    def pulls_until(self, stop):
        raise AssertionError("an overhaul reads no pull requests")

    def pull(self, number):
        raise AssertionError("an overhaul reads no pull requests")


def test_the_read_takes_only_the_closed_issues_since_the_last_overhaul(checkout):
    """A door that reads server-side hands over the runs by their labels and then only the
    closed issues since overhaul #40 closed, not #41 before it: the draft of the whole read. With
    no labelled overhaul to start from, every closed issue is read, as nothing bounds the window."""
    given = answers()
    given["issues.json"][0]["labels"] = [{"name": "discovery"}]
    rules, facts = overhaul.book_rules(ROOT), overhaul.find(overhaul.read(checkout))
    door = WindowDoor(given)
    found = overhaul.gather(THIS, door, rules, facts, NOW, show)
    whole = overhaul.gather(THIS, FakeDoor(given), rules, facts, NOW, show)
    assert found is not None and whole is not None and found.data() == whole.data()
    assert sorted(door.handed) == [40, 42, 43, 44, 46, 47] and "issues.json" not in door.reads

    door = WindowDoor(answers())
    assert overhaul.gather(THIS, door, rules, facts, NOW, show).data() == gathered(checkout).data()
    assert sorted(door.handed) == [40, 41, 42, 43, 44, 46, 47]


@pytest.mark.distinct("asserts each rule with what checks it")
def test_the_draft_names_every_rule_with_what_checks_it(checkout):
    found = gathered(checkout)
    text = overhaul.draft(found)
    rules = overhaul.book_rules(ROOT)
    assert len(rules) > 40
    for rule in rules:
        assert f"- **{rule.id} {rule.name}** (checked by: " in text
    block = overhaul.read_block(text)
    assert [rule["id"] for rule in block["rules"]] == [rule.id for rule in rules]
    checks = {rule["id"]: rule["checked_by"] for rule in block["rules"]}
    assert checks["gen-002"] == ["test", "check", "judgment"]
    assert checks["gen-004"] == ["judgment"]
    assert checks["pub-001"] == ["check"]
    assert "p-go-001" not in checks, "a retired rule is no live rule"
    assert checks["doc-006"] == ["check"]
    assert block["looked_at"] == {part: "" for part in overhaul.LOOKED_AT}
    assert block["verdicts"] == block["findings"] == block["went_well"] == []


def test_the_draft_holds_the_retros_since_the_last_overhaul_and_its_findings(checkout):
    found = gathered(checkout)
    assert (found.since_overhaul, found.since) == (40, "2026-10-01T00:00:00Z")
    assert [row["retro"] for row in found.retros] == [42, 43, 46]
    assert found.retros[0]["broken"] == ["field-report"]
    assert found.retros[0]["findings"] == {"work": 2, "decision": 1}
    assert found.retros[0]["previous"] == {"scored": 2, "closed": 1, "recurred": 1}
    assert found.retros[2] == {"retro": 46, "closed_at": "2026-11-05T00:00:00Z", "block": False}
    assert [(item["finding"], item["issues"], item["state"])
            for item in found.previous["findings"]] == [(1, [44], "closed"), (2, [45], "open"),
                                                        (3, [], "none")]
    text = overhaul.draft(found)
    assert "Since overhaul #40 closed, 2026-10-01T00:00:00Z" in text
    assert "| #42 | 6 | 5 | 1 | field-report | 2, 1 | 1 of 2, 1 |" in text
    assert "| #46 | no report block found | | | | | |" in text
    assert "Finding classes more than one retro named: Lost reports." in text
    assert "| 2. Split the long command | des-007 | work | #45 | open |" in text
    assert "Against overhaul #40: unreached 9 then, 3 now" in text
    assert "### Reached by nothing but tests" in text


@pytest.mark.distinct("asserts too early to score")
def test_with_the_countdown_on_a_finding_still_open_is_too_early_to_score(checkout):
    """Overhaul #40's finding 2, which open #45 takes, had no time to land: too early to score,
    not open; each retro row counts the previous findings it found too early apart from those it
    scored, here a third one retro #42 listed so."""
    given = answers()
    block = retro_block(42, ["Lost reports", "Slow suite"], True)
    sha, path = f"{42:040x}", "docs/retro-42.md"
    data = retro.read_block(DOCS[(sha, path)])
    data["previous"]["findings"].append({"state": retro.TOO_EARLY, "recurred": False})
    DOCS[(sha, path)] = f"# Retro draft\n\n{retro.BLOCK_MARKER}\n```yaml\n{json.dumps(data)}\n```\n"
    given["comments-42.json"] = [{"body": block}]
    found = gathered(checkout, given, too_early=True)
    assert found.retros[0]["previous"] == {"scored": 2, "closed": 1, "recurred": 1, "too_early": 1}
    assert [(item["finding"], item["issues"], item["state"])
            for item in found.previous["findings"]] == [(1, [44], "closed"),
                                                        (2, [45], "too early to score"),
                                                        (3, [], "none")]
    text = overhaul.draft(found)
    assert "| previous findings closed, recurred, too early |" in text
    assert "| #42 | 6 | 5 | 1 | field-report | 2, 1 | 1 of 2, 1, 1 |" in text
    assert "| 2. Split the long command | des-007 | work | #45 | too early to score |" in text
    off = gathered(checkout, given)  # off, the built-in: scored as before the countdown
    assert off.retros[0]["previous"] == {"scored": 3, "closed": 1, "recurred": 1}
    assert "| 2. Split the long command | des-007 | work | #45 | open |" in overhaul.draft(off)
    DOCS.pop((sha, path))


def test_an_overhaul_is_due_after_three_retros_or_thirty_days_and_resets_at_its_start(tmp_path):
    """The countdown retro-due counts too (components/retro-due), a pure function of the runs it
    is given: the retros closed since the newest overhaul started, a duplicate retro not among
    them; the next overhaul resets it at its start, open or closed. Due at 3 retros or 30 days
    after that start with a retro closed; each rule is off at 0."""
    given = answers()
    given["issues.json"].append(issue(48, "docs/retro-20261106", "2026-11-06T00:00:00Z",
                                      reason="duplicate"))
    closed = [retro.issue_of(item) for item in given["issues.json"]]
    built_in = retro.settings(tmp_path, "overhaul")
    assert built_in == {"due_after": 3, "days": 30} and overhaul.countdown_on(tmp_path)

    def counted(closed, opened=(), now=NOW, settings=built_in):
        return overhaul.overhaul_countdown(closed, list(opened), settings, now)

    found = counted(closed)
    assert (found.since_run, found.count, found.due) == (40, 3, True)  # #42, #43 and #46
    assert found.reason == "3 retros closed since the last overhaul (due at 3)"
    for title in ("docs/overhaul-20261107", "overhaul-20261107"):
        found = counted(closed + [retro.issue_of(issue(49, title, "2026-11-07T00:00:00Z"))])
        assert (found.since_run, found.count, found.due) == (49, 0, False)
    # A work ticket whose name starts like an overhaul's is no overhaul.
    assert counted(closed + [retro.issue_of(issue(49, "overhaul-the-docs",
                                                  "2026-11-07T00:00:00Z"))]).count == 3
    without = [item for item in closed if not overhaul.is_overhaul(item)]
    open_overhaul = retro.issue_of({**issue(THIS, "docs/overhaul-20261112", None),
                                    "created_at": "2026-10-25T00:00:00Z"})
    found = counted(without, [open_overhaul])
    assert (found.count, found.open, found.due) == (2, [THIS], False)  # #43 and #46
    found = counted(without, [open_overhaul], datetime(2026, 11, 24, 0, tzinfo=timezone.utc))
    assert found.due and found.reason == ("30 days since the last overhaul with 2 retros closed "
                                          "(due after 30 days)")
    assert counted(without).count == 4  # the whole history: #41 too
    assert not counted(without, settings={"due_after": 0, "days": 0}).due
    (tmp_path / "se.toml").write_text("[overhaul]\ndue_after = 0\ndays = 0\n", encoding="utf-8")
    assert not overhaul.countdown_on(tmp_path)
    (tmp_path / "se.toml").write_text("[overhaul]\ndue_after = -1\n", encoding="utf-8")
    with pytest.raises(work_tickets.QueueError, match="must be a whole number, 0 for off"):
        overhaul.countdown_on(tmp_path)


def test_without_a_closed_overhaul_the_window_is_the_whole_history(checkout):
    given = answers()
    given["issues.json"] = [item for item in given["issues.json"] if item["number"] != 40]
    found = gathered(checkout, given)
    assert found.since is None and found.previous is None
    assert [row["retro"] for row in found.retros] == [41, 42, 43, 46]
    assert "no overhaul issue has closed" in overhaul.draft(found)


def test_without_gh_read_prints_its_reads_round_by_round_and_takes_the_answers(
        checkout, tmp_path, monkeypatch, capsys):
    monkeypatch.setattr(work_tickets, "hand_off", lambda: True)
    monkeypatch.setattr(retro, "git_show", lambda root: show)  # the linked retro docs
    directory, out = tmp_path / "answers", tmp_path / "draft.md"
    directory.mkdir()
    arguments = ["read", str(THIS), "--answers", str(directory), "--out", str(out), "--repo", REPO,
                 "--worktree", str(checkout)]
    given = answers()
    # The host's list_issues names no close time: each retro and overhaul is read one by one.
    listed = {name: [{key: value for key, value in item.items() if key != "closed_at"}
                     for item in given[name]] for name in ("issues.json", "open-issues.json")}
    # The overhaul issue itself is read first, for its kind (issue_kinds.check).
    this = next(item for item in given["open-issues.json"] if item["number"] == THIS)
    rounds = [{**listed, f"issue-{THIS}.json": this},
              {f"issue-{item['number']}.json": item for item in given["issues.json"]
               if item["number"] in (40, 41, 42, 43, 46)},
              {name: value for name, value in given.items() if name.startswith("comments-")}]
    expected = [["issue_read", "list_issues", "list_issues"], ["issue_read"] * 5, ["issue_read"] * 4]
    for answer, tools in zip(rounds, expected):
        assert overhaul.main(arguments) == 0
        output = capsys.readouterr().out
        steps = [line.split(" ", 2)[1] for line in output.splitlines() if line[:1].isdigit()]
        assert steps == tools, output
        assert f"Then: overhaul.py read {THIS} --answers {directory}" in output
        for name, value in answer.items():
            (directory / name).write_text(json.dumps(value), encoding="utf-8")
    assert overhaul.main(arguments) == 0
    assert "Wrote the overhaul draft of #50" in capsys.readouterr().out
    assert overhaul.read_block(out.read_text(encoding="utf-8"))["since_overhaul"] == 40


def answered(text: str) -> str:
    """The draft `text` with every standing question and every question of the overhaul's own
    answered: the first "The suite stays fast.", each "None" does not answer "The tests.", the rest
    None."""
    open_ended = {item.name for item in retro.questions().fields if not item.none_ok}
    text = re.sub(r"^(### [^\n]+\n\n)<!-- (\w+): [^\n]*-->$",
                  lambda match: match[1] + ("The tests." if match[2] in open_ended else "None."),
                  text, flags=re.MULTILINE)
    return text.replace("None.", "The suite stays fast.", 1)


def judged_draft(checkout: Path, **changes: object) -> str:
    """The draft of overhaul #50 with its questions answered and its block judged; `changes`
    replace parts of the judgment."""
    text = answered(overhaul.draft(gathered(checkout)))
    data = overhaul.read_block(text)
    data.update({
        "verdicts": [{"rule": rule["id"], "strays": "none", "how": "Holds."}
                     for rule in data["rules"]],
        "looked_at": {part: "Nothing to change." for part in overhaul.LOOKED_AT},
        "findings": [
            {"title": "Prune the three functions only tests reach", "body": "See the facts.",
             "rule": "des-015", "place": "scripts/overhaul.py", "controversial": False, "others": "Gerrit and GitHub both gate a merge on its checks."},
            {"title": "Name the speed of the suite as a rule", "body": "The suite grows.",
             "rule": "tst-002", "place": overhaul.BOOK.as_posix(), "controversial": False, "others": "Gerrit and GitHub both gate a merge on its checks."},
            {"title": "Add a rule that every overhaul compares itself", "body": "None compares.",
             "rule": "new", "place": "src/agents/se.md", "controversial": False,
             "sources": ["https://example.com/practice"], "others": "Gerrit and GitHub both gate a merge on its checks."}],
        "went_well": ["The retros kept their blocks."]})
    data.update(changes)
    return text[:text.rfind(overhaul.BLOCK_MARKER)] + overhaul.BLOCK_MARKER + "\n```yaml\n" + \
        json.dumps(data, indent=2) + "\n```\n"


def finding(**changes: object) -> dict:
    return {"title": "Prune the three functions only tests reach", "body": "See the facts.",
            "rule": "des-015", "place": "scripts/overhaul.py", "controversial": False, **changes}


def verdicts(**changes: object) -> list[dict]:
    rules = overhaul.book_rules(ROOT)
    return [{"rule": rule.id, "strays": "none", "how": "Holds.", **changes} for rule in rules]


@pytest.mark.parametrize(("changes", "refusal"), [
    ({"verdicts": verdicts()[1:]}, "gen-001 has no verdict"),
    ({"verdicts": [*verdicts(), verdicts()[0]]}, "gen-001 has two verdicts"),
    ({"verdicts": verdicts(strays="a bit")}, "the verdict on gen-001: strays is one of none"),
    ({"verdicts": verdicts(how=" ")}, "the verdict on gen-001 has no how"),
    ({"verdicts": [*verdicts(), {"rule": "gen-999", "strays": "none", "how": "x"}]},
     "the verdict on gen-999 names no rule of the book"),
    ({"looked_at": {**{part: "x" for part in overhaul.LOOKED_AT}, "speed": ""}},
     '`looked_at.speed` is empty ("nothing to change" is an answer)'),
    ({"looked_at": {part: "x" for part in overhaul.LOOKED_AT[1:]}}, "`looked_at.outside` is empty"),
    ({"findings": [finding(rule="")]}, "has no rule: a rule's id, or new"),
    ({"findings": [finding(rule="des-999")]}, 'names the rule "des-999", which is not in the book'),
    ({"findings": [finding(place="")]}, "has no place: the file it changes"),
    ({"findings": [finding(body="")]}, "has no body"),
    ({"findings": [finding(title="Prune it")]}, "needs a title of 5 words or more"),
    ({"findings": [finding(controversial=True)]}, "is controversial without a why"),
    ({"findings": [finding(issue=60)]}, "has the unknown field issue"),
    ({"went_well": [" "]}, "`went_well` is empty: record what went well"),
])
def test_file_refuses_an_incomplete_judgment_and_writes_nothing(checkout, tmp_path, monkeypatch,
                                                                changes, refusal):
    writes = []
    monkeypatch.setattr(work_tickets, "hand_off", lambda: False)
    monkeypatch.setattr(work_tickets, "run_plan", lambda plan, actions: writes.append(plan))
    draft = tmp_path / "draft.md"
    draft.write_text(judged_draft(checkout, **changes), encoding="utf-8")

    assert overhaul.main(["file", str(THIS), "--draft", str(draft), "--repo", REPO,
                          "--worktree", str(checkout)]) == 1
    assert writes == []
    with pytest.raises(work_tickets.QueueError) as raised:
        overhaul.judged(draft.read_text(encoding="utf-8"), THIS)
    assert "The judgment of overhaul #50 is not complete, so nothing was written" in str(raised.value)
    assert refusal in str(raised.value)


def test_the_judged_block_s_adapter_finds_what_judgment_problems_finds(checkout):
    """templates/overhaul-judgment.md checks the block through judgment_problems: on the drafts
    of the refusal test, and on the complete judgment, its problems are the same."""
    test = test_file_refuses_an_incomplete_judgment_and_writes_nothing
    drafts = [judged_draft(checkout, **case[0]) for mark in test.pytestmark
              if mark.name == "parametrize" for case in mark.args[1]] + [judged_draft(checkout)]
    for draft in drafts:
        assert retro.adapter_problems(overhaul.JUDGMENT_TEMPLATE, draft) == overhaul.judgment_problems(
            overhaul.read_block(draft))
    assert retro.adapter_problems(overhaul.JUDGMENT_TEMPLATE, drafts[-1]) == []


def test_file_refuses_another_overhauls_draft_and_a_draft_without_its_block(checkout):
    with pytest.raises(work_tickets.QueueError, match="The draft is overhaul #50's, not #51's"):
        overhaul.judged(judged_draft(checkout), 51)
    with pytest.raises(work_tickets.QueueError, match="The draft has no"):
        overhaul.judged("# Overhaul draft for #50\n", THIS)


def test_the_overhauls_deck_uses_the_retros_template_its_steps_then_a_decision_per_finding(
        checkout, tmp_path, monkeypatch, capsys):
    """SE#1826: the overhaul's one output is a deck of the same template as the retro's."""
    import retro_deck
    asked = {}

    def build(kind, written, destination, host=None, answers=None):
        asked.update(kind=kind, written=written, host=host)
        return 0

    monkeypatch.setattr(retro_deck, "build", build)
    text = judged_draft(checkout)
    steps, decisions = overhaul.deck_parts(text, overhaul.judged(text, THIS), THIS)
    assert [heading for heading, _ in steps] == [item.heading for item in overhaul.overhaul_template().fields]
    body = dict(steps)
    assert "| gen-001 Mechanize first | none | Holds. |" in body["Verdicts"]
    assert body["Findings"].split("\n") == ["- 1. Prune the three functions only tests reach (work)",
                                            "- 2. Name the speed of the suite as a rule (decision)",
                                            "- 3. Add a rule that every overhaul compares itself (decision)"]
    assert overhaul.BLOCK_MARKER not in body["The facts"] and body["The facts"].strip()
    assert body[
        "The standing questions"].startswith("## What came back from real use since the last retro?\n\nThe suite stays fast.")
    assert [heading for heading, _ in decisions] == [
        "1. Prune the three functions only tests reach", "2. Name the speed of the suite as a rule",
        "3. Add a rule that every overhaul compares itself"]
    for _, note in decisions:
        assert re.findall(r"^## (.+)$", note, re.MULTILINE) == ["Current situation", "The problem", "What others do"]
        assert "\n```pugh\ncriteria:\n" in note and retro_deck.decision_problems(note) == []
    assert decisions[1][1].startswith("## Current situation\n\nThe suite grows.")
    assert "It is the person's decision." in decisions[1][1]
    assert "Rule: tst-002 (a rule change)." in decisions[1][1]
    assert "Sources: https://example.com/practice." in decisions[2][1]
    draft = tmp_path / "draft.md"
    draft.write_text(text, encoding="utf-8")
    assert overhaul.main(["deck", str(THIS), "--draft", str(draft), "--destination", str(tmp_path / "o.html"),
                          "--host", "claude-app"]) == 0
    fields = templates.parse(templates.own("retro-deck"), asked["written"]).fields
    assert fields["title"] == "Overhaul #50" and asked["host"] == "claude-app"
    assert asked["kind"].document_type == "Overhaul report" and "### Anything else?" not in asked["written"]
    assert "a title page, 7 steps and 3 decision chapter(s)" in capsys.readouterr().out


class FakeTracker:
    """The issue writes of the gh door, recorded."""

    def __init__(self) -> None:
        self.calls: list[tuple[str, dict]] = []

    def actions(self, root, repo):
        return {name: (lambda arguments, _, name=name: self.calls.append((name, arguments)))
                for name in ("comment_issue", "close_issue", "add_label", "remove_label")}

    def issue(self, number: int) -> dict:
        """The run's issue, read for its kind (issue_kinds.check) before anything is written."""
        return {"number": number, "title": "overhaul-20261112", "labels": ["discovery"], "state": "open"}

    def comments(self, number: int) -> list[dict]:
        return []


def test_file_marks_rule_changes_for_the_person_posts_the_report_and_files_nothing(
        checkout, tmp_path, monkeypatch, capsys):
    tracker = FakeTracker()
    monkeypatch.setattr(work_tickets, "hand_off", lambda: False)
    monkeypatch.setattr(work_tickets, "tracker_actions", tracker.actions)
    monkeypatch.setattr(work_tickets, "filing_door", lambda root, repo: tracker)
    draft = tmp_path / "draft.md"
    draft.write_text(judged_draft(checkout), encoding="utf-8")

    assert overhaul.main(["file", str(THIS), "--draft", str(draft), "--repo", REPO,
                          "--worktree", str(checkout)]) == 0
    # The report, then its blessed state: the report is the overhaul's blessing, the gate open,
    # its three findings filed with `file --finding 50:<k>` until the last outcome closes it
    # (SE#2006).
    assert [name for name, _ in tracker.calls] == ["comment_issue", "comment_issue"]
    assert all(arguments["issue_number"] == THIS for _, arguments in tracker.calls)
    assert tracker.calls[1][1]["body"].startswith(retro.report_state_comment("blessed", 3))
    comment = tracker.calls[0][1]["body"]
    assert comment.startswith(overhaul.REPORT_MARKER + "\n# Overhaul #50: the report\n")
    template = overhaul.overhaul_template()
    headings = [item.heading for item in template.fields if item.in_body]
    at = [comment.index(f"\n## {heading}\n") for heading in headings]
    assert at == sorted(at)
    assert ("## The standing questions\n\n### What came back from real use since the last retro?"
            "\n\nThe suite stays fast.\n") in comment
    assert ("### What does the outside world do, and what can we learn from it?\n\nNone."
            in comment)
    assert [finding for finding in templates.check(template, templates.parse(template, comment))
            if finding.severity == templates.REFUSE] == []
    assert "| gen-001 Mechanize first | none | Holds. |" in comment
    assert "- **outside**: Nothing to change." in comment
    assert ("- **1. Prune the three functions only tests reach** (work, for SE to file; rule "
            "des-015; place `scripts/overhaul.py`)") in comment
    assert ("- **2. Name the speed of the suite as a rule** (decision, for the owner's decision "
            "list: it changes a rule; a rule change; rule tst-002; place "
            "`src/skills/work-model/references/rules.md`)") in comment
    assert ("- **3. Add a rule that every overhaul compares itself** (decision, for the owner's "
            "decision list: it changes a rule; a rule change; rule new;") in comment
    assert "  - Source: https://example.com/practice" in comment
    assert "This overhaul filed no issue." in comment and "`overhaul #50 finding <k>`" in comment
    assert "## The facts" in comment and "\n#### The rule book (" in comment
    assert "#### The standing questions" not in comment  # answered above, not repeated as facts
    assert overhaul.JUDGE_BEGIN not in comment and "## Judgment" not in comment
    block = overhaul.read_block(comment)
    assert [(item["finding"], item["kind"], item["rule_change"]) for item in block["findings"]] == [
        (1, "work", False), (2, "decision", True), (3, "decision", True)]
    out = capsys.readouterr().out
    assert "1 work and 2 decision finding(s), 2 of them rule changes; no issue filed" in out


def test_file_refuses_a_draft_that_leaves_a_question_open(checkout):
    question = overhaul.overhaul_template().field("overhaul_questions").nested.fields[-1].heading
    text = judged_draft(checkout)
    left = text.replace(f"### {question}\n\nNone.\n", f"### {question}\n\n")
    assert left != text
    with pytest.raises(work_tickets.QueueError,
                       match=re.escape(f"The overhaul's own questions: {question} is empty")):
        overhaul.judged(left, THIS)
    assert overhaul.judged(text, THIS)["overhaul"] == THIS


def test_the_next_read_scores_the_findings_file_posted(checkout, tmp_path, monkeypatch):
    tracker = FakeTracker()
    monkeypatch.setattr(work_tickets, "hand_off", lambda: False)
    monkeypatch.setattr(work_tickets, "tracker_actions", tracker.actions)
    monkeypatch.setattr(work_tickets, "filing_door", lambda root, repo: tracker)
    draft = tmp_path / "draft.md"
    draft.write_text(judged_draft(checkout), encoding="utf-8")
    assert overhaul.main(["file", str(THIS), "--draft", str(draft), "--repo", REPO,
                          "--worktree", str(checkout)]) == 0
    given = answers()
    given["issues.json"].append(issue(THIS, "docs/overhaul-20261112", "2026-11-12T13:00:00Z"))
    given["open-issues.json"] = [issue(51, "feat/rules-20261113", None, "overhaul #50 finding 2")]
    given[f"comments-{THIS}.json"] = [{"body": tracker.calls[0][1]["body"]}]

    found = overhaul.gather(60, FakeDoor(given), overhaul.book_rules(ROOT),
                            overhaul.find(overhaul.read(checkout)), NOW, show)
    assert found.since_overhaul == THIS and found.retros == []
    assert [(item["finding"], item["kind"], item["issues"], item["state"])
            for item in found.previous["findings"]] == [
        (1, "work", [], "none"), (2, "decision", [51], "open"), (3, "decision", [], "none")]


def test_file_without_gh_prints_the_report_and_its_state(checkout, tmp_path, monkeypatch, capsys):
    monkeypatch.setattr(work_tickets, "hand_off", lambda: True)
    draft = tmp_path / "draft.md"
    draft.write_text(judged_draft(checkout), encoding="utf-8")

    assert overhaul.main(["file", str(THIS), "--draft", str(draft), "--repo", REPO,
                          "--worktree", str(checkout)]) == 0
    out = capsys.readouterr().out
    assert "GitHub plan: the report of overhaul #50" in out
    assert '1. add_issue_comment {"body": "<!-- se:overhaul-report -->' in out
    assert '2. add_issue_comment {"body": "<!-- se:retro-state blessed findings=3 -->' in out
    assert "issue_write {" not in out


def test_new_files_the_overhaul_issue_through_file_labelled_discovery(checkout, monkeypatch,
                                                                       capsys):
    filed = []
    real = work_tickets.file_work_issue

    def recorded(root, title, file, blockers, repo, extra=(), **options):
        filed.append((title, file.read_text(encoding="utf-8"), blockers, repo, extra, options))
        return real(root, title, file, blockers, repo, extra, **options)

    monkeypatch.setattr(work_tickets, "file_work_issue", recorded)
    monkeypatch.setattr(work_tickets, "hand_off", lambda: True)
    monkeypatch.setattr(work_tickets, "today_stamp", lambda: "20261112")

    assert overhaul.main(["new", "--repo", REPO, "--worktree", str(checkout)]) == 0
    title, body, blockers, repo, extra, options = filed[0]
    assert (title, blockers, repo, extra) == ("overhaul-20261112", [], REPO, ("discovery",))
    assert options == {"gate": False, "ready": False}  # the filing check files it; no worker
    assert body.startswith("<!-- se:fleet -->\n\n## Situation\n") and "---" not in body.split("\n")[0]
    assert "overhaul.py read <this issue> --out <draft>" in body
    assert "overhaul.py file <this issue> --draft <draft>" in body
    out = capsys.readouterr().out
    assert "GitHub plan: file overhaul-20261112" in out
    assert '"labels": ["work", "repo:repo", "discovery"]' in out
    assert '"title": "overhaul-20261112"' in out


def test_new_files_the_overhaul_template_while_the_work_template_refuses(checkout, monkeypatch,
                                                                       capsys, tmp_path):
    """The template passes the work template as it stands: with `[templates] enforce = "refuse"` on the
    integration branch, `overhaul.py new` files it, marked with the work template."""
    monkeypatch.setenv("HOME", str(tmp_path / "home"))
    (checkout / "se.toml").write_text('[project]\nauthored_content = ["README.md"]\n\n'
                                      '[templates]\nenforce = "refuse"\n', encoding="utf-8")
    git(checkout, "add", ".")
    git(checkout, "commit", "-q", "-m", "Templates refuse", when="2026-03-02T00:00:00Z")
    git(checkout, "update-ref", "refs/remotes/origin/main", "HEAD")
    monkeypatch.setattr(work_tickets, "hand_off", lambda: True)
    monkeypatch.setattr(work_tickets, "today_stamp", lambda: "20261116")

    assert overhaul.main(["new", "--repo", REPO, "--worktree", str(checkout)]) == 0
    captured = capsys.readouterr()
    assert "the work template refuses" not in captured.err  # at most the title-shape warning
    out = captured.out
    assert "GitHub plan: file overhaul-20261116" in out
    assert '"labels": ["work", "repo:repo", "discovery"]' in out
    assert "<!-- se:template se/work " in out
    assert "overhaul.py read <this issue> --out <draft>" in out
    assert "overhaul.py file <this issue> --draft <draft>" in out
