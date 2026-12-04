# se:template se/python-test 1.0.0
"""The battery's progress log and resuming (scripts/battery.py, tests/battery_log.py)."""

from __future__ import annotations

import json
import os
import types
from pathlib import Path

import battery
import battery_log
import impact_selection

TESTS = Path(__file__).resolve().parent


def test_go_events_log_each_package_and_print_what_plain_go_test_prints(tmp_path):
    lines = []
    log = battery.Log(tmp_path / "log", clock=iter(range(100)).__next__)
    log.line = lines.append
    run = battery.GoRun(log)
    events = [
        {"Action": "start", "Package": "m/a"},
        {"Action": "run", "Package": "m/a", "Test": "TestA"},
        {"Action": "output", "Package": "m/a", "Test": "TestA", "Output": "=== RUN   TestA\n"},
        {"Action": "output", "Package": "m/a", "Output": "ok  \tm/a\t0.5s\n"},
        {"Action": "pass", "Package": "m/a", "Elapsed": 0.5},
        {"Action": "start", "Package": "m/b"},
        {"Action": "output", "Package": "m/b", "Test": "TestB", "Output": "--- FAIL: TestB (0.00s)\n"},
        {"Action": "output", "Package": "m/b", "Output": "FAIL\tm/b\t2.0s\n"},
        {"Action": "fail", "Package": "m/b", "Elapsed": 2.0},
    ]
    run.feed("# m/c\nbuild failed")
    for event in events:
        run.feed(json.dumps(event))

    assert run.verdicts == {"m/a": "pass", "m/b": "fail"}
    assert run.text == ["# m/c\nbuild failed", "ok  \tm/a\t0.5s", "--- FAIL: TestB (0.00s)",
                        "FAIL\tm/b\t2.0s"]
    assert lines == ["GO START m/a", "GO END   m/a 0.5s pass", "GO START m/b", "GO END   m/b 2.0s fail"]
    assert run.durations() == ["       2.0 m/b", "       0.5 m/a"]


def test_the_follower_shows_each_piece_as_it_ends_with_its_time_and_count(tmp_path):
    path = tmp_path / "suite.log"
    path.write_text("suite +     0.0s SUITE START in /checkout\nsuite +     0.1s CHECK START layout\n",
                    encoding="utf-8")
    shown = []
    follower = battery.Follower(path, shown.append, clock=iter([0.0, 3.0, 9.0, 12.0]).__next__)
    follower.read()
    with open(path, "a", encoding="utf-8") as log:
        log.write("suite +     1.4s CHECK END   layout 1.3s passed\n12:00:01 +   2.0s END   tests/test_a.py 2.0s "
                  "passed | 1/2 files\n12:00:02 +   2.1s END   tests/test_b.py 0.1s pa")
    follower.read()
    with open(path, "a", encoding="utf-8") as log:
        log.write("ssed | 2/2 files\nsuite +     9.0s GO END   se/a 0.4s pass\n")
    follower.read()

    assert shown == [
        "suite: 3 s, 0 done | suite +     0.0s SUITE START in /checkout",
        "suite: 9 s, 1 done | suite +     1.4s CHECK END   layout 1.3s passed",
        "suite: 9 s, 2 done | 12:00:01 +   2.0s END   tests/test_a.py 2.0s passed | 1/2 files",
        "suite: 12 s, 3 done | 12:00:02 +   2.1s END   tests/test_b.py 0.1s passed | 2/2 files",
        "suite: 12 s, 4 done | suite +     9.0s GO END   se/a 0.4s pass",
    ]


def test_follower_reports_an_unreadable_log(tmp_path):
    path = tmp_path / "missing.log"
    shown = []
    follower = battery.Follower(path, shown.append, clock=lambda: 0.0)
    follower.read()
    follower.read()
    assert len(shown) == 1 and "cannot read suite progress log" in shown[0] and str(path) in shown[0]
    path.write_text("suite + 1s CHECK END layout 1s passed\n", encoding="utf-8")
    follower.read()
    assert len(shown) == 2 and "1 done" in shown[1]


def test_a_file_split_across_workers_ends_only_after_every_test(tmp_path, monkeypatch):
    monkeypatch.delenv(battery.KEYS_VARIABLE, raising=False)
    log = battery_log.Log(tmp_path / "progress.log", fresh=True)
    progress = battery_log.Progress(tmp_path, log)
    progress.count(["test_contract.py::test_a", "test_contract.py::test_b"])
    for name, worker in (("a", "gw0"), ("b", "gw1")):
        report = types.SimpleNamespace(nodeid=f"test_contract.py::test_{name}", when="teardown",
                                       node=types.SimpleNamespace(gateway=types.SimpleNamespace(id=worker)),
                                       duration=1.0, failed=False)
        progress.pytest_runtest_logreport(report)
        if name == "a":
            assert progress.ended == 0
    log.file.close()
    text = (tmp_path / "progress.log").read_text(encoding="utf-8")
    assert text.count("END   test_contract.py") == 1
    assert "passed on gw0,gw1;" in text


def keys_of(root: Path) -> dict[str, str]:
    files = sorted(path.relative_to(root).as_posix() for path in root.rglob("*") if path.is_file())
    sources = {path: impact_selection.python_source(path, (root / path).read_text(encoding="utf-8"))
               for path in files if path.endswith(".py")}
    return battery.python_keys(root, files, sources, impact_selection.Rules(), impact_selection)


def test_a_test_files_key_moves_with_what_it_reaches_and_only_that(tmp_path):
    for path, text in {
        "scripts/used.py": "TABLE = 'tables/used.toml'\n",
        "scripts/other.py": "X = 1\n",
        "tables/used.toml": "a = 1\n",
        "tables/other.toml": "b = 1\n",
        "tests/test_used.py": "import used\n",
    }.items():
        (tmp_path / path).parent.mkdir(parents=True, exist_ok=True)
        (tmp_path / path).write_text(text, encoding="utf-8")
    before = keys_of(tmp_path)["tests/test_used.py"]

    (tmp_path / "scripts/other.py").write_text("X = 2\n", encoding="utf-8")
    (tmp_path / "tables/other.toml").write_text("b = 2\n", encoding="utf-8")
    assert keys_of(tmp_path)["tests/test_used.py"] == before

    (tmp_path / "tables/used.toml").write_text("a = 2\n", encoding="utf-8")
    named = keys_of(tmp_path)["tests/test_used.py"]
    assert named != before

    (tmp_path / "scripts/used.py").write_text("TABLE = 'tables/used.toml'\nY = 1\n", encoding="utf-8")
    assert keys_of(tmp_path)["tests/test_used.py"] != named


CONFTEST = f"""
import sys
sys.path[:0] = [{str(TESTS)!r}, {str(TESTS.parent / 'scripts')!r}]
import battery_log

def pytest_configure(config):
    battery_log.open_log(config, config.rootpath)

def pytest_collection_modifyitems(config, items):
    battery_log.deselect(config, items)
"""


def test_a_rerun_skips_the_files_that_passed_on_unchanged_inputs_and_runs_the_rest(pytester, monkeypatch):
    monkeypatch.setattr(battery_log, "log", battery_log.log)  # the inner runs open their own
    pytester.makeconftest(CONFTEST)
    pytester.makepyfile(test_good="def test_good():\n    pass\n",
                        test_bad="def test_bad():\n    assert False\n")
    keys = pytester.path / "keys.json"
    keys.write_text(json.dumps({"keys": {"test_good.py": "k1", "test_bad.py": "k2"}, "resume": True}))
    log = pytester.path / "run.log"

    def run():  # as `work_tickets.py suite` starts each run: the variables set anew
        monkeypatch.setenv(battery.KEYS_VARIABLE, str(keys))
        monkeypatch.setenv(battery.LOG_VARIABLE, str(log))
        return pytester.runpytest_inprocess("-p", "no:xdist", "-p", "no:cacheprovider")

    run().assert_outcomes(passed=1, failed=1)
    # the run took them out of its environment: a pytest a test starts writes nothing of this run's
    assert battery.KEYS_VARIABLE not in os.environ and battery.LOG_VARIABLE not in os.environ
    verdicts = json.loads((pytester.path / battery.VERDICTS).read_text())
    assert verdicts["test_good.py"]["verdict"] == "passed" and verdicts["test_bad.py"]["verdict"] == "failed"
    text = log.read_text()
    assert "END   test_good.py" in text and "DURATIONS pytest, 2 files" in text

    rerun = run()
    rerun.assert_outcomes(failed=1, deselected=1)
    assert "RESUME skips 1 test files" in log.read_text()

    pytester.makepyfile(test_bad="def test_bad():\n    pass\n")
    keys.write_text(json.dumps({"keys": {"test_good.py": "k1", "test_bad.py": "k3"}, "resume": True}))
    run().assert_outcomes(passed=1, deselected=1)
    keys.write_text(json.dumps({"keys": {"test_good.py": "k1", "test_bad.py": "k3"}, "resume": True}))
    assert run().ret == 0
