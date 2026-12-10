# fix-suite: the release suite's five failures (CR-13 #823 to #827, #830, #832 to #837, #839)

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

- #833: the retro still removes each branch whose work is on the default branch. For each other branch it prints
  the commits not on the default branch and the date of the last one, then asks "Delete branch <name>? [y/N]".
  Yes deletes it ("removed: branch <name> (<n> commits not on main)"); no or no answer keeps it ("kept: ...").
  Go test first (red, then green). C31's line in `ch6/contracts.py` says so; `contracts.json`, `ch7/claims.md` and
  `ch7/matrix.md` are regenerated. F22.ve covers the answer no, the new F22.vf the answer yes. F22.vd unchanged.
- #834, #835: an agent step may name a model (`"model": "sonnet"` gives `claude -p --model sonnet`; Go test
  `TestAgentArgs`, red first; `se/tests/README.md` says so). Q4.vb names sonnet, starts from a clone of SE, and its
  criterion 1 is "the README's steps for Linux, with each prerequisite the README names". F27.vc's `text` names the
  one-run test (#827).

- #836 (final form, the person's words: the in-memory tests are enough, only the outside is tested against the
  real world): every case runs in memory, with the fakes, also in the release suite. Real mode runs only the agent
  runs and two measurements of the real system. Go test `TestOneMode` (red first) fixes the choice. A setup step
  with no fake in a memory case is an error. `SE_REFERENCE` and the `reference` key are gone (no case used them).
- New fakes for the cases (tests/gofake_test.go, tests/memory_test.go):
  - the `go` setup step: the programs fake answers `go list` and `go test -json` from the fake tree. Tests pass,
    or fail (`fail`), need a file (`needs`), fail when run sealed (`reach_git`, C9), or take fake time
    (`seconds`). The programs suite test `TestRealGoJSON` (SE_REAL=1) checks the real `go` answers in that form.
    Each fake key was checked: without it, the case that uses it fails.
  - the `sh_test` step: the programs fake answers `sh -c "test -f <path>"` from the fake files (F22.vd).
  - the programs fake says when a call came through `Sealed` (`InSealed`); the git fake notes each repository
    `New` makes (`Made`), and the memory world shows its `.git/HEAD` (S2.r2d).
- Moved to memory, each with its claim: C6.v (with #840's two wants), C9.v, F15.vc, F15.vd, F15.ve, F15.vh, F22.vd,
  F27.v, F27.vb, F27.vc, F29.vc, F29.vd, F30.v, F30.vb, Q15.v, S2.r2d. Q15.v: the 65 s test takes 65 s on the fake
  clock; it lost `within` and `suite` and is now a work test. No case was deleted. The integrator's later message
  said to delete S2.r2d and most Go cases; the earlier one (the person's words) said to move them. They run in
  memory now, so nothing is lost; the integrator may still delete them.
- The one check of the real `go`: the programs suite tests `TestRealGoJSON` (the real output has the form the fake
  gives) and `TestRealGoAdapter` (`se test --all` on a tiny package reads a pass, a fail and a suite-only test from
  the real `go`). Both pass with `SE_REAL=1`.
- Q2.vc stays real: a measurement of the real system, like Q2.v and Q11.v. Their notes say so.
- #837: three tiers. Work tests at every change and at gates; the release tier (`SE_SUITE=1`: the judged tests and
  the agent runs); the overhaul tier (`SE_OVERHAUL=1`: the timed tests F10.v, Q2.v, Q2.vc, Q11.v). Each tier runs
  alone: a tier run skips and counts the work tests. Go tests `TestTiers` and `TestTierRuns` (red first). The tally
  names the tiers; the runner README says so. F10.v ("within 1 minute") is now a real measurement too
  (`real_only`): a time in memory measures nothing. It passes in real mode (0.2 s).
- #839: Q4.vb's criterion 1 is "the README's install lines".
- F30.vb: its want held when SE does nothing (SE_WRONG never ran it before, it was real only). It now also wants
  the hook's report of the open test ("TestAdd has no pass since a change"). That is a change to a case want.

## Real-mode cases after #836
- Agent runs (a real model): F8.vb, F19.v, F32.vb, Q2.vb, Q4.vb, S2.r1b, S2.r2c, S2.r4b, S3.1.r4c, S3.2.r1b,
  S3.2.r2, S3.r3, S3.r3b, S3.r3c, S3.r4b, S4.r1d, S5.r2, UC6.f1, UC6.v1, _smoke.agent.
- `real_only`, a measurement of the real system (overhaul tier): F10.v (a real hook run within 1 minute), Q11.v (the wall time of SE's own suite, 98 s of
  120 in the last run), Q2.vc (a real push to dev with the real go, 6 s of 300) and Q2.v (the wall time of a real
  install on a clean machine, not run here). Q4.vb also keeps the key (an agent run).

## Runs (real mode, SE_SUITE=1, last runs on commits 41b72793 to 173a213f)

| Case | Result | Cause |
|---|---|---|
| F32.vb | pass, 7 of 7 | The SE agent started `se-prose-review`; every break found, as warnings |
| Q11.v | pass, 98 s of 120 | `se test --all` on a clone of the commit under test |
| Q15.v | pass, 71 s | One run of the 65 s test, with the progress line |
| F27.vc | pass | One run, tst-001 "TestFails failed" |
| S3.r3c | pass (6 runs: 5 pass) | The one fail was the cut transcript, before #832; 3 of 3 pass after it |
| Q4.vb | fail, 2 of 3 (one Sonnet run, after #834) | See below |

- Q4.vb, last run (sonnet, README with "RUNME starts your agent with SE"): criteria 1 and 2 pass. Criterion 3
  fails: the newcomer cannot tell whether RUNME runs from the clone it already has; the README shows only
  `se/RUNME` after its own clone line. One run, 0.04 USD.
- Q4.vb, the run before (landing page without the start line): criterion 3 failed on "how to start a session".
- Q4.vb, an earlier run (sonnet, after #834): criteria 1 and 2 pass. Criterion 3 fails: the newcomer still says the
  README gives no repository URL and no branch, so it "could not obtain the clone". The prompt now says the newcomer
  has a clone, but the model ignored that. The rubric's criterion 3 or the prompt needs one more change (a CR row).
- Q4.vb ran twice more with the default model and the #830 README before the "run once" message came: 1 of 3 both
  times (the same cause as below).
- Q4.vb after #830, before #834 (default model): 1 of 3. The README names no repository URL and no branch, and a
  branch without a build needs Go; the old criterion 1 wanted "nothing missing for a machine that has only Git".
- Before #830, against the `book-v1` draft, Q4.vb failed 2 of 3: "run the same line again" to update did a
  `git clone` into an existing folder. The new README says "pull, then run the same line again", which fixes it.
- An earlier S3.r3c run passed while its worker had Bash refused ("asyncAgent"), so kickoff did not run. Worker
  shell calls under the case's allow list are unreliable.
- Work tests: `go test ./...` passes; `go test ./tests/` passes; `SE_MODE=real go test ./tests/`: 146 pass, 0 fail before #836; after the final #836 and #837, `go test ./tests/`: 173 pass, 0 fail; `SE_WRONG=1` passes; `SE_MODE=real go test ./tests/` runs no work case (every real case is in the release suite); `SE_REAL=1 go test ./internal/io/...` passes.

## Cost
- Agent runs: 2.74 USD for 16 runs. First round: F32.vb 0.30, Q4.vb 0.04, S3.r3c 0.32, 0.19 and 0.51. Second round:
  F32.vb 0.18, Q4.vb 0.04, S3.r3c 0.39. Repeat runs: S3.r3c 0.25 and 0.28, Q4.vb 0.04 and 0.04. Q4.vb on sonnet:
  0.04, 0.04, 0.04 and 0.04. The grader calls are not counted.

## For the next worker
- The SE agent may now start a prose review after any step that writes prose (F32 asks for it). That makes runs
  longer and dearer.
- The installer was changed for #826 (agent files) and #825 (`cli.Slow`) before the message "do not touch install"
  came. The session that removes Vale and lefthook (#828, #829) merges over these two changes.
- The branch merges concept-research (a merge, not a rebase: the branch was already pushed).
