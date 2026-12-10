# fix-suite: the release suite's five failures (CR-13 #823 to #827, #830, #832)

## Done
- #823, #830: the real runner gives each `sh` setup step `SE_SOURCE`, the root of the source checkout under test
  (`git rev-parse --show-toplevel`). Q11.v clones it (`git clone -q "$SE_SOURCE" .`). Q4.vb copies
  `$SE_SOURCE/README.md`, SE's root README. Both notes say "SE as released (K1; lookback-1 #25): the commit a
  release would carry; before a release, the build under test (CR-13 #823)". The `sh` row of
  `se/tests/README.md` names the variable.
- #824: S3.r3c's prompt names the project, as S3.r3 does.
- #825: `se test` prints `se: progress: go tests, 60 s` on stderr each whole minute of a run (C43 use 8's form;
  Go test `TestProgress`, red first). The helper is `cli.Slow`; the installer uses it too. `cli.Term` has a new
  field `Err` for the progress lines.
- #827: each test runs once (`go test -count=1`). SE does not look for flaky tests: a failed test is the error
  finding tst-001 "<test> failed". The `Flaky` field of a result and the "is flaky" finding are gone. F27.vc now
  runs one `se test --all` on a test that always fails and wants that finding. Its `text` keeps F27's
  verification sentence, which still names a flaky test: the integrator owns that text.
- #826: the agent file `agents/se-prose-review.md` (E5): the seven F32 rules, the severity from
  `rule.doc-003.level`, one line per break. The installer writes every file of `release/agents/` and removes them
  all (Go test `TestAgentFiles`, red first). `agents/se.md` hands the prose review to that agent.
- #832: the judge sees the first 20 000 and the last 40 000 characters of a long transcript, with a line that
  says how much was cut (`headAndTail`, Go test `TestHeadAndTail`, red first).

## Runs (real mode, SE_SUITE=1, last run on commit 41b72793)

| Case | Result | Cause |
|---|---|---|
| F32.vb | pass, 7 of 7 | The SE agent started `se-prose-review`; every break found, as warnings |
| Q11.v | pass, 98 s of 120 | `se test --all` on a clone of the commit under test |
| Q15.v | pass, 71 s | One run of the 65 s test, with the progress line |
| F27.vc | pass | One run, tst-001 "TestFails failed" |
| S3.r3c | pass (4 runs: 3 pass) | Run 3 of the first round failed on the cut transcript (#832, now fixed) |
| Q4.vb | fail, 1 of 3 | See below |

- Q4.vb reads the root README of #830. It names no repository URL and no branch ("clone SE from the branch you
  want"), and a branch without a build needs Go. The newcomer listed placeholder commands and guessed a Go install.
  Criterion 1 wants "the install line of the README for Linux, with nothing missing for a machine that has only
  Git"; criterion 3 failed on the unclear URL, branch and Go. The rubric and the README now disagree. This needs a
  decision (a CR row): change the rubric, or let the README name the repository and the Go need.
- Before #830, against the `book-v1` draft, Q4.vb failed 2 of 3: "run the same line again" to update did a
  `git clone` into an existing folder. The new README says "pull, then run the same line again", which fixes it.
- An earlier S3.r3c run passed while its worker had Bash refused ("asyncAgent"), so kickoff did not run. Worker
  shell calls under the case's allow list are unreliable.
- Work tests: `go test ./...` passes; `go test ./tests/` passes; `SE_MODE=real go test ./tests/`: 145 pass, 0 fail.

## Cost
- Agent runs: 1.97 USD for 8 runs. First round: F32.vb 0.30, Q4.vb 0.04, S3.r3c 0.32, 0.19 and 0.51. Last round:
  F32.vb 0.18, Q4.vb 0.04, S3.r3c 0.39. The grader calls are not counted.

## For the next worker
- The SE agent may now start a prose review after any step that writes prose (F32 asks for it). That makes runs
  longer and dearer.
- The installer was changed for #826 (agent files) and #825 (`cli.Slow`) before the message "do not touch install"
  came. The session that removes Vale and lefthook (#828, #829) merges over these two changes.
- The branch merges concept-research (a merge, not a rebase: the branch was already pushed).
