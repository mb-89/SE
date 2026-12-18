---
id: CK1.8
title: se test keeps the output of a failed test
group: CK1
kind: fix
where: [se/internal/testsel/, se/internal/checks/]
estimate_min: 90
---
# CK1.8 se test keeps the output of a failed test

Outcome: when `se test` has a failed test, the person or an agent reads why it failed in the answer and in one
file that the answer names, and so can fix it without running `go test` by hand.

Bottom line: today the Go adapter reads only the pass, fail and skip events of `go test -json` and drops the output
events. So `.se/results/<tree>.json` holds only "fail". The fix keeps the output of each failed test in
`.se/results/<tree>.log`, shows its first lines under the test in the answer, and names the file. The second half
of the card (`se test --all` on a clean tree runs all tests) goes against the CK3.1 bless (S9). I keep S9 and make
the answer say why it selected none.

## For the person

1. **The card's second half goes against your CK3.1 bless.** You decided that `--all` is the ask "all", ANDed with
   the touched set (S9): on a clean tree it runs nothing. The card asks for all tests, "or say why". I take "say
   why": the answer then says "no file changed since HEAD, so no test is touched". I do not change S9.
2. **Risk of that choice:** an agent still has no way to get a baseline of all tests, because the guard refuses
   `go test` by hand. Only the release suite runs every test. If you want a baseline, send it back, or I open
   "→ new card: se test runs every asked test on request (a baseline)".
3. **The output is kept in a plain text file**, `.se/results/<tree>.log`, beside the results JSON. I rejected a
   field in the results JSON: its escapes make the output hard to read, and it would change the `results/1`
   format.
4. The answer shows at most 5 lines of each failed test, below its `<id>: fail` line. The file holds up to 200
   lines per test.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| O1 | The Go adapter keeps the `output` events of `go test -json` per top-level test, its subtests included. It keeps them only for a test that failed. | The output is the cause; a pass needs none (DEC-U62). | Keep all output: large, and nobody reads it. |
| O2 | A package that does not build, or stops before its tests (a panic in `TestMain`), gives each of its tests the package's output: the `build-output` events of its import path, its package-level `output` events, and the stderr of `go test` when both are empty. | Today such a test shows "fail" with no cause; this was one of the two cases in CI1.3. | Leave a build failure to `se check`: `se check` does not build test files. |
| O3 | The run writes `.se/results/<tree>.log` when a test failed: per failed test a line `=== <id>: fail`, then its output. A run with no failure removes the log of its tree. | Plain text, readable with one file read; one file per run, like the results JSON. Removal keeps no stale cause. | A field in `results/1`: hard to read, a format change. One file per test: many files, and the ids hold `/` and `::`. |
| O4 | Per test at most 200 lines: the first 100 and the last 100, with one line "… <n> lines left out". | A panic loop or a large dump must not fill the disk. | No cap. |
| O5 | The answer gives, below each `<id>: fail` line, up to 5 indented lines of its output, without the framing lines of `go test` (`=== RUN`, `--- FAIL`, `=== PAUSE`, `=== CONT`). The warning of the failed tests names the log in its remedy. | The agent sees the cause at once; the file has the rest. | Print all output: long answers for many failures. |
| O6 | The finding `tst-001` of a failed test says "`<Test>` failed: `<first output line>`" and its remedy names the log. | The cockpit and the hook show findings, not the answer. | Unchanged finding. |
| O7 | Python and Jest keep what their tools give: the reason after ` - ` on pytest's `FAILED` line, and Jest's `failureMessages`. | Same rule for every adapter (DEC-U52: no old exception). | Go only. |
| O8 | `se test` with no file changed since HEAD and 0 selected adds the line "no file changed since HEAD: no test is touched (S9)". | The card's "say why"; S9 is a bless of the person. | Run every test on a clean tree: reverses S9. |
| O9 | `passed()` reads only the `.json` files of `.se/results/`. | The log is not a result. | |

`se/internal/checks/` needs no change, I expect: the findings come from `testsel.findings` and go through
`checks.Apply` as today. If the build shows otherwise, the design output says so.

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Run tests | person, agent | CLI `se test [--all \| <name>...]` (unchanged) | the arguments | `cli.Answer` as today; new: up to 5 indented output lines below each `<id>: fail`; the warning "`<n>` tests failed: …" with the remedy "read `.se/results/<tree>.log`, fix them, then se test"; on a clean tree the line of O8 |
| Failure output | agent, person | file `.se/results/<tree>.log`, written by E7 (owner `checks`) | none | text: per failed test `=== <id>: fail`, then its output lines (O4 cap) |
| Results | hub, other modules | file `.se/results/<tree>.json`, call `E7.results_for {tree}` | `{tree}` | `Results` (`results/1`), unchanged |
| Finding | E6 | `checks.Apply` | `api.Finding` `tst-001` | cause "`<Test>` failed: `<first line>`", remedy names the log |
| Go tool | the Go adapter | programs door, `go test -json -count=1 …` (unchanged) | args | stdout events: `output`, `build-output`, `pass`, `fail`, `skip`; stderr |

## Tests

All in `se/internal/testsel/`, with the fake programs door (no real `go`):

- T1 `TestFailedOutputKept` (card): a planted failing test with a subtest. `se test` gives its failure lines below
  `<id>: fail`, and the log holds them. The output of a passing test is not in the log.
- T2 `TestBuildFailureOutputKept`: `build-output` events of a package that does not build reach each of its tests;
  with no events, the stderr does.
- T3 `TestFailedOutputCapped`: 1000 output lines give 200 lines and the line "… 800 lines left out".
- T4 `TestLogRemovedWhenGreen`: a second run on the same tree with no failure removes the log.
- T5 `TestCleanTreeSaysWhy` (card, per O8): no change since HEAD gives 0 selected and the line of O8.
- T6 `TestFailedFindingNamesLog`: the `tst-001` finding carries the first output line and names the log.
- T7 `TestPytestAndJestReasonKept`: the pytest reason and the Jest failure message reach the log.
- T8 `TestPassedReadsOnlyJSON`: a log in `.se/results/` does not disturb the reuse of kept passes.

Live check for the design output: the built `se test` in a scratch Go module with one planted failing test.

## Open

- A baseline of all tests is not possible through SE (For the person, point 2). → new card: se test runs every
  asked test on request (a baseline), if the person wants it.
- The card's test "`se test --all` on a clean tree selects more than 0 tests" is replaced by T5, per S9.
  → mb-89/SE#2797
