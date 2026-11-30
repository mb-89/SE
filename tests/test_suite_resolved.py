# se:template se/python-test 1.0.0
"""Every suite run resolves its dependencies again, and its verdict is keyed by what it resolved
(docs/modules.md "The lock"): se.lock and uv.lock are ignored local caches no repository commits,
so a dependency that moved on the same tree finds no verdict, and a failed run names each one that
moved since the integration branch's last passing run. The checkout is test_push_guard's: a clone
of a bare origin on main, its git the door's fake, its suite passing where verdict.txt says pass."""

from __future__ import annotations

from pathlib import Path

import pytest
import fake_processes as fake_processes_module

from test_push_guard import INTERPRETER, checkout, commit, git, run_suite, verdicts, work_tickets  # noqa: F401


def with_caches(root: Path, pytest_version: str) -> None:
    """The ignored local caches a suite run resolves (docs/modules.md "The lock"): uv.lock holding
    pytest at `pytest_version`, se.lock holding one component."""
    (root / ".gitignore").write_text("se.lock\nuv.lock\n", encoding="utf-8")
    (root / "uv.lock").write_text(f'version = 1\n\n[[package]]\nname = "pytest"\nversion = "{pytest_version}"\n',
                                  encoding="utf-8")
    (root / "se.lock").write_text(f'[components.lib]\nversion = "1.3.0"\nref = "{"a" * 40}"\n', encoding="utf-8")


def test_a_changed_resolved_version_on_the_same_tree_finds_no_verdict(checkout, capsys):
    """The suite's verdict is keyed by the versions it resolved beside the tree hash: a dependency
    that moved on the same tree invalidates it (docs/modules.md "The lock")."""
    with_caches(checkout, "9.2.0")
    head = commit(checkout)
    verdicts.record(checkout, "public-check", head, True)
    run_suite(checkout)
    tree = git(checkout, "rev-parse", "HEAD^{tree}")
    resolved = verdicts.resolved_versions(checkout)
    assert resolved == {"component lib": "1.3.0", "python pytest": "9.2.0"}
    assert verdicts.verdict(checkout, "suite", tree, resolved)["resolved"] == resolved
    assert work_tickets.tree_refusals(checkout, head) == []
    with_caches(checkout, "9.3.0")
    assert verdicts.verdict(checkout, "suite", tree, verdicts.resolved_versions(checkout)) is None
    refused = work_tickets.tree_refusals(checkout, head)
    assert len(refused) == 1 and "suite: no verdict is recorded" in refused[0]
    assert "with the versions the local caches resolve now" in refused[0]


def test_a_failed_suite_names_each_dependency_that_moved_since_the_integration_branchs_last_pass(
        checkout, capsys):
    with_caches(checkout, "9.2.0")
    commit(checkout)
    run_suite(checkout)
    git(checkout, "push", "-q", "origin", "main")
    with_caches(checkout, "9.3.0")
    commit(checkout, "fail", text="broken")
    capsys.readouterr()
    run_suite(checkout)
    out = capsys.readouterr().out
    passed = git(checkout, "rev-parse", "HEAD~1")
    assert f"Dependencies moved since the last passing suite on origin/main (commit {passed[:12]}):" in out
    assert "  python pytest: 9.2.0 -> 9.3.0" in out
    assert "component lib" not in out


def test_a_failed_suite_without_a_pass_on_the_integration_branch_says_so(checkout, capsys):
    with_caches(checkout, "9.2.0")
    commit(checkout, "fail")
    run_suite(checkout)
    assert ("Dependencies: no passing suite on origin/main is recorded here to compare the resolved "
            "versions with") in capsys.readouterr().out


def test_the_suite_resolves_its_components_fresh_and_its_python_packages_first(checkout, fake_processes,
                                                                                  monkeypatch):
    """Every suite run resolves again before its setup: se.toml's components at the newest release
    each range admits (sync --fresh), a pyproject.toml's packages by `uv lock --upgrade`."""
    se_modules = work_tickets.sibling("se_modules")
    placed: list[bool] = []
    monkeypatch.setattr(se_modules, "load_manifest", lambda root: ["lib"])
    monkeypatch.setattr(se_modules, "place_tree", lambda root, local, fresh=False: placed.append(fresh) or ([], []))
    fake_processes.on("uv", lambda call: fake_processes_module.Answer(0))
    (checkout / "pyproject.toml").write_text("[project]\nname = \"app\"\n", encoding="utf-8")
    commit(checkout)
    run_suite(checkout)
    assert placed == [True]
    assert [call.words for call in fake_processes.calls if call.words[0] == "uv"] == [["uv", "lock", "--upgrade"]]


def test_a_failed_resolution_refuses_the_suite_before_it_runs(checkout, fake_processes):
    fake_processes.on("uv", lambda call: fake_processes_module.Answer(1, "", "no solution for pytest>=99\n"))
    (checkout / "pyproject.toml").write_text("[project]\nname = \"app\"\n", encoding="utf-8")
    commit(checkout)
    with pytest.raises(work_tickets.QueueError, match=r"(?s)Resolving the Python packages failed .*no solution"):
        work_tickets.run_suite(checkout)
    assert not [call for call in fake_processes.calls if call.words[0] == INTERPRETER.name]


def test_a_suite_verdict_taken_from_ci_is_keyed_by_the_versions_resolved_here(checkout, monkeypatch):
    """The landing takes CI's pass of its tree instead of running the suite (work_tickets.py
    `taken_verdict`): it resolves first and records the verdict under those versions, so the push's
    acceptance, which reads the caches, finds it (the refusal of a landing, SE#2148)."""
    with_caches(checkout, "9.2.0")
    head = commit(checkout)
    verdicts.record(checkout, "public-check", head, True)
    reuse = work_tickets.sibling("ci_reuse")
    passed = type("Decision", (), {"suite": "reused", "result": "success", "source": "run 1", "why": "passed"})
    monkeypatch.setattr(reuse, "earlier_result", lambda *arguments: passed)
    monkeypatch.setattr(work_tickets, "GitHub", lambda root, remote: type(
        "Door", (), {"check_workflow_runs": lambda self, sha: [], "run_jobs": lambda self, run: []})())
    resolved: list[Path] = []
    monkeypatch.setattr(work_tickets, "resolve_dependencies", lambda root: resolved.append(root))
    assert work_tickets.taken_verdict(checkout, "origin", head).startswith("not run here")
    assert resolved == [checkout]
    assert work_tickets.tree_refusals(checkout, head) == []
