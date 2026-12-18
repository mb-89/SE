# RD1.6: Rewrite the app, the mains, the installer and the process model at 41% of their size

Gain: 2,143 production lines, from 3,655 to 1,512 or fewer.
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
| `se/internal/app` | 755 | 313 |
| `se/cmd/se` | 529 | 219 |
| `se/cmd/se-hub` | 90 | 37 |
| `se/cmd/se-hook` | 64 | 26 |
| `se/cmd/runme` | 62 | 25 |
| `se/internal/runme` | 16 | 6 |
| `se/internal/install` | 833 | 346 |
| `se/internal/process` | 786 | 326 |
| `se/internal/guidance` | 341 | 141 |
| `se/internal/tools` | 144 | 59 |
| `se/internal/delegate` | 35 | 14 |
| Sum | 3,655 | 1,512 |

## Moves

Each package is rewritten fresh from its tests and its contract, not trimmed: the trimming angle is used up (phase 1
of ch7/i2/research/half-the-code.md). The moves below are where the gain comes from.
- Collapse the layer: the hook and command switch of app becomes a table read from the manifests.
- One start-up path for the four mains. A shared package under cmd/ may not use os (the boundary rule refused it in step 6): put the shared parts behind the OS door, or generate the wiring of each main.
- install: install, upgrade, repair and remove as one plan-and-apply loop over the lockfile.
- process: decode the process model straight from CUE into Go values (cue.Value.Decode).
- Move oldHelp of app/old.go into internal/resolve/old-tools.yaml.

## Steps

1. Branch from main. Name the branch `rd/rd1.6-app`. Build `se` from it.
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

- The boundary rule allows os only in a package main and in the doors; step 2 broke it and step 6 reverted it.
- install_real_test and the runme tests need a real machine (SE_REAL=1).

## Done

The packages are at 1,512 lines or fewer, and every gate is green on the last commit.
Or: a report in `ch7/i2/research/half-spikes/RD1.6-report.md` gives the lines reached, what blocked each move, and
what would reach the target (proposals with their level and gain).

## Branch

Start from main. Push to `rd/rd1.6-app` only. Do not merge. Do not open a pull request.
