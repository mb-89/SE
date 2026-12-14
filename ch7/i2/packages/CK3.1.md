---
id: CK3.1
title: Affected tests only
group: CK3
serves: [F29.a, F29.b, DEC-8f, DEC-8g]
in: [CK1.1, PR1, MSG1.2]
where: [se/internal/testsel/select.go]
---
# CK3.1 Affected tests only

For the person:

- Tests run only through SE's test tool. A direct test command by the agent (`go test`, `pytest`, `npx jest`) is
  refused and names `se test` instead.
- SE runs only the tests a change is proven to reach. In doubt, a test is not counted as affected; the release
  suite still runs everything (F29.b).
- For Go, the proof comes from Go's own package graph and test cache: after a one-file change only the packages
  that build from that file run, and a test that passed before on the same inputs is not run again.
- Choice for GN5-1/GN5-4 (suites that are not Go): a language with no selector runs all tests of each affected
  module, as DEC25 says, rather than scoping the time budget to Go.
- Left out: stopping the ripple at a passing contract (DEC-8g, CK3.2), tests in the background.

## What the package does

It ports old SE's `testsel` selector (`go list -deps -test -json`, the inputs hash per test, results kept per
tree) onto the programs module of PR1, and adds the refusal of a direct test command. It is DEC25's lower layer:
the Go adapter of the selector port.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| S1 | Port `testsel.Select` and its Go selector (`golang.go`) into `select.go`: the changed files are mapped to the packages that build from them (with their tests), through `go list -deps -test -json`. | Reuse: old SE's selector works and has tests. DEC25: Go's test cache is the first adapter. | A new selector. |
| S2 | Every program run (`go list`, `go test`) goes through `programs/run` (PR1), not `os/exec`. | C38: one place starts programs; the contract rows (`programs/run` 2). | Old SE's direct runs through `sio.IO`. |
| S3 | "Affected" needs proof: a test is affected when a changed file is among the files its package builds from. A changed file that no package builds from (a doc, a fixture outside `testdata`) affects no Go test. A file whose reach is unclear (a `go.mod` change, an embedded file pattern) affects all tests of its module. | F29.b: in doubt, not affected; but a module-wide input reaches all. | Treat every unclear change as reaching nothing: a `go.mod` change would run no tests. |
| S4 | Reuse: a test whose inputs hash equals that of its last pass is not run (old `Reused`). The results are kept per tree (old `results.go`). | F15, old behaviour. | Rely on Go's cache alone: SE could not report the reuse. |
| S5 | A language with no selector runs all tests of each affected module and says so in one note. | DEC25 (CR-18). This answers GN5-1/GN5-4 for this package. | Scope Q2 to Go only: other suites would go untested. |
| S6 | The direct test command: three entries in the block list of PS3.1's format, `se/process/guards/programs.yaml`, guard `tests.direct`, matches `go test`, `pytest`, `npx jest`, cause "a test run outside SE's test tool", remedy "se test". The guard is registered in the Checks manifest. It takes effect when PS3.1's responder runs. | Old SE's `programs.toml` entries (`step.test.manual`), ported to a refusal; F29.a. | A check inside `se test`: it cannot see a direct command. |
| S7 | `se test` (old command) keeps its words; its body calls the new `Select`. | No special treatment of single commands; the old tests of `se test` stay green. | A new command name. |

## Ports and message types

- Calls `programs/run` (`request` → `answer`). Uses CK1.1's finding shape for test failures.
- The guard entry is read by PS3.1's `guard/check`.

## Tests

Contract (`se/internal/testsel/contract_test.go`, as the instance `checks`): `programs/run` within assume; the
example's answer taken.

Element (`se/internal/testsel/select_test.go`, programs fake with a recorded `go list` output):

- S-1 `TestOneFileChangeRunsSmallSubset` (the card): a change in one package runs that package's tests and its
  importers', not the module.
- S-2 `TestDirectTestCommandRefused` (the card): `go test ./...` from the agent is refused by `tests.direct` with
  the remedy `se test` (through PS3.1's verdict; until PS3.1 merges, the entry is checked to load and match).
- S-3 `TestUnclearReachRunsModule`: a `go.mod` change.
- S-4 `TestDocChangeRunsNone`.
- S-5 `TestPassedOnSameInputsReused`.
- S-6 `TestLanguageWithoutSelectorRunsModule`.
- The old `testsel` tests pass after the port.
