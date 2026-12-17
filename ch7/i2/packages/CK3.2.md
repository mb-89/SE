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
current inputs at any earlier run, not only in the same run.

## For the person

1. CK3.1 already built the shortcut for one case: the helper's contract suite runs in the same `se test` call. This
   package re-scopes the card to the case that is still open: the suite is not in this call.
2. New: SE looks up the kept results of the suite. When each suite test has a pass for its current inputs, the users
   stay closed. They do not run and they get no "affected, no pass" finding.
3. When no such pass is kept, the users run as before (in doubt, they run). SE does not start the suite on its own:
   that would break the rule "only what the caller asks for".
4. Example: you change `items`, then run `se test internal/work`. The `items` suite passed earlier on this code. So
   `work` does not run; the answer says "stopped at a passing contract".
5. Risk taken: a kept pass can come from another tree. The suite's inputs hash includes every file it builds from,
   so the same hash means the same code.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| C1 | Move the contract logic of CK3.1 (`suiteOK`, the contract branch of `goInputs`) into `contract.go`, behind one function `contractHeld(module) bool`. | The card's `where`; one place for the rule. | Leave it in `golang.go`. |
| C2 | `contractHeld` is true when the suite ran in this call and passed, or when each test of the suite has a kept pass for its inputs now (`passed()` over `.se/results/`). | F29.c: "keep their results", not "ran now". | Only a run in the same call (CK3.1 today). |
| C3 | No kept pass: the user's inputs hold the helper's code, so the user runs. The suite is never added to the ask. | F29.b (in doubt, run); CK3.1 S9 (the AND rule). | Start the suite first on its own. |
| C4 | The same rule applies in the dry selection that `Pending` uses. So the PostToolUse hook gives no open finding for a closed user. | "Closed" means no open finding (F26.b, CK3.4). | Shortcut only in `se test`. |
| C5 | A suite with a test that is not a pass for its inputs now (fail, pending, none) does not hold. | One failed contract test means the contract changed. | A majority rule. |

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

## Open

- None for the person. CK3.1 noted that this card could be closed. I keep it, re-scoped to C2 to C4.
