# RD1.9: Rewrite the learning element and the agent binding at 41% of their size

Gain: 1,411 production lines, from 2,408 to 997 or fewer.
estimate_min: 300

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
| `se/internal/learn` | 1,125 | 467 |
| `se/internal/learn/retro` | 152 | 63 |
| `se/internal/agent` | 177 | 73 |
| `se/internal/agent/bridgehead` | 295 | 122 |
| `se/internal/agent/typed` | 200 | 83 |
| `se/internal/agent/plugin` | 172 | 71 |
| `se/internal/agent/statusbar` | 157 | 65 |
| `se/internal/agent/start` | 70 | 29 |
| `se/internal/agent/doors` | 60 | 24 |
| Sum | 2,408 | 997 |

## Moves

Each package is rewritten fresh from its tests and its contract, not trimmed: the trimming angle is used up (phase 1
of ch7/i2/research/half-the-code.md). The moves below are where the gain comes from.
- learn: one log reader for the retro and the miner; the op-log format checked by one function (started).
- agent: the hook events and their answers as one table; the plugin generated from the registry in one loop.
- statusbar and bridgehead: one renderer of the band values.

## Steps

1. Branch from main. Name the branch `rd/rd1.9-learn`. Build `se` from it.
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
  `se` from the branch first). It selects only the tests that the uncommitted changes touch, so mark every test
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

- internal/agent/transcript.go is reached only by its tests (about 150 lines; "Low value, high cost").
- The plugin output is checked against a golden file: keep it byte for byte.

## Done

The packages are at 997 lines or fewer, and every gate is green on the last commit.
Or: a report in `ch7/i2/research/half-spikes/RD1.9-report.md` gives the lines reached, what blocked each move, and
what would reach the target (proposals with their level and gain).

## Branch

Start from main. Push to `rd/rd1.9-learn` only. Do not merge. Do not open a pull request.
