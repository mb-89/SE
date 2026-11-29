"""kern, the Go core, as SE uses it from kern's repository at the pin se.toml [components.kern] reads
from components/go.mod: the check main requires, the release of `se` on it, the battery every
application calls, and kern's application template in the pinned clone."""

import os
import re
import subprocess
import tomllib
from pathlib import Path

import pytest
import yaml

import child_environment
import fake_processes
import se_modules

PROJECT = Path(__file__).resolve().parents[1]


WORKFLOW = PROJECT / ".github" / "workflows" / "check.yml"
# The first major of actions/setup-go that runs on Node 24.
SETUP_GO_NODE_24 = 6


def test_the_required_check_vets_ses_go_components_on_kern_at_the_pin_their_go_mod_requires() -> None:
    workflow = WORKFLOW.read_text(encoding="utf-8")
    jobs = workflow[workflow.index("\njobs:\n"):]
    assert re.findall(r"(?m)^  (\w[\w-]*):\n", jobs) == ["check", "kern-platforms", "kern-platforms-queue",
                                                         "showcase", "reuse"], (
        "the Go components run in the required job check, SE's start and hook on Windows in "
        "kern-platforms, which check needs and kern-platforms-queue bounds the queue of; reuse "
        "decides whether either runs (docs/tests.md \"One suite run per tree\")"
    )
    setups = re.findall(r"uses: actions/setup-go@v(\d+)\n        with:\n((?:          .*\n)+)", workflow)
    assert len(setups) == 1, "Go is set up on Linux only, for SE's Go components"
    [(major, inputs)] = setups
    assert int(major) >= SETUP_GO_NODE_24, "setup-go below v6 runs on Node 20"
    assert "go-version-file: components/go.mod" in inputs and "cache-dependency-path: components/go.sum" in inputs
    # kern is placed at its pin and the lock held to the require before anything reads kern (the
    # command reference imports its SDK), Go is set up before the suite, and the suite step vets
    # and runs the components' tests as se.toml declares them.
    check = re.search(r"(?ms)^  check:\n(.*?)(?=^  \w|\Z)", jobs)[1]
    steps = ["uv run python scripts/se_modules.py sync --frozen kern",
             "actions/setup-go", "scripts/work_tickets.py suite --worktree .",
             "needs.kern-platforms.result"]
    assert [check.index(step) for step in steps] == sorted(check.index(step) for step in steps)
    tests = tomllib.loads((PROJECT / "se.toml").read_text(encoding="utf-8"))["tests"]
    assert tests["checks"]["go-vet"]["command"] == ["go", "vet", "./..."]
    assert tests["checks"]["go-vet"]["directory"] == "components"
    assert "working-directory: kern" not in workflow and "gofmt" not in workflow, "kern's own CI is kern's"
    assert "go test" not in check and "go vet" not in check, (
        "the components' vet and tests have one declaration each, se.toml [tests.checks.go-vet] "
        "and [tests.beside.go-components]")


def test_a_committed_lock_that_lags_the_require_fails_the_check_naming_the_sync() -> None:
    """The step runs before the components' vet, where trust is on too (it takes a second): it
    places kern lock-only, which refuses a se.lock that lags the require, naming the update
    (tests/test_se_modules.py, the frozen sync's tests)."""
    workflow = WORKFLOW.read_text(encoding="utf-8")
    assert ("      - name: kern at the pin components/go.mod requires\n"
            "        run: uv run python scripts/se_modules.py sync --frozen kern\n") in workflow
    replace = (PROJECT / "components" / "go.mod").read_text(encoding="utf-8")
    assert re.search(r"(?m)^replace kern/v4 => \.\./\.se/modules/kern$", replace)  # kern 4 on: the major in the path


def test_the_required_check_fails_unless_ses_start_and_hook_passed_on_windows() -> None:
    workflow = WORKFLOW.read_text(encoding="utf-8")
    jobs = workflow[workflow.index("\njobs:\n"):]
    platforms = jobs[jobs.index("\n  kern-platforms:\n"):jobs.index("\n  kern-platforms-queue:\n")]
    check = re.search(r"(?ms)^  check:\n(.*?)(?=^  \w|\Z)", jobs)[1]
    assert "    runs-on: ${{ matrix.os }}\n" in platforms
    [matrix] = re.findall(r"(?m)^        os: \[(.*)\]$", platforms)
    assert matrix == "windows-2025", "the one leg is Windows; darwin is built by the release, not tested"
    assert "      fail-fast: false\n" in platforms, "each platform answers, whichever fails first"
    assert "go " not in platforms and "setup-go" not in platforms, "kern's Go tests on Windows are kern's"
    # SE's start and hook scripts, whose paths differ off Linux, run there in Git's bash.
    assert ("        shell: bash\n        run: uv run pytest -q tests/test_bootstrap.py tests/test_se_hook.py "
            "tests/test_se_mcp.py tests/test_runme.py\n") in platforms
    # RUNME.ps1 runs from PowerShell itself, Windows only; `-k powershell` selects its cases.
    assert ("      - name: RUNME from PowerShell\n        if: runner.os == 'Windows'\n        shell: powershell\n"
            "        run: uv run pytest -q tests/test_runme.py -k powershell\n") in platforms
    # The worktree clean-up's links (tests/test_worktree_removal.py), junctions among them, there too.
    assert "        shell: bash\n        run: uv run pytest -q -rs tests/test_worktree_removal.py\n" in platforms
    # setup.ps1 runs where PowerShell is, Windows only; `-k powershell` selects its SETUPS cases.
    assert ("        if: runner.os == 'Windows'\n        shell: bash\n"
            "        run: uv run pytest -q tests/test_public_check.py -k powershell\n") in platforms
    # The hand-off to Git's bash (scripts/bash.ps1) runs from PowerShell itself, Windows only.
    assert ("        if: runner.os == 'Windows'\n        shell: powershell\n"
            "        run: uv run pytest -q tests/test_windows_entry.py\n") in platforms
    assert "work_tickets.py suite" not in platforms, "the Python suite and its budget stay on Linux"
    assert "    needs: [reuse, kern-platforms, showcase]\n" in check
    # A required check that is skipped counts as passed: check runs whatever kern-platforms answered.
    assert "    if: ${{ !cancelled() }}\n" in check
    import ci_steps  # the step's one line runs it (tests/test_ci_reuse.py holds each answer)
    assert "PLATFORMS: ${{ needs.kern-platforms.result }}" in check
    assert "        run: python3 scripts/ci_steps.py platforms\n" in check
    assert ci_steps.platforms({"PLATFORMS": "failure", "SUITE": "run"}) == 1, "check fails unless kern-platforms passed"
    assert "      - name: SE's start, hook and setup scripts passed on Windows\n" in check


RELEASE = PROJECT / ".github" / "workflows" / "kern-release.yml"
BATTERY = PROJECT / ".github" / "workflows" / "kern-battery.yml"
TEMPLATE = se_modules.kern_dir(PROJECT) / "template"  # kern at its pin (tests/conftest.py)
# The first major of each action kern's workflows use that runs on Node 24.
NODE_24 = {"actions/checkout": 5, "actions/setup-go": SETUP_GO_NODE_24, "actions/upload-artifact": 6,
           "actions/download-artifact": 7, "astral-sh/setup-uv": 7}

def workflow(path: Path) -> dict:
    """A workflow as GitHub reads it: YAML, its `on:` (YAML 1.1's true) under "on"."""
    data = yaml.safe_load(path.read_text(encoding="utf-8"))
    if True in data:
        data["on"] = data.pop(True)
    return data


def step(job: dict, name: str) -> dict:
    """The one step of `job` named `name`, or whose `uses` is that action."""
    found = [s for s in job["steps"] if name in (s.get("name"), str(s.get("uses", "")).split("@")[0])]
    assert len(found) == 1, f"one step {name!r}, found {len(found)}"
    return found[0]


# The one action that places kern, the battery's and the release's (docs/running.md "Workflows").
KERN_AT_PIN = "./.github/actions/kern-at-pin"
ACTION = PROJECT / KERN_AT_PIN / "action.yml"


def test_the_battery_holds_the_applications_tests_to_se_toml_tests() -> None:
    battery = workflow(BATTERY)
    assert set(battery["on"]) == {"workflow_call"}
    assert battery["on"]["workflow_call"]["inputs"]["directory"]["default"] == "."
    job = battery["jobs"]["battery"]
    assert job["defaults"]["run"]["working-directory"] == "${{ inputs.directory }}"
    assert step(job, "actions/setup-go")["with"]["go-version-file"] == "${{ inputs.directory }}/go.mod"
    assert step(job, "The Go code vets")["run"] == "go vet ./..."
    tests = step(job, "The tests, within their budget")
    assert tests["shell"] == "python3 {0}"
    assert 'tests.get("command"), tests.get("target_seconds"), tests.get("limit_seconds")' in tests["run"]
    assert "if seconds > limit:" in tests["run"] and "if seconds > target:" in tests["run"]


def test_the_battery_runs_in_full_on_the_callers_permissions_and_trusts_no_record() -> None:
    """A project's CI runs its own tests its own way (SE's docs/method.md "What goes with the second
    run"): the battery has one job, vets and tests every run, and reads no record of the integrator's."""
    battery = workflow(BATTERY)
    assert list(battery["jobs"]) == ["battery"]
    assert "permissions" not in battery and "permissions" not in battery["jobs"]["battery"]
    job = battery["jobs"]["battery"]
    assert job["steps"][0] == {"uses": "actions/checkout@v7"}
    assert all("if" not in s for s in job["steps"]), "every step runs"
    # kern at the commit the application's se.lock locks, before the vet builds on it.
    kern = step(job, "kern at the pin")
    assert kern["uses"] == KERN_AT_PIN and kern["with"] == {"folder": "${{ inputs.directory }}"}
    order = [s.get("name") or s.get("uses") for s in job["steps"]]
    assert order.index("actions/checkout@v7") < order.index("kern at the pin") < order.index("The Go code vets")
    text = BATTERY.read_text(encoding="utf-8")
    assert "integrator-pass" not in text and "job.workflow" not in text and "trust" not in text


def test_the_template_is_a_bare_application_in_ses_shape() -> None:
    """docs/go-core.md "A bare application, and `se new app`"."""
    for path in ("go.mod", "cmd/app/main.go", "components/doc.go", "types/doc.go", "wiring.toml",
                 "se.toml", "AGENTS.md", "README.md", "tests/test_core.py", "tests/test_go.py",
                 ".github/workflows/check.yml"):
        assert (TEMPLATE / path).is_file(), path
    settings = tomllib.loads((TEMPLATE / "se.toml").read_text(encoding="utf-8"))
    assert settings["tests"]["command"] == ["uv", "run", "pytest", "-q"]
    assert 0 < settings["tests"]["target_seconds"] <= settings["tests"]["limit_seconds"]
    assert settings["modules"]["kern"]["go"] is True
    assert tomllib.loads((TEMPLATE / "wiring.toml").read_text(encoding="utf-8")) == {}, "no instances"
    # A bare application has no Go components, so it sets no [binary] and runs the bare kern; the
    # README shows how it builds its own binary once it has some (requirement 3).
    assert "binary" not in settings, "a bare application runs the bare kern"
    readme = (TEMPLATE / "README.md").read_text(encoding="utf-8")
    assert "Building your own binary" in readme and "kern-release.yml" in readme
    check = (TEMPLATE / ".github" / "workflows" / "check.yml").read_text(encoding="utf-8")
    # The battery's copy `se new app` writes beside it at kern's pin (scripts/se_workflows.py).
    assert re.search(r"(?m)^  check:\n    uses: \./\.github/workflows/kern-battery\.yml$", check)
    main = (TEMPLATE / "cmd" / "app" / "main.go").read_text(encoding="utf-8")
    assert 'cli.Run("app", os.Args[1:], os.Stdout, os.Stderr)' in main


def test_the_templates_check_runs_the_full_battery() -> None:
    """The template application's check calls the battery on contents: read, with no schedule."""
    check = workflow(TEMPLATE / ".github" / "workflows" / "check.yml")
    assert check["jobs"] == {"check": {"uses": "./.github/workflows/kern-battery.yml"}}
    assert check["permissions"] == {"contents": "read"}
    assert set(check["on"]) == {"pull_request", "push"}


def test_kerns_workflows_use_only_node_24_actions() -> None:
    for path in (RELEASE, BATTERY, ACTION):
        text = path.read_text(encoding="utf-8")
        uses = re.findall(r"uses: ([\w.-]+/[\w.-]+)@v(\d+)", text)
        assert uses, path
        for action, major in uses:
            assert action in NODE_24, f"{path.name}: {action} is not in NODE_24; add its Node 24 major"
            assert int(major) >= NODE_24[action], f"{path.name}: {action}@v{major} runs on Node 20"

def test_the_release_is_reusable_built_on_every_change_and_published_only_from_main() -> None:
    """kern's README "Release": a reusable workflow any application calls for its own binary; a
    pull request proves the build without publishing. kern's own release is kern's repository's."""
    release = workflow(RELEASE)
    assert set(release["on"]) == {"workflow_call"}, "kern's own triggers are kern's repository's"
    assert release["on"]["workflow_call"]["inputs"]["directory"]["default"] == "."
    assert list(release["jobs"]) == ["build", "publish"], "no template job: kern's battery runs in kern's CI"
    build = release["jobs"]["build"]
    names = [s.get("name") or s.get("uses") for s in build["steps"]]
    # kern is placed one way, by the action the battery calls too, for the checkout's se.lock.
    kern = step(build, "kern at the pin")
    assert kern == {"name": "kern at the pin", "uses": KERN_AT_PIN}, "the folder is the checkout's, the default"
    assert all("se.lock" not in str(s.get("run", "")) for s in build["steps"]), "no inline lock reader"
    go = step(build, "actions/setup-go")
    assert go["with"]["go-version-file"] == "${{ inputs.directory }}/go.mod"
    assert names.index("actions/checkout@v7") < names.index(kern["name"]) < names.index(go["uses"])
    plan, archives = step(build, "The release the folder names"), step(build, "Six binaries and SHA256SUMS")
    for each in (plan, archives):
        assert each["working-directory"] == "${{ inputs.directory }}", "kern's tool runs from the binary's module"
    assert plan["run"].startswith('go run kern/v4/tools/release plan --dir . --repository "$GITHUB_REPOSITORY"')
    assert 'go run kern/v4/tools/release build --dir . --out "$RUNNER_TEMP/dist"' in archives["run"]
    assert "sha256sum -c SHA256SUMS" in archives["run"]
    assert build["outputs"]["binary"] == "${{ steps.plan.outputs.binary }}", "the artifact and title carry the binary's name"
    publish = release["jobs"]["publish"]
    assert publish["needs"] == "build"
    assert "needs.build.result == 'success'" in publish["if"]
    assert "github.ref == 'refs/heads/main' && github.event_name != 'pull_request'" in publish["if"]
    assert publish["permissions"] == {"contents": "write"} and "permissions" not in build
    # A release that exists is never changed.
    run = step(publish, "Publish the release where it is missing")["run"]
    assert run.index('gh release view "$TAG"') < run.index('gh release create "$TAG"')


def kern_at_pin(folder: Path, files: dict[str, str]) -> tuple[subprocess.CompletedProcess, str]:
    """Run the action kern-at-pin's step "The kern se.lock locks" for `folder`, holding `files`."""
    for name, text in files.items():
        (folder / name).parent.mkdir(parents=True, exist_ok=True)
        (folder / name).write_text(text, encoding="utf-8")
    output = folder.parent / f"{folder.name}.output"
    output.write_text("", encoding="utf-8")
    script = step(yaml.safe_load(ACTION.read_text(encoding="utf-8"))["runs"], "The kern se.lock locks")
    assert script["shell"] == "python3 {0}" and script["env"] == {"PYTHONUNBUFFERED": "1", "FOLDER": "${{ inputs.folder }}"}
    # The step's Python, run in this process as `python3 {0}` would run it: in the folder's parent,
    # with the step's environment, its exit code and output answered (tests/fake_processes.py).
    code = compile(script["run"], f"{KERN_AT_PIN}/action.yml", "exec")
    invocation = fake_processes.Invocation(["python3", "-c", "<step>"], {
        "cwd": folder.parent, "env": child_environment.environment({"FOLDER": folder.name, "GITHUB_OUTPUT": str(output)})})
    answer = fake_processes.run_main(lambda _arguments: exec(code, {"__name__": "__main__"}), invocation)
    result = subprocess.CompletedProcess(invocation.argv, answer.returncode, answer.stdout.decode("utf-8"),
                                         answer.stderr.decode("utf-8"))
    return result, output.read_text(encoding="utf-8")


LOCKED = '[components.kern]\nversion = "0.14.1"\nref = "' + "a" * 40 + '"\n'
REQUIRES = "module se/components\n\nrequire (\n\tgolang.org/x/sys v0.41.0\n\tkern v{}\n)\n\nreplace kern => ../.se/modules/kern\n"
SE_PIN = '[components.kern]\ngo = "components/go.mod"\n'
APP_PIN = '[components.kern]\ngo = true\n'


def test_the_action_places_kern_at_the_commit_se_lock_locks_for_the_go_mod_se_toml_names(tmp_path) -> None:
    """SE's shape (go names components/go.mod) and an application's (go = true, its own go.mod)."""
    action = yaml.safe_load(ACTION.read_text(encoding="utf-8"))
    assert action["inputs"]["folder"]["default"] == "."
    checkout = step(action["runs"], "kern at the commit se.lock locks")
    assert checkout["if"] == "steps.lock.outputs.ref != ''"
    assert checkout["with"] == {"repository": "${{ github.repository_owner }}/kern",
                                "ref": "${{ steps.lock.outputs.ref }}", "path": "${{ steps.lock.outputs.path }}"}
    for name, files in (("se", {"se.toml": SE_PIN, "se.lock": LOCKED, "components/go.mod": REQUIRES.format("0.14.1")}),
                        ("app", {"se.toml": APP_PIN, "se.lock": LOCKED, "go.mod": REQUIRES.format("0.14.1")})):
        result, output = kern_at_pin(tmp_path / name, files)
        assert result.returncode == 0, result.stdout + result.stderr
        assert output == f"ref={'a' * 40}\npath={name}/.se/modules/kern\n"
        assert result.stdout == f"kern-at-pin: kern 0.14.1 at {'a' * 12} into {name}/.se/modules/kern\n"


def test_the_action_reads_a_require_above_major_1_as_go_spells_it(tmp_path, monkeypatch, capsys) -> None:
    """kern 2 is required as v2.1.0+incompatible (se_modules.go_version); the lock's version is
    2.1.0. The step's script runs in this process, its exit caught, so the test starts none."""
    folder = tmp_path / "se"
    locked = '[components.kern]\nversion = "2.1.0"\nref = "' + "c" * 40 + '"\n'
    for name, text in {"se.toml": SE_PIN, "se.lock": locked,
                       "components/go.mod": REQUIRES.format("2.1.0+incompatible")}.items():
        (folder / name).parent.mkdir(parents=True, exist_ok=True)
        (folder / name).write_text(text, encoding="utf-8")
    output = tmp_path / "output"
    output.write_text("", encoding="utf-8")
    monkeypatch.chdir(tmp_path)
    monkeypatch.setenv("FOLDER", "se")
    monkeypatch.setenv("GITHUB_OUTPUT", str(output))
    script = step(yaml.safe_load(ACTION.read_text(encoding="utf-8"))["runs"], "The kern se.lock locks")["run"]
    try:
        exec(compile(script, str(ACTION), "exec"), {"__name__": "__main__"})
    except SystemExit as stop:
        assert not stop.code, capsys.readouterr().out
    assert output.read_text(encoding="utf-8") == f"ref={'c' * 40}\npath=se/.se/modules/kern\n"
    assert capsys.readouterr().out == f"kern-at-pin: kern 2.1.0 at {'c' * 12} into se/.se/modules/kern\n"


def test_the_action_refuses_a_lock_off_the_require_naming_both_lines(tmp_path) -> None:
    result, output = kern_at_pin(tmp_path / "off", {"se.toml": SE_PIN, "se.lock": LOCKED,
                                                    "components/go.mod": REQUIRES.format("0.15.0")})
    assert result.returncode == 1 and output == ""
    assert result.stdout == (
        '::error::kern-at-pin: off/se.lock [components.kern] version = "0.14.1" but off/components/go.mod says '
        "require kern v0.15.0: run se_modules.py sync kern and commit se.lock\n")
    result, _ = kern_at_pin(tmp_path / "unnamed", {"se.toml": '[components.kern]\n', "se.lock": LOCKED})
    assert result.returncode == 1 and "unnamed/se.toml [components.kern] names no go" in result.stdout


def test_the_action_leaves_a_folder_carrying_kerns_source_as_it_is(tmp_path) -> None:
    """An application made before kern left SE: its se.lock locks no kern, its kern/ carries kern."""
    for name, lock in (("none", {}), ("other", {"se.lock": '[components.obs]\nversion = "4.0.1"\nref = "' + "b" * 40 + '"\n'})):
        result, output = kern_at_pin(tmp_path / name, {"se.toml": APP_PIN, **lock, "kern/go.mod": "module kern\n",
                                                       "go.mod": "module app\n\nrequire kern v0.0.0\n\nreplace kern => ./kern\n"})
        assert result.returncode == 0 and output == "", result.stdout + result.stderr
        assert result.stdout == (f"kern-at-pin: {name}/se.lock locks no kern and {name}/kern/go.mod carries "
                                 "kern's source; nothing is placed\n")


def test_the_action_refuses_a_folder_with_neither_naming_the_sync(tmp_path) -> None:
    result, output = kern_at_pin(tmp_path / "bare", {"se.toml": APP_PIN, "go.mod": "module app\n\nrequire kern v0.14.1\n"})
    assert result.returncode == 1 and output == ""
    assert result.stdout == ("::error::kern-at-pin: bare/se.lock locks no kern and bare/kern/go.mod does not exist: "
                             "run se_modules.py sync kern and commit se.lock\n")


SE_RELEASE = PROJECT / ".github" / "workflows" / "se-release.yml"


def test_se_builds_its_own_binary_through_kerns_reusable_release() -> None:
    """Requirement: SE releases the `se` binary (core plus its Go components) through kern's reusable
    release workflow, with the se-v<version> tag scheme components/release.toml owns."""
    text = SE_RELEASE.read_text(encoding="utf-8")
    assert re.search(r"(?m)^    uses: \./\.github/workflows/kern-release\.yml\n", text)
    assert re.search(r"(?m)^    with:\n      directory: components\n", text)
    assert "contents: write\n" in text
    # It builds on a change to the binary's inputs, and proves the build on a pull request.
    for event in ("  pull_request:\n", "  push:\n"):
        assert event in text
    paths = ["components/**", "se.lock", "se.toml", ".github/workflows/se-release.yml",
             ".github/workflows/kern-release.yml", ".github/actions/kern-at-pin/action.yml"]
    release = workflow(SE_RELEASE)
    for event in ("pull_request", "push"):
        assert release["on"][event]["paths"] == paths, "the binary's inputs: its folder, the kern pin, the workflows"
    release = tomllib.loads((PROJECT / "components" / "release.toml").read_text(encoding="utf-8"))
    assert release["binary"] == "se" and release["package"] == "./cmd/se"
    assert release["download"] == "releases/download/se-v{version}", (
        "the se-v<version> tag scheme, distinct from SE's v<version>, under the home origin names")
