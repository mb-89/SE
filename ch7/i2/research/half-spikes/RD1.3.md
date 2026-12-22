# RD1.3: Rewrite the guard and its shell reader at 41% of their size

Gain: 3,006 production lines, from 5,141 to 2,135 or fewer.
estimate_min: 540

## Packages

The counts are from branch claude/happy-tesla-va0d5i-night-half at step 19 (2026-12-18).
Measure with the count of the goal. Run it in `se/`:

```
python3 - <<'PY'
import os
n={'prod':0,'test':0}
for d,_,fs in os.walk('.'):
    if '/testdata' in d or '/fixtures' in d: continue
    for f in fs:
        if not f.endswith('.go'): continue
        s=open(os.path.join(d,f),errors='ignore').read()
        if 'Code generated' in s[:500]: continue
        k='test' if f.endswith('_test.go') else 'prod'
        n[k]+=sum(1 for l in s.split('\n') if l.strip() and not l.strip().startswith('//'))
print(n)
PY
```

For one package, run the same script inside its folder (it counts the sub-folders too).

| Package | Prod lines today | Target |
|---|---|---|
| `se/internal/checks` | 3,753 | 1,560 |
| `se/internal/checks/boundary` | 422 | 175 |
| `se/internal/guard` | 298 | 123 |
| `se/internal/process/guards/shell` | 668 | 277 |
| Sum | 5,141 | 2,135 |

## Moves

Each package is rewritten fresh from its tests and its contract, not trimmed: the trimming angle is used up (phase 1
of ch7/i2/research/half-the-code.md). The moves below are where the gain comes from.
- One shell reader. `internal/checks/shell.go` and `process/guards/shell/lex.go` are two lexers of one language (the second is a port of the first, with a PowerShell mode). Make one lexer that keeps what the old guard needs. It needs redirect targets, the end of each word, subshell marks and the raw quotes that decide whether $VAR and ~ expand. A named dependency may replace both: mvdan.cc/sh/v3/syntax (bash only; the PowerShell mode stays ours). Report it in "New dependencies".
- The option grammar of the programs is already one table (steps 11 and 18). Turn the per-program effects (curl, wget, tar, unzip, sed, copy and link) into rows of that table where the effect is a pattern.
- Rewrite `verdict.go`, `findings.go` and `check.go` fresh from their tests: one finding builder, one level table, one merge of finding sets.
- boundary: one walker (done) and one rule table.

## Steps

1. Branch from main. Name the branch `rd/rd1.3-guard`. Build `se` from it.
2. Measure the packages with the count. Write the numbers into the first commit message.
3. Run the gates on the untouched branch. Note the tests that fail before any change.
4. Take one move at a time, the largest first. Keep each step small: one file group or one kind of change.
5. After each step, run all gates. Commit only a green step. Push it at once.
6. When a move needs a change of what SE does, stop that move. Write it as a proposal (level, ID, what changes for
   the person, lines gained, tests and claims that change) and go to the next move.
7. When the target is reached, or no move is left, write the report (see Done) and push it.

## Gates

- `gofmt -l .` gives nothing (in `se/`).
- `go vet ./...` passes, and `GOOS=windows go vet ./...` passes.
- The full test suite passes. SE's guard refuses a direct `go test` in an agent session: run `se test --all` (build
  `se` from the branch first). It selects only the tests that the uncommitted changes touch. So mark every test
  file for the run (append one unique comment line, run, remove the line again). Then it selects the whole suite,
  TestTodaysTree (the tree-wide boundary test) and the contract tests included. A log with "0 selected" is a failure.
  On a CI runner with no guard, `go test -count=1 ./...` in `se/` is the same gate.
- `python3 ch6/i2/verify65.py` prints "errors 0".
- Two tests fail in the cloud container on the baseline already: TestNoDaemonStillTakes and
  TestElementSuitesHubOff. Check them on main before the spike starts; do not count them against the spike.
- Readability is at least as before: no packed statements, no one-letter names, the comments that explain why stay.
- No behaviour is lost. Every command, request, setting, guard, check and message works the same way for the person
  and for agents. The tests are the proof: no test is deleted or weakened to make a step pass. A change of what SE
  does is a proposal for the person, not a step of the spike.
- No package-level variables (TestNoGlobalState). Only the doors under `internal/io` and a `main` may use `os`
  (the boundary rules).

## Risks and what the tests pin

- guard_test.go pins each verdict and text of the old guard, row by row (TestRead and the TestGuard* tests).
- Step 11 changed three untested command forms (rsync --link-dest DIR, git push -ofoo, install -dm). The person confirms them; see half-the-code.md, "Behaviour differences found after a merge".
- Two guards answer every tool call today (checks.Guard and the sentinel in internal/guard). Retiring the old one is a proposal at use-case level (half-the-code.md); the spike does not do it.

## Done

The packages are at 2,135 lines or fewer, and every gate is green on the last commit.
Or: a report in `ch7/i2/research/half-spikes/RD1.3-report.md` gives the lines reached, what blocked each move, and
what would reach the target (proposals with their level and gain).

## Branch

Start from main. Push to `rd/rd1.3-guard` only. Do not merge. Do not open a pull request.
