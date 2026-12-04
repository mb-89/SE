---
name: se-tests
description: 'SE''s test suites, when each runs, and the rules its tests keep: no processes, no mutated checkout, file order, kern, the test environment. Read it before you test a change to SE.'
---

# Tests


| Suite | Command | When it runs |
|---|---|---|
| Focused | `uv run pytest -q tests/<file>.py` (add `-k <name>` for one test) | the tests of what changed |
| SE's Go components under `components/` | `uv run --no-project python <se>/scripts/se_modules.py sync kern`, then `cd components && go vet ./... && go test ./...` | on kern at the pin `se.toml` `[components.kern]` reads from `components/go.mod`, in `.se/modules/kern` (every pytest run places it first, `tests/conftest.py`); declared beside the suite as `se.toml` `[tests.beside.go-components]`; the fleet's recording holds the answers SE's Python tests stand on to the Go component, and their agreement test the greeting's review count to `retro.py due`'s and collect's ([components/README.md](../../components/README.md#tests)); kern's own tests run in kern's repository |
| Selected and complete | `work_tickets.py suite --worktree <checkout>` selects what the change reaches ([Selected runs](../../docs/tests.md#selected-runs)); `suite --full` and bare `uv run pytest -q` run only nightly in CI, at an overhaul and before a major release | declared in `se.toml` `[tests]`, after `[tests.checks]`; the selected run records the verdict that `deliver`, `push`, `integrate` and CI read ([One acceptance](../work/delivery/01-integration-branch.md#one-acceptance)) |
| Repository hygiene | `uv run --no-project python <se>/scripts/go_door.py hygiene --repo .` (`se hygiene`, `components/checks`) | a check of the tree, not a test, run before the suite (`se.toml` `[tests.checks]`): it checks SE's own checkout through git's real door; its logic is tested on a fixture, each check failing on it (`components/checks`, its Python checks in `tests/test_references.py` and beside them) |
| Dangling references | the same command | it fails where the agents, the skills, the guidance notes (the rules among them), README.md or AGENTS.md name what the repository lacks |

- Focused, also run:
  - on a change to Markdown the docs build publishes (`docs.md` and every note it lists),
    `tests/test_docs.py`, whose build fails on obs's lints, a paragraph over five lines among them
    (a quote of the person stands in a paragraph of its own, not after the rule it backs);
  - on a change to the prose of an agent or a skill, `tests/test_agent_definitions.py`, which
    pins their sentences;
  - on a change to `.github/workflows/check.yml`, `tests/test_public_check.py`, which holds the
    workflow's jobs and their order, beside the tests of the steps it changed (such as
    `tests/test_kern.py` for kern's, `components/delivery`'s Go tests for the issue rule's).
- Removing a name: search every reference to it, an `except` clause's included, and test each
  refusal a command line catches: Python reads an `except` tuple only when an exception arrives, so
  a stale name there passes every test that never refuses.
- Processes: a test starts none; it calls the code under test in-process, a script through its
  `main(argv)`, a hook through its logic (the guidance note
  [tests-spawn-no-processes](../pull-request/field-report/tests-spawn-no-processes.md)).
  - Every program but git starts through `<se>/scripts/process_door.py`; a test's code reaches the
    fake, `tests/fake_processes.py`, which answers SE's scripts and hooks in-process and `gh` or a
    suite command by the test's handlers (`fake_processes` fixture).
  - The shell is a door, like git, gh and the network; a test never starts a shell. Every shell
    starts through `<se>/scripts/shell_door.py`, to which the process door hands a shell command; a
    test's code reaches its fake (`fake_shell` fixture). Only the shell door's contract,
    `tests/test_shell_door.py`, and a shell script's one entry-point test start a real one.
  - A real tool (obs, a browser, Go's toolchain, pytest-xdist) is a door too: it runs only in its
    contract test, and a browser Playwright launches counts as a start (`contract: browser`).
  - A test that hands a child a changed environment builds it with `tests/child_environment.py`,
    the one builder, from the test's own; `tests/conftest.py` refuses an environment built by hand
    (one without the git door's variable), naming it.
  - The spawn guard, `<se>/scripts/spawn_guard.py`, refuses a start outside a door's contract
    (`@pytest.mark.spawns("contract: <door>")`) or a script's one entry-point test (`entry:
    <script>`), naming each call. There is no baseline: `pyproject.toml` sets it to `error`.
- Checkout: a suite never mutates its checkout
  ([tst-006](../rules/tst/tst-006.md));
  a test writes into its own temporary folder, and `work_tickets.py suite` refuses a run that
  changed the checkout, naming each file. The setup's writes (`tests/conftest.py`: the layout,
  kern, obs, the `se` binary) hold the checkout's lock, `<se>/scripts/checkout_lock.py`, which `suite`
  and `integrate` hold for their whole run.
  - A test reads nothing a session wrote into the checkout, such as `.se/.runtime/kern.path`,
    which CI's checkout lacks: a test of se's real hooks runs them from an se root of its own
    (`tests/test_public_check.py` `session_free_se`).
- The `se` binary: in SE's own checkout every check, hook and test runs the one built from its
  tree, through `<se>/scripts/go_door.py` (`tree_binary`; the tests' `se_binary` fixture), as CI does.
  Wrong: a test or check that runs the session's binary (`go_door.session_file`) or PATH's `se`,
  a release that can predate the tree it checks.
- File order: `tests/file-seconds.json` holds CI's seconds per test file, as CI's runner runs the
  PowerShell cases and skips the Playwright ones; a change that moves a test file's time by
  several seconds refreshes it from its pull request's `check` run with
  `uv run --no-project python <se>/scripts/work_tickets.py file-seconds`, and that run names each file that drifted.
- kern: the `check` job syncs kern afresh at the `require kern` of `components/go.mod`, as no
  repository commits `se.lock` ([The lock](../../docs/modules.md#the-lock)).
  - The job `kern-platforms` runs the tests of SE's start and hook scripts on Windows, with those
    of `setup.ps1` (`tests/test_public_check.py -k powershell`); darwin is built, not tested.
  - kern's vet, gofmt and Windows run are kern's repository's `check`.
- Test environment: none to load; `tests/conftest.py` clears the runner's variables (`CI`,
  `SE_CLOUD_AGENT`, `SE_DEFAULT_AGENT`, every `GITHUB_*`) for the session, and a test that needs one sets it. Where uv warns that it cannot verify TLS behind a proxy, set
  `UV_SYSTEM_CERTS=1` in that shell.
  - Each test runs in an empty home of its own (`own_home`, no global or system git config, obs's
    components in `.se/obs-local`); the machine's tool caches stay (`machine_caches`).
    On Windows the home starts with empty local and roaming app-data folders for child processes.
