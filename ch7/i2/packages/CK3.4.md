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

## Open

- Finding for the contracts: `#Result` has no flaky mark, so the cockpit cannot show a flaky test from
  `results/tests` alone. It shows it through the finding. A later contract change can add `flaky?: bool`.
