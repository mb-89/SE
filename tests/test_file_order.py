"""The order the suite's workers take its test files in (tests/conftest.py, "The order the
workers take the test files in"): the heaviest file first, by the seconds the checkout's last
parallel run recorded in pytest's cache, else by the tracked table tests/file-seconds.json, which
seeds the order where the cache records nothing (CI, a fresh clone, a new worktree), else by its
tests. The cache wins file by file. The table holds CI's seconds, as CI's runner runs the
PowerShell cases and skips the Playwright ones: CI's suite step records them into its artifact
file-seconds, and `uv run python scripts/work_tickets.py file-seconds` writes the table from it."""
from __future__ import annotations

import json
import os
import re
import subprocess
import sys
from pathlib import Path

import pytest
from types import SimpleNamespace

import child_environment
import conftest
import work_tickets

ROOT = Path(__file__).resolve().parents[1]
# The suite's own conftest cannot run nested in this run, as its spawn guard and its doors are this
# process's: its runs start as processes.
PARALLEL_RUN = ("contract: pytest-xdist, a real parallel run of the suite's own conftest records each file's "
                "seconds in the cache and the next run collects by them; the conftest cannot nest in this run")


class Cache:
    """pytest's cache as FileSeconds reads and writes it."""

    def __init__(self, values: dict | None = None) -> None:
        self.values = dict(values or {})

    def get(self, key, default):
        return self.values.get(key, default)

    def set(self, key, value) -> None:
        self.values[key] = value


class Plugins:
    def __init__(self) -> None:
        self.registered: dict[str, object] = {}

    def register(self, plugin, name) -> None:
        self.registered[name] = plugin


def config(tmp_path: Path, table: Path | None = None, record: str | None = None, workers: int = 2,
           keyword: str = "", recorded: dict | None = None, args=()) -> SimpleNamespace:
    """A controller's pytest config as the suite's conftest reads it: the table `-o file_seconds`
    names, `--record-file-seconds`, the workers, `-k`, the cache's recorded seconds and the args."""
    ini = {"file_seconds": str(table) if table is not None else ""}
    options = {"record_file_seconds": record}
    return SimpleNamespace(getini=ini.__getitem__, getoption=options.__getitem__, rootpath=ROOT,
                           option=SimpleNamespace(numprocesses=workers, dist="load" if workers else "no",
                                                  keyword=keyword, markexpr="", loadscopereorder=True),
                           args=list(args), stash={}, cache=Cache({conftest.FILE_SECONDS_KEY: recorded or {}}),
                           pluginmanager=Plugins())


def items(*files: str) -> list[SimpleNamespace]:
    return [SimpleNamespace(nodeid=f"{name}::test_{index}") for name in files for index in range(2)]


def ran(plugin, seconds: dict[str, float], failed: int = 0, exitstatus: int = 0) -> None:
    """A run of the tests of `seconds`' files, each taking its file's seconds over its reports, ended."""
    for name, total in seconds.items():
        for when in ("setup", "call", "teardown"):
            plugin.pytest_runtest_logreport(SimpleNamespace(nodeid=f"{name}::test", duration=total / 3))
    plugin.pytest_sessionfinish(SimpleNamespace(testsfailed=failed), exitstatus)


def test_recorded_seconds_order_the_files_heaviest_first():
    counts = {"a.py": 300, "b.py": 3, "c.py": 40}
    assert conftest.file_order(counts, {"a.py": 10.0, "b.py": 14.0, "c.py": 2.0}) == ["b.py", "a.py", "c.py"]


def test_without_seconds_the_files_go_by_their_tests_and_ties_keep_the_collection_order():
    assert conftest.file_order({"a.py": 2, "b.py": 9, "c.py": 2}, {}) == ["b.py", "a.py", "c.py"]


def test_a_file_the_cache_does_not_know_counts_its_tests_at_the_known_mean():
    # Known: 10 s over 101 tests, about 0.1 s a test: the new file's 50 tests weigh about 5 s.
    counts = {"old.py": 100, "new.py": 50, "small.py": 1}
    assert conftest.file_order(counts, {"old.py": 4.0, "small.py": 6.0}) == ["small.py", "new.py", "old.py"]


@pytest.mark.spawns(PARALLEL_RUN)
def test_a_parallel_run_records_each_files_seconds_and_the_next_run_collects_by_them(tmp_path, monkeypatch):
    """Two quick files of the suite, run on two workers with the cache in tmp_path: the cache then
    holds each file's seconds, and a run collecting with a recorded heavier second file takes it first."""
    files = ["tests/test_se_home.py", "tests/test_outside_text.py"]
    cache = ["-o", f"cache_dir={tmp_path / 'cache'}", "--rootdir", str(ROOT)]
    # The outer run's JUnit report (work_tickets.py suite) stays the outer run's.
    monkeypatch.delenv("SE_TEST_DOOR", raising=False)
    env = child_environment.environment({"SE_TEST_DOOR": ROOT}, unset=[conftest.REPORTS_VARIABLE])
    ran = subprocess.run([sys.executable, "-m", "pytest", "-q", "-n", "2", *cache, *files],
                         cwd=ROOT, env=env, capture_output=True, text=True, check=False)
    assert ran.returncode == 0, ran.stdout + ran.stderr
    recorded = tmp_path / "cache" / "v" / "se" / "file-seconds"
    seconds = json.loads(recorded.read_text(encoding="utf-8"))
    assert set(seconds) == set(files) and all(value >= 0 for value in seconds.values())

    recorded.write_text(json.dumps({files[0]: 0.1, files[1]: 99.0}), encoding="utf-8")
    listed = subprocess.run([sys.executable, "-m", "pytest", "-q", "-n", "0", "--collect-only", *cache, *files],
                            cwd=ROOT, env=env, capture_output=True, text=True, check=False)
    assert listed.returncode == 0, listed.stdout + listed.stderr
    order = [line.split("::")[0] for line in listed.stdout.splitlines() if "::" in line]
    assert order and order[0] == files[1] and set(order) == set(files)


QUICK = ["tests/test_se_home.py", "tests/test_outside_text.py"]


def table_problems(path: Path, root: Path) -> list[str]:
    """What keeps the table at `path` from requirement 3's form: each problem names the entry."""
    remedy = f"write it with `{conftest.RECORD_COMMAND}`"
    if not path.exists():
        return [f"{path}: missing; {remedy}"]
    text = path.read_text(encoding="utf-8")
    try:
        table = conftest.read_table(path)
    except pytest.UsageError as error:
        return [str(error)]
    problems = []
    if list(table) != sorted(table):
        problems.append(f"{path}: its files are not sorted; {remedy}")
    for name, raw in re.findall(r'^\s*"([^"]+)": (\S+?),?$', text, flags=re.MULTILINE):
        if not re.fullmatch(r"\d+(\.\d)?", raw):
            problems.append(f"{path}: {name}: {raw} is not seconds rounded to 0.1; {remedy}")
    for name in table:
        if not (root / name).exists():
            problems.append(f"{path}: {name}: no such file; {remedy}")
    return problems


def test_the_cache_wins_the_table_fills_the_rest_and_a_file_in_neither_goes_by_the_mean():
    merged = conftest.merged_seconds({"a.py": 1.0}, {"a.py": 50.0, "b.py": 6.0})
    assert merged == {"a.py": 1.0, "b.py": 6.0}
    # Known: 7 s over 7 tests, 1 s a test: c.py's 3 tests weigh 3 s, between b.py and a.py.
    assert conftest.file_order({"a.py": 2, "b.py": 5, "c.py": 3}, merged) == ["b.py", "c.py", "a.py"]


def test_with_nothing_recorded_the_table_orders_the_files(tmp_path):
    table = tmp_path / "file-seconds.json"
    table.write_text(json.dumps({QUICK[0]: 0.1, QUICK[1]: 99.0}), encoding="utf-8")
    serial = config(tmp_path, table, workers=0)
    conftest.order_by_file_seconds(serial)
    collected = items(*QUICK)
    serial.pluginmanager.registered["se-file-seconds"].pytest_collection_modifyitems(collected)
    assert [conftest.file_of(item.nodeid) for item in collected][0] == QUICK[1]

    parallel = config(tmp_path, table)
    conftest.order_by_file_seconds(parallel)
    assert parallel.option.loadscopereorder is False, "the workers' collection order is the order"
    node = SimpleNamespace(workerinput={})
    parallel.pluginmanager.registered["se-file-seconds"].pytest_configure_node(node)
    worker = SimpleNamespace(workerinput=node.workerinput, pluginmanager=Plugins())
    conftest.order_by_file_seconds(worker)
    collected = items(*QUICK)
    worker.pluginmanager.registered["se-file-order"].pytest_collection_modifyitems(collected)
    assert [conftest.file_of(item.nodeid) for item in collected] == [QUICK[1]] * 2 + [QUICK[0]] * 2


def test_record_file_seconds_writes_the_files_of_a_passing_parallel_run(tmp_path):
    table = tmp_path / "file-seconds.json"
    plugin = conftest.FileSeconds(config(tmp_path, record=str(table)))
    ran(plugin, {QUICK[0]: 1.23, QUICK[1]: 0.4})
    assert plugin.summary.startswith("file seconds: wrote")
    seconds = json.loads(table.read_text(encoding="utf-8"))
    assert list(seconds) == sorted(QUICK) and all(value == round(value, 1) >= 0 for value in seconds.values())
    assert table_problems(table, ROOT) == []

    table.write_text(json.dumps({"tests/test_gone.py": 3.0, "tests/test_docs.py": 7.5, QUICK[0]: 40.0}),
                     encoding="utf-8")
    ran(conftest.FileSeconds(config(tmp_path, record=str(table))), {QUICK[0]: 1.23, QUICK[1]: 0.4})
    seconds = json.loads(table.read_text(encoding="utf-8"))
    assert list(seconds) == sorted([*QUICK, "tests/test_docs.py"]) and seconds["tests/test_docs.py"] == 7.5
    assert seconds[QUICK[0]] != 40.0  # this run's seconds, not the earlier table's


def test_record_file_seconds_writes_nothing_after_a_run_of_part_of_the_files_and_says_why(tmp_path):
    table = tmp_path / "file-seconds.json"
    for named, reason in ((dict(keyword="home"), "whole files"), (dict(args=[QUICK[0] + "::test"]), "whole files"),
                          (dict(workers=0), "not parallel")):
        plugin = conftest.FileSeconds(config(tmp_path, record=str(table), **named))
        ran(plugin, {QUICK[0]: 1.0})
        assert not table.exists()
        assert "file seconds: wrote nothing" in plugin.summary and reason in plugin.summary
    plugin = conftest.FileSeconds(config(tmp_path, record=str(table)))
    ran(plugin, {QUICK[0]: 1.0}, failed=1)
    assert not table.exists() and "a test failed" in plugin.summary


def test_a_table_that_is_not_files_to_non_negative_seconds_is_refused_naming_it(tmp_path):
    for number, text in enumerate(['["tests/a.py"]', '{"tests/a.py": -1}', '{"tests/a.py": "5"}', "{"]):
        table = tmp_path / f"bad-{number}.json"
        table.write_text(text, encoding="utf-8")
        with pytest.raises(pytest.UsageError, match=re.escape(str(table))):
            conftest.read_table(table)
        assert table_problems(table, ROOT) and str(table) in table_problems(table, ROOT)[0]
    with pytest.raises(pytest.UsageError, match=re.escape(str(tmp_path / "bad-1.json"))):
        conftest.order_by_file_seconds(config(tmp_path, tmp_path / "bad-1.json", workers=0))  # pytest_configure's part
    assert conftest.read_table(tmp_path / "missing.json") == {}  # a missing table is today's order


def test_a_table_out_of_form_is_refused_naming_the_entry(tmp_path):
    cases = {
        "unsorted": ('{\n  "tests/test_se_home.py": 1.0,\n  "tests/test_docs.py": 2.0\n}\n', "not sorted"),
        "decimals": ('{\n  "tests/test_docs.py": 2.25\n}\n', "tests/test_docs.py: 2.25"),
        "gone": ('{\n  "tests/test_gone.py": 2.0\n}\n', "tests/test_gone.py: no such file"),
    }
    for name, (text, problem) in cases.items():
        table = tmp_path / f"{name}.json"
        table.write_text(text, encoding="utf-8")
        problems = table_problems(table, ROOT)
        assert any(problem in line and str(table) in line for line in problems), (name, problems)
    assert "missing" in table_problems(tmp_path / "none.json", ROOT)[0]


def test_the_committed_table_is_sorted_rounded_and_names_existing_files():
    assert table_problems(conftest.FILE_SECONDS_TABLE, ROOT) == []



# CI records its seconds and the table is written from them (work_tickets.py `suite
# --record-file-seconds`, `file-seconds`).


def test_the_suites_pytest_command_carries_the_record_and_another_runner_runs_as_declared():
    record = Path("/tmp/run/file-seconds.json")
    command = work_tickets.with_file_seconds(work_tickets.with_durations(["uv", "run", "pytest", "-q"], 10), record)
    assert command == ["uv", "run", "pytest", "-q", "--durations=10", f"--record-file-seconds={record}"]
    assert work_tickets.with_file_seconds(["go", "test", "./..."], record) == ["go", "test", "./..."]
    assert work_tickets.with_file_seconds(["uv", "run", "pytest"], None) == ["uv", "run", "pytest"]


class FakeCi:
    """CI's runs as gh answers them: `runs` the passing pushes newest first, `artifacts` the runs
    that kept file-seconds with the seconds it holds."""

    def __init__(self, runs: list[int], artifacts: dict[str, dict[str, float]]) -> None:
        self.runs, self.artifacts, self.calls = runs, artifacts, []

    def __call__(self, root: Path, arguments: list[str]) -> str:
        self.calls.append(arguments)
        if arguments[:2] == ["run", "list"]:
            return json.dumps([{"databaseId": run} for run in self.runs])
        if arguments[0] == "api":
            run = arguments[1].split("/")[-2]
            kept = [{"name": "file-seconds", "expired": False}] if run in self.artifacts else []
            return json.dumps({"artifacts": [{"name": "other", "expired": False}, *kept]})
        if arguments[:2] == ["run", "download"]:
            directory = Path(arguments[arguments.index("--dir") + 1])
            (directory / "file-seconds.json").write_text(json.dumps(self.artifacts[arguments[2]]), encoding="utf-8")
            return ""
        raise AssertionError(f"unexpected gh {arguments}")


@pytest.fixture
def checkout(tmp_path, monkeypatch):
    """A checkout of three test files and a table that also names a gone one."""
    for name in ("test_a.py", "test_b.py", "test_kept.py"):
        (tmp_path / "tests").mkdir(exist_ok=True)
        (tmp_path / "tests" / name).write_text("", encoding="utf-8")
    table = {"tests/test_a.py": 1.0, "tests/test_kept.py": 4.0, "tests/test_gone.py": 3.0}
    conftest.write_table(tmp_path / "tests" / "file-seconds.json", table)
    monkeypatch.setattr(work_tickets, "remote_repo", lambda root: "github.com/alice/example")
    return tmp_path


def test_file_seconds_writes_the_table_from_ci_keeping_a_file_the_run_lacks_and_dropping_a_gone_one(
        checkout, monkeypatch, capsys):
    ci = FakeCi([9, 7], {"7": {"tests/test_a.py": 6.04, "tests/test_b.py": 0.5}})
    monkeypatch.setattr(work_tickets, "run_gh", ci)
    assert work_tickets.main(["file-seconds", "--worktree", str(checkout)]) == 0
    table = checkout / "tests" / "file-seconds.json"
    expected = {"tests/test_a.py": 6.0, "tests/test_b.py": 0.5, "tests/test_kept.py": 4.0}
    assert json.loads(table.read_text(encoding="utf-8")) == expected
    conftest.write_table(checkout / "form.json", expected)
    assert table.read_text(encoding="utf-8") == (checkout / "form.json").read_text(encoding="utf-8")
    assert table_problems(table, checkout) == []
    out = capsys.readouterr().out
    assert "from run 7 (2 files of the run, 1 kept from the table); 2 moved by 1 s or more" in out
    assert "  tests/test_a.py: 1.0 s -> 6.0 s" in out and "  tests/test_gone.py: 3.0 s -> none" in out
    assert "test_b.py" not in out and "test_kept.py" not in out  # moved by less than 1 s, or not at all
    listed = ci.calls[0]
    assert listed[:2] == ["run", "list"] and listed[listed.index("--event") + 1] == "push"
    assert listed[listed.index("--branch") + 1] == "main" and listed[listed.index("--status") + 1] == "success"


def test_file_seconds_refuses_a_run_without_the_artifact_in_one_line_naming_it(checkout, monkeypatch, capsys):
    before = (checkout / "tests" / "file-seconds.json").read_text(encoding="utf-8")
    monkeypatch.setattr(work_tickets, "run_gh", FakeCi([], {}))
    assert work_tickets.main(["file-seconds", "--worktree", str(checkout), "--run", "8"]) == 1
    error = capsys.readouterr().err.strip()
    assert len(error.splitlines()) == 1 and "run 8 has no artifact file-seconds" in error
    assert (checkout / "tests" / "file-seconds.json").read_text(encoding="utf-8") == before


def test_file_seconds_reads_an_artifact_the_host_downloaded(checkout, capsys):
    artifact = checkout / "artifact.json"
    artifact.write_text(json.dumps({"tests/test_b.py": 9.0}), encoding="utf-8")
    assert work_tickets.main(["file-seconds", "--worktree", str(checkout), "--artifact", str(artifact),
                              "--run", "12"]) == 0
    assert json.loads((checkout / "tests" / "file-seconds.json").read_text(encoding="utf-8")) == {
        "tests/test_a.py": 1.0, "tests/test_b.py": 9.0, "tests/test_kept.py": 4.0}
    assert "from run 12" in capsys.readouterr().out


def junit_report(path: Path, cases: list[tuple[str, float, str, float | None]], cpu: str | None = "Some CPU x2",
                 wall: float = 12.0) -> Path:
    """A JUnit report as tests/conftest.py writes se.xml: (test, seconds, worker, started) per case;
    `started` and `cpu` left out where None."""
    def case(test: str, seconds: float, worker: str, started: float | None) -> str:
        module, name = test.split("::")
        start = f'<property name="started" value="{started:.3f}"/>' if started is not None else ""
        return (f'<testcase classname="{module}" name="{name}" time="{seconds}"><properties>'
                f'<property name="setup_time" value="0.100"/><property name="worker" value="{worker}"/>'
                f'{start}</properties></testcase>')
    named = f'<property name="cpu" value="{cpu}"/>' if cpu else ""
    path.write_text(f'<testsuites><testsuite name="pytest" time="{wall}"><properties>'
                    f'<property name="workers" value="2"/>{named}</properties>'
                    + "".join(case(*item) for item in cases) + "</testsuite></testsuites>", encoding="utf-8")
    return path


def test_test_seconds_prints_each_runs_workers_and_the_median_of_the_slowest_tests(tmp_path, capsys):
    first = junit_report(tmp_path / "first.xml", [("tests.test_a::test_slow", 2.0, "gw0", 1.5),
                                                 ("tests.test_b::test_other", 1.0, "gw1", 1.6),
                                                 ("tests.test_c::test_some", 5.0, "gw1", 2.6)])
    second = junit_report(tmp_path / "second.xml", [("tests.test_a::test_slow", 4.0, "gw0", 0.5),
                                                   ("tests.test_b::test_other", 3.0, "gw1", 0.7),
                                                   ("tests.test_c::test_some", 7.0, "gw0", 4.5)])
    third = junit_report(tmp_path / "third.xml", [("tests.test_a::test_slow", 9.0, "gw0", None),
                                                 ("tests.test_b::test_other", 2.0, "gw1", None)],
                         cpu=None, wall=11.5)
    arguments = [item for path in (first, second, third) for item in ("--report", str(path))]
    assert work_tickets.main(["test-seconds", *arguments]) == 0
    assert capsys.readouterr().out.splitlines() == [
        "Test seconds of 3 runs:",
        f"  {first}: 12.0 s wall; 8.0 s test time / 2 workers; cpu Some CPU x2",
        "    gw0: first test at 1.5 s, busy 2.0 s, last done at 3.5 s",
        "    gw1: first test at 1.6 s, busy 6.0 s, last done at 7.6 s",
        f"  {second}: 12.0 s wall; 14.0 s test time / 2 workers; cpu Some CPU x2",
        "    gw0: first test at 0.5 s, busy 11.0 s, last done at 11.5 s",
        "    gw1: first test at 0.7 s, busy 3.0 s, last done at 3.7 s",
        f"  {third}: 11.5 s wall; 11.0 s test time / 2 workers; cpu not reported",
        "    gw0: busy 9.0 s",
        "    gw1: busy 2.0 s",
        "Slowest tests, median of 3 runs:",
        "  7.00 s (5.00-7.00 s, 2 of 3 runs) tests.test_c::test_some",  # even count: the slower middle
        "  4.00 s (2.00-9.00 s, 3 of 3 runs) tests.test_a::test_slow",
        "  2.00 s (1.00-3.00 s, 3 of 3 runs) tests.test_b::test_other",
    ]
    assert work_tickets.main(["test-seconds", *arguments, "--slowest", "1"]) == 0
    assert capsys.readouterr().out.splitlines()[-2:] == [
        "Slowest tests, median of 3 runs:", "  7.00 s (5.00-7.00 s, 2 of 3 runs) tests.test_c::test_some"]


class FakeReportsCi:
    """CI's runs as gh answers them: `runs` the passing pushes newest first (id, commit), `kept`
    the runs that kept test-reports, each run's report seconds its id."""

    def __init__(self, runs: list[tuple[int, str]], kept: set[str]) -> None:
        self.runs, self.kept, self.calls = runs, kept, []

    def __call__(self, root: Path, arguments: list[str]) -> str:
        self.calls.append(arguments)
        if arguments[:2] == ["run", "list"]:
            return json.dumps([{"databaseId": run, "headSha": sha} for run, sha in self.runs])
        if arguments[0] == "api":
            run = arguments[1].split("/")[-2]
            kept = [{"name": "test-reports", "expired": False}] if run in self.kept else []
            return json.dumps({"artifacts": [{"name": "file-seconds", "expired": False}, *kept]})
        if arguments[:2] == ["run", "download"]:
            assert arguments[arguments.index("--name") + 1] == "test-reports"
            directory = Path(arguments[arguments.index("--dir") + 1])
            junit_report(directory / "se.xml", [("tests.test_a::test_slow", float(arguments[2]), "gw0", 0.5)])
            return ""
        raise AssertionError(f"unexpected gh {arguments}")


def test_test_seconds_reads_the_newest_pushes_that_kept_test_reports(checkout, monkeypatch, capsys):
    runs = [(run, f"abc{run}def" + "0" * 32) for run in (17, 16, 15, 14, 13, 12, 11)]
    ci = FakeReportsCi(runs, {"16", "14", "13", "12"})
    monkeypatch.setattr(work_tickets, "run_gh", ci)
    assert work_tickets.main(["test-seconds", "--worktree", str(checkout), "--runs", "3"]) == 0
    out = capsys.readouterr().out
    assert out.splitlines()[0] == "Test seconds of 3 runs:"
    for run in (16, 14, 13):
        assert f"  run {run} (commit abc{run}de): 12.0 s wall; {run}.0 s test time / 1 workers" in out
    assert "run 12" not in out and "run 17" not in out and "run 15" not in out
    assert "  14.00 s (13.00-16.00 s, 3 of 3 runs) tests.test_a::test_slow" in out
    listed = ci.calls[0]
    assert listed[:2] == ["run", "list"] and listed[listed.index("--event") + 1] == "push"
    assert listed[listed.index("--branch") + 1] == "main" and listed[listed.index("--status") + 1] == "success"
    assert "headSha" in listed[listed.index("--json") + 1]
    assert [call[2] for call in ci.calls if call[:2] == ["run", "download"]] == ["16", "14", "13"]


def test_test_seconds_refuses_a_run_without_the_artifact_in_one_line_naming_it(checkout, monkeypatch, capsys):
    ci = FakeReportsCi([], {"9"})
    monkeypatch.setattr(work_tickets, "run_gh", ci)
    assert work_tickets.main(["test-seconds", "--worktree", str(checkout), "--run", "9", "--run", "8"]) == 1
    captured = capsys.readouterr()
    error = captured.err.strip()
    assert len(error.splitlines()) == 1 and "run 8 has no artifact test-reports" in error
    assert captured.out == "" and not [call for call in ci.calls if call[:2] == ["run", "download"]]

    monkeypatch.setattr(work_tickets, "run_gh", FakeReportsCi([(5, "a" * 40)], set()))
    assert work_tickets.main(["test-seconds", "--worktree", str(checkout)]) == 1
    error = capsys.readouterr().err.strip()
    assert len(error.splitlines()) == 1 and "--run" in error and "--report" in error


def test_record_file_seconds_without_a_path_is_refused_naming_the_refresh_from_ci(tmp_path):
    before = conftest.FILE_SECONDS_TABLE.read_bytes()
    with pytest.raises(pytest.UsageError) as refused:
        conftest.order_by_file_seconds(config(tmp_path, record=""))
    assert conftest.RECORD_COMMAND in str(refused.value) and "PowerShell" in str(refused.value)
    assert conftest.RECORD_COMMAND == "uv run python scripts/work_tickets.py file-seconds"
    assert conftest.FILE_SECONDS_TABLE.read_bytes() == before


def test_drift_names_a_file_more_than_5_s_and_more_than_half_over_the_table_and_no_other():
    table = {"far.py": 4.0, "slow.py": 20.0, "near.py": 4.0, "new.py": 0.0, "gone.py": 9.0}
    run = {"far.py": 9.5, "slow.py": 29.0, "near.py": 8.9, "unknown.py": 50.0, "new.py": 5.1}
    # far: 5.5 s over and 138 % over; slow: 9 s over but 45 %; near: 4.9 s over; unknown: no entry.
    assert conftest.drift_lines(run, table) == [
        "file seconds: far.py took 9.5 s here, the table says 4.0 s; refresh it with " + conftest.RECORD_COMMAND,
        "file seconds: new.py took 5.1 s here, the table says 0.0 s; refresh it with " + conftest.RECORD_COMMAND,
    ]
    assert conftest.drift_lines({"a.py": 1.0}, {"a.py": 1.0}) == []


def test_a_run_that_writes_a_table_names_a_file_that_drifted_and_one_that_writes_none_names_none(tmp_path):
    table = tmp_path / "table.json"
    table.write_text(json.dumps({QUICK[0]: 0.5, QUICK[1]: 60.0}), encoding="utf-8")
    for record, named in ((str(tmp_path / "out.json"), True), (None, False)):
        plugin = conftest.FileSeconds(config(tmp_path, table, record=record))
        ran(plugin, {QUICK[0]: 6.0, QUICK[1]: 0.2})  # the first file 5.5 s over its entry
        lines = [line for line in plugin.summary.splitlines() if " took " in line]
        assert len(lines) == int(named), plugin.summary
        if named:
            assert lines[0] == (f"file seconds: {QUICK[0]} took 6.0 s here, the table says 0.5 s; refresh it with "
                                f"{conftest.RECORD_COMMAND}")
