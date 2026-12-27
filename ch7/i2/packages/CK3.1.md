---
id: CK3.1
title: Affected tests only
group: CK3
serves: [F29.a, F29.b, DEC-8f, DEC-8g]
in: [CK1.1, PR1, MSG1.2]
where: [se/internal/testsel/select.go]
---
# CK3.1 Affected tests only

Bottom line: a test runs only when the caller asks for it AND the change touches it. Even then it runs only when
the tool's own filter keeps it. A direct test command of the agent is refused and names `se test`.

For the person:

- Tests run only through SE's test tool. A direct test command of the agent (`go test`, `pytest`, `npx jest`) is
  refused and names `se test` instead.
- Selection is always the AND of two sets: what the caller asks for, and what the change touches. "All" asked
  runs only the touched tests. A named test that the change does not touch does not run.
- Below that, the tool's own filter can take tests out. These are suite-only tests and a test that passed before on the
  same inputs. It can also take out a user of a module whose contract tests still pass (the ripple stops there, DEC-8g).
- Example: a change touches `items` and its user `work`; `log` is not touched. `se test` (all) runs the
  `items` tests with its contract tests. `work` passed before and uses `items` only through that contract, which
  still passes: the filter stops it. `se test internal/log` runs nothing: `log` is not touched.
- For Go, "touched" comes from the code. A test is touched when something that it uses changed or is gone: a function, a
  type or a constant, directly or through others. Something new touches nothing old. A `go.mod` change touches the whole module. A
  doc change touches no test.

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
| Run tests | person, agent | CLI `se test [--all \| <name>...]`; a name is a test id `<file>::<Test>`, a test file or a folder | the arguments | `cli.Answer`: a head line `<n> selected of <m> (asked: <all or names>; touched by <k> changed files)`. Then one line `<id>: pass\|fail` per test that ran, and one line per reason a test did not run with the count. Then warnings for failed tests and notes. Results go to `.se/results/<tree>.json` (`Results`), findings `tst-001` through `checks.Apply` |
| Direct test command | agent | its shell tool, through the PreToolUse hook (`se hook`) and the guard | the shell line, for example `go test ./...` | a refusal with cause "a test run outside SE's test tool" and remedy `se test` (entry `go test`, `pytest` or `npx jest` of the programs list, setting `step.test.manual`) |
| Run a program | this package (instance `checks`) | hub request `programs/run`, through `ViaHub` | `msg.Request` with `args: {program: "go", args: [...]}` | `msg.Answer` with `text`: the program's output |
| Select in code | CK5.2 (release suite), the CLI | Go functions `testsel.SelectAsk(x, ask, base, changed, tree)`, `testsel.Select(x, base, changed, tree)` (the ask "all") and `testsel.All(x, files, tree)` | the ask, the change base, the changed files | `Outcome`: the results, and per test not run, its reason |
| Results of a tree | other old elements | call `E7.results_for {tree}` | the tree | `Results` (unchanged) |

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| S1 | Port `testsel.Select` and its Go selector (`golang.go`) into `select.go`: the changed files are mapped to the packages that build from them (with their tests), through `go list -deps -test -json`. | Reuse: old SE's selector works and has tests. DEC25: Go's test cache is the first adapter. | A new selector. |
| S2 | Every program run (`go list`, `go test`) can go through `programs/run` (PR1), with `ViaHub`, not `os/exec`. | C38: one place starts programs; the contract rows (`programs/run` 2). | Old SE's direct runs through `sio.IO`. |
| S3 | Corrected on 27 Dec 2026 (provisional). "Touched" needs proof. A test is touched when a declaration that it uses changed or is gone, directly or through others. S3a to S3h below say what counts. A file whose reach is unclear (a `go.mod` change) touches all tests of its module. | F29.b: a change must be proven to reach a test. In doubt it does not. | A changed file among the files its package builds from, as S3 said before. A new interface that nobody used then selected 2358 of 2452 tests. |
| S4 | Reuse: a test whose inputs hash equals that of its last pass is not run (old `Reused`). The results are kept per tree (old `results.go`). | F15, old behaviour. | Rely on Go's cache alone: SE could not report the reuse. |
| S5 | A language with no selector runs all tests of each affected module and says so in one note. | DEC25 (CR-18). This answers GN5-1/GN5-4 for this package. | Scope Q2 to Go only: other suites would go untested. |
| S6 | The direct test command: three entries in the block list of PS3.1's format, `se/process/guards/programs.yaml`, guard `tests.direct`, matches `go test`, `pytest`, `npx jest`. The cause is "a test run outside SE's test tool" and the remedy is "se test". The guard is registered in the Checks manifest. It takes effect when PS3.1's responder runs. | Old SE's `programs.toml` entries (`step.test.manual`), ported to a refusal; F29.a. | A check inside `se test`: it cannot see a direct command. |
| S7 | `se test` (old command) keeps its words; its body calls the new `Select`. | No special treatment of single commands; the old tests of `se test` stay green. | A new command name. |
| S8 | The ripple stops at a passing contract: the contract suite of a module (`modules.toml`) runs before its users. While it passes, a user's inputs hold the suite's file in place of the module's code. A user with a pass for these inputs does not run; the reason is "stopped at a passing contract". | DEC-8g; the person wants it now. Old SE's `goReady` and `goInputs` already do this for `--all`. | A separate contract layer: the inputs hash already carries it. |
| S9 | The rule is the AND of two sets: the caller's ask (all, or named tests, files or folders) and the touched set. `--all` is the ask "all", not "every test". | Bless change 2. | `--all` runs every test (old behaviour). |
| S10 | The tool filter comes after the AND: suite-only tests in a work run (C6), a pass on the same inputs (S4), the contract stop (S8). Each test not run carries one reason. | Bless change 3; the person sees why a test did not run. | A count of skipped tests with no reason. |

### What counts as proof (S3)

| # | The change | What it touches | What this can miss |
|---|---|---|---|
| S3a | A changed or removed function, method, type, constant or variable; the same code with another import | Each test that uses it, directly or through others. | What only reflection uses. |
| S3b | A new declaration, a comment, the form of the code, a move to another file of the package | Nothing old. A new test runs. | Nothing that the compiler sees. |
| S3c | A method that is called through an interface | A test that reaches the type and a call of that method through an interface that the type satisfies. For an interface of Go's own library the use of the type is enough, and for the Unwrap, Is and As of an error. | A call from a plugin, or from another process over the bus. |
| S3d | A new constant of a type. The type is the one that Go gives it, also with no type in its line (`New = On + 1`). A type of Go's own library, such as `time.Duration`, does not count. | Each switch over that type, and each written list, map or table column with two or more of its constants. Each switch and each list counts by itself. It counts when it names at least half of the constants that were there before and still are, and not each new one. | An `if` or a `case m == A` that compares with a constant and has to know the new one. A switch with few of them. A row inside a row of a table, and a table whose rows name their fields in some rows only. A constant that was there and gets another type. The hook after an edit reads no types: it can miss a test here or name one too many, and `se test` does not. |
| S3e | `init`; a directive such as `//go:build` | `init`: each test whose program holds the package. A directive: the whole file. | The first value of a package variable, when it panics and the test does not use the variable. |
| S3f | A bound file (`//go:embed`) | Each test that reaches the variable. An entry that was only added touches the tests that ask for the whole file. A test asks for it when it uses the variable. It also asks when it calls a function that nobody tells an entry. That function gives a list, a map or bytes made from the file. This holds for yaml, json and cue, and for a table in a generated file. A new field in an entry that was there changes that entry. | A test that would find fault with the new entry, and gets the whole through a function with an argument or in a field. In an entry that has only lists and maps, a new one of these counts as an entry. |
| S3g | A file that a test opens | The tests in whose code its path from their own folder stands (`"../agents/se.md"`), and those of a file with the line `// se: reads <path>...`. A pattern there (`"*.go"`) counts for each file that it fits, also when only a comment changed. A file in `testdata` touches each test of its package. | A path that the test builds, or a whole folder that it walks, with no such line. |
| S3h | `go.mod`, `go.sum`, `go.work` | Each test of the module. | A change of the toolchain itself, or of an environment variable. |

The test of a merge (`tools/merge-test.sh`) runs `se test --since <commit> --counts`. It knows the same proof, so it has the
same gaps. The gap of S3g counts most there. A test opens a text or a yaml file by a path that it builds, and no line `se: reads`
names the file. A change of that file alone then runs no test and passes. For code there is a second look. When no test is
chosen for changed code, the tests in its folder run. When its folder has none, the merge gets no result. A change of only
comments or spaces of Go code passes.

The release suite runs every test, so it catches each of these misses. It leaves out the tests that start the paid agent, unless `SE_PAID=1` is set.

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
- S-3b `TestEmbeddedAndTestdataTouch`: a changed embedded file or `testdata` file touches its package's tests.
- S-7 `TestAskAndTouched`: a named test that is not touched does not run. A touched test that is not named does
  not run; "all" runs only the touched ones.
- S-8 `TestRippleStopsAtPassingContract`: a change in a module whose contract suite passes runs the suite, not the
  user with a pass; a failing suite runs the user.
- S-9 `TestFilterReasons`: each test not run carries its reason. `TestChoose`: the rule alone.
- The old `testsel` tests pass after the port.

## Red

The tests ran first against stubs: `Wants` and `Choose` gave nothing and `SelectAsk` gave "not implemented".
`ViaHub` gave the door back, the guard default stayed "allow", and the PS3.1 list did not exist.

- S-1 `TestOneFileChangeRunsSmallSubset`: `{... Selected:0 ...} not implemented []`.
- S-2 `TestDirectTestCommandRefused`: `go test ./...: {Kind:0 ... Warnings:[{Cause:go test by hand: a hand-started
  step that se test replaces Remedy:se test}] ...}` (a warning, not a refusal), and `open
  ../../process/guards/programs.yaml: no such file or directory`.
- S-3 `TestUnclearReachRunsModule`, S-4 `TestDocChangeRunsNone`, S-3b `TestEmbeddedAndTestdataTouch`, S-7
  `TestAskAndTouched`, S-8 `TestRippleStopsAtPassingContract`, S-9 `TestFilterReasons`: `not implemented`.
- S-5 `TestPassedOnSameInputsReused`: `first: {...} not implemented`.
- `TestChoose`: `{Run:[] Left:map[]}` and `"x" wants "x/x_test.go::TestX": false`.
- Contract `TestContractProgramsRunSendsWithinAssume` and `TestContractProgramsRunTakesTheAnswer`: `not
  implemented`.

## Design output

Bottom line: built. `se test` now runs the AND of the ask and the touched set, then the tool filter, and names why
each other test did not run. A direct `go test`, `pytest` or `npx jest` of the agent is refused today, with the
remedy `se test`. The ripple stops at a passing contract. `gofmt`, `go vet` and `go test ./...` pass in `se/`.

For the person:

- How the three sets combine, in one run of `se test internal/work internal/log` after a change to `items`:
  touched is `items` and `work`; the ask is `work` and `log`; the AND is `work`. The filter then stops `work`
  when it passed before and the `items` contract suite still passes. The answer lists each reason with a count,
  for example `1 not run: not touched by the change` and `1 not run: stopped at a passing contract`.
- `se test --all` changed meaning: it is the ask "all", so it runs only the touched tests. On a clean tree it runs
  nothing. Six old acceptance cases ran `se test --all` on a clean tree; each now first changes `go.mod`.
- A direct test command is now refused by default (setting `step.test.manual`, default `refuse`). Before, it
  passed with a warning. A person can set it back to `allow`.
- Risk taken: the contract stop needs the module's contract suite to run in the same call. A user whose contract
  suite is not asked or not touched runs as before (in doubt, it runs).

### What was built, where

- `se/internal/testsel/select.go`: `Ask` (all, or test ids, files, folders), `Choose` (the rule), `SelectAsk`,
  the reasons, and `ViaHub` (the programs door over `programs/run`).
- `se/internal/testsel/golang.go`: the Go adapter applies `Choose` per package. Touched now also covers embedded
  files and `testdata` files; the inputs hash includes them; the contract reason comes from the hash.
- `se/internal/testsel/tools.go`: the ask's names narrow pytest and Jest.
- `se/internal/testsel/testsel.go`: `se test [--all | <name>...]`; work runs skip a pass on the same inputs
  (`fresh`); `Outcome.Left` holds each reason; the answer lists the counts.
- `se/internal/checks/guard.go`: default `step.test.manual: refuse`. `install/release/checks/programs.toml`: the
  cause names "a test run outside SE's test tool".
- `se/process/guards/programs.yaml`: the three entries in PS3.1's form (guard `tests.direct`), for PS3.1 to read.
- Tests: `affected_test.go` (S-1 to S-9, `TestAskNarrowsOtherRunners`, `TestChoose`), `contract_test.go` (`programs/run` 2, as `checks`).

### How it differs from the design input

- S5 (a language with no selector runs all tests of its module) is not built. Every language with a runner has a
  selector today (Go, pytest-testmon, Jest). A language with no runner cannot run its tests at all. It keeps the
  old note "no selector for <language>: its tests run in the release suite". S-6 is not written.
- S2: `se test` still runs programs through the `sio.Programs` door. No process serves `programs/run` yet (PR1's
  `Runner.Serve` is not started in `main`), so a call through the hub would find no responder. `ViaHub` is built
  and tested on the fake hub; the switch is one line where the hub serves `programs/run`.
- S6: the guard is not registered in a Checks manifest (none exists for guards yet). Today's guard applies the
  same three entries from `programs.toml`, so the refusal works now.
- S7: the old `Select(x, base, changed, tree)` stays (CK5's dev push uses it) as `SelectAsk` with the ask "all".
- pytest and Jest: their own selection (testmon, `--changedSince`) is the touched set. The ask's names go to them
  as arguments (a folder to both; a file or test id to its language's runner). An ask that names nothing of a
  language does not start its runner. The reasons per test exist only for Go.
- Old tests changed by the bless changes: `TestGoAll`, `TestProgress`, `TestGoSelect` (one more answer line).
  The bless changes also changed `TestRealGoAdapter` (a change first), `TestDoorLogsModuleAndEntry` (refused, not warned), and
  the cases C6.v, C9.v, F27.vc, F29.vb, F29.vd, Q15.v.

### Findings for later packages

- PR1 / contracts: the answer of `programs/run` has no exit code and mixes stderr into `text`, and the ask has no
  sealed mode (C9). `ViaHub` runs a sealed test unsealed. Before `se test` moves onto the hub, `programs/run` needs
  `exit` in its answer and a `sealed` flag in its ask.
- PR1 / integration: nobody serves `programs/run` in the running `se`. The integrator or HUB1 wires
  `programs.NewRunner(...).Serve` before any caller switches.
- `ViaHub` sends `actor: agent` for every run. The caller's actor does not reach it.
- CK3.2: the contract stop is built here (S8). CK3.2's card ("a helper change with unchanged contract results
  leaves its users closed") is met by S-8; CK3.2 can be closed or re-scoped.
- CK5.2: the release suite (`All`) is the AND with "everything touched" (no change base). So it still runs every
  test without a pass on its inputs (F29.b).
- PS3.1: read `se/process/guards/programs.yaml` (blocklist/2) and drop the `programs.toml` entries.
