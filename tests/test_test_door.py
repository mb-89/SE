# se:template se/python-test 1.0.0
"""The runner's dead-man switch and the suite's scoped opening."""

import json
import os
from pathlib import Path

import pytest

import conftest
import work_tickets


@pytest.mark.parametrize("named", ["", "other", "missing"])
def test_pytest_stops_before_setup_without_its_checkout(monkeypatch, tmp_path, named):
    monkeypatch.delenv("GITHUB_ACTIONS", raising=False)
    monkeypatch.setenv("SE_TEST_DOOR", str(tmp_path / named) if named else "")
    if named == "other":
        (tmp_path / named).mkdir()
    with pytest.raises(pytest.exit.Exception, match="work_tickets.py suite") as stopped:
        conftest.require_test_door()
    assert stopped.value.returncode == 2


def test_pytest_accepts_the_open_checkout_and_ci(monkeypatch, tmp_path):
    monkeypatch.delenv("GITHUB_ACTIONS", raising=False)
    monkeypatch.setenv("SE_TEST_DOOR", str(conftest.ROOT))
    conftest.require_test_door()
    monkeypatch.setenv("SE_TEST_DOOR", os.pathsep.join([str(tmp_path), str(conftest.ROOT)]))
    conftest.require_test_door()
    monkeypatch.delenv("SE_TEST_DOOR")
    monkeypatch.setenv("GITHUB_ACTIONS", "true")
    conftest.require_test_door()


@pytest.mark.parametrize("previous", [None, "previous checkout"])
@pytest.mark.parametrize("focused", [False, True])
def test_battery_opens_only_its_checkout_and_restores_on_failure(
        tmp_path, monkeypatch, fake_git_door, previous, focused):
    if previous is None:
        monkeypatch.delenv("SE_TEST_DOOR", raising=False)
    else:
        monkeypatch.setenv("SE_TEST_DOOR", previous)
    monkeypatch.setattr(work_tickets, "python_test_keys", lambda *args: {"test.py": "key"})
    with pytest.raises(RuntimeError, match="runner failed"):
        with work_tickets.battery_run(tmp_path, False, [], focused=focused):
            *outer, own = os.environ["SE_TEST_DOOR"].split(os.pathsep)
            assert Path(own).samefile(tmp_path)
            assert outer == ([previous] if previous else [])  # a nested suite keeps the outer door open
            keys = json.loads(Path(os.environ["SE_BATTERY_KEYS"]).read_text(encoding="utf-8"))
            assert keys == {"keys": {} if focused else {"test.py": "key"}, "resume": not focused}
            raise RuntimeError("runner failed")
    assert os.environ.get("SE_TEST_DOOR") == previous
