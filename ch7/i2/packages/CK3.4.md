---
id: CK3.4
title: Affected and flaky tests as errors
group: CK3
kind: feature
serves: [F26.b, F26.c]
in: [CK3.1, MSG1.2]
do: "Make unpassed affected tests and flaky tests error findings."
out: test findings
where: [se/internal/testsel/findings.go]
test: "a deliberately flaky test is an error"
names: [results/tests]
estimate_min: 70
---
# CK3.4 Affected and flaky tests as errors

Outcome: The push verdict refuses work while a test that the change reaches has no pass. A test that gave two
different results on the same inputs is a note for the repository, not an error.

## For the person

1. Three test findings, each with its own ID: `tst-001` a test failed (error), `tst-002` a test the change reaches
   has no pass since the change (error), `tst-003` a test is flaky (a note for the repository, level info).
2. Flaky means: the same test, on the same inputs hash, gave a pass once and a fail once. SE finds this from the
   results it keeps. It never runs a test twice to hunt for flakiness.
3. A flaky finding is not cleared by the next pass. It stays open until the test or the code it builds from
   changes. Rejected: "rerun until it passes", which hides the flake.
4. `tst-002` closes when the test passes on its current inputs (change a file, see the finding, run the test, see it
   close).
5. Each test result also goes to the hub value `results/tests`, so the cockpit and the work queue see it.

## Decisions

| # | Decision | Reason | Rejected |
|---|---|---|---|
| F1 | Move `findings` out of `testsel.go` into `findings.go`, and split the rule: `tst-001` failed, `tst-002` affected with no pass (today the "pending" cause of `tst-001`), `tst-003` flaky. Each has a cause, an expectation and a remedy. | DEC-U81: an ID per error that a search finds; the card's `where`. | One rule with three causes. |
| F2 | Register `finding.tst-002` and `finding.tst-003` in the Checks manifest, type text, the levels of `finding.no-example`. Default `error` for `tst-002`, `info` for `tst-003` (change at bless). | ST1.1 finding: each rule registers its own level; F26.b says error; the person: a flaky test is a note. | Fixed levels in code; flaky as an error. |
| F3 | Flaky comes from the kept results: when a run writes a result for an id and inputs that `.se/results/` already holds with the other result (pass against fail), the test is flaky. The mark is kept with the result (`flaky: true`) until its inputs change. | 8.46 (results ledger); HANDOVER: no test runs twice to find flaky tests. | A rerun with `-count=N`; background hunting (8.47). |
| F4 | A rewrite of the same tree's file keeps the earlier results for the same inputs, so a fail then a pass on one tree is still seen. | Today `keepResults` overwrites and loses the fail. | A separate ledger file. |
| F5 | "Skip" and "pending" are no results for F3. Only pass and fail count. | A skip is not a different outcome of the code. | Count skips. |
| F6 | Write `results/tests` on the hub after each run: one `#Result` per test (`test`, `inputs`, `pass`, `duration` from `go test -json` `Elapsed`). The flaky mark has no field there; the finding carries it. | The card's `names`; `contracts.cue` stays unchanged. | Add `flaky` to `#Result` (a contract change, not mine). |

## Interfaces

| Way | Who calls | Through what | Request | Answer |
|---|---|---|---|---|
| Findings of a run | `se test`, `Pending` (PostToolUse), the release suite | Go function `testsel.Findings(tests []Result) []api.Finding` in `findings.go` | the results of the run, with their flaky marks | findings `tst-001`, `tst-002`, `tst-003`, and a closed finding per test file that ran |
| Into the verdict | `checks.Apply` (CK1.1) | findings into `findings/checks` | - | the push verdict (CK1.2) refuses on each error |
| Test results | this package (instance `checks`), read by `pages` and `work` | hub value `results/tests` (`many: set`, key `test`) | - | `#Result {test, inputs, pass, duration}` |
| Kept results | this package | file `.se/results/<tree>.json` (`results/1`); `Result` gains `flaky` | - | - |
| Levels | person | `se cfg set finding.tst-003 warn --project --why <text>` | `settings/set` | `settings/effective` |

## Tests

Element tests in `se/internal/testsel/findings_test.go`, programs fake with recorded `go test -json` output:

- T-1 `TestDeliberatelyFlakyIsNote` (the card, changed at bless): the fake gives fail, then pass, for one test on
  unchanged inputs. The second run gives `tst-003` with severity info, and the push verdict does not refuse on it.
- T-2 `TestFlakyStaysUntilInputsChange`: a third pass on the same inputs keeps `tst-003`; a change of the test file
  and a pass close it.
- T-3 `TestAffectedNoPassThenCloses` (F26.b): change a file; `Pending` gives `tst-002`; run the test to a pass; the
  finding closes.
- T-4 `TestSkipIsNotFlaky`: skip then pass gives no `tst-003`.
- T-5 `TestRewriteKeepsEarlierResult`: two runs on one tree keep the first fail for F3.
- Contract, as the instance `checks`: the three `results/tests` rows of the verification list.

## Changes at bless

- The person: "flaky tests are a finding/note for the repo. otherwise ok". So `tst-003` is a finding at level info
  (a note), not an error. It does not stop a push. The person can raise it with `se cfg set finding.tst-003 error`.
  The outcome, F2 and T-1 changed to match. The rest of the design input stays.

## Red

The IDs in the lines below are the IDs of the build (`tst-004`, `tst-005`); see "Design output".

- T-1 `TestDeliberatelyFlakyIsNote`: `findings_test.go:56: flaky: [] [... m/b ... m/b]`. Fail then pass ran twice,
  but no note: SE had no flaky rule.
- T-2 `TestFlakyStaysUntilInputsChange`: `findings_test.go:74: third pass: [] [2 runs]`. The second pass was kept as
  a pass, so the third run did not start and no note was open.
- T-3 `TestAffectedNoPassThenCloses`: `findings_test.go:91: pending: [{Rule:tst-001 ... Cause:TestB has no pass
  since a change it builds from ...}]`. The affected test had the rule of a failed test.
- T-4 `TestSkipIsNotFlaky`: green before the build. It guards F5.
- T-5 `TestRewriteKeepsEarlierResult`: `findings_test.go:142: {... Tests:[TestA pass, TestA2 pass]}`. The second
  run on tree `t1` lost the fail of TestB.
- Contract `results/tests` 1 to 3: `not built` (the stub of `PublishResults`).

## Open

- Finding for the contracts: `#Result` has no flaky mark, so the cockpit cannot show a flaky test from
  `results/tests` alone. It shows it through the finding. A later contract change can add `flaky?: bool`.

## Design output

### For the person

1. Change at bless applied: a flaky test is a note at level info, not an error. It never stops a push. Raise it
   with `se cfg set finding.tst-005 error --project --why <text>` if you want it to block.
2. The rule IDs differ from the design input. `tst-002` and `tst-003` already exist in Checks (a contract use with
   no test, a stale I/O suite). So "affected, no pass" is `tst-004` (error) and "flaky" is `tst-005` (info).
3. Flaky means a pass and a fail on the same inputs in the kept results. SE never runs a test twice to find it. The
   pass of a flaky test does not count as a pass, so the test runs at each `se test` until its inputs change.
4. Risk: `results/tests` has a writer (`PublishResults`) and its three contract tests, but nothing calls it yet. The
   `se test` path has no hub port today; the same holds for `checks.Publish`.

### What was built

- `se/internal/testsel/findings.go`: the three rules, `findings`, the flaky tally of the kept results (`kept`,
  `markFlaky`) and `PublishResults` for `results/tests`.
- `results.go`: `Result` gains `flaky` (kept in `.se/results/<tree>.json`) and the seconds it took (not kept). A
  rewrite of one tree's file keeps the earlier results of the tests the new run did not give (F4). `passed` leaves
  out a flaky pass.
- `golang.go`: `goResults` and `goRun` also give the `Elapsed` seconds of each test.
- `testsel.go`: `run` marks flaky results before it keeps them.
- Checks: `tst-004` and `tst-005` in the rule levels and expectations; `finding.tst-004` (default error) and
  `finding.tst-005` (default info) with a help topic each in `se/internal/registry/manifests/checks.yaml`. The
  fixtures of the built-in manifests and of the default settings were written again with `-update`.

### Differences from the design input

- The IDs `tst-004` and `tst-005`, for the reason in "For the person" 2. Rejected: renumber the old Checks rules,
  which would change rules that other packages and findings files use.
- The level of the flaky note is info, from the change at bless.
- F3: a flaky pass is no kept pass. The design input left open whether the test runs again. Running it again keeps
  the note open on each run with no extra rule, and it is not a hunt: each run is one the caller asked for.
- `TestEveryOldRuleHasAnExpectation` in `checks` counted 17 rules. It counts 19 now, with a comment.

### Findings for later packages

- `results/tests` needs a caller: the instance `checks` must get a hub port in the `se test` path. The same gap
  holds for `findings/checks`.
- The example of `results/tests` in `contracts.cue` says `inputs: =~"^5d2a"`, but its fixture holds `9c1e07`. The
  contract test checks against the fixture. A later contract change can align the two.
- `#Result` has no flaky field, as the design input said. The cockpit sees a flaky test only through `tst-005`.
- The kept results of one tree now grow with each run on that tree. A tree is a commit and its change hash, so the
  growth stops when the tree changes.

### Time

- **Work:** 16
- **Overhead:** 5 (reading the card, the checks rules and the kit; the full test run)
- **Lost:** 2 (the ID clash with the old `tst-002` and `tst-003`; the settings fixture needed a second `-update`)
