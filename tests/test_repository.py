"""The suite's own rules, so it behaves on GitHub's runner as it does locally: no test starts with
a runner's variable set (tests/conftest.py), each runs in an empty home of its own, and its door
refuses real git outside the contract suite. The checks of the repository, its hygiene, are
`se hygiene` (components/checks), whose Go tests hold each check to a fixture.
"""

from __future__ import annotations

import os
from pathlib import Path

import git_door
import fake_git
import pytest
from conftest import (MACHINE_HOME, REAL_GIT, XDG_VARIABLES, RefusedGit, door_backend, door_variable,
                      machine_caches, runner_variables, use_machine_home)

ROOT = Path(__file__).resolve().parents[1]


class Item:
    """What tests/conftest.py's door_backend reads of a collected test."""

    def __init__(self, path: Path) -> None:
        self.path, self.nodeid = path, f"{path.relative_to(ROOT).as_posix()}::test_example"


def test_a_test_reaching_real_git_through_the_door_fails_outside_the_contract_suite(tmp_path: Path) -> None:
    outside = door_backend(Item(ROOT / "tests" / "test_example.py"))
    assert isinstance(outside, RefusedGit)
    with git_door.use(outside), pytest.raises(pytest.fail.Exception) as refused:
        fake_git.init(tmp_path / "repo", "-b", "main")
    assert "tests/test_example.py::test_example ran real git (git init -q -b main" in str(refused.value)
    assert "fake_git_door" in str(refused.value) and not (tmp_path / "repo").exists()
    with git_door.use(outside), pytest.raises(pytest.fail.Exception):
        git_door.popen("fast-export", "--all", root=tmp_path)
    assert isinstance(door_backend(Item(ROOT / "tests" / "test_git_door.py")), git_door.RealGit)
    # A child process the test starts is told the same: refused outside the contract suite.
    assert door_variable(Item(ROOT / "tests" / "test_example.py")) == "refused"
    assert door_variable(Item(ROOT / "tests" / "test_git_door.py")) == "real"


def test_only_the_contract_suite_is_allowed_real_git_and_says_why() -> None:
    assert list(REAL_GIT) == ["tests/test_git_door.py"] and (ROOT / "tests" / "test_git_door.py").is_file()
    assert all(reason.strip() for reason in REAL_GIT.values())


def test_no_test_starts_with_a_runner_variable() -> None:
    assert runner_variables(os.environ) == []


def test_the_runner_variables_are_ci_se_cloud_agent_and_every_github_variable() -> None:
    environment = {"CI": "true", "SE_CLOUD_AGENT": "a", "GITHUB_ACTIONS": "true", "GITHUB_SHA": "1",
                   "PATH": "/bin", "SE_METRICS": "x", "CIRCLE": "y"}
    assert runner_variables(environment) == ["CI", "SE_CLOUD_AGENT", "GITHUB_ACTIONS", "GITHUB_SHA"]


def test_a_test_that_needs_a_runner_variable_sets_it_itself(monkeypatch) -> None:
    monkeypatch.setenv("GITHUB_ACTIONS", "true")
    assert runner_variables(os.environ) == ["GITHUB_ACTIONS"]


def test_each_test_runs_in_an_empty_home_of_its_own_that_reads_no_git_configuration(own_home) -> None:
    assert Path.home() == own_home and os.environ["HOME"] == os.environ["USERPROFILE"] == str(own_home)
    if os.name == "nt":
        assert os.environ["APPDATA"] == str(own_home / "AppData" / "Roaming")
        assert os.environ["LOCALAPPDATA"] == str(own_home / "AppData" / "Local")
        assert sorted(path.name for path in (own_home / "AppData").iterdir()) == ["Local", "Roaming"]
        assert not list((own_home / "AppData" / "Local").iterdir())
        assert not list((own_home / "AppData" / "Roaming").iterdir())
        assert [path.name for path in own_home.iterdir()] == ["AppData"]
    else:
        assert list(own_home.iterdir()) == []
    assert own_home != Path(MACHINE_HOME["HOME"] or "/")
    assert [name for name in XDG_VARIABLES if name in os.environ] == []
    assert "GIT_CONFIG_GLOBAL" not in os.environ and os.environ["GIT_CONFIG_NOSYSTEM"] == "1"
    (own_home / ".se").mkdir()  # what a test writes under ~ is its own: the next test's home is empty


def test_the_next_test_finds_nothing_the_last_one_wrote_under_its_home(own_home) -> None:
    assert not (Path.home() / ".se").exists()


def test_obs_setup_restores_the_machines_windows_app_data(monkeypatch) -> None:
    for name in ("APPDATA", "LOCALAPPDATA"):
        monkeypatch.setenv(name, "isolated")
    use_machine_home(monkeypatch)
    for name in ("APPDATA", "LOCALAPPDATA"):
        assert os.environ.get(name) == MACHINE_HOME[name]


def test_the_machine_caches_are_where_each_tool_finds_them_without_its_variable() -> None:
    def at(*paths: str) -> tuple[str, ...]:
        return tuple(str(Path(path)) for path in paths)

    def found(environ: dict[str, str], platform: str, *names: str) -> tuple[str, ...]:
        caches = machine_caches(environ, platform)
        return tuple(caches[name] for name in names)

    every = ("UV_CACHE_DIR", "UV_PYTHON_INSTALL_DIR", "GOCACHE", "GOPATH", "GOMODCACHE", "npm_config_cache",
             "PLAYWRIGHT_BROWSERS_PATH")
    assert list(machine_caches({"HOME": "/u/alice"}, "linux")) == list(every)
    assert found({"HOME": "/u/alice"}, "linux", *every) == at(
        "/u/alice/.cache/uv", "/u/alice/.local/share/uv/python", "/u/alice/.cache/go-build", "/u/alice/go",
        "/u/alice/go/pkg/mod", "/u/alice/.npm", "/u/alice/.cache/ms-playwright")
    xdg = {"HOME": "/u/alice", "XDG_CACHE_HOME": "/c", "XDG_DATA_HOME": "/d", "GOPATH": "/g"}
    assert found(xdg, "linux", "UV_CACHE_DIR", "UV_PYTHON_INSTALL_DIR", "GOCACHE", "GOPATH", "GOMODCACHE") == (
        *at("/c/uv", "/d/uv/python", "/c/go-build"), "/g", *at("/g/pkg/mod"))
    assert found({"HOME": "/u/alice"}, "darwin", "UV_CACHE_DIR", "GOCACHE", "PLAYWRIGHT_BROWSERS_PATH") == at(
        "/u/alice/.cache/uv", "/u/alice/Library/Caches/go-build", "/u/alice/Library/Caches/ms-playwright")
    windows = {"USERPROFILE": "/u/alice", "LOCALAPPDATA": "/l", "APPDATA": "/r"}
    assert found(windows, "win32", *every) == at(
        "/l/uv/cache", "/r/uv/data/python", "/l/go-build", "/u/alice/go", "/u/alice/go/pkg/mod", "/l/npm-cache",
        "/l/ms-playwright")
