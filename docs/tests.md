# Tests and landings

## The test door

Run `uv run python scripts/work_tickets.py suite --worktree .` once when your change is ready.
It selects the tests the change reaches and opens their runners for this checkout.
Do not start `pytest` or `go test` by hand: the session hook refuses them, including each call
in an agent host's batched tool request.

The runners also stop before their first test unless `SE_TEST_DOOR` names their own checkout.
This is the dead-man switch: a broken or absent hook does not silently let direct testing run.
Every Go test package requires the door at initialization, and Python checks it before setup.
The Go registration test refuses a new test package without its guard.

The suite adds its checkout to the doors already open and restores the variable afterwards.
The variable is a path list, so a suite a test starts inside a door run keeps the outer door open.
Do not set the variable yourself. Its stable checkout value preserves Go's test cache.
GitHub Actions' direct platform legs are allowed when `GITHUB_ACTIONS=true`.

A runner older than the door never sets the variable, so its tests stop at once with the remedy.
Update the SE that runs them first: `uv run python scripts/se_start.py update` in its checkout.
Tests that start another runner keep the variable through `tests/child_environment.py`.

## Test budget

```toml
[tests]
command = ["uv", "run", "pytest", "-q"]
target_seconds = 60
limit_seconds = 120
setup = ["uv", "sync"] # optional
tier = "tests.tiers:tier" # optional
shards = 1 # optional: how many shards CI runs the suite in

[tests.beside.go-components] # optional, one table per suite in another toolchain
setup = ["go", "test", "-run", "^$", "./..."] # optional
command = ["go", "test", "./..."]
directory = "components"
target_seconds = 30
limit_seconds = 60
paths = ["components/", "se.lock"] # optional: run only where the change touches one
```

| Key | Default | Meaning |
|---|---|---|
| `command` | — | the project's suite, an argument array run without a shell from the project root. `work_tickets.py suite` records its verdict for landing. |
| `setup` | optional | of the same form as `command`; it installs the test dependencies (packages, browsers) and runs first. The gate prints its time and its last lines apart, and that time does not count against the budget. A failing setup stops the run before the suite, naming the command and its output. |
| `target_seconds` | 60 | above it the run is recorded as slow. |
| `limit_seconds` | 120 | the budget; above it too the run is recorded as slow, never refused. |
| `shards` | 1 | how many shards the project's own CI runs the suite in, side by side (below). SE's own suite, unsharded, keeps the default: its limit is the whole suite's. |
| `beside.<name>` | optional | a suite in another toolchain, such as SE's Go components' tests on kern at its pin (`setup` places it); kern's own tests run in kern's repository. Its `command` runs in `directory` (relative to the root, default `.`) after the selected suite, in `work_tickets.py suite` and CI's `check`. |

- `shards`:
  - Over 1, `target_seconds` and `limit_seconds` are each shard's, which CI's slowest shard is
    measured against.
  - A run of the whole suite (`integrate`, a worker's `suite`) is measured against `shards` times
    each.
  - How the project's CI shards and times its suite is the project's own: SE ships no CI
    machinery for it (docs/method.md "What a project keeps").
- `beside.<name>`:
  - Its `setup`, optional, runs first in the same folder, outside its budget, as the suite's
    does: for a Go suite, `go test -run '^$' ./...` builds every test binary, so a cold build
    (kern's took 35.1 s once on CI, while SE carried it) never counts as test time. A failing setup refuses the run, and the suite beside does not run.
  - Its `paths`, optional, keep a slow suite off the landing path: a file, or a folder ending
    with `/`, relative to the root. The suite then runs only where the change touches one: the
    commits since their merge base with origin's integration branch (a landing's merge, a pull
    request's merge on CI) and what the checkout holds uncommitted.
    - Elsewhere it is skipped, in one line of the output and of the result, naming the base and
      the paths. Where that branch is not fetched, it runs, saying why.
    - `work_tickets.py suite --full` runs it anyway, as CI's nightly run does (`check`'s
      `schedule`). On CI a failing suite beside is also an error annotation naming its failed
      tests.
  - A key the running scripts do not know is refused on the reference run (CI's `check`, which
    runs the merged tree's scripts) and elsewhere warns and is ignored. `integrate` runs the
    integration branch's scripts, so a branch can add a key and use it in one landing.
  - A suite beside that passed without running a test is named in one line after its time, and
    its verdict stands; `scripts/suite_runs.py` says which output counts as no test run.

Before either runs, a checkout that still holds a moved folder's output is refused: a folder
with ignored files and no tracked one, where git deleted tracked files before, as a move to another
repository leaves its tool environments and bytecode behind.

The refusal names each folder and its remedy, `git clean -fdX <folder>`; a folder git never
tracked, such as `.venv`, is no such folder.

A folder that holds only Python's cache (`__pycache__` folders, `.pyc` files), as a restored
container brings it back, refuses nothing: SE removes it and names it in one line.

The two budgets are apart, and neither spends the other's time:

- Each run prints and reports both times, `Suite: <result>; <time> (target, limit); go-components passed
  in <time> (target, limit)`, and the metrics line notes `beside_seconds` beside `suite_seconds`;
  `work_tickets.py metrics` flags a suite beside over its limit as it does the suite
  ([Metrics](running.md#metrics)).
- A failing suite beside refuses the run as a failing suite does, with its output. A suite beside
  over its target or its limit is recorded as the suite is, below.
- `suite --compare` and the sharded suite's actions time the complete suite alone.

Every budget is advisory under [tst-003](../guidance/rules/tst/tst-003.md), including time, size
and count: exceeding one never refuses a landing, delivery or release.
Budget reports are recorded notices, so a zero-warning gate cannot turn advice into a refusal.
Failed tests and non-budget warnings still refuse.

A run over its target or its limit passes and prints one recorded line, and the metrics line notes
the time:

```text
Slow, recorded: the complete suite took 130.0 s, over its limit of 120 s ([tests] limit_seconds in se.toml); not refused, the overhaul's facts collect it
```

The overhaul's facts (`overhaul.py facts`) list each recorded overrun and the slowest test files,
and the overhaul checks every budget and files one fix issue per exceeded budget; a retro does
not optimize performance.

The budget's reference is the suite of the CI `check` job, on the same runner type every time, as
cloud hosts differ by about 25 s for the same tree. Every CI run reports its time as a `se suite
time` notice on its check run, and a time over the target or the limit as a `::notice`
annotation.

CI's suite time is the wall time of the run the budget judges: for SE, the `suite` step of its
own `check`, which prints it as the `se suite time` notice. A project's CI runs its own tests its
own way, sharded or not, with no SE action (docs/method.md "What goes with the second run").

Other `suite` runs select affected tests unless a full run is requested or selection cannot decide.
They may also read CI's suite time on the integration branch through github.com's API without an account (a
private repository's time reads as unknown), prints it and notes it in the metrics line beside its
own, so the overhaul can tell a slow host from a slow suite.

The time it reads is the median of the last five successful `check` runs that report one, the
newest on each of the last eight first-parent commits, so one slow runner does not count and a
shorter failed run is never read; the run names the times it took the median of.

The gate measures the suite's wall time and prints it with the last lines of the suite's own output
and the ten slowest tests (`suite --slowest N` lists N). Failed tests exit with code 1. How tests are written is owned by the
[work model](../guidance/work/06-tests.md).

Tests have no deadline: progress is reported while they run, and an observer may stop a stalled run,
which fails. Durations are recorded for the overhaul. The suite also refuses its own process the
network beyond this machine (`tests/network_guard.py`).

A test that measures its own time, such as the discovery budget's or the status command's,
records it and asserts nothing about it: `measure(seconds, budget)` (`tests/conftest.py`) writes
the test case's `measured_seconds` and `budget_seconds` properties into se.xml.

The gate prints each measurement over its budget as a recorded line and notes it, `measured_over`,
in the metrics line. `tests/test_no_clock_assertions.py` refuses an assert on a duration the real
clock measured.

A runner of any kind may write JUnit XML reports into the directory named by the environment
variable `SE_TEST_REPORTS`, one file per part. The gate then lists the slowest tests across all
reports, each with its part (the file's name), and prints one line per part, so a speed issue names
the right lever, one long test or the part's total work:

```text
<part>: 84.2 s wall; 309.6 s test time / 4 workers = 77.4 s; slowest 17.5 s
```

The wall time is the report's own `time`, the worker count its `workers` testsuite property
(pytest's `record_testsuite_property`), 1 without one.

Where a test case carries a `setup_time` property (pytest's `record_property`, with `worker` and
optionally `fixture`), the part's line is followed by each test whose setup took over 2 s. Each
such setup, named by its fixture or else its module, that more than one worker paid follows too:
the signature of broken test grouping.

se's own suite writes such a report, `se.xml`, from `tests/conftest.py`.

```text
    slow setup 6.0 s tests.test_ui::test_a (browser, worker gw0)
    setup browser paid on 2 workers (gw0, gw1): 12.5 s; group its tests on one worker
```

CI's suite step keeps that report as the artifact `test-reports` (`suite --keep-test-reports DIR`,
also from a failed run), with the runner's `cpu` and each test's `started`, its seconds from the
session's start. `work_tickets.py test-seconds` prints, per run, its wall, cpu and when each worker
started and finished, then the slowest tests' medians over CI's recent runs.

Without reports the gate reads pytest's lines
(it adds `--durations=<N>` to a pytest command), and where neither names a test it says so and names
that remedy.

Where `tier` names the project's tier function, `<module>:<function>` with the module importable
from the project root, the gate calls it with each reported test's id (`<classname>::<name>`, as the
listing names it) and prints, per tier, from the reports, its slowest test and time:

```text
Slowest per tier:
  browser: 1.10s browser ui::page11
  unit: 2.50s unit tests.test_a::test_slow
```

A `tier` it cannot import is refused before the suite runs; without `tier`, nothing changes.

`work_tickets.py guard` checks deleted sentences in the configured project paths. Each configured
glob is relative to the project root. The field report must name every removed sentence in its
authored-prose section.

A sentence ends at a dot, `!` or `?` before whitespace, and at the start
and end of a fenced block, at a heading and at a block-id line, so a paragraph added or removed
between two unchanged blocks is that paragraph alone.

Generated text is not authored, and the guard leaves it out by the mark its generator writes with
it. That is a block from a `<!-- generated by <generator>: begin -->` line to a
`<!-- generated by <generator>: end -->` line (the command reference below), and the whole of a
file that holds the notice `se_plugin.py build` opens each generated Markdown file with.

## CI minutes

`integrate` requires suite evidence on exactly the tree it lands, and SE's own `check` runs once
per tree: every later run of that tree takes that run's result
([One suite run per tree](#one-suite-run-per-tree)).

A project's CI runs no SE step and trusts no record of the integrator's: it runs its own tests its
own way, and a project that wants fewer minutes trims its own CI (docs/method.md "What goes with
the second run").

Free minutes for a private repository, which the owner sets up:

- Linux runners only (`ubuntu-*`): a Windows minute counts double.
- `check` on pull requests only, so a push to main starts no run at all; the nightly `schedule`
  keeps main covered. Where it runs on the push, it takes its landing's result
  ([One suite run per tree](#one-suite-run-per-tree)).
- Never on data-only pushes: `paths-ignore` for the files no test reads.
- An Actions budget of $0 in the account's billing settings, so a month past the free minutes
  stops the runs instead of billing them.
- Each run's job is billed by the started minute.

### Landing without CI

Some hosts give a repository no runners (the host's administrator turned Actions off): no
`check` ever runs, so nothing lands. There the integrator's own
complete run is the verdict, through the same landing and the same code path.

Whether cloud CI runs is a fact about the host that se measures, once per session (SE#1867, the
person: "if CI is available in the cloud ... I prefer it ... if that fails then the fallback is
to run that thing locally"):

```toml
[tests]
ci = false # forces the local verdict, unprobed; unset or true: the session's probe decides
```

- **The probe.** `scripts/ci_trust.py` "The CI probe", cheapest evidence first: the repository's
  newest workflow runs and their jobs. A job that ran steps, or names its runner, means CI; one
  that never got a runner (no runner, no steps, an annotation that hosted runners are disabled),
  or a run queued past 30 minutes, means none.
  - Only where there is no run to read, it dispatches the probe workflow
    `.github/workflows/ci-probe.yml`, one job that prints the runner's OS, and waits five minutes
    at most for a runner to take it. It never runs the suite.
  - It runs in the start's background, with the work check (`work_tickets.py work-check`), and
    records its answer, time and host for the session (`.se/.runtime/ci-probe.json`); the greeting
    shows its line ([docs/boot.md "Versions and self-tests"](boot.md#versions-and-self-tests)).
  - Every later command of the session reads the record and probes no more; a new session probes
    again. A landing that finds no record probes then, once, through `gh`.
  - A host it cannot read decides nothing: the landing keeps CI's `check`.
- **The choice.** A landing (`integrate`, `release`) takes its verdict source from se.toml's
  `ci = false` on the integration branch it starts from, else from the probe: CI, `check` as
  ever; none, the integrator's complete local suite and the status below. The pre-push gate reads
  the setting on the pushed commit's first parent and the session's record, and never probes.
  - A run that reached a runner and failed is CI that failed, never a reason for the local
    verdict: only "no runner takes the job" is.
  - A landing on the local verdict says so, naming the probe's evidence, in its output and in the
    closing comment on its work issue.
- **The verdict.** Once the complete suite, the project's checks and the public check passed on
  the landing head, the landing plan writes the commit status `se integrator verdict` on that
  head through the host's API, before it opens the landing pull request. No workflow, no runner.
  - Its state is `success` and its description `passed tree <tree> suite <suite hash>`: the
    tree and the hash of `[tests]` (`scripts/ci_trust.py` `suite_hash`), the hash by its first
    40 digits, so a sha256 tree fits the host's 140 characters too.
  - The host and its API come from origin (`gh api`, with origin's host), as every step does.
- **Its check.** The plan's check step reads the newest status of that context on the head
  instead of the check run `check`, and merges only once it is accepted. The pause, the pull
  request, the squash at that head (or the fast-forward to it, where `[integrate] landing` says
  so) and the read-back are the landing above.
- **Accepted only where bound.** A status is accepted only where all of these hold:
  - its state is `success`, its context exactly `se integrator verdict`;
  - its tree is the commit's tree, and its suite hash the commit's;
  - its creator is the integrator (`[tests] integrator`, default the repository's owner).
    The host sets a status's creator from the token that wrote it, so no text in a status can
    claim it.
  - Any other status, or none, merges nothing and escalates (`tests/test_ci_trust.py`).
- **The pre-push gate.** Where the local verdict is the source, `verified` and `push` accept a push
  of the integration branch whose tree lacks the local verdicts where that commit, or the head of
  the pull request that landed it, carries an accepted status. Where CI is, they read no status.
- **Through `gh` only.** The host's GitHub tools write no commit status, so where `gh` is not
  signed in a landing on the local verdict is refused before anything is merged, naming the
  setting.
- **The host's side, the owner's step.** The ruleset of the integration branch requires the
  status `se integrator verdict` in place of `check`; the token `gh` holds is the integrator's.


## Platform legs and their queue

kern-platforms runs SE's start, hook and setup tests and its worktree removal tests on a Windows
runner, and `check` needs every leg; kern's own tests on Windows run in kern's repository's
`check`. The job keeps its name, which `work_tickets.py`, `ci_queue.py` and `check-rerun.yml` read.
The `se` binary is built for darwin; neither it nor the start and hook scripts are tested there.

A job's `timeout-minutes` counts only from when a runner takes it, so it
bounds a leg that runs (45 minutes) and not one that waits: a leg that never gets a runner waits
until GitHub fails it after 24 hours, and `check` with it.

- **The queue bound.** The job kern-platforms-queue
  ([scripts/ci_queue.py](../scripts/ci_queue.py) `watch`) reads the run's jobs every 30 s. Once every
  leg has a runner it passes; a leg still queued after 20 minutes is reported as never run, an
  error naming the leg and in the job's summary, not as a test failure, and the run is cancelled.
- **Re-run once.** `.github/workflows/check-rerun.yml` hears each completed run of `check`
  (`ci_queue.py rerun`): a first attempt that was cancelled while a leg never had a runner is
  re-run; a second attempt, or a run that ended any other way, stays as it ended.
- **Tested** against a fake of the jobs API and a fake clock (`tests/test_ci_queue.py`); GitHub's
  own queue, cancel and re-run are not reproducible there.

## One suite run per tree

A landing checks one tree several times: the work pull request's run, the landing pull request's
and the push to main check the same tree where nothing moved between them, and a pull request's
description and labels change many times without a new commit. So every run checks again only what
it can change and takes the rest from an earlier run of the same tree
([scripts/ci_reuse.py](../scripts/ci_reuse.py)).

- **What runs again.** The gate of the commits, the issue rule, the field report and every other
  cheap step run as always, on every event.
- **What is taken.** The suite, the Go checks, kern-platforms and showcase: the job `reuse` reads
  the runs of `check` of the landing's own pull requests, newest first, and takes the first result
  of the same reuse key.
  - On a pull request: its head's runs, and those of the work pull request its landing description
    links (`<!-- se:field-report-in <n> -->`, [Landing on main](settings.md#landing-on-main)).
  - On a push to main: the runs of the merged pull requests that landed the commit, and of the work
    pull requests they link.
  - The key is the tree checked out, the merge of the head into its base, so a base that moved is
    another tree; and the Component kinds the description gives the suite's release guard, where
    no kinds stated and none set are one key, as the guard reads them alike.
  - A run of the same key checked out the same tree, so it ran the same workflow and tests: its
    result is the tree's, whichever of the landing's pull requests it ran for.
  - Each run names its decision step with its key, `Reuse an earlier result of this tree (reuse
    key <key>)`, which a later run reads in the jobs API; a run that took a result or stopped
    before the suite holds none, and the run before it is read.
- **The integrator too.** `integrate` reads the runs of `check` on the work pull request's head
  the same way, where `gh` is signed in, and takes a pass of exactly the landing's tree, with no
  Component kinds, as the suite's verdict; otherwise it requires a recorded verdict without starting a run.
- **A failure stays.** A failed suite, Go check, leg or showcase of that tree keeps `check` failed,
  as an error naming the run it came from; a pass is a notice naming it.
- **Everything runs** where no completed run of those heads holds a result for the key, where the
  head's newest completed run was cancelled, on a re-run attempt (re-run all jobs to run them
  again), where the runs cannot be read, and on the nightly `schedule`, the safety net.
- **Tested** against a fake of the runs and jobs API and through a local GitHub
  (`tests/test_ci_reuse.py`), with the steps of `check` that act on the decision run as the runner
  runs them.

## Selected runs

For explicit local targets, `work_tickets.py suite --worktree <checkout> --focus
--python-file <test.py> --go-package <package> --go-run <pattern>` runs only the named files and
packages. A Python file may include `::test` to select one test. Repeat either target option as
needed; `--go-run` is optional and applies to the named Go packages.

The run records its commands, results and durations separately as focused evidence, not as a suite
verdict or a whole-file or whole-package resume result.

Real-service checks declared under `[tests.live]` run when a major release is made, not in the
ordinary suite. A failing or unavailable live check refuses the release. SE's live start check runs
the launcher and its MCP handshake, the session hooks and core, and the startup report and guidance.

A worker's `suite` and CI's pull request runs select tests the change can affect; publication and
integration do not start a suite. The complete battery runs on CI's nightly `schedule`, with `suite --full`, and wherever
the selection cannot decide ([scripts/impact_selection.py](../scripts/impact_selection.py)).

- **The change** is what the checkout holds against `origin/<integration branch>`: its commits
  since their merge base and what is uncommitted, as the suites beside read it for their `paths`.
- **Python** by its graph: a test file runs where it, or a module it reaches through `import`, a
  `sibling("<name>")` or a `"<name>.py"` path, changed, or where one of them names a changed file
  by its path or file name; the test file itself also by a folder above it (`ROOT / "guidance"`).
- **Go** by package: the package holding a changed file, a package that reads SE's root and names
  a changed file or a script that reaches one, and every package that depends on one
  (`go list -test -deps`). A suite beside that is one `tests/` file runs where that file is selected.
- **se.toml `[tests.selection]`** holds what no graph sees: `everything`, the paths whose change
  selects everything (pyproject.toml, uv.lock, components/go.mod); `map`, what a changed path
  selects besides (the tests that own `guidance/`, `templates/`, `skills/`, `agents/`, `docs/`);
  `fixtures`, a conftest fixture and the paths it reads (`se_binary`, components/).
- **Everything runs** where the change cannot be read, a `conftest.py` or a harness module it
  imports changed, an `everything` path, se.toml `[tests]` or the selector changed, a Python file
  does not parse, or the suite command is not pytest.
- **The verdict says so.** A selected run's suite verdict records `selection`: the base, the
  changed files, the test files and Go packages selected and the suites beside skipped; a verdict
  without it ran everything. The run prints one `Selection:` line.

What a one-file change selected on SE in December 2026, of 124 test files, 30 Go packages under
components/ and 8 suites beside:

| Changed file | Test files | Go packages run | Suites beside skipped |
|---|---|---|---|
| tests/test_godmode.py | 1 | none | 6 |
| scripts/readme.py | 2 | 2 | 5 |
| guidance/rules/des-001.md | 18 | none | 6 |
| templates/work.md | 20 | 15 | 4 |
| components/checks/hygiene.go | 80 | 2 | 2 |
| scripts/verdicts.py | 84 | 16 | 1 |

## Progress log

Every suite run writes a log a person can read while it runs; `suite` names its path at its start
(`Phase: progress log: ...`). In SE's checkout, which ignores `.se/`, it is `.se/battery/suite.log`;
elsewhere `se-battery/` in the checkout's git directory ([scripts/battery.py](../scripts/battery.py),
[tests/battery_log.py](../tests/battery_log.py)).

- **What it holds:** each check's, each suite beside's and the setup's start and end; per test file
  its `START` and `END` with its seconds, verdict, worker, slowest test and the count of files done.
- **The setup steps** of each xdist worker are there too: the obs fixture and its wait for the
  checkout's lock.
- **Go** packages each get a `GO START` and `GO END` from `go test -json`, whose raw events stream
  live into `<suite>.jsonl` beside the log. Each part ends with a durations table, slowest first.
- **A file still running** has a `START` and no `END`; a run that stopped names it `UNFINISHED`.
- **A plain `pytest`** writes the same lines to `.se/battery/pytest.log`.
- **The caller sees it live:** `suite` shows each line where a piece ends (a step, a check, a test
  file, a Go package, a suite beside) on its own output as it is written, as
  `suite: <seconds> s, <count> done | <line>`.

## Resuming the battery

A rerun of `suite` runs only what is new, failed or not run yet. Each test file and Go package that
ends records its verdict in `verdicts.json` beside the log, keyed on the hash of what it tests.

A later run outside `suite --full` skips each whose key is unchanged since it passed. So a battery
that stopped halfway goes on where it stopped instead of starting over; the goal stays one clean pass.

- **A test file's key** hashes the files it and the harness (every `conftest.py`) reach, but only
  the data files its own dependencies' strings name, its own folders' files, and the
  `[tests.selection]` paths that concern it, se.toml and se.lock: what impact selection reads.
- **A Go package's key** hashes its files, its module's local dependencies' files, go.mod and
  go.sum and, for a package that reads SE's root, every tracked file outside its module.
- **A full run** (`suite --full`, CI's nightly) resumes nothing and records every verdict anew;
  deleting `verdicts.json` does the same for one run.
