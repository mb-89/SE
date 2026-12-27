---
id: CK3.2
title: Contract shortcut
group: CK3
kind: feature
serves: [F29.c]
in: [CK3.1, MSG1.2]
do: "Treat users as unaffected while contract results hold."
out: contract shortcut
where: [se/internal/testsel/contract.go]
test: "a helper change with unchanged contract results leaves its users closed"
estimate_min: 60
---
# CK3.2 Contract shortcut

Outcome: After a change to a helper, the users of that helper stay closed when its contract suite passed for its
current inputs. The pass may come from any earlier run, not only from the same run.

## For the person

1. CK3.1 already built the shortcut for one case: the helper's contract suite runs in the same `se test` call. This
   package re-scopes the card to the case that is still open: the suite is not in this call.
2. New: SE looks up the kept results of the suite. When each suite test has a pass for its current inputs, the users
   stay closed. They do not run and they get no "affected, no pass" finding.
3. When the suite neither passes in this run nor has such a pass, the users run. SE does not start the suite on its own:
   that would break the rule "only what the caller asks for". A user needs no pass of its own (C3).
4. Example: you change `items`, then run `se test internal/work`. The `items` suite passed earlier on this code. So
   `work` does not run; the answer says "stopped at a passing contract".
5. Risk taken: a kept pass can come from another tree. The suite's inputs hash includes every file it builds from,
   so the same hash means the same code.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| C1 | Move the contract logic of CK3.1 (`suiteOK`, the contract branch of `goInputs`) into `contract.go`, behind one function `contractHeld(module) bool`. | The card's `where`; one place for the rule. | Leave it in `golang.go`. |
| C2 | `contractHeld` is true when the suite ran in this call and passed. It is also true when each test of the suite has a kept pass for its inputs now (`passed()` over `.se/results/`). | F29.c: "keep their results", not "ran now". | Only a run in the same call (CK3.1 today). |
| C3 | Corrected on 27 Dec 2026 (provisional). A user is closed when each change that touches it lies in another module. The contract of that module did not change, nor did what its tests expect in a test file or a data file. It uses what changed, and it passes, in this run or by a kept pass. A test of it that uses what changed has to run and pass. One that skipped itself, whole or in a case, proves nothing. The test of a real door does so without `SE_REAL=1`. It needs no kept pass of its own. The suite is never added to the ask. | F29.b says: in doubt, a test is not affected. F29.c asks only that the contract tests keep their results. CK3.1 S9 (the AND rule). | The user runs when it has no kept pass, as C3 said before. That read F29.b the other way round, and in a new clone no contract stopped anything. |
| C4 | The same rule applies in the dry selection that `Pending` uses. So the PostToolUse hook gives no open finding for a closed user. | "Closed" means no open finding (F26.b, CK3.4). | Shortcut only in `se test`. |
| C5 | A suite with a test that is not a pass for its inputs now (fail, pending, none) does not hold. | One failed contract test means the contract changed. (27 Dec 2026, provisional: a suite test that the change does not touch keeps its result. It holds unless its last result was a fail.) | A majority rule. |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Run tests | person, agent | CLI `se test [--all \| <name>...]` (unchanged) | the arguments | `cli.Answer` as in CK3.1; a closed user is counted under `not run: stopped at a passing contract` |
| Open tests after an edit | the PostToolUse hook, through `testsel.Pending(x, path)` | Go call (unchanged) | the changed path | findings `tst-001`; a closed user gives none |
| Contract rule | `golang.go` | Go function `contractHeld(s selection, md checks.Module, inputsNow map[string]string) bool` in `contract.go` | the module of `modules.yaml`, the suite's inputs hash per test | true or false |
| Kept results | this package | file `.se/results/<tree>.json` (`Results`, unchanged) | - | each test's result with its inputs hash |

No new hub message and no new port. The contract tests of the instance `checks` (`programs/run`) stay as CK3.1 built
them.

## Tests

Element tests in `se/internal/testsel/contract_test.go`, with the programs fake and a recorded `go list` output:

- K-1 `TestHelperChangeKeepsUsersClosed` (the card): change `items`; the `items` suite has a kept pass for its new
  inputs; ask `work` only. `work` does not run; its reason is "stopped at a passing contract".
- K-2 `TestNoKeptPassRunsUsers`: the same change with no kept suite pass: `work` runs.
- K-3 `TestFailedSuiteTestOpensUsers`: one suite test has a kept fail for the inputs now: `work` runs.
- K-4 `TestPendingSkipsClosedUser`: `Pending` gives no finding for `work` after the change of K-1.
- K-5 `TestSameCallStillWorks`: CK3.1's S-8 stays green with the logic moved.

## Red

- K-1 `TestHelperChangeKeepsUsersClosed`: `contract_test.go:129: {... Tests:[{ID:b/b_test.go::TestB Result:pass ...}] ...} <nil> ["test -json -count=1 -run ^(TestB)$ m/b"]`.
  Right reason: `b` ran, because its inputs held the code of `c` and not the suite.
- K-2 `TestNoKeptPassRunsUsers`: green before the build. It guards C3: with no kept pass, `b` must still run.
- K-3 `TestFailedSuiteTestOpensUsers`: green before the build. It guards C5: a kept fail must not hold.
- K-4 `TestPendingSkipsClosedUser`: green before the build. In `Pending`, the suite of `c` is touched, so it is in
  the dry run. Its kept pass leaves it out as "passed before", and CK3.1's same-call rule then holds the contract.
- K-5 is CK3.1's S-8 `TestRippleStopsAtPassingContract`, unchanged. It stays green.

## Open

- None for the person. CK3.1 noted that this card could be closed. I keep it, re-scoped to C2 to C4.

## Design output

### For the person

1. Outcome reached. You change a helper, then run `se test` on its users only. When the helper's contract suite has
   a kept pass for the code now, the users do not run. The answer counts them under "stopped at a passing contract".
2. With no kept pass, or with one kept fail, the users run as before. SE never starts the suite on its own.
3. The hook (`Pending`) already gave no finding for such users before this package. There the suite is part of the
   dry run, and its kept pass held the contract. K-4 now locks that in.
4. Risk: a kept pass from another tree counts. The suite's inputs hash holds each file it builds from, so the same
   hash means the same code.

### What was built

- `se/internal/testsel/contract.go`: `suiteOf`, `contractHeld`, `keptContracts` and `throughContract`.
- `golang.go`: `goModuleTests` keeps the files and tests of every package with tests. Before the first group runs,
  `keptContracts` marks each module whose suite does not run in this call and holds by its kept results. `goInputs`
  asks `throughContract` for each file.
- Tests K-1 to K-4 in `contract_test.go`. K-5 is CK3.1's S-8, unchanged.

### Differences from the design input

- C1: the same-call part of the rule (`suiteOK` filled after a group runs) stays in `golang.go`. It reads the
  results of the run loop there. Only the kept-result rule and the file swap moved to `contract.go`.
- `contractHeld` takes the selection, the module and the inputs per suite test, as designed. The "ran in this
  call" case stays in the shared map, not in the function.
- A suite's inputs can go through another module's contract. `keptContracts` repeats until nothing changes, at
  most once per module and once more.

### Findings for later packages

- K-2, K-3 and K-4 were green before the build. They are guards, not red tests. Only K-1 showed the gap.
- A suite file marked `se: suite-only` leaves a work run. Then `Pending` uses the kept-result rule too. No test
  covers that case yet.
- When a suite starts to hold, its users get a new inputs hash once (the suite file in place of the code). They run
  once more. This is "in doubt, run" (F29.b) and costs one run.

### Time

- **Work:** 7
- **Overhead:** 4 (reading the brief, the records and the code; the full test run)
- **Lost:** 0
