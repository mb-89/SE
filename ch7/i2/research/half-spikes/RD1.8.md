# RD1.8: Rewrite the document component, the issues sync and the log at 41% of their size

Gain: 2,051 production lines, from 3,508 to 1,457 or fewer.
estimate_min: 360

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
| `se/internal/sedoc` | 1,710 | 711 |
| `se/internal/issues` | 1,337 | 555 |
| `se/internal/log` | 461 | 191 |
| Sum | 3,508 | 1,457 |

## Moves

Each package is rewritten fresh from its tests and its contract, not trimmed: the trimming angle is used up (phase 1
of ch7/i2/research/half-the-code.md). The moves below are where the gain comes from.
- issues/write.go: the write rules D6 to D15 as one rule table.
- issues fake host and internal/io/forge share one issue model.
- sedoc: one handler pipeline (read, gate, write, answer); manifests decoded straight from CUE.
- sedoc HTML adapter on an embedded html/template (page, field table, matrix): watch the escaping (marks need template.HTML).
- log: share the filter of internal/items/filter (needs the proposal on LOG1.2 R6 in half-the-code.md).

## Steps

1. Branch from main. Name the branch `rd/rd1.8-docs`. Build `se` from it.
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

- Step 15 put the sedoc gate on CUE and lost one case. The mark of a wrong criterion key, in a candidate that is not the datum, must show as unknown. Step 17 restored it; TestWrongKeyNamesItsMarks pins it. A stricter test with exact paths and allowed values is on branch half2-sedoc (commit 1197fee9, TestWrongKeyListsItsMarks): add it first.
- The four invalid se-std examples and the draft and complete cases pin the gate's errors.

## Done

The packages are at 1,457 lines or fewer, and every gate is green on the last commit.
Or: a report in `ch7/i2/research/half-spikes/RD1.8-report.md` gives the lines reached, what blocked each move, and
what would reach the target (proposals with their level and gain).

## Branch

Start from main. Push to `rd/rd1.8-docs` only. Do not merge. Do not open a pull request.
