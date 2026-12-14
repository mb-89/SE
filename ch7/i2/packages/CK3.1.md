---
id: CK3.1
title: Affected tests only
group: CK3
serves: [F29.a, F29.b, DEC-8f, DEC-8g]
in: [CK1.1, PR1, MSG1.2]
where: [se/internal/testsel/select.go]
---
# CK3.1 Affected tests only

Bottom line: a test runs only when the caller asks for it AND the change touches it, and then only when the tool's
own filter keeps it. A direct test command of the agent is refused and names `se test`.

For the person:

- Tests run only through SE's test tool. A direct test command of the agent (`go test`, `pytest`, `npx jest`) is
  refused and names `se test` instead.
- Selection is always the AND of two sets: what the caller asks for, and what the change touches. "All" asked
  runs only the touched tests. A named test that the change does not touch does not run.
- Below that, the tool's own filter can take tests out: suite-only tests, a test that passed before on the same
  inputs, and a user of a module whose contract tests still pass (the ripple stops there, DEC-8g).
- Example: a change touches `items` and its user `work`; `log` is not touched. `se test` (all) runs the
  `items` tests with its contract tests. `work` passed before and uses `items` only through that contract, which
  still passes: the filter stops it. `se test internal/log` runs nothing: `log` is not touched.
- For Go, "touched" comes from Go's package graph. A `go.mod` change touches the whole module. A doc change
  touches no test.

## Changes at bless

The person blessed the design input with these changes:

1. "Stopping the ripple at a passing contract" is no longer left out. It is built here (decision S8).
2. Selection is always the intersection of the caller's request and the touched set (decision S9). Requested but
   not touched: not run. "Test all" asked: only the touched tests run.
3. Below that, the tool-specific filter may narrow the set further (decision S10).
4. The person asked for an "Interfaces" section and for BLUF with progressive disclosure.

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Run tests | person, agent | CLI `se test [--all \| <name>...]`; a name is a test id `<file>::<Test>`, a test file or a folder | the arguments | `cli.Answer`: a head line `<n> selected of <m> (asked: <all or names>; touched by <k> changed files)`, one line `<id>: pass\|fail` per test that ran, one line per reason a test did not run with the count, warnings for failed tests and notes. Results go to `.se/results/<tree>.json` (`Results`), findings `tst-001` through `checks.Apply` |
| Direct test command | agent | its shell tool, through the PreToolUse hook (`se hook`) and the guard | the shell line, for example `go test ./...` | a refusal with cause "a test run outside SE's test tool" and remedy `se test` (entry `go test`, `pytest` or `npx jest` of the programs list, setting `step.test.manual`) |
| Run a program | this package (instance `checks`) | hub request `programs/run`, through `ViaHub` | `msg.Request` with `args: {program: "go", args: [...]}` | `msg.Answer` with `text`: the program's output |
| Select in code | CK5.2 (release suite), the CLI | Go functions `testsel.Select(x, Ask, base, changed, tree)` and `testsel.All(x, files, tree)` | the ask, the change base, the changed files | `Outcome`: the results, and per test not run, its reason |
| Results of a tree | other old elements | call `E7.results_for {tree}` | the tree | `Results` (unchanged) |

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| S1 | Port `testsel.Select` and its Go selector (`golang.go`) into `select.go`: the changed files are mapped to the packages that build from them (with their tests), through `go list -deps -test -json`. | Reuse: old SE's selector works and has tests. DEC25: Go's test cache is the first adapter. | A new selector. |
| S2 | Every program run (`go list`, `go test`) can go through `programs/run` (PR1), with `ViaHub`, not `os/exec`. | C38: one place starts programs; the contract rows (`programs/run` 2). | Old SE's direct runs through `sio.IO`. |
| S3 | "Touched" needs proof: a test is touched when a changed file is among the files its package builds from. A changed file that no package builds from (a doc, a fixture outside `testdata`) touches no Go test. A file whose reach is unclear (a `go.mod` change) touches all tests of its module. | F29.b: in doubt, not touched; but a module-wide input reaches all. | Treat every unclear change as reaching nothing: a `go.mod` change would run no tests. |
| S4 | Reuse: a test whose inputs hash equals that of its last pass is not run (old `Reused`). The results are kept per tree (old `results.go`). | F15, old behaviour. | Rely on Go's cache alone: SE could not report the reuse. |
| S5 | A language with no selector runs all tests of each affected module and says so in one note. | DEC25 (CR-18). This answers GN5-1/GN5-4 for this package. | Scope Q2 to Go only: other suites would go untested. |
| S6 | The direct test command: three entries in the block list of PS3.1's format, `se/process/guards/programs.yaml`, guard `tests.direct`, matches `go test`, `pytest`, `npx jest`, cause "a test run outside SE's test tool", remedy "se test". The guard is registered in the Checks manifest. It takes effect when PS3.1's responder runs. | Old SE's `programs.toml` entries (`step.test.manual`), ported to a refusal; F29.a. | A check inside `se test`: it cannot see a direct command. |
| S7 | `se test` (old command) keeps its words; its body calls the new `Select`. | No special treatment of single commands; the old tests of `se test` stay green. | A new command name. |
| S8 | The ripple stops at a passing contract: the contract suite of a module (`modules.toml`) runs before its users. While it passes, a user's inputs hold the suite's file in place of the module's code. A user with a pass for these inputs does not run; the reason is "stopped at a passing contract". | DEC-8g; the person wants it now. Old SE's `goReady` and `goInputs` already do this for `--all`. | A separate contract layer: the inputs hash already carries it. |
| S9 | The rule is the AND of two sets: the caller's ask (all, or named tests, files or folders) and the touched set. `--all` is the ask "all", not "every test". | Bless change 2. | `--all` runs every test (old behaviour). |
| S10 | The tool filter comes after the AND: suite-only tests in a work run (C6), a pass on the same inputs (S4), the contract stop (S8). Each test not run carries one reason. | Bless change 3; the person sees why a test did not run. | A count of skipped tests with no reason. |

## Ports and message types

- Calls `programs/run` (`request` → `answer`). Uses CK1.1's finding shape for test failures.
- The guard entry is read by PS3.1's `guard/check`.

## Tests

Contract (`se/internal/testsel/contract_test.go`, as the instance `checks`): `programs/run` within assume; the
example's answer taken.

Element (`se/internal/testsel/affected_test.go`, programs fake with a recorded `go list` output):

- S-1 `TestOneFileChangeRunsSmallSubset` (the card): after a one-file change, asking for all tests runs that
  package's tests and its importers', not the module.
- S-2 `TestDirectTestCommandRefused` (the card): `go test ./...` from the agent is refused with the remedy
  `se test`, by today's guard; the PS3.1 entry loads and matches.
- S-3 `TestUnclearReachRunsModule`: a `go.mod` change.
- S-4 `TestDocChangeRunsNone`.
- S-5 `TestPassedOnSameInputsReused`.
- S-6 `TestLanguageWithoutSelectorRunsModule`.
- S-7 `TestAskAndTouched`: a named test that is not touched does not run; a touched test that is not named does
  not run; "all" runs only the touched ones.
- S-8 `TestRippleStopsAtPassingContract`: a change in a module whose contract suite passes runs the suite, not the
  user with a pass; a failing suite runs the user.
- S-9 `TestFilterReasons`: each test not run carries its reason.
- The old `testsel` tests pass after the port.
