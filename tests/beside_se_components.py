"""SE's components against the real core, the suite beside se.toml `[tests.beside.se-components]`
(docs/start.md "Commands as components"): where the `se` binary serves a checkout with SE's wiring,
`se status` lists SE's four Python command groups placed and attached beside its Go components
(fleet, github, origin, retro-due, template) in process, an interactive command answers through the core as it
answers directly, and once the core has stopped it runs directly again; the Stop hook (docs/fleet.md "Stop
hook") answers through the delivery component as stop-check answers directly.

It builds the `se` binary (kern's core plus SE's Go components, components/cmd/se), so it runs beside
the suite, after kern's tests have warmed Go's build cache, not in it (its file name keeps the suite
from collecting it): docs/tests.md "Test budget".
"""

from __future__ import annotations

import json
import os
import shutil
import subprocess
import tomllib
import sys
import time
from pathlib import Path

import pytest

import child_environment
import fake_git
import git_door
import go_door
import work_tickets

ROOT = Path(__file__).resolve().parents[1]

# A suite beside the suite runs the real programs it holds to their contract (scripts/spawn_guard.py).
pytestmark = pytest.mark.spawns("contract: the real se binary, built from kern and SE's Go components, serving "
                                "a checkout, beside the suite")
# SE's instances as its wiring.toml names them: the Python command groups, each placed by its
# command, and the Go components in the se binary (components/README.md), which have none.
INSTANCES = tomllib.loads((ROOT / "wiring.toml").read_text(encoding="utf-8"))["instances"]
GROUPS = sorted(name for name, instance in INSTANCES.items() if "command" in instance)
GO = sorted(name for name, instance in INSTANCES.items() if "command" not in instance)


def run(*args: str, cwd: Path, env: dict[str, str] | None = None) -> subprocess.CompletedProcess:
    return subprocess.run(list(args), cwd=cwd, capture_output=True, text=True, timeout=120,
                          env=child_environment.environment({"UV_SYSTEM_CERTS": "1", **(env or {})}))


def unsigned_gh(folder: Path) -> None:
    """A `gh` in `folder` that is not signed in: every call fails. On Windows a `.cmd`, the name
    PATH finds there, so the stub shadows a signed-in gh instead of being passed over."""
    gh = folder / ("gh.cmd" if os.name == "nt" else "gh")
    gh.write_text("exit 1\n" if os.name == "nt" else "#!/bin/sh\nexit 1\n", encoding="utf-8")
    gh.chmod(0o755)


@pytest.fixture
def checkout(tmp_path: Path, shared_fake_git) -> Path:
    """A checkout of its own for the core, SE's components, scripts and SDK linked into it, so the
    core's files and its lease never touch this checkout's own kern. It is a git repository so
    the origin component reads its refs (the bare core refuses a wiring with a component it lacks;
    the se binary carries fleet, github, origin, retro-due and template): the fake the test shares with the
    core it starts (`shared_fake_git`)."""
    root = tmp_path / "se"
    fake_git.init(root, "-b", "main")
    for part in ("components", "scripts", ".se/modules/kern"):  # kern: the clone se.toml pins
        (root / part).parent.mkdir(parents=True, exist_ok=True)
        work_tickets.share_folder(ROOT / part, root / part)  # a junction where Windows links none
    (root / "wiring.toml").write_bytes((ROOT / "wiring.toml").read_bytes())
    return root


def test_kern_lists_ses_components_and_a_command_answers_through_it_and_without_it(
        checkout: Path, tmp_path: Path, se_binary: Path) -> None:
    kern = se_binary
    queue = tmp_path / "queue"
    (queue / ".git").mkdir(parents=True)
    script = str(checkout / "scripts" / "work_tickets.py")
    command = [sys.executable, script, "status", "--worktree", str(queue)]
    assert run(sys.executable, script, "init", "--worktree", str(queue), cwd=checkout,
               env={"SE_KERN": "off"}).returncode == 0
    direct = run(*command, cwd=checkout, env={"SE_KERN": "off"})
    refused = run(*command[:-1], str(tmp_path / "none"), cwd=checkout, env={"SE_KERN": "off"})
    assert (direct.returncode, refused.returncode) == (0, 1) and "Initialized: yes" in direct.stdout

    started = run(str(kern), "start", "--root", str(checkout), cwd=checkout)
    assert started.returncode == 0, started.stderr
    try:
        assert run(str(kern), "status", "--root", str(checkout), "--wait", "5s",
                   cwd=checkout).returncode == 0
        # SE_KERN=on refuses the direct path: these answers came through kern.
        through = run(*command, cwd=checkout, env={"SE_KERN": "on"})
        assert (through.returncode, through.stdout) == (0, direct.stdout), through.stderr
        through_refused = run(*command[:-1], str(tmp_path / "none"), cwd=checkout,
                              env={"SE_KERN": "on"})
        assert (through_refused.returncode, through_refused.stdout, through_refused.stderr) == (
            1, refused.stdout, refused.stderr)
        # The Go components run in process, so attached with the core; the calls above reached
        # the tickets component, whose attach kern's health names a moment later, as kern tells
        # no attach as an event: its status is asked again, each answer the next ask's start.
        deadline = time.monotonic() + 30  # a failure bound
        while True:
            status = run(str(kern), "status", "--root", str(checkout), "--json", cwd=checkout)
            health = json.loads(status.stdout)["health"]
            if {"tickets", *GO} <= set(health["attached"] or []) or time.monotonic() > deadline:
                break
        # The Python groups placed beside the Go components in the se binary.
        assert sorted(health["instances"]) == sorted(GROUPS + GO)
        assert {"tickets", *GO} <= set(health["attached"]) <= set(GROUPS + GO)
        # The github instance names the backend it chose at start.
        assert health["backends"].get("github") in ("relay", "token")
    finally:
        run(str(kern), "stop", "--root", str(checkout), cwd=checkout)

    after = run(*command, cwd=checkout, env={"SE_KERN": ""})
    assert (after.returncode, after.stdout) == (0, direct.stdout)


def worker_checkout(root: Path) -> Path:
    """A worker's checkout on its branch, its ticket queue for a work issue."""
    root.mkdir(parents=True)
    fake_git.init(root, "-b", "main")
    for args in (("config", "user.name", "Worker test"),
                 ("config", "user.email", "worker-test@example.invalid"), ("commit", "-q",
                 "--allow-empty", "-m", "baseline"), ("checkout", "-q", "-b", "feat/example-20261113")):
        assert git_door.run(*args, root=root).returncode == 0
    (root / ".se" / "work").mkdir(parents=True)
    (root / ".se" / "work" / "body-read.json").write_text('{"sha256": "0"}\n', encoding="utf-8")
    return root


def test_a_stop_answers_through_the_delivery_component_as_stop_check_answers_directly(
        checkout: Path, tmp_path: Path, se_binary: Path) -> None:
    kern = se_binary
    worker = worker_checkout(tmp_path / "worker")
    no_gh = tmp_path / "no-gh"  # gh refuses to sign in on both paths: they judge by the answer file
    no_gh.mkdir()
    unsigned_gh(no_gh)
    # The machine's se is the tree's, on PATH as an installed one is: the delivery component's
    # stop-check routes to it (scripts/go_door.py `route`) rather than building se for each call,
    # which on Windows takes longer than the hook waits.
    env = {"PATH": os.pathsep.join([str(no_gh), str(kern.parent), os.environ["PATH"]])}
    bare = tmp_path / "bare"  # a project whose session start named no kern
    (bare / ".git").mkdir(parents=True)
    # The hook as scripts/se_hook.sh hands it over, with no shell: the binary's session-hook. Its
    # scripts as the link resolves, as Python names them: Go's EvalSymlinks follows a symbolic link
    # but not the junction that stands for one on Windows.
    hook = [str(kern), "session-hook", "Stop", "--scripts", str((checkout / "scripts").resolve())]
    event = json.dumps({"session_id": "s1", "hook_event_name": "Stop", "cwd": str(worker),
                        "stop_hook_active": False})

    def stop(project: Path) -> tuple[str, float]:
        (worker / ".se" / "work" / "stop-refusals.json").unlink(missing_ok=True)
        began = time.perf_counter()
        said = subprocess.run(hook, input=event, capture_output=True, text=True, timeout=60,
                              env=child_environment.environment({**env, "CLAUDE_PROJECT_DIR": str(project)}))
        took = time.perf_counter() - began
        assert said.returncode == 0, said.stderr
        return said.stdout, took

    started = run(str(kern), "start", "--root", str(checkout), cwd=checkout, env=env)
    assert started.returncode == 0, started.stderr
    go_door.session_file(checkout).write_text(f"{kern}\n", encoding="utf-8")
    try:
        # The delivery component's process attaches within seconds; kern tells no attach as an
        # event, so its status is asked again, each answer the next ask's start, until it names it.
        deadline = time.monotonic() + 60  # a failure bound
        while True:
            status = run(str(kern), "status", "--root", str(checkout), "--json", cwd=checkout)
            if status.returncode == 0 and "delivery" in (json.loads(status.stdout)["health"]["attached"] or []):
                break
            if time.monotonic() > deadline:
                pytest.fail("the delivery component never attached")
        description = tmp_path / "description.md"
        description.write_text("Fixes it, no report\n", encoding="utf-8")
        states = {"no pull request recorded": None, "a description without a report": description}
        for state, recorded in states.items():
            if recorded is not None:
                run(sys.executable, str(checkout / "scripts" / "work_tickets.py"), "stop-check",
                    "--pull", "7", "--pr-description", str(recorded), "--worktree", str(worker),
                    cwd=worker, env={**env, "SE_KERN": "off"})
            direct, direct_took = stop(bare)
            through, through_took = stop(checkout)
            (worker / ".se" / "work" / "stop-refusals.json").unlink(missing_ok=True)
            asked = subprocess.run([str(kern), "hook", "Stop", "--root", str(checkout),
                                    "--wait", "10s", "--unanswered", "3"], input=event,
                                   capture_output=True, text=True, timeout=60)
            assert asked.returncode == 0, f"{state}: no command of kern's answered: {asked.stderr}"
            assert through == direct == asked.stdout and direct, state
            print(f"{state}: through kern {through_took * 1000:.1f} ms, "
                  f"directly {direct_took * 1000:.1f} ms")
        assert json.loads(direct)["decision"] == "block"
    finally:
        run(str(kern), "stop", "--root", str(checkout), cwd=checkout)
