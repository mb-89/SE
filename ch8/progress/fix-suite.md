# fix-suite: the release suite's five failures (CR-13 #823 to #826)

## Done
- #823: the real runner gives each `sh` setup step `SE_SOURCE`, the root of the source checkout under test (`git
  rev-parse --show-toplevel`). Q11.v clones it (`git clone -q "$SE_SOURCE" .`). Q4.vb copies
  `$SE_SOURCE/book/README.md`. Both notes say "SE as released (K1; lookback-1 #25): the commit a release would
  carry; before a release, the build under test (CR-13 #823)". The `sh` row of `se/tests/README.md` names the
  variable.
- #824: S3.r3c's prompt names the project, as S3.r3 does.
- #825: `se test` prints `se: progress: go tests, 60 s` on stderr each whole minute of a run (Go test
  `TestProgress`, red first). The line uses C43 use 8's form, "<operation>, <n> s", the form `RUNME setup` already
  prints. CR-13 #825's words say "<n> s, running <what>"; the case checks only "se: progress: ". The integrator
  decides which form is right. The helper is `cli.Slow`; the installer uses it too. `cli.Term` has a new field
  `Err` for the progress lines.
- #825, the run count (the integrator's option b): each test runs once (`-count=1`). A work run runs a second time
  each test that took under 10 s (the `Elapsed` of `go test -json`). A pass and a fail is flaky, as before. A test
  of 10 s or more runs once and is not checked for flakiness in that run. Without this rerun, F27.vc would fail.
- #826: the agent file `agents/se-prose-review.md` (E5): the seven F32 rules, the severity from
  `rule.doc-003.level`, one line per break. The installer writes every file of `release/agents/` and removes them
  all (Go test `TestAgentFiles`, red first). `agents/se.md` hands the prose review to that agent.

## Runs (real mode, SE_SUITE=1)

| Case | Result | Cause |
|---|---|---|
| F32.vb | pass, 7 of 7 | The SE agent started `se-prose-review`; it found 11 breaks, all warnings |
| Q11.v | pass, 100 s of 120 | `se test --all` on a clone of this commit |
| Q15.v | pass, 71 s | One run of the 65 s test, with the progress line |
| Q4.vb | fail, 2 of 3 | See below |
| S3.r3c | 2 of 3 runs pass | See below |

- Q4.vb ran against `book/README.md` of branch `book-v1`, copied in and not committed. It is not on
  concept-research yet. The judge failed criterion 3: the README says "To update SE later, run the same line
  again", and `git clone` into an existing `~/.se` fails. That is a defect of the README draft, not of the case.
- S3.r3c, run 3 failed. The agent did answer the person before the worker's result. But the run was long: after
  kickoff, the SE agent also started `se-prose-review` on `ch6/goals.md`. The judge sees only the last 60000
  characters of the transcript (`clip` in `tests/judged_test.go`), and the early answer fell out. The judge said
  "the earlier text in the transcript is cut off". The fix is in the runner, outside these rows.
- S3.r3c, run 2 passed, but its worker had Bash refused ("asyncAgent"), so kickoff did not run. Worker shell calls
  under the case's allow list are unreliable.
- Work tests: `go test ./...` passes; `go test ./tests/` passes; `SE_MODE=real go test ./tests/`: 145 pass, 0 fail.

## Cost
- Agent runs: 1.37 USD for 5 runs (F32.vb 0.30, Q4.vb 0.04, S3.r3c 0.32, 0.19 and 0.51). The grader calls are not
  counted.

## For the next worker
- S3.r3c stays flaky until the judge sees the start of a long transcript (keep the head and the end).
- The SE agent may now start a prose review after any step that writes prose (F32 asks for it). That makes runs
  longer and dearer.
- Q4.vb needs `book/README.md` on the branch under test, and a correct update line in it.
