# RD1.1: Rewrite the hub, the module SDK and the message kit at 41% of their size

Gain: 3,689 production lines, from 6,305 to 2,616 or fewer.
estimate_min: 600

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
| `se/internal/hub` | 3,403 | 1,415 |
| `se/internal/module` | 492 | 204 |
| `se/internal/testkit/fakehub` | 394 | 163 |
| `se/internal/testkit/cost` | 359 | 149 |
| `se/internal/msg` | 543 | 225 |
| `se/internal/msg/contract` | 360 | 149 |
| `se/internal/msg/kit` | 278 | 115 |
| `se/internal/api` | 101 | 41 |
| `se/internal/mcp` | 375 | 155 |
| Sum | 6,305 | 2,616 |

## Moves

Each package is rewritten fresh from its tests and its contract, not trimmed: the trimming angle is used up (phase 1
of ch7/i2/research/half-the-code.md). The moves below are where the gain comes from.
- Generate from `internal/msg/contracts.cue` what is only a copy of it. These copies are the message types, the registry, and the op protocol of the module host (Op, OpReply and the pairing of remotePort and forward.do). The registry part is done in step 7 of the hub agent, not merged: branch half-hub, commit 8b25717a. Generated code does not count; the generator does. Keep the generator in the repository with a go:generate line and a test that the output is current.
- One router. The daemon, the static router (hub off) and the fake hub of the contract tests share the in-memory router of `static.go` (started in phase 1). Fold the lock map of FakeProcs into the fake machine's lock map.
- Rewrite `supervise.go` fresh from its tests: one state table for start, crash, restart and stop.
- Read the routes of each module from `module.yaml` through the resolver, instead of route tables in Go.
- mcp: build the tools from the registry in one loop; reuse the value correction of `internal/cli`.
- testkit/cost: one Cachegrind runner for Count and AtMostCommand. kit: one helper for its repeated checks.

## Steps

1. Branch from main. Name the branch `rd/rd1.1-hub`. Build `se` from it.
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

- The real hub tests run only with SE_REAL=1. Run them on a machine where they pass on main.
- The contract tests (tests/contracts, verify65) pin every message name and field.
- TestHostPartsAreTheModulesParts and the module-host tests pin process isolation of module parts.

## Done

The packages are at 2,616 lines or fewer, and every gate is green on the last commit.
Or: a report in `ch7/i2/research/half-spikes/RD1.1-report.md` gives the lines reached, what blocked each move, and
what would reach the target (proposals with their level and gain).

## Branch

Start from main. Push to `rd/rd1.1-hub` only. Do not merge. Do not open a pull request.
