# RD1.7: Rewrite the test runners, the page checks and the benchmark tools at 41% of their size

Gain: 2,109 production lines, from 3,594 to 1,485 or fewer.
estimate_min: 420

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
| `se/tests/runner` | 740 | 307 |
| `se/tests/pages` | 608 | 252 |
| `se/tests/contracts` | 535 | 222 |
| `se/tests/contracts/write` | 45 | 18 |
| `se/tests/cases/casegen` | 345 | 143 |
| `se/tests/cases/casegen/write` | 37 | 15 |
| `se/tests/sandbox` | 239 | 99 |
| `se/tests/sandbox/reset` | 25 | 10 |
| `se/tests/fake` | 31 | 12 |
| `se/tools/benchmark/run` | 474 | 197 |
| `se/tools/benchmark/replay` | 442 | 183 |
| `se/tools/benchmark/replay/cmd/se-replay` | 55 | 22 |
| `se/tools/benchmark` | 2 | 0 |
| `se/` (root files) | 7 | 2 |
| `se/process` | 6 | 2 |
| `se/std` | 3 | 1 |
| Sum | 3,594 | 1,485 |

## Moves

Each package is rewritten fresh from its tests and its contract, not trimmed: the trimming angle is used up (phase 1
of ch7/i2/research/half-the-code.md). The moves below are where the gain comes from.
- tests/contracts: generate the contract test cases from contracts.cue with one generator; the generated cases do not count.
- tests/pages: the page rules become data (YAML) read by one checker.
- tests/runner: one case runner for the real and the fake runs.
- tools/benchmark: run and replay share one reader and one refusal builder, on the module SDK.

## Steps

1. Branch from main. Name the branch `rd/rd1.7-tests`. Build `se` from it.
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

- verify65.py counts the contract tests per package: a generated suite must keep every case.
- tools/benchmark/run is reached only by its tests (474 lines; "Low value, high cost"). It stays.

## Done

The packages are at 1,485 lines or fewer, and every gate is green on the last commit.
Or: a report in `ch7/i2/research/half-spikes/RD1.7-report.md` gives the lines reached, what blocked each move, and
what would reach the target (proposals with their level and gain).

## Branch

Start from main. Push to `rd/rd1.7-tests` only. Do not merge. Do not open a pull request.
